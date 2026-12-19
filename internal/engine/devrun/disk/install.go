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
type approvedInstall struct{ Name, Package, Version, Integrity, SHA256 string }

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

// installsOf makes each approved install's local feature. The approved version and digest, and for pi
// the package, are written into the script, and agy's version also wherever its script says
// @version@. Each takes a folder of its own below configDir, apart
// from every local feature of the project.
func installsOf(approved []approvedInstall, locals []port.Local, configDir string) ([]port.Install, error) {
	var installs []port.Install
	for _, a := range approved {
		name := freeName(installPrefix+a.Name, locals, configDir)
		manifest := map[string]any{"id": name, "version": a.Version, "name": a.Name + " " + a.Version}
		var known bool
		var script string
		switch a.Name {
		case "agy":
			known = plain(a.Version, "") && plain(a.SHA256, "")
			script = "version=" + a.Version + "\nsum=" + a.SHA256 + "\n" + strings.ReplaceAll(agyScript, "@version@", a.Version)
		case "codex":
			known = plain(a.Version, "") && plain(a.SHA256, "")
			script = "version=" + a.Version + "\nsum=" + a.SHA256 + "\n" + codexScript
		case "pi":
			known = plain(a.Package, "@/") && plain(a.Version, "") && plain(a.Integrity, "+/=")
			script = "package=" + a.Package + "\nversion=" + a.Version + "\nsum=" + a.Integrity + "\n" + piScript
			// a Node the project's own features install must be there first
			manifest["installsAfter"] = []string{"ghcr.io/devcontainers/features/node"}
		}
		if !known {
			return nil, errors.New("approved settings hold an install the product cannot make")
		}
		feature, _ := json.Marshal(manifest) // texts only: it never fails
		installs = append(installs, port.Install{Name: name, Files: map[string]string{
			"devcontainer-feature.json": string(feature),
			"install.sh":                "#!/bin/sh\nset -eu\n" + script,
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
