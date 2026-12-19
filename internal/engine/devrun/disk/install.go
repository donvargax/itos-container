package disk

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/donvargax/itos-container/internal/engine/devrun/port"
)

// installPrefix starts the folder name of each of the product's installs.
const installPrefix = "itos-container-"

// approvedInstall is an install of the approved settings.
type approvedInstall struct{ Name, Version, SHA256 string }

// scripts are the install.sh of each program the product can add, given its approved version and the
// SHA-256 of its release package as the variables version and sum.
var scripts = map[string]string{"agy": agyScript, "codex": codexScript}

// codexScript installs the release package whole under /usr/local/lib, since codex runs the helpers
// beside it, such as codex-code-mode-host. The package's SHA-256 is checked before it is opened.
const codexScript = `url="https://github.com/openai/codex/releases/download/rust-v$version/codex-package-x86_64-unknown-linux-musl.tar.gz"
dir=/usr/local/lib/itos-container-codex
tarball=$(mktemp)
if command -v curl >/dev/null; then
  curl -fsSL -o "$tarball" "$url"
elif command -v node >/dev/null && node -e 'process.exit(typeof fetch === "function" ? 0 : 1)'; then
  node -e 'fetch(process.argv[1]).then(async r => { if (!r.ok) throw new Error("HTTP " + r.status); require("fs").writeFileSync(process.argv[2], Buffer.from(await r.arrayBuffer())) })' "$url" "$tarball"
else
  apt-get update && apt-get install -y --no-install-recommends ca-certificates curl && curl -fsSL -o "$tarball" "$url"
fi
echo "$sum  $tarball" | sha256sum -c -
mkdir -p "$dir"
tar -xzf "$tarball" -C "$dir"
rm "$tarball"
ln -sf "$dir/bin/codex" /usr/local/bin/codex
`

// installsOf makes each approved install's local feature. The version and the SHA-256 are the
// approved ones, written into the script: the version also wherever it says @version@. Each takes a folder of its own below configDir, apart
// from every local feature of the project.
func installsOf(approved []approvedInstall, locals []port.Local, configDir string) ([]port.Install, error) {
	var installs []port.Install
	for _, a := range approved {
		script, known := scripts[a.Name]
		if !known || !plain(a.Version) || !plain(a.SHA256) {
			return nil, errors.New("approved settings hold an install the product cannot make")
		}
		name := freeName(installPrefix+a.Name, locals, configDir)
		feature, _ := json.Marshal(map[string]any{"id": name, "version": a.Version, "name": a.Name + " " + a.Version}) // texts only: it never fails
		installs = append(installs, port.Install{Name: name, Files: map[string]string{
			"devcontainer-feature.json": string(feature),
			"install.sh":                "#!/bin/sh\nset -eu\nversion=" + a.Version + "\nsum=" + a.SHA256 + "\n" + strings.ReplaceAll(script, "@version@", a.Version),
		}})
	}
	return installs, nil
}

// freeName is name, or name with the first number from 2, whose folder below configDir is no local
// feature's folder and holds none. It cannot lie in one: the plan has no local feature that is or
// holds configDir. The locals are few, so a free number is always reached.
func freeName(name string, locals []port.Local, configDir string) string {
	free := name
	for n := 2; ; n++ {
		folder := filepath.Join(configDir, free)
		if !slices.ContainsFunc(locals, func(l port.Local) bool {
			return l.Relative == folder || strings.HasPrefix(l.Relative, folder+string(filepath.Separator))
		}) {
			return free
		}
		free = name + "-" + strconv.Itoa(n)
	}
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
