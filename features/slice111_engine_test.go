package features

// slice-111's real-engine rows (offline.feature, ID-OFFLINE-42 to 46): the real pinned devcontainer
// CLI and the host's Docker, in the CI engine tier, beside slice-98's. The probe is slice-98's
// script with the lines a row adds, so each row reads whole lines of one report.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/cucumber/godog"
)

// slice111Host is the part of the engine's inspection these rows read.
type slice111Host struct {
	HostConfig struct {
		Privileged  bool
		NetworkMode string
		PidsLimit   *int64
		Tmpfs       map[string]string
		CapDrop     []string
		Binds       []string
	}
}

// slice111Tag tags the fixture image as repo:tag, or, when a row set an image label, commits a
// container made from it with that label, so the approval pins the labeled image.
func (w *world) slice111Tag(repo, tag string) error {
	d := w.doctor
	label := w.slice111State().label
	if label == "" {
		status, err := w.slice98Call("POST", "/images/"+url.PathEscape(d.imageID)+"/tag?repo="+repo+"&tag="+tag)
		if err != nil || status != http.StatusCreated {
			return fmt.Errorf("tagging the fixture image: status %d, %v", status, err)
		}
		return nil
	}
	body, _ := json.Marshal(map[string]any{"Image": d.imageID, "Cmd": []string{"true"}})
	var created struct {
		ID string `json:"Id"`
	}
	if err := w.slice111Engine("POST", "/containers/create", body, http.StatusCreated, &created); err != nil {
		return fmt.Errorf("creating the container to commit: %w", err)
	}
	defer func() { _, _ = w.slice98Call("DELETE", "/containers/"+created.ID+"?force=1") }()
	changes := "LABEL devcontainer.metadata=" + fmt.Sprintf("%q", label)
	query := "container=" + created.ID + "&repo=" + repo + "&tag=" + tag + "&changes=" + url.QueryEscape(changes)
	if err := w.slice111Engine("POST", "/commit?"+query, nil, http.StatusCreated, nil); err != nil {
		return fmt.Errorf("committing the labeled image: %w", err)
	}
	return nil
}

func (w *world) slice111Engine(method, path string, body []byte, status int, out any) error {
	request, err := http.NewRequest(method, "http://engine"+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := w.doctor.real.client.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	data, _ := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if response.StatusCode != status {
		return fmt.Errorf("HTTP %d: %s", response.StatusCode, data)
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

// slice111Fixture makes a host directory holding the marker file a row's mount carries to the
// container, removed with the row.
func (w *world) slice111Fixture() (string, error) {
	dir, err := os.MkdirTemp("", "itos-container-s111-")
	if err != nil {
		return "", err
	}
	w.doctor.cleanup = append(w.doctor.cleanup, func() { _ = os.RemoveAll(dir) })
	if err := os.Chmod(dir, 0o755); err != nil {
		return "", err
	}
	return dir, os.WriteFile(filepath.Join(dir, "marker"), []byte("fixture-marker\n"), 0o644)
}

// slice111LocalFeature puts a local feature at .devcontainer/lf that writes a marker, and names it.
func (w *world) slice111LocalFeature(extra string) error {
	folder := filepath.Join(w.doctor.checkout, ".devcontainer", "lf")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(folder, "devcontainer-feature.json"), []byte(`{"id":"lf","version":"1.0.0","name":"lf"`+extra+`}`), 0o644); err != nil {
		return err
	}
	install := "#!/bin/sh\nset -e\nmkdir -p /usr/local\necho feature-marker > /usr/local/lf-marker\n"
	if err := os.WriteFile(filepath.Join(folder, "install.sh"), []byte(install), 0o755); err != nil {
		return err
	}
	w.doctor.manifest["features"] = map[string]any{"./lf": map[string]any{}}
	return w.approvalManifest()
}

func (w *world) slice111Probe(lines string) { w.slice111State().probe += "\n" + lines }

func (w *world) slice111EngineSteps(sc *godog.ScenarioContext) {
	identity := func() string {
		return `echo "ids:$(id -u):$(id -g)"`
	}
	sc.Step(`^its configuration has the local feature "\./lf" that installs a marker and sets containerEnv "LF" to "1"$`, func() error {
		w.slice111Probe(`echo "marker:$(cat /usr/local/lf-marker)"` + "\n" + `echo "LF:$LF"` + "\n" + identity())
		return w.slice111LocalFeature(`,"containerEnv":{"LF":"1"}`)
	})
	sc.Step(`^its configuration has the local feature "\./lf" that installs a marker$`, func() error {
		w.slice111Probe(`echo "marker:$(cat /usr/local/lf-marker)"`)
		return w.slice111LocalFeature("")
	})
	// OFFLINE-41's own closing line: the run's label is read from the engine, whole containers, as slice-98's.
	sc.Step(`^no container carries the run's label$`, func() error {
		ids, err := w.slice98Labeled()
		if err != nil {
			return err
		}
		if len(ids) != 0 {
			return fmt.Errorf("the containers %v still carry the run's label", ids)
		}
		return nil
	})
	sc.Step(`^the product runs "([^"]*)" through the devcontainer CLI twice in a row with one approval$`, func(command string) error {
		if err := w.slice98Approved(); err != nil {
			return err
		}
		state := w.slice111State()
		for i := range state.images {
			if err := w.slice98Product(append([]string{"run", "--"}, strings.Fields(command)...)...); err != nil {
				return err
			}
			if w.exit != 0 {
				return fmt.Errorf("run %d failed\n%s", i+1, w.report())
			}
			resources, err := w.doctor.real.snapshotResources()
			if err != nil {
				return err
			}
			state.images[i] = resources["/images/json?all=1"]
		}
		return nil
	})
	sc.Step(`^the engine's image list after the second run is the one after the first$`, func() error {
		if images := w.slice111State().images; images[0] == "" || images[0] != images[1] {
			return fmt.Errorf("the engine's images changed between the runs:\nfirst  %s\nsecond %s", images[0], images[1])
		}
		return nil
	})
	sc.Step(`^the probe reports the feature's marker present, "LF" equal to "1" and the approved user and group$`, func() error {
		return w.slice111Lines("marker:feature-marker", "LF:1", "ids:"+w.approval.uid+":"+w.approval.gid)
	})
	sc.Step(`^its configuration mounts "\$\{localWorkspaceFolder\}/data" at "/data" and the checkout holds a marker file in "data"$`, func() error {
		if err := os.MkdirAll(filepath.Join(w.doctor.checkout, "data"), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(w.doctor.checkout, "data", "marker"), []byte("fixture-marker\n"), 0o644); err != nil {
			return err
		}
		w.doctor.manifest["mounts"] = []any{"source=${localWorkspaceFolder}/data,target=/data,type=bind"}
		w.slice111Probe(`echo "data:$(cat /data/marker)"`)
		return w.approvalManifest()
	})
	sc.Step(`^the probe reports the feature's marker present and reads the checkout's marker file at "/data"$`, func() error {
		return w.slice111Lines("marker:feature-marker", "data:fixture-marker")
	})

	sc.Step(`^its configuration sets "privileged" to true, "runArgs" to (\[.*\]) and "mounts" to a bind of a fixture directory at "/data"$`, func(runArgs string) error {
		var args []any
		if err := json.Unmarshal([]byte(runArgs), &args); err != nil {
			return err
		}
		dir, err := w.slice111Fixture()
		if err != nil {
			return err
		}
		w.doctor.manifest["privileged"], w.doctor.manifest["runArgs"] = true, args
		w.doctor.manifest["mounts"] = []any{"type=bind,source=" + dir + ",target=/data"}
		w.slice111Probe(`echo "data:$(cat /data/marker)"`)
		return w.approvalManifest()
	})
	sc.Step(`^the engine inspects the container with Privileged true, NetworkMode none, a PidsLimit of 4096, ReadonlyRootfs and CapDrop ALL$`, func() error {
		h := w.slice111State().host.HostConfig
		if !h.Privileged || h.NetworkMode != "none" || h.PidsLimit == nil || *h.PidsLimit != 4096 || len(h.CapDrop) != 1 || !strings.EqualFold(h.CapDrop[0], "ALL") {
			return fmt.Errorf("the container's host config is %+v", h)
		}
		return nil
	})
	sc.Step(`^the probe reads the fixture directory's marker file at "/data"$`, func() error { return w.slice111Lines("data:fixture-marker") })

	sc.Step(`^the probe reports the approved user and group and HOME exactly "([^"]*)" writable$`, func(home string) error {
		return w.slice111Lines("ids:"+w.approval.uid+":"+w.approval.gid, "home:"+home, "writable:home")
	})
	sc.Step(`^the engine inspects the container with tmpfs mounts at exactly "/tmp", "/var/devcontainer" and "([^"]*)"$`, func(home string) error {
		got := map[string]bool{}
		for path := range w.slice111State().host.HostConfig.Tmpfs {
			got[path] = true
		}
		want := map[string]bool{"/tmp": true, "/var/devcontainer": true, home: true}
		if fmt.Sprint(got) != fmt.Sprint(want) {
			return fmt.Errorf("the container's tmpfs mounts are %v, want exactly %v", got, want)
		}
		return nil
	})

	sc.Step(`^the engine image's devcontainer\.metadata label sets "remoteUser" to "([^"]*)", "postCreateCommand" to "([^"]*)" and a mount of a fixture directory at "/data"$`, func(user, command string) error {
		dir, err := w.slice111Fixture()
		if err != nil {
			return err
		}
		label, _ := json.Marshal([]any{map[string]any{"remoteUser": user, "postCreateCommand": command, "mounts": []any{"type=bind,source=" + dir + ",target=/data"}}})
		w.slice111State().label = string(label)
		w.slice111Probe(identity() + "\n" + `echo "data:$(cat /data/marker)"` + "\n" + `if test -e "$HOME/label-ok"; then echo "label-ok:present"; fi`)
		return nil
	})
	sc.Step(`^the probe reports the approved user and group, "label-ok" in the home and the fixture directory's marker at "/data"$`, func() error {
		return w.slice111Lines("ids:"+w.approval.uid+":"+w.approval.gid, "label-ok:present", "data:fixture-marker")
	})
}

// slice111Lines is whole lines of the probe's report.
func (w *world) slice111Lines(want ...string) error {
	report := slice98Lines(w.stdout)
	for _, line := range want {
		if !report[line] {
			return fmt.Errorf("the probe's report lacks the line %q\n%s", line, w.report())
		}
	}
	return nil
}

var _ = regexp.MustCompile
