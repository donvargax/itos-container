package features

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/cucumber/godog"
)

type hardlinkPair struct {
	path, alias     string
	linked, outside hardlinkEntry
}

func (w *world) hardlinkObjectSteps(sc *godog.ScenarioContext) {
	sc.Step(`^the hard-link fixture gives each of these checkout files a second name:$`, w.hardlinkObjectPairs)
	sc.Step(`^the hard-link command is admitted with the original matching approval$`, w.hardlinkAdmitted)
	sc.Step(`^the hard-link observations prove every listed pair shared one inode before invocation$`, w.hardlinkPairsShared)
	sc.Step(`^the hard-link checkout and outside clone are unchanged$`, w.hardlinkCloneUnchanged)
	sc.Step(`^the shared object-store names are unchanged$`, w.hardlinkPairsUnchanged)
	sc.Step(`^the hard-link fixture adds the "([^"]*)" below the shared object store$`, w.hardlinkObjectEntry)
	sc.Step(`^doctor inspects the hard-link checkout, the fixture removes the "([^"]*)" it added below the shared object store, and doctor inspects again$`, w.hardlinkObjectDoctors)
}

func (w *world) hardlinkObjectPairs(table *godog.Table) error {
	h, err := w.hardlinkFixture()
	if err != nil {
		return err
	}
	for _, row := range table.Rows[1:] {
		path, second, mode := row.Cells[0].Value, row.Cells[1].Value, row.Cells[2].Value
		perm, err := strconv.ParseUint(mode, 8, 32)
		if err != nil {
			return err
		}
		pair := hardlinkPair{path: filepath.Join(w.doctor.checkout, path)}
		if _, err := os.Lstat(pair.path); os.IsNotExist(err) {
			if err := writeManifestFixture(pair.path, []byte("slice-67 synthetic "+path+"\n"), os.FileMode(perm)); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		if err := os.Chmod(pair.path, os.FileMode(perm)); err != nil {
			return err
		}
		pair.alias = filepath.Join(w.doctor.checkout, second)
		if second == "outside clone" {
			pair.alias = filepath.Join(w.dir, "slice-67-clone", path)
		}
		if err := os.MkdirAll(filepath.Dir(pair.alias), 0700); err != nil {
			return err
		}
		if err := os.Link(pair.path, pair.alias); err != nil {
			return err
		}
		pair.linked, err = hardlinkObserve(pair.path)
		if err != nil {
			return err
		}
		pair.outside, err = hardlinkObserve(pair.alias)
		if err != nil {
			return err
		}
		h.pairs = append(h.pairs, pair)
	}
	return nil
}

func (w *world) hardlinkAdmitted() error {
	var err error
	switch w.hardlinks.command {
	case "doctor":
		err = errors.Join(w.doctorReady(), w.approvalCandidate(), w.approvalStatus("matching"))
	case "approve":
		err = w.approvalSuccess()
	case "run":
		err = w.localOfflineSuccess()
	default:
		return fmt.Errorf("unknown hard-link command %q", w.hardlinks.command)
	}
	return errors.Join(err, w.approvalRecordUnchanged())
}

func (w *world) hardlinkPairsShared() error {
	for _, pair := range w.hardlinks.pairs {
		if pair.linked.Inode == "" || pair.linked.Device != pair.outside.Device || pair.linked.Inode != pair.outside.Inode || pair.linked.Links != "2" || pair.outside.Links != "2" {
			return fmt.Errorf("listed names did not share a two-link inode: %s", pair.path)
		}
	}
	return w.hardlinkIdentity()
}

func (w *world) hardlinkPairsUnchanged() error {
	if err := w.hardlinkPairsShared(); err != nil {
		return err
	}
	for _, pair := range w.hardlinks.pairs {
		for path, want := range map[string]hardlinkEntry{pair.path: pair.linked, pair.alias: pair.outside} {
			got, err := hardlinkObserve(path)
			if err != nil {
				return err
			}
			if got != want {
				return fmt.Errorf("shared object-store name changed: %s\nwant %+v\ngot %+v", path, want, got)
			}
		}
	}
	return nil
}

func (w *world) hardlinkCloneUnchanged() error {
	for _, root := range []string{w.doctor.checkout, filepath.Join(w.dir, "slice-67-clone")} {
		got, err := hardlinkTree(root, "")
		if err != nil {
			return err
		}
		want := map[string]hardlinkEntry{}
		for path, entry := range w.hardlinks.before {
			if path == root || strings.HasPrefix(path, root+string(os.PathSeparator)) {
				want[path] = entry
			}
		}
		if err := hardlinkEqual(want, got); err != nil {
			return err
		}
	}
	return nil
}

func (w *world) hardlinkObjectEntryPath(entry string) (string, error) {
	var relative string
	switch entry {
	case "unreadable subtree":
		relative = "slice-67-closed"
	case "directory chain past the depth budget":
		relative = "slice-67-budget"
	case "objects/info/alternates file":
		relative = "info/alternates"
	default:
		return "", fmt.Errorf("unknown shared object-store entry %q", entry)
	}
	return filepath.Join(w.doctor.checkout, ".git", "objects", relative), nil
}

func (w *world) hardlinkObjectEntry(entry string) error {
	path, err := w.hardlinkObjectEntryPath(entry)
	if err != nil {
		return err
	}
	switch entry {
	case "unreadable subtree":
		if err := writeManifestFixture(filepath.Join(path, "nested", "file"), []byte("slice-67 synthetic unreadable file\n"), 0600); err != nil {
			return err
		}
		h := w.hardlinks
		h.hidden, err = hardlinkTree(path, "")
		if err != nil {
			return err
		}
		h.closed = path
		w.doctor.cleanup = append(w.doctor.cleanup, func() { _ = os.Chmod(path, 0700) })
		return os.Chmod(path, 0000)
	case "directory chain past the depth budget":
		if err := os.Mkdir(path, 0700); err != nil {
			return err
		}
		for i := 0; i < 62; i++ {
			path = filepath.Join(path, "d")
			if err := os.Mkdir(path, 0700); err != nil {
				return err
			}
		}
		return nil
	case "objects/info/alternates file":
		return writeManifestFixture(path, []byte("../../outside\n"), 0600)
	default:
		return fmt.Errorf("unknown shared object-store entry %q", entry)
	}
}

func (w *world) hardlinkObjectDoctors(entry string) error {
	path, err := w.hardlinkObjectEntryPath(entry)
	if err != nil {
		return err
	}
	h := w.hardlinks
	for i := 0; i < 2; i++ {
		if i == 1 {
			if h.closed != "" {
				if err := os.Chmod(h.closed, 0700); err != nil {
					return err
				}
			}
			// This is exactly the disposable entry installed by the Given.
			if err := os.RemoveAll(path); err != nil {
				return err
			}
			h.closed = ""
		}
		count, n := w.doctor.engine.listener.connections.Load(), len(w.doctor.engine.requests())
		if err := w.runPreflightProcess(w.env(), "doctor", "--json"); err != nil {
			return err
		}
		h.results = append(h.results, doctorResult{stdout: w.stdout, stderr: w.stderr, exit: w.exit})
		h.connections = append(h.connections, w.doctor.engine.listener.connections.Load()-count)
		h.journals = append(h.journals, w.doctor.engine.requests()[n:])
	}
	return nil
}
