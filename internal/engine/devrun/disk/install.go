package disk

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// installPrefix starts the folder name of each of the product's installs, apart from any folder a
// project's local feature is likely to have.
const installPrefix = "itos-container-"

// approvedInstall is an install of the approved settings.
type approvedInstall struct{ Name, Version, SHA256 string }

// scripts are the install.sh of each program the product can add, given its approved version and the
// SHA-256 of its release package as the variables version and sum.
var scripts = map[string]string{"agy": agyScript}

// installsOf makes each approved install's local feature. The version and the SHA-256 are the
// approved ones, written into the script: the version also wherever it says @version@.
func installsOf(approved []approvedInstall) ([]port.Install, error) {
	var installs []port.Install
	for _, a := range approved {
		script, known := scripts[a.Name]
		if !known || !plain(a.Version) || !plain(a.SHA256) {
			return nil, errors.New("approved settings hold an install the product cannot make")
		}
		name := installPrefix + a.Name
		feature, _ := json.Marshal(map[string]any{"id": name, "version": a.Version, "name": a.Name + " " + a.Version}) // texts only: it never fails
		installs = append(installs, port.Install{Name: name, Files: map[string]string{
			"devcontainer-feature.json": string(feature),
			"install.sh":                "#!/bin/sh\nset -eu\nversion=" + a.Version + "\nsum=" + a.SHA256 + "\n" + strings.ReplaceAll(script, "@version@", a.Version),
		}})
	}
	return installs, nil
}

// plain is a non-empty text of letters, digits, dots and dashes: one word to a shell.
func plain(value string) bool {
	for _, c := range value {
		if (c < '0' || c > '9') && (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && c != '.' && c != '-' {
			return false
		}
	}
	return value != ""
}

// additionalFeatures is the --additional-features value: the harness's, when there is one, with
// every install. "" adds none.
func additionalFeatures(harness string, installs []port.Install) (string, error) {
	if len(installs) == 0 {
		return harness, nil
	}
	features := map[string]any{}
	if harness != "" {
		if err := json.Unmarshal([]byte(harness), &features); err != nil {
			return "", err
		}
	}
	for _, i := range installs {
		features["./"+i.Name] = map[string]any{}
	}
	data, err := json.Marshal(features)
	return string(data), err
}

// install writes each install's folder below the copy's configuration folder.
func install(folder string, installs []port.Install) error {
	for _, i := range installs {
		dir := filepath.Join(folder, i.Name)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			return err
		}
		for name, content := range i.Files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
				return err
			}
		}
	}
	return nil
}

// installed is whether the copy holds each install's files as they are made now.
func installed(folder string, installs []port.Install) bool {
	for _, i := range installs {
		for name, content := range i.Files {
			held, err := os.ReadFile(filepath.Join(folder, i.Name, name)) // #nosec G304 -- the kept copy in the control state, read-only.
			if err != nil || string(held) != content {
				return false
			}
		}
	}
	return true
}
