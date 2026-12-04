package features

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
)

const diskShmTmpfsMagic = 0x01021994
const diskShmClaudeTarget = "/run/itos-container/credentials/claude-token"

var diskShmStagingSource = regexp.MustCompile(`^/dev/shm/(itos-container-[0-9a-f]{32})/claude-token$`)

// diskShmWorld is ID-CREDRUN-19's fixture: a private mount namespace in which
// /dev/shm is a root-owned sticky directory on the runner's disk filesystem.
// The runner's own /dev/shm is never touched.
type diskShmWorld struct {
	dir, namespace string
	hostBefore     []string
	hostAfter      []string
	capture        diskShmCapture
}

// diskShmCapture is what the local engine fixture saw on the disk-backed side
// when it answered create, before replying.
type diskShmCapture struct {
	taken               bool
	err                 error
	name                string
	sum                 [sha256.Size]byte
	mode                os.FileMode
	links, owner        uint64
	dirMode             os.FileMode
	dirOwner            uint64
	filesystem          int64
	filesystemAvailable bool
}

func (w *world) credentialRunDiskShmSteps(sc lifecycleStepRegistrar) {
	sc.Step(`^a private mount namespace for the product has a root-owned sticky /dev/shm on the runner's disk filesystem while the host's own /dev/shm stays tmpfs$`, w.diskShmNamespace)
	sc.Step(`^itos-container runs with "([^"]*)" inside that mount namespace as the host user$`, w.diskShmRun)
	sc.Step(`^the create request binds only that run's staged Claude file under /dev/shm read-only at the fixed Claude path$`, w.diskShmBinds)
	sc.Step(`^when the engine answered create the staged file on the disk-backed /dev/shm held the source's exact bytes as one mode-0400 link in a mode-0700 directory owned by the host UID$`, w.diskShmStaged)
	sc.Step(`^no staging directory remains on the disk-backed /dev/shm and none appeared on the host's own /dev/shm$`, w.diskShmAbsent)
}

// diskShmSudo runs one fixed host tool through the runner's sudo, as
// isolationSudo does, and keeps its output for the fixture's own checks.
func diskShmSudo(argv ...string) ([]byte, error) {
	if err := doctorRealGuard(); err != nil {
		return nil, err
	}
	cmd := exec.Command("sudo", append([]string{"-n", "--"}, argv...)...)
	cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LANG=C"}
	var out bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &out
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("required native fixture operation %s failed: %w", argv[0], err)
	}
	timer := time.AfterFunc(10*time.Second, func() { _ = cmd.Process.Kill() })
	defer timer.Stop()
	if err := cmd.Wait(); err != nil {
		return out.Bytes(), fmt.Errorf("required native fixture operation %s failed: %w: %s", argv[0], err, strings.TrimSpace(out.String()))
	}
	return out.Bytes(), nil
}

func (w *world) diskShmNamespace() error {
	if w.run == nil || w.doctor == nil || w.doctor.engine == nil || w.doctor.engine.offline == nil || w.credentials == nil {
		return errors.New("the disk-backed /dev/shm fixture extends the local owned run fixture of a credential approval checkout")
	}
	if err := doctorRealGuard(); err != nil {
		return err
	}
	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		return err
	}
	base := "/var/tmp/slice-84-" + hex.EncodeToString(random[:])
	s := &diskShmWorld{dir: base, namespace: base + ".ns"}
	w.diskShm = s
	// Registered first, so a setup that fails part-way still unwinds.
	w.doctor.cleanup = append(w.doctor.cleanup, func() {
		_, _ = diskShmSudo("umount", s.namespace)
		_, _ = diskShmSudo("rm", "-f", "--", s.namespace)
		_, _ = diskShmSudo("rm", "-rf", "--one-file-system", "--", s.dir)
	})
	for _, argv := range [][]string{
		{"install", "-d", "-m", "1777", "-o", "root", "-g", "root", s.dir},
		{"install", "-m", "0600", "-o", "root", "-g", "root", "/dev/null", s.namespace},
		{"unshare", "--mount=" + s.namespace, "--propagation", "private", "mount", "--bind", s.dir, "/dev/shm"},
	} {
		if _, err := diskShmSudo(argv...); err != nil {
			return err
		}
	}
	out, err := diskShmSudo("nsenter", "--mount="+s.namespace, "stat", "-f", "-c", "%t", "/dev/shm")
	if err != nil {
		return err
	}
	magic, err := strconv.ParseUint(strings.TrimSpace(string(out)), 16, 64)
	if err != nil || magic == diskShmTmpfsMagic {
		return fmt.Errorf("the namespace's /dev/shm is not on a disk filesystem: %q", out)
	}
	out, err = diskShmSudo("nsenter", "--mount="+s.namespace, "stat", "-c", "%U %a %F", "/dev/shm")
	if err != nil {
		return err
	}
	if strings.TrimSpace(string(out)) != "root 1777 directory" {
		return fmt.Errorf("the namespace's /dev/shm is not a root-owned sticky directory: %q", out)
	}
	host, err := diskShmFilesystem("/dev/shm")
	if err != nil || host != diskShmTmpfsMagic {
		return fmt.Errorf("the host's own /dev/shm is not tmpfs: %d %v", host, err)
	}
	s.hostBefore, err = diskShmNames("/dev/shm")
	return err
}

func diskShmNames(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names, err
}

func diskShmNode(info os.FileInfo) (links, owner uint64, ok bool) {
	raw := reflect.Indirect(reflect.ValueOf(info.Sys()))
	if !raw.IsValid() || raw.Kind() != reflect.Struct {
		return 0, 0, false
	}
	nlink, uid := raw.FieldByName("Nlink"), raw.FieldByName("Uid")
	if !nlink.IsValid() || !uid.IsValid() || !nlink.CanUint() || !uid.CanUint() {
		return 0, 0, false
	}
	return nlink.Uint(), uid.Uint(), true
}

// observe is called by the local engine fixture while it holds its lock and
// before it answers create. It reads the staged file from the disk side.
func (s *diskShmWorld) observe(host map[string]any) {
	mounts, _ := host["Mounts"].([]any)
	for _, raw := range mounts {
		m := object(raw)
		match := diskShmStagingSource.FindStringSubmatch(fmt.Sprint(m["Source"]))
		if m["Type"] != "bind" || match == nil {
			continue
		}
		c := &s.capture
		*c = diskShmCapture{taken: true, name: match[1]}
		directory := filepath.Join(s.dir, match[1])
		file := filepath.Join(directory, "claude-token")
		dirInfo, err := os.Lstat(directory)
		if err != nil {
			c.err = err
			return
		}
		info, err := os.Lstat(file)
		if err != nil {
			c.err = err
			return
		}
		data, err := os.ReadFile(file)
		if err != nil {
			c.err = err
			return
		}
		var ok, dirOK bool
		c.links, c.owner, ok = diskShmNode(info)
		_, c.dirOwner, dirOK = diskShmNode(dirInfo)
		if !ok || !dirOK {
			c.err = errors.New("staged file metadata is unavailable")
			return
		}
		c.sum, c.mode, c.dirMode = sha256.Sum256(data), info.Mode(), dirInfo.Mode()
		c.filesystem, c.err = diskShmFilesystem(s.dir)
		c.filesystemAvailable = c.err == nil
		return
	}
}

func (w *world) diskShmRun(args string) error {
	s := w.diskShm
	if s == nil || w.run == nil || w.doctor == nil || w.doctor.engine.offline == nil {
		return errors.New("the namespaced run needs the disk-backed /dev/shm fixture")
	}
	fields, err := commandWords(args)
	if err != nil {
		return err
	}
	separator := slices.Index(fields, "--")
	if len(fields) < 2 || fields[0] != "run" || separator < 0 || separator == len(fields)-1 {
		return fmt.Errorf("the namespaced run needs a run command with a workload: %q", args)
	}
	bin, err := w.sessionProbeBinary()
	if err != nil {
		return err
	}
	bin = w.egressController(bin)
	product, err := filepath.EvalSymlinks(bin)
	if err != nil {
		return err
	}
	env := append(w.env(), "SLICE_17_LOCAL_RUN=1", "SLICE_17_LOCAL_MOUNT_ROOT="+w.doctor.checkout)
	argv := append([]string{"-test.run=^TestLocalRunCommand$", "-test.count=1", "--"}, fields...)
	if err := doctorRealGuard(); err != nil {
		return err
	}
	if s.hostBefore, err = diskShmNames("/dev/shm"); err != nil {
		return err
	}
	approvalBefore, err := runTree(filepath.Dir(w.approval.record))
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	command := []string{"-n", "--", "nsenter", "--mount=" + s.namespace, "setpriv",
		"--reuid", strconv.Itoa(os.Getuid()), "--regid", strconv.Itoa(os.Getgid()), "--init-groups",
		"env", "-i"}
	command = append(append(append(command, env...), bin), argv...)
	p := &runProcess{approval: approvalBefore, cancel: func() {}, done: make(chan struct{}), start: time.Now(), count: w.doctor.engine.listener.connections.Load()}
	p.cmd = exec.Command("sudo", command...)
	p.cmd.Env = []string{"PATH=/usr/sbin:/usr/bin:/sbin:/bin", "LANG=C"}
	p.cmd.Dir = w.doctor.cwd
	p.cmd.Stdout, p.cmd.Stderr = &p.out, &p.err
	p.cmd.WaitDelay = time.Second

	// Hold the engine's request lock from before sudo starts until the product's
	// own PID is registered: no request is answered before its frozen argv is known.
	unlock := w.lockLocalAPI()
	if err := p.cmd.Start(); err != nil {
		unlock()
		return err
	}
	waited := make(chan struct{})
	go func() {
		_ = p.cmd.Wait()
		close(waited)
	}()
	pid, err := diskShmProduct(p.cmd.Process.Pid, product, waited)
	if err != nil {
		_ = p.cmd.Process.Kill()
		unlock()
		<-waited
		return err
	}
	a := w.doctor.engine.offline
	a.mu.Lock()
	a.expected[pid] = append([]string{}, fields[separator+1:]...)
	a.mu.Unlock()
	unlock()

	// The limit is startRun's. Cancelling the command would kill only sudo.
	timer := time.AfterFunc(8*time.Second, func() {
		if process, err := os.FindProcess(pid); err == nil {
			_ = process.Kill()
		}
	})
	<-waited
	timer.Stop()
	unlock = w.lockLocalAPI()
	close(p.done)
	unlock()
	r, err := w.finishRun(p)
	r.pid, r.journal = pid, nil
	for _, request := range w.doctor.engine.requests() {
		if request.PID == pid {
			r.journal = append(r.journal, request)
		}
	}
	w.run.results = append(w.run.results, r)
	w.stdout, w.stderr, w.exit = r.result.stdout, r.result.stderr, r.result.exit
	return err
}

// diskShmProduct walks sudo's descendants for the one process running the
// assembly. sudo forks its command; nsenter, setpriv and env exec in place.
func diskShmProduct(sudo int, product string, exited <-chan struct{}) (int, error) {
	deadline := time.Now().Add(2 * time.Second)
	for {
		queue, seen := []int{sudo}, map[int]bool{sudo: true}
		for len(queue) > 0 {
			pid := queue[0]
			queue = queue[1:]
			tasks, _ := filepath.Glob("/proc/" + strconv.Itoa(pid) + "/task/*/children")
			for _, task := range tasks {
				data, _ := os.ReadFile(task)
				for _, field := range strings.Fields(string(data)) {
					child, err := strconv.Atoi(field)
					if err != nil || seen[child] {
						continue
					}
					seen[child] = true
					queue = append(queue, child)
					if exe, err := os.Readlink("/proc/" + field + "/exe"); err == nil && exe == product {
						return child, nil
					}
				}
			}
		}
		select {
		case <-exited:
			return 0, errors.New("sudo exited before the product process was found")
		default:
		}
		if time.Now().After(deadline) {
			return 0, errors.New("no process running the product assembly appeared under sudo within 2 seconds")
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// diskShmCreate returns the journaled create request body of the run's worker.
func (w *world) diskShmCreate() (map[string]any, error) {
	w.doctor.engine.mu.Lock()
	journal := slices.Clone(w.doctor.engine.bodyJournal)
	w.doctor.engine.mu.Unlock()
	var found []map[string]any
	for i := 0; i < len(journal); i += 2 {
		var body map[string]any
		if json.Unmarshal([]byte(journal[i]), &body) == nil && object(body["Labels"])["io.itos-container.intent"] != nil && object(body["HostConfig"]) != nil {
			found = append(found, body)
		}
	}
	if len(found) != 1 {
		return nil, fmt.Errorf("the journal holds %d worker create requests, not one\n%s", len(found), w.report())
	}
	return found[0], nil
}

func (w *world) diskShmBinds() error {
	body, err := w.diskShmCreate()
	if err != nil {
		return err
	}
	host := object(body["HostConfig"])
	mounts, _ := host["Mounts"].([]any)
	if len(mounts) != 2 {
		return fmt.Errorf("create holds %d mounts, not the anchor and one credential file", len(mounts))
	}
	var binds []map[string]any
	for _, raw := range mounts {
		if m := object(raw); m["Type"] == "bind" {
			binds = append(binds, m)
		} else if m["Type"] != "volume" || m["Target"] != "/workspace" {
			return fmt.Errorf("create holds a mount that is neither the checkout anchor nor a bind: %v", m)
		}
	}
	if len(binds) != 1 {
		return fmt.Errorf("create holds %d bind mounts, not one", len(binds))
	}
	m := binds[0]
	match := diskShmStagingSource.FindStringSubmatch(fmt.Sprint(m["Source"]))
	if match == nil || m["ReadOnly"] != true || m["Target"] != diskShmClaudeTarget {
		return fmt.Errorf("the credential bind is not a read-only staged Claude file at the fixed path: %v", m)
	}
	token := fmt.Sprint(object(body["Labels"])["io.itos-container.intent"])
	path := filepath.Join(w.doctor.env["XDG_STATE_HOME"], "itos-container", "intents", w.approval.project, token+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var record struct {
		Credentials struct{ Directory string }
	}
	if err = json.Unmarshal(data, &record); err != nil {
		return err
	}
	if record.Credentials.Directory != "/dev/shm/"+match[1] {
		return fmt.Errorf("the bind's directory is not the run's recorded credentials directory: %q", record.Credentials.Directory)
	}
	return nil
}

func (w *world) diskShmStaged() error {
	s := w.diskShm
	if s == nil || !w.diskShmCaptured().taken {
		return errors.New("the fixture saw no staged Claude file when the engine answered create")
	}
	c := w.diskShmCaptured()
	if c.err != nil {
		return fmt.Errorf("the staged file could not be observed from the disk side: %w", c.err)
	}
	source, err := os.ReadFile(w.credentials.paths["claude-a"])
	if err != nil {
		return err
	}
	uid := uint64(os.Getuid())
	switch {
	case c.sum != sha256.Sum256(source):
		return errors.New("the staged file's bytes differ from the approved source's")
	case !c.filesystemAvailable || c.filesystem == diskShmTmpfsMagic:
		return fmt.Errorf("the staging side was not a disk filesystem: %d", c.filesystem)
	case !c.mode.IsRegular() || c.mode.Perm() != 0o400 || c.mode&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0:
		return fmt.Errorf("the staged file is not a regular mode-0400 file: %v", c.mode)
	case c.links != 1:
		return fmt.Errorf("the staged file has %d links", c.links)
	case !c.dirMode.IsDir() || c.dirMode.Perm() != 0o700 || c.dirMode&(os.ModeSetuid|os.ModeSetgid|os.ModeSticky) != 0:
		return fmt.Errorf("the staging directory is not mode 0700: %v", c.dirMode)
	case c.owner != uid || c.dirOwner != uid:
		return fmt.Errorf("the staged file or its directory is not owned by the host UID: %d %d", c.owner, c.dirOwner)
	}
	return nil
}

func (w *world) diskShmAbsent() error {
	s := w.diskShm
	if s == nil || !w.diskShmCaptured().taken {
		return errors.New("the fixture saw no staging directory to look for")
	}
	c := w.diskShmCaptured()
	left, err := diskShmNames(s.dir)
	if err != nil {
		return err
	}
	for _, name := range left {
		if strings.HasPrefix(name, "itos-container-") {
			return fmt.Errorf("staging %s remains on the disk-backed /dev/shm", name)
		}
	}
	if s.hostAfter, err = diskShmNames("/dev/shm"); err != nil {
		return err
	}
	for _, names := range [][]string{s.hostBefore, s.hostAfter} {
		if slices.Contains(names, c.name) {
			return fmt.Errorf("staging %s appeared on the host's own /dev/shm", c.name)
		}
	}
	return nil
}

// diskShmCaptured reads the capture under the lock the engine fixture holds
// while it takes it.
func (w *world) diskShmCaptured() diskShmCapture {
	a := w.doctor.engine.offline
	a.mu.Lock()
	defer a.mu.Unlock()
	return w.diskShm.capture
}
