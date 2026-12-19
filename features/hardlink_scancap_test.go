package features

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cucumber/godog"
)

const scanCapWarningPrefix = "itos-container: warning checkout.scan-cap "

func (w *world) hardlinkScanCapSteps(sc *godog.ScenarioContext) {
	sc.Step(`^the hard-link command is otherwise admitted with the original matching approval$`, w.hardlinkOtherwiseAdmitted)
	sc.Step(`^the hard-link command printed exactly one scan-cap warning, naming the "([^"]*)" cap$`, w.hardlinkScanCapWarning)
	sc.Step(`^the hard-link checkout is unchanged$`, w.hardlinkCheckoutTreeUnchanged)
	sc.Step(`^the hard-link fixture puts "([^"]*)" at the bottom of a directory chain past the depth budget$`, w.hardlinkDeepEntry)
}

func (w *world) hardlinkOtherwiseAdmitted() error {
	stderr := w.stderr
	defer func() { w.stderr = stderr }()
	var kept strings.Builder
	for _, line := range strings.SplitAfter(stderr, "\n") {
		if !strings.HasPrefix(line, scanCapWarningPrefix) {
			kept.WriteString(line)
		}
	}
	w.stderr = kept.String()
	return w.hardlinkAdmitted()
}

func (w *world) hardlinkScanCapWarning(cap string) error {
	var text string
	switch cap {
	case "entries":
		text = "the 100000-entry cap"
	case "depth":
		text = "the depth-64 cap"
	default:
		return fmt.Errorf("unknown scan cap %q", cap)
	}
	var lines []string
	for _, line := range strings.Split(w.stderr, "\n") {
		if strings.Contains(line, "scan-cap") {
			lines = append(lines, line)
		}
	}
	want := scanCapWarningPrefix + strconv.Quote(w.doctor.checkout) + ": the hard-link scan passed " + text + " and went on to the end"
	if len(lines) != 1 || lines[0] != want {
		return fmt.Errorf("want exactly one scan-cap warning %q, got %q\n%s", want, lines, w.report())
	}
	return nil
}

func (w *world) hardlinkCheckoutTreeUnchanged() error {
	h := w.hardlinks
	root := w.doctor.checkout
	got, err := hardlinkTree(root, h.closed)
	if err != nil {
		return err
	}
	want := map[string]hardlinkEntry{}
	for path, entry := range h.before {
		if path == root || strings.HasPrefix(path, root+string(os.PathSeparator)) {
			want[path] = entry
		}
	}
	return hardlinkEqual(want, got)
}

func (w *world) hardlinkDeepEntry(entry string) error {
	h, err := w.hardlinkFixture()
	if err != nil {
		return err
	}
	relative := "slice-76-deep"
	path := filepath.Join(w.doctor.checkout, relative)
	if err := os.Mkdir(path, 0700); err != nil {
		return err
	}
	for i := 0; i < 64; i++ {
		relative = filepath.Join(relative, "d")
		path = filepath.Join(w.doctor.checkout, relative)
		if err := os.Mkdir(path, 0700); err != nil {
			return err
		}
	}
	switch entry {
	case "a file linked outside":
		return w.hardlinkLink(filepath.Join(relative, "file"), "outside", "0600")
	case "an unreadable directory":
		if err := w.hardlinkLink(filepath.Join(relative, "closed", "nested", "file"), "outside", "0600"); err != nil {
			return err
		}
		closed := filepath.Join(path, "closed")
		h.closed = closed
		h.hidden, err = hardlinkTree(closed, "")
		if err != nil {
			return err
		}
		w.doctor.cleanup = append(w.doctor.cleanup, func() { _ = os.Chmod(closed, 0700) })
		return os.Chmod(closed, 0000)
	default:
		return fmt.Errorf("unknown deep entry %q", entry)
	}
}
