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
type approvedInstall struct{ Name, Package, Version, Integrity string }

// scripts are the install.sh of each program the product can add, given its approved package,
// version and integrity as the variables package, version and sum.
var scripts = map[string]string{"pi": piScript}

// piScript installs the npm package after checking its tarball against the approved integrity. The
// image must hold Node 22.19 or later and npm, as pi needs. The package has no shrinkwrap, so its
// dependencies are what the registry serves.
const piScript = `if ! command -v node >/dev/null 2>&1 || ! command -v npm >/dev/null 2>&1; then
  echo "pi $version needs Node 22.19 or later and npm in the image" >&2
  exit 1
fi
if ! node -e 'const [a, b] = process.versions.node.split(".").map(Number); process.exit(a > 22 || (a === 22 && b >= 19) ? 0 : 1)'; then
  echo "pi $version needs Node 22.19 or later, and the image has $(node --version)" >&2
  exit 1
fi
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cd "$work"
tarball=$(npm pack --silent --cache "$work/cache" "$package@$version")
node -e '
const [file, want] = process.argv.slice(1);
const got = "sha512-" + require("crypto").createHash("sha512").update(require("fs").readFileSync(file)).digest("base64");
if (got !== want) {
  console.error("the package " + file + " has integrity " + got + ", not the approved " + want);
  process.exit(1);
}
' "$tarball" "$sum"
npm install --global --cache "$work/cache" "./$tarball"
`

// installsOf makes each approved install's local feature. The package, the version and the
// integrity are the approved ones, written into the script.
func installsOf(approved []approvedInstall) ([]port.Install, error) {
	var installs []port.Install
	for _, a := range approved {
		script, known := scripts[a.Name]
		if !known || !plain(a.Package, "@/") || !plain(a.Version, "") || !plain(a.Integrity, "+/=") {
			return nil, errors.New("approved settings hold an install the product cannot make")
		}
		name := installPrefix + a.Name
		feature, err := json.Marshal(map[string]any{
			"id": name, "version": a.Version, "name": a.Name + " " + a.Version,
			// a Node the project's own features install must be there first
			"installsAfter": []string{"ghcr.io/devcontainers/features/node"},
		})
		if err != nil {
			return nil, err
		}
		installs = append(installs, port.Install{Name: name, Files: map[string]string{
			"devcontainer-feature.json": string(feature),
			"install.sh":                "#!/bin/sh\nset -eu\npackage=" + a.Package + "\nversion=" + a.Version + "\nsum=" + a.Integrity + "\n" + script,
		}})
	}
	return installs, nil
}

// plain is a non-empty text of letters, digits, dots, dashes and the characters of also: one word
// to a shell.
func plain(value, also string) bool {
	for _, c := range value {
		if (c < '0' || c > '9') && (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && c != '.' && c != '-' && !strings.ContainsRune(also, c) {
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
