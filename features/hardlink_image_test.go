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
