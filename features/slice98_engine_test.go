package features

// slice-98's real-engine rows (offline.feature, ID-OFFLINE-39 to 41): the real pinned devcontainer
// CLI and the host's Docker, in the CI engine tier. The CLI would pull the fixture image if it were
// named by repository@digest, so a row tags the cached image and names the tag (bug-23); the approval
// pins the image ID. A row approves through the product itself, at a terminal that answers yes (no
// fingerprint approves a devcontainer configuration), so no oracle stands between the real engine
// and the run.

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"os"

	"github.com/cucumber/godog"
)

const slice98Repo = "itos-container-slice98"

// slice98Script reports what the hardened container looks like from inside, after the harness has
// looked at the container from outside and released it by creating the file "go" in the checkout.
const slice98Script = `while [ ! -e go ]; do sleep 0.1; done
echo "rootopts:$(awk '$2=="/"{print $4}' /proc/mounts | tail -1)"
for d in /tmp /var/devcontainer; do if test -w "$d"; then echo "writable:$d"; else echo "readonly:$d"; fi; done
echo "home:$HOME"
if test -w "$HOME"; then echo "writable:home"; else echo "readonly:home"; fi
for d in /tmp "$HOME"; do
  case "$d" in /tmp) n=/tmp;; *) n=home;; esac
  printf '#!/bin/sh\nexit 0\n' > "$d/slice98-exec" && chmod +x "$d/slice98-exec"
  if "$d/slice98-exec" 2>/dev/null; then echo "exec:$n"; else echo "noexec:$n"; fi
  rm -f "$d/slice98-exec"
done
echo "cap:$(grep CapEff /proc/self/status | cut -f2)"
echo "nnp:$(grep NoNewPrivs /proc/self/status | cut -f2)"
echo "net:$(ls /sys/class/net | tr '\n' ' ')"
if nslookup example.com >/dev/null 2>&1; then echo "dns:resolved"; else echo "dns:none"; fi`

type slice98Process struct {
	cmd      *exec.Cmd
	out, err bytes.Buffer
	cancel   context.CancelFunc
	done     chan struct{}
}

func (w *world) slice98Start(args ...string) (*slice98Process, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	p := &slice98Process{cancel: cancel, done: make(chan struct{})}
	p.cmd = exec.CommandContext(ctx, w.bin, args...)
	p.cmd.Env, p.cmd.Dir = w.env(), w.doctor.cwd
	p.cmd.Stdout, p.cmd.Stderr = &p.out, &p.err
	p.cmd.WaitDelay = time.Second
	if err := w.startLocalCommand(p.cmd); err != nil {
		cancel()
		return nil, err
	}
	go func() { _ = p.cmd.Wait(); close(p.done) }()
	return p, nil
}

func (w *world) slice98Finish(p *slice98Process) {
	<-p.done
	p.cancel()
	w.stdout, w.stderr, w.exit = p.out.String(), p.err.String(), p.cmd.ProcessState.ExitCode()
}

// slice98Product runs one product command to its end.
func (w *world) slice98Product(args ...string) error {
	p, err := w.slice98Start(args...)
	if err != nil {
		return err
	}
	w.slice98Finish(p)
	return nil
}

// slice98Images is the engine's image tags and their IDs.
func (w *world) slice98Images() (map[string]string, error) {
	var list []struct {
		ID       string `json:"Id"`
		RepoTags []string
	}
	if err := w.doctor.real.read("/images/json", &list, 200); err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, image := range list {
		for _, tag := range image.RepoTags {
			out[tag] = image.ID
		}
	}
	return out, nil
}

func (w *world) slice98Call(method, path string) (int, error) {
	request, err := http.NewRequest(method, "http://engine"+path, nil)
	if err != nil {
		return 0, err
	}
	response, err := w.doctor.real.client.Do(request)
	if err != nil {
		return 0, err
	}
	_ = response.Body.Close()
	return response.StatusCode, nil
}

// slice98Approved tags the fixture image, names the tag in the project's file and approves the
// result through the product, so the run that follows finds a matching approval.
func (w *world) slice98Approved() error {
	if err := w.slice98Tagged(); err != nil {
		return err
	}
	if err := w.slice98Person(); err != nil {
		return err
	}
	if w.exit != 0 {
		return fmt.Errorf("approve at a terminal failed\n%s", w.report())
	}
	return nil
}

// slice98Tagged tags the fixture image, registers the row's cleanup of what the run starts and builds,
// and names the tag in the project's file. A row that copies the checkout does this first.
func (w *world) slice98Tagged() error {
	d := w.doctor
	before, err := w.slice98Images()
	if err != nil {
		return err
	}
	tag := fmt.Sprintf("%d", time.Now().UnixNano())
	ref := slice98Repo + ":" + tag
	if err := w.slice111Tag(slice98Repo, tag); err != nil {
		return err
	}
	d.cleanup = append(d.cleanup, func() {
		// Every container the row or the product started, labeled or not, goes before the images do.
		w.slice98RemoveContainers(ref, d.imageID)
		_, _ = w.slice98Call("DELETE", "/images/"+url.PathEscape(ref)+"?noprune=1")
		after, err := w.slice98Images()
		if err != nil {
			return
		}
		// The CLI builds an image of its own for the user it runs as; none outlives the row.
		for name := range after {
			if _, existed := before[name]; !existed && strings.HasPrefix(name, "vsc-") {
				_, _ = w.slice98Call("DELETE", "/images/"+url.PathEscape(name)+"?noprune=1")
			}
		}
	})
	d.image = ref
	d.manifest["image"] = ref
	return w.approvalManifest()
}

// slice98Person approves as the person does, at a terminal that answers yes: no fingerprint
// approves a devcontainer configuration.
func (w *world) slice98Person() error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, w.bin, "approve")
	cmd.Env, cmd.Dir = w.env(), w.doctor.cwd
	cmd.WaitDelay = time.Second
	var out, errs bytes.Buffer
	cmd.Stderr = &errs
	release, err := attachPerson(cmd, &out)
	if err != nil {
		return err
	}
	if err := w.startLocalCommand(cmd); err != nil {
		return err
	}
	drained := release()
	_ = cmd.Wait()
	<-drained
	w.stdout, w.stderr, w.exit = out.String(), errs.String(), cmd.ProcessState.ExitCode()
	return nil
}

// slice98RemoveContainers force-removes every container made from one of the images, or from an
// image built on them, and every one carrying the run label's key.
func (w *world) slice98RemoveContainers(images ...string) {
	for _, filter := range []map[string][]string{{"ancestor": images}, {"label": {"itos-container.run"}}} {
		raw, err := json.Marshal(filter)
		if err != nil {
			continue
		}
		var list []struct {
			ID string `json:"Id"`
		}
		if w.doctor.real.read("/containers/json?all=1&filters="+url.QueryEscape(string(raw)), &list, 200) != nil {
			continue
		}
		for _, c := range list {
			_, _ = w.slice98Call("DELETE", "/containers/"+c.ID+"?force=1")
		}
	}
}

// slice98Labeled is the engine's containers carrying the run label's key, running or not.
func (w *world) slice98Labeled() ([]string, error) {
	filters := url.QueryEscape(`{"label":["itos-container.run"]}`)
	var list []struct {
		ID string `json:"Id"`
	}
	if err := w.doctor.real.read("/containers/json?all=1&filters="+filters, &list, 200); err != nil {
		return nil, err
	}
	var ids []string
	for _, c := range list {
		ids = append(ids, c.ID)
	}
	return ids, nil
}

func (w *world) slice98Steps2(sc *godog.ScenarioContext) {
	var inspected struct {
		HostConfig struct {
			ReadonlyRootfs bool
			CapDrop        []string
			SecurityOpt    []string
			NetworkMode    string
			PidsLimit      *int64
		}
	}
	sc.Step(`^the product runs the offline isolation probe through the devcontainer CLI$`, func() error {
		if err := w.slice98Approved(); err != nil {
			return err
		}
		p, err := w.slice98Start("run", "--", "sh", "-c", slice98Script+w.slice111State().probe)
		if err != nil {
			return err
		}
		// The container exists once up has finished; read it from outside, then release the probe.
		deadline := time.Now().Add(90 * time.Second)
		for {
			select {
			case <-p.done:
				w.slice98Finish(p)
				return fmt.Errorf("the run ended before its container could be inspected\n%s", w.report())
			default:
			}
			ids, err := w.slice98Labeled()
			if err != nil {
				p.cancel()
				return err
			}
			if len(ids) == 1 {
				if err := w.doctor.real.read("/containers/"+ids[0]+"/json", &inspected, 200); err != nil {
					p.cancel()
					return err
				}
				if err := w.doctor.real.read("/containers/"+ids[0]+"/json", &w.slice111State().host, 200); err != nil {
					p.cancel()
					return err
				}
				break
			}
			if time.Now().After(deadline) {
				p.cancel()
				return fmt.Errorf("no container carried the run's label within 90 seconds")
			}
			time.Sleep(500 * time.Millisecond)
		}
		if err := os.WriteFile(filepath.Join(w.doctor.checkout, "go"), nil, 0o600); err != nil {
			p.cancel()
			return err
		}
		w.slice98Finish(p)
		return nil
	})
	sc.Step(`^the probe reports a read-only root, a writable "/tmp", "/var/devcontainer" and home, an empty effective capability set and no_new_privs set$`, func() error {
		// Whole lines: "noexec:/tmp" contains "exec:/tmp", so a substring would pass a noexec mount.
		report := slice98Lines(w.stdout)
		for _, want := range []string{"writable:/tmp", "writable:/var/devcontainer", "cap:0000000000000000", "nnp:1"} {
			if !report[want] {
				return fmt.Errorf("the probe's report lacks the line %q\n%s", want, w.report())
			}
		}
		if !report["rootopts:ro"] && !slice98LinePrefixed(w.stdout, "rootopts:ro,") {
			return fmt.Errorf("the probe saw a root that is not read-only\n%s", w.report())
		}
		// A temporary binary must run from /tmp and from home: go test and go run write one and run it.
		for _, want := range []string{"exec:/tmp", "exec:home"} {
			if !report[want] {
				return fmt.Errorf("the probe could not execute a binary it wrote: lacks the line %q\n%s", want, w.report())
			}
		}
		for line := range report {
			if strings.HasPrefix(line, "noexec:") {
				return fmt.Errorf("the probe found a mount that refuses execution: %q\n%s", line, w.report())
			}
		}
		if !report["writable:home"] {
			return fmt.Errorf("the probe's home is not writable\n%s", w.report())
		}
		return nil
	})
	sc.Step(`^the probe reports no network interface but loopback and no name resolution$`, func() error {
		report := slice98Lines(w.stdout)
		if !report["net:lo "] || !report["dns:none"] {
			return fmt.Errorf("the probe saw a network or name resolution\n%s", w.report())
		}
		return nil
	})
	sc.Step(`^the engine inspects the container with ReadonlyRootfs, CapDrop ALL, no-new-privileges, NetworkMode none and a PidsLimit of 4096$`, func() error {
		h := inspected.HostConfig
		okCap := len(h.CapDrop) == 1 && strings.EqualFold(h.CapDrop[0], "ALL")
		okOpt := false
		for _, o := range h.SecurityOpt {
			okOpt = okOpt || strings.HasPrefix(o, "no-new-privileges")
		}
		if !h.ReadonlyRootfs || !okCap || !okOpt || h.NetworkMode != "none" || h.PidsLimit == nil || *h.PidsLimit != 4096 {
			return fmt.Errorf("the container's host config is %+v", h)
		}
		return nil
	})
	sc.Step(`^the product returns zero and no container carries the run's label$`, func() error { return w.slice98ExitAndGone(0) })

	sc.Step(`^the product runs the offline argument probe through the devcontainer CLI and it exits with (\d+)$`, func(code int) error {
		if err := w.buildOfflineProbe(); err != nil {
			return err
		}
		if err := w.slice98Approved(); err != nil {
			return err
		}
		// /etc/environment is the empty file the product mounts for the CLI path: the command ran
		// in the container the product configured when it is writable, and exits 99 when it is not.
		args := []string{"run", "--", "sh", "-c", fmt.Sprintf(`test -w /etc/environment || exit 99; ./slice-10-probe argv "$@"; exit %d`, code), "sh"}
		if err := w.slice98Product(append(args, w.offline.arguments...)...); err != nil {
			return err
		}
		w.offline.stdout, w.offline.exit = []byte(w.stdout), w.exit
		return nil
	})
	sc.Step(`^the product exits with (\d+) and no container carries the run's label$`, func(code int) error { return w.slice98ExitAndGone(code) })

	sc.Step(`^its configuration sets "([^"]*)" to "([^"]*)"$`, func(key, value string) error {
		w.doctor.manifest[key] = value
		if key == "remoteUser" {
			// ID-OFFLINE-44 reads the user and group the probe ran as.
			w.slice111Probe(`echo "ids:$(id -u):$(id -g)"`)
		}
		return w.approvalManifest()
	})
	sc.Step(`^the product runs "([^"]*)" through the devcontainer CLI$`, func(command string) error {
		if w.slice117World != nil {
			// slice-117: the row keeps its own Node image.
			return w.slice117Run(append([]string{"run", "--"}, strings.Fields(command)...)...)
		}
		if err := w.slice98Approved(); err != nil {
			return err
		}
		return w.slice98Product(append([]string{"run", "--"}, strings.Fields(command)...)...)
	})
	sc.Step(`^the product exits with (\d+)$`, func(code int) error { return w.exitsWith(code) })
	sc.Step(`^the post-create command succeeded in the hardened container$`, func() error {
		if w.exit != 0 {
			return fmt.Errorf("the run failed, so up did not finish its post-create command\n%s", w.report())
		}
		return nil
	})
}

func (w *world) slice98ExitAndGone(code int) error {
	if err := w.exitsWith(code); err != nil {
		return err
	}
	ids, err := w.slice98Labeled()
	if err != nil {
		return err
	}
	if len(ids) != 0 {
		return fmt.Errorf("the containers %v still carry the run's label", ids)
	}
	return nil
}

// slice98Lines is the set of whole lines of a probe's report.
func slice98Lines(report string) map[string]bool {
	lines := map[string]bool{}
	for _, line := range strings.Split(report, "\n") {
		lines[line] = true
	}
	return lines
}

// slice98LinePrefixed is whether some whole line of the report starts with prefix.
func slice98LinePrefixed(report, prefix string) bool {
	for _, line := range strings.Split(report, "\n") {
		if strings.HasPrefix(line, prefix) {
			return true
		}
	}
	return false
}
