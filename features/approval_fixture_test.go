package features

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
)

type approvalWorld struct {
	policyVersion                            int
	allow                                    []string
	open                                     bool // slice-106: network.mode open
	settings                                 map[string]any
	recorded                                 map[string]any // the settings of the record seeded last, which status shows
	showsRecorded                            bool
	prior                                    map[string]any
	project, fingerprint, record, generation string
	before                                   map[string]string
	recordBefore                             []byte
	recordInfo                               os.FileInfo
	results                                  []doctorResult
	beforeReview                             string
	mode, condition, uid, gid, location      string
	contract                                 map[string]any
	secondRoot, firstRecord                  string
	firstBytes                               []byte
	literal                                  string
	home                                     map[string]any
	checkout                                 map[string]any // the run's own checkout identity, which settings schema 2 no longer holds
	legacy                                   bool           // slice-102: the oracle calculates canonical settings schema 1, as a record written before it
	projectRoot                              string         // slice-102: the named main clone, when the run's own checkout is another
	extra                                    []string       // slice-102: arguments that follow "approve"
}

func approvalJSON(value any) []byte { b, _ := json.Marshal(value); return b }
func approvalHash(value any) string {
	sum := sha256.Sum256(approvalJSON(value))
	return hex.EncodeToString(sum[:])
}
func approvalClone(value map[string]any) map[string]any {
	var out map[string]any
	_ = json.Unmarshal(approvalJSON(value), &out)
	return out
}

func (w *world) approvalCheckout() error {
	if err := w.doctorCheckout(); err != nil {
		return err
	}
	if err := w.doctorUsers(strconv.Itoa(os.Geteuid()), strconv.Itoa(os.Geteuid())); err != nil {
		return err
	}
	if err := w.doctorLocalAPI(false); err != nil {
		return err
	}
	w.approval = &approvalWorld{uid: strconv.Itoa(os.Geteuid()), gid: strconv.Itoa(os.Getegid())}
	for _, key := range []string{"USER", "LOGNAME", "UID", "GID", "SUDO_UID", "SUDO_GID"} {
		w.doctor.env[key] = ""
	}
	return w.approvalOracle()
}

// This oracle uses only fixture inputs and independent filesystem observations.
// It never calls the product's canonicalizer or requires a successful doctor.
func (w *world) approvalOracle() error {
	a, d := w.approval, w.doctor
	checkout, err := doctorCheckoutIdentity(d.checkout)
	if err != nil {
		return err
	}
	name := d.manifest["name"]
	workspace, ok := d.manifest["workspaceFolder"]
	if !ok {
		workspace = "/workspace"
	}
	env, ok := d.manifest["containerEnv"]
	if !ok {
		env = map[string]any{}
	}
	path := ".devcontainer/devcontainer.json"
	data, err := os.ReadFile(filepath.Join(d.checkout, "itos-container.yaml"))
	if err != nil {
		return err
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "manifest:") {
			path = strings.TrimSpace(strings.TrimPrefix(line, "manifest:"))
		}
	}
	d.engine.mu.Lock()
	id := d.engine.info["ID"]
	imageID := d.engine.image["Id"]
	d.engine.mu.Unlock()
	endpoint := d.env["DOCKER_HOST"]
	d.engine.mu.Lock()
	engineArchitecture, imageArchitecture := fixtureArchitecture(d.engine.info["Architecture"]), fixtureArchitecture(d.engine.image["Architecture"])
	d.engine.mu.Unlock()
	a.settings = map[string]any{"schema": 1, "profile": "offline-v1", "host": map[string]any{"uid": a.uid, "gid": a.gid}, "checkout": checkout,
		"engine":   map[string]any{"endpoint": endpoint, "id": id, "os": "linux", "architecture": engineArchitecture},
		"policy":   map[string]any{"version": 1, "manifest": path, "network": map[string]any{"mode": "offline"}},
		"manifest": map[string]any{"name": name, "image": d.manifest["image"], "workspaceFolder": workspace, "containerEnv": env, "containerUser": a.uid, "remoteUser": a.uid, "configuration": approvalClone(d.manifest)},
		"image":    map[string]any{"reference": d.manifest["image"], "id": imageID, "os": "linux", "architecture": imageArchitecture}}
	a.checkout = approvalClone(checkout)
	// The merged devcontainer configuration, its feature digests and its lock file
	// (slice-97), calculated from the fake CLI's report and the fixture's files.
	member, err := w.devcontainerMember()
	if err != nil {
		return err
	}
	a.settings["devcontainer"] = member
	if a.policyVersion != 0 {
		a.settings["policy"].(map[string]any)["version"] = a.policyVersion
	}
	if a.allow != nil {
		// Canonical approval bytes sort names independently of the request's
		// order. Keep the input intact for the scenario's later comparisons.
		allow := slices.Clone(a.allow)
		slices.Sort(allow)
		a.settings["profile"] = "allowlist-v1"
		a.settings["policy"].(map[string]any)["network"] = map[string]any{"mode": "allowlist", "allow": allow}
		a.settings["proxy"] = map[string]any{"image": busyboxFixturePin}
	}
	if a.open {
		// slice-106: open mode binds the mode and the proxy's pinned image, as the allowlist does.
		a.settings["profile"] = "open-v1"
		a.settings["policy"].(map[string]any)["network"] = map[string]any{"mode": "open"}
		a.settings["proxy"] = map[string]any{"image": busyboxFixturePin}
	}
	if w.credentialApproval != nil {
		w.credentialApprovalSettings()
	}
	if a.home != nil {
		// The harness-home profiles name the home object in the profile.
		a.settings["profile"] = strings.TrimSuffix(a.settings["profile"].(string), "-v1") + "-home-v1"
		a.settings["home"] = approvalClone(map[string]any{"home": a.home})["home"]
	}
	if !a.legacy {
		// slice-102: the project key keeps its mechanics and names the main clone; the
		// fingerprint holds no location of the clone that is run.
		if err := w.slice102Settings(); err != nil {
			return err
		}
		if a.projectRoot != "" {
			if checkout, err = doctorCheckoutIdentity(a.projectRoot); err != nil {
				return err
			}
		}
	}
	a.fingerprint = "sha256:" + approvalHash(a.settings)
	a.project = approvalHash(map[string]any{"schema": 1, "uid": a.uid, "checkout": checkout})
	state := d.env["XDG_STATE_HOME"]
	if state == "" {
		state = filepath.Join(d.env["HOME"], ".local/state")
	}
	a.record = filepath.Join(state, "itos-container", "approvals", a.project, "current.json")
	return nil
}

func (w *world) approvalSeed(generation string, changed bool) error {
	if err := w.approvalOracle(); err != nil {
		return err
	}
	a := w.approval
	settings := approvalClone(a.settings)
	if changed {
		m := settings["manifest"].(map[string]any)
		m["containerEnv"] = map[string]any{"APP": "old"}
		m["workspaceFolder"] = "/workspace/old"
	}
	record := map[string]any{"schema": 1, "project": a.project, "generation": generation, "fingerprint": "sha256:" + approvalHash(settings), "settings": settings}
	if err := writeManifestFixture(a.record, approvalJSON(record), 0600); err != nil {
		return err
	}
	a.prior = settings
	a.generation = generation
	if w.credentialApproval != nil {
		if err := w.seedControlLocations(); err != nil {
			return err
		}
	}
	return w.approvalCapture()
}

func (w *world) approvalCapture() error {
	a := w.approval
	var err error
	a.before, err = doctorTree(w.dir)
	if w.credentialApproval != nil {
		a.before, err = w.credentialApprovalTree()
	}
	if err != nil {
		return err
	}
	a.recordBefore = nil
	a.recordInfo, _ = os.Lstat(a.record)
	if a.recordInfo != nil && a.recordInfo.Mode().IsRegular() {
		a.recordBefore, _ = os.ReadFile(a.record)
	}
	return nil
}
func (w *world) approvalManifest() error {
	path, err := w.devcontainerManifestPath()
	if err != nil {
		path = ".devcontainer/devcontainer.json"
	}
	return writeManifestFixture(filepath.Join(w.doctor.checkout, path), approvalJSON(w.doctor.manifest), 0600)
}
func (w *world) approvalState(state string) error {
	switch state {
	case "missing":
		return nil
	case "matching":
		return w.approvalSeed("1", false)
	case "changed", "historical A with active B":
		return w.approvalSeed("2", true)
	case "invalid":
		return w.approvalDefect("truncated JSON")
	case "matching only in the checkout":
		if err := w.approvalSeed("1", false); err != nil {
			return err
		}
		if err := os.Rename(filepath.Dir(filepath.Dir(filepath.Dir(w.approval.record))), filepath.Join(w.doctor.checkout, "itos-container")); err != nil {
			return err
		}
		return w.approvalCapture()
	default:
		return fmt.Errorf("unknown state %q", state)
	}
}
func (w *world) approvalDefect(defect string) error {
	if err := w.approvalSeed("1", false); err != nil {
		return err
	}
	a := w.approval
	data := a.recordBefore
	var obj map[string]any
	_ = json.Unmarshal(data, &obj)
	switch defect {
	case "truncated JSON":
		data = []byte(`{"schema":`)
	case "duplicate decoded member":
		data = append([]byte(`{"sch\u0065ma":1,`), data[1:]...)
	case "unknown schema or member":
		obj["extra"] = true
		data = approvalJSON(obj)
	case "noncanonical JSON bytes":
		data = append(data, '\n')
	case "invalid generation":
		obj["generation"] = "01"
		data = approvalJSON(obj)
	case "fingerprint does not hash settings":
		obj["fingerprint"] = "sha256:" + strings.Repeat("0", 64)
		data = approvalJSON(obj)
	case "project does not hash host and checkout":
		obj["project"] = strings.Repeat("0", 64)
		data = approvalJSON(obj)
	case "settings belong to another effective UID":
		s := obj["settings"].(map[string]any)
		s["host"].(map[string]any)["uid"] = "999999"
		obj["fingerprint"] = "sha256:" + approvalHash(s)
		data = approvalJSON(obj)
	case "record larger than 1 MiB":
		data = []byte(strings.Repeat(" ", 1024*1024+1))
	case "record deeper than 32 levels":
		data = []byte(strings.Repeat("[", 33) + "0" + strings.Repeat("]", 33))
	default:
		if err := approvalNetworkDefect(obj["settings"].(map[string]any), defect); err != nil {
			return err
		}
		obj["fingerprint"] = "sha256:" + approvalHash(obj["settings"])
		data = approvalJSON(obj)
	}
	if err := os.WriteFile(a.record, data, 0600); err != nil {
		return err
	}
	return w.approvalCapture()
}

func (w *world) approvalEdit(edit string) error {
	d := w.doctor
	switch edit {
	case "reorder YAML and JSON keys and add comments and whitespace":
		if err := os.WriteFile(filepath.Join(d.checkout, "itos-container.yaml"), []byte("# request\nnetwork: {mode: offline}\nmanifest: .devcontainer/devcontainer.json\nversion: 1\n"), 0600); err != nil {
			return err
		}
		data := approvalJSON(d.manifest)
		return os.WriteFile(filepath.Join(d.checkout, ".devcontainer/devcontainer.json"), append([]byte("// comment\n"), data...), 0600)
	case "spell default workspace and empty environment explicitly":
		d.manifest["workspaceFolder"] = "/workspace"
		d.manifest["containerEnv"] = map[string]string{}
	case "omit both manifest users that equal the effective host UID":
		delete(d.manifest, "containerUser")
		delete(d.manifest, "remoteUser")
	case "change JSON string escaping without changing decoded values":
		data := strings.ReplaceAll(string(approvalJSON(d.manifest)), "worker", `\u0077orker`)
		return os.WriteFile(filepath.Join(d.checkout, ".devcontainer/devcontainer.json"), []byte(data), 0600)
	case "change unused editor and accepted image-label display data":
		d.manifest["customizations"] = map[string]any{"vscode": map[string]any{}}
		d.engine.config()["Labels"] = map[string]string{"devcontainer.metadata": `[{"name":"display"}]`}
	case "change Git HEAD, origin and an ordinary source file":
		for name, data := range map[string]string{".git/HEAD": "ref: refs/heads/other\n", ".git/config": "[core]\nbare=false\n[remote \"origin\"]\nurl=example.test/repo\n", "source.go": "package fixture\n"} {
			if err := os.WriteFile(filepath.Join(d.checkout, name), []byte(data), 0600); err != nil {
				return err
			}
		}
		return nil
	case "negotiate another supported Engine API version":
		d.engine.version["ApiVersion"] = "1.55"
	case "change the literal application environment", "the manifest environment":
		d.manifest["containerEnv"] = map[string]string{"APP": "new value"}
	case "select an existing nested workspace":
		d.manifest["workspaceFolder"] = "/workspace/nested"
		if err := os.Mkdir(filepath.Join(d.checkout, "nested"), 0700); err != nil {
			return err
		}
	case "change the manifest display name":
		d.manifest["name"] = "quoted \\\" <>&\u2028"
	case "select an identical manifest at another path", "the policy manifest path":
		if err := writeManifestFixture(filepath.Join(d.checkout, "other.json"), approvalJSON(d.manifest), 0600); err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(d.checkout, "itos-container.yaml"), []byte("version: 1\nmanifest: other.json\nnetwork: {mode: offline}\n"), 0600)
	case "request and inspect another pinned image digest":
		d.image = "worker.test/agent@sha256:" + strings.Repeat("c", 64)
		d.manifest["image"] = d.image
		d.engine.expectedImage = d.image
		d.engine.image["RepoDigests"] = []string{d.image}
	case "observe another config digest for the image", "the selected image config ID":
		d.engine.image["Id"] = "sha256:" + strings.Repeat("c", 64)
	case "observe another daemon at the same endpoint", "daemon ID":
		d.engine.info["ID"] = "engine-B"
	case "select another outside socket for the same daemon":
		old := d.engine
		if err := w.doctorLocalAPI(false); err != nil {
			return err
		}
		d.cleanup = append(d.cleanup, old.close)
	case "socket device/inode":
		return d.engine.replaceSocket()
	case "the active approval record":
		// the same settings, but the stored record is no longer one any approval could have written
		if err := os.WriteFile(w.approval.record, []byte(`{"schema":`), 0600); err != nil {
			return err
		}
		return w.approvalCapture()
	case "checkout root":
		old := d.checkout + "-old"
		if err := os.Rename(d.checkout, old); err != nil {
			return err
		}
		if err := w.writeDoctorCheckout(d.checkout); err != nil {
			return err
		}
		d.env["ITOS_ROOT"] = d.checkout
		d.replacement = d.checkout
		var err error
		d.replacementSnapshot, err = doctorTree(d.checkout)
		return err
	case "embedded .git":
		if err := os.Rename(filepath.Join(d.checkout, ".git"), filepath.Join(w.dir, "git-old")); err != nil {
			return err
		}
		if err := w.writeDoctorCheckout(d.checkout); err != nil {
			return err
		}
		d.replacement = d.checkout
		var err error
		d.replacementSnapshot, err = doctorTree(d.checkout)
		return err
	default:
		return w.approvalNetworkEdit(edit)
	}
	return w.approvalManifest()
}

func (w *world) approvalUnsafe(layout string) error {
	if err := w.approvalSeed("1", false); err != nil {
		return err
	}
	a, d := w.approval, w.doctor
	managed := filepath.Join(d.env["XDG_STATE_HOME"], "itos-container")
	target := filepath.Join(w.dir, "outside-target")
	switch layout {
	case "XDG_STATE_HOME beneath the checkout":
		d.env["XDG_STATE_HOME"] = filepath.Join(d.checkout, "state")
	case "a symlinked state ancestor":
		if err := os.Rename(d.env["XDG_STATE_HOME"], target); err != nil {
			return err
		}
		if err := os.Symlink(target, d.env["XDG_STATE_HOME"]); err != nil {
			return err
		}
	case "itos-container is a symlink", "approvals project directory is a symlink", "current.json is a symlink":
		path := managed
		if layout == "approvals project directory is a symlink" {
			path = filepath.Dir(a.record)
		}
		if layout == "current.json is a symlink" {
			path = a.record
		}
		if err := os.Rename(path, target); err != nil {
			return err
		}
		if err := os.Symlink(target, path); err != nil {
			return err
		}
	case "current.json is a FIFO":
		if err := os.Remove(a.record); err != nil {
			return err
		}
		if err := approvalFIFO(a.record); err != nil {
			return err
		}
	case "current.json has a second hard link":
		if err := os.Link(a.record, target); err != nil {
			return err
		}
	case "managed directory mode is 0777":
		if err := os.Chmod(managed, 0777); err != nil {
			return err
		}
	case "current.json mode is 0644":
		if err := os.Chmod(a.record, 0644); err != nil {
			return err
		}
	default:
		return fmt.Errorf("unknown unsafe fixture %q", layout)
	}
	if err := w.approvalOracle(); err != nil {
		return err
	}
	return w.approvalCapture()
}

func (w *world) approvalSameTree() error {
	actual, err := doctorTree(w.dir)
	if w.credentialApproval != nil {
		actual, err = w.credentialApprovalTree()
	}
	if err != nil {
		return err
	}
	expected := w.approval.before
	if expected == nil {
		expected = w.doctor.snapshot
	}
	if !reflect.DeepEqual(actual, expected) {
		return fmt.Errorf("approval changed checkout/host entries")
	}
	return nil
}

// fixtureArchitecture names what an Engine API fixture reports, as the oracle
// records it: the Go spelling, with amd64 for a fixture that reports nothing.
func fixtureArchitecture(reported any) string {
	switch reported {
	case "x86_64", nil, "":
		return "amd64"
	case "aarch64":
		return "arm64"
	}
	value, _ := reported.(string)
	return value
}
