package features

// The fixture image (busybox) has no /etc/os-release, which the devcontainer CLI reads to detect the
// platform, and it prints its own failure on stderr when it finds none. A real image has one. This
// row makes a derived image with the file, on the host's engine, so the shared fixture recipe, its
// pins and its checks stay as they are.

import (
	"archive/tar"
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"time"
)

const hardlinkOSRelease = "NAME=\"itos-container fixture\"\nID=itos-fixture\nVERSION_ID=1\nPRETTY_NAME=\"itos-container fixture\"\n"

// hardlinkOSReleaseImage builds, from the fixture image already on the engine, an image that differs
// by one file, and makes it the row's image. The build needs no network and pulls nothing.
func (w *world) hardlinkOSReleaseImage() error {
	d := w.doctor
	var base struct{ Config struct{ User string } }
	if err := d.real.read("/images/"+url.PathEscape(d.imageID)+"/json", &base, 200); err != nil {
		return err
	}
	if base.Config.User == "" {
		return fmt.Errorf("the fixture image names no user")
	}
	recipe := fmt.Sprintf("FROM %s\nUSER 0:0\nRUN printf '%%b' '%s' > /etc/os-release\nUSER %s\n", d.imageID, strings.ReplaceAll(hardlinkOSRelease, "\n", `\n`), base.Config.User)
	var context bytes.Buffer
	archive := tar.NewWriter(&context)
	if err := archive.WriteHeader(&tar.Header{Name: "Dockerfile", Mode: 0o600, Size: int64(len(recipe))}); err != nil {
		return err
	}
	if _, err := io.WriteString(archive, recipe); err != nil {
		return err
	}
	if err := archive.Close(); err != nil {
		return err
	}
	request, err := http.NewRequest(http.MethodPost, "http://engine/build?pull=0&rm=1&forcerm=1&networkmode=none&platform=linux%2Famd64", &context)
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/x-tar")
	client := *d.real.client
	client.Timeout = 2 * time.Minute
	response, err := client.Do(request)
	if err != nil {
		return err
	}
	defer func() { _ = response.Body.Close() }()
	var id, failure string
	lines := bufio.NewScanner(response.Body)
	lines.Buffer(make([]byte, 0, 1<<16), 1<<20)
	for lines.Scan() {
		var event struct {
			Aux   struct{ ID string }
			Error string
		}
		if json.Unmarshal(lines.Bytes(), &event) == nil {
			if event.Aux.ID != "" {
				id = event.Aux.ID
			}
			if event.Error != "" {
				failure = event.Error
			}
		}
	}
	if response.StatusCode != http.StatusOK || failure != "" || !strings.HasPrefix(id, "sha256:") {
		return fmt.Errorf("building the fixture image with an os-release failed: status %d, id %q, error %q", response.StatusCode, id, failure)
	}
	d.cleanup = append(d.cleanup, func() {
		w.slice98RemoveContainers(id)
		_, _ = w.slice98Call("DELETE", "/images/"+url.PathEscape(id)+"?force=1&noprune=1")
	})
	d.imageID = id
	return nil
}

// hardlinkResourceDiff names what differs between two resource snapshots: for each kind of
// resource the entries added, removed or changed, by name or ID and, for a changed one, the fields.
func hardlinkResourceDiff(before, after map[string]string) string {
	index := func(text string) map[string]map[string]any {
		out := map[string]map[string]any{}
		for _, line := range strings.Split(text, "\n") {
			var entry map[string]any
			if line == "" || json.Unmarshal([]byte(line), &entry) != nil {
				continue
			}
			key := fmt.Sprint(entry["Id"])
			if key == "<nil>" {
				key = fmt.Sprint(entry["Name"])
			}
			out[key] = entry
		}
		return out
	}
	label := func(entry map[string]any) string {
		for _, field := range []string{"Names", "RepoTags", "Name"} {
			if value, ok := entry[field]; ok && value != nil {
				return fmt.Sprint(value)
			}
		}
		return ""
	}
	short := func(id string) string {
		id = strings.TrimPrefix(id, "sha256:")
		if len(id) > 12 {
			return id[:12]
		}
		return id
	}
	var report []string
	kinds := map[string]bool{}
	for kind := range before {
		kinds[kind] = true
	}
	for kind := range after {
		kinds[kind] = true
	}
	var names []string
	for kind := range kinds {
		names = append(names, kind)
	}
	slices.Sort(names)
	for _, kind := range names {
		was, now := index(before[kind]), index(after[kind])
		for id, entry := range now {
			old, existed := was[id]
			switch {
			case !existed:
				report = append(report, fmt.Sprintf("%s: added %s %s", kind, short(id), label(entry)))
			case !reflect.DeepEqual(old, entry):
				var fields []string
				for field := range entry {
					if !reflect.DeepEqual(old[field], entry[field]) {
						fields = append(fields, field)
					}
				}
				slices.Sort(fields)
				report = append(report, fmt.Sprintf("%s: changed %s %s in %v", kind, short(id), label(entry), fields))
			}
		}
		for id, entry := range was {
			if _, still := now[id]; !still {
				report = append(report, fmt.Sprintf("%s: removed %s %s", kind, short(id), label(entry)))
			}
		}
	}
	slices.Sort(report)
	return strings.Join(report, "\n")
}
