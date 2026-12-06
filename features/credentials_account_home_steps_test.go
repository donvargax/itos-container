package features

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/cucumber/godog"
)

// The account home is the directory the probe answers for the effective user's
// account record, SLICE_21_ACCOUNT_HOME. HOME names another directory, so a
// source that expanded through HOME would not find the file.
func (w *world) credentialAccountHomeSteps(sc *godog.ScenarioContext) {
	sc.Step(`^credential source "([^"]*)" is a private regular file at "([^"]*)" under the credential fixture account home$`, w.credentialHomeFile)
	sc.Step(`^the credential fixture requests these sources written from the account home:$`, func(table *godog.Table) error {
		c := w.credentials
		c.grants, c.home = nil, w.manifest.env["SLICE_21_ACCOUNT_HOME"]
		for _, row := range table.Rows[1:] {
			path, ok := c.paths[row.Cells[1].Value]
			if !ok {
				return fmt.Errorf("unknown fixture source %q", row.Cells[1].Value)
			}
			if !strings.HasPrefix(path, c.home+"/") {
				return fmt.Errorf("fixture source %q does not lie under the account home", row.Cells[1].Value)
			}
			c.grants = append(c.grants, credentialGrant{Kind: row.Cells[0].Value, Source: path})
		}
		return w.credentialPolicy(3)
	})
	sc.Step(`^the credential fixture account home cannot be looked up$`, func() error {
		w.manifest.env["SLICE_21_ACCOUNT_HOME"] = "unavailable"
		return nil
	})
	sc.Step(`^the credential fixture account home lies at a real path of exactly (\d+) bytes$`, w.credentialHomeOfLength)
	sc.Step(`^credential source "([^"]*)" names a file under the account home whose expanded path has exactly (\d+) bytes$`, w.credentialHomeFileOfLength)
}

func (w *world) credentialHomeFile(name, relative string) error {
	c := w.credentials
	home := w.manifest.env["SLICE_21_ACCOUNT_HOME"]
	if _, err := os.Lstat(filepath.Join(w.manifest.env["HOME"], relative)); err == nil {
		return fmt.Errorf("HOME already holds %q", relative)
	}
	path := filepath.Join(home, relative)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	// MkdirAll applies the umask, so each parent is set private again.
	for dir := filepath.Dir(path); dir != home; dir = filepath.Dir(dir) {
		if err := os.Chmod(dir, 0o700); err != nil {
			return err
		}
	}
	c.paths[name] = path
	return w.credentialMarkerFile(path)
}

func (w *world) credentialHomeOfLength(size int) error {
	parent, path, err := credentialLongParent(w.dir, size, "account-home")
	if err != nil {
		return err
	}
	defer func() { _ = parent.Close() }()
	if err := parent.Mkdir("account-home", 0o700); err != nil {
		return err
	}
	w.manifest.env["SLICE_21_ACCOUNT_HOME"] = path
	return nil
}

func (w *world) credentialHomeFileOfLength(name string, size int) error {
	home := w.manifest.env["SLICE_21_ACCOUNT_HOME"]
	leaf := size - len(home) - 1
	if leaf < 1 || leaf > 255 {
		return fmt.Errorf("a file name of %d bytes cannot lie under the account home", leaf)
	}
	file := strings.Repeat("t", leaf)
	// Only a path the kernel can name gets a file; none is longer.
	if size <= 4095 {
		root, err := os.OpenRoot(home)
		if err != nil {
			return err
		}
		defer func() { _ = root.Close() }()
		marker := "itos-synthetic-" + rand.Text()
		w.credentials.markers = append(w.credentials.markers, marker)
		if err := root.WriteFile(file, []byte(marker), 0o600); err != nil {
			return err
		}
	}
	w.credentials.paths[name] = home + "/" + file
	return nil
}

func (w *world) credentialApprovalSourcesUnderHome() error {
	home := w.doctor.env["SLICE_21_ACCOUNT_HOME"]
	if w.doctor.env["HOME"] == home {
		return fmt.Errorf("HOME and the account home must differ")
	}
	target := filepath.Join(home, "sources")
	if err := os.Mkdir(target, 0o700); err != nil {
		return err
	}
	if err := os.Chmod(target, 0o700); err != nil {
		return err
	}
	for _, name := range []string{"claude-a", "claude-b", "github-a"} {
		moved := filepath.Join(target, name)
		if err := os.Rename(w.credentials.paths[name], moved); err != nil {
			return err
		}
		w.credentials.paths[name] = moved
	}
	return nil
}
