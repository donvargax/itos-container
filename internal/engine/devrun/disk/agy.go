package disk

// agyScript installs the one file of the release archive as agy. The archive's SHA-256 is checked
// before it is opened. agy and the download both need CA certificates, which a slim image lacks.
const agyScript = `url="https://github.com/google-antigravity/antigravity-cli/releases/download/@version@/agy_cli_linux_x64.tar.gz"
if [ ! -s /etc/ssl/certs/ca-certificates.crt ]; then
  apt-get update && apt-get install -y --no-install-recommends ca-certificates
fi
tarball=$(mktemp)
if command -v curl >/dev/null; then
  curl -fsSL -o "$tarball" "$url"
elif command -v node >/dev/null && node -e 'process.exit(typeof fetch === "function" ? 0 : 1)'; then
  node -e 'fetch(process.argv[1]).then(async r => { if (!r.ok) throw new Error("HTTP " + r.status); require("fs").writeFileSync(process.argv[2], Buffer.from(await r.arrayBuffer())) })' "$url" "$tarball"
else
  apt-get update && apt-get install -y --no-install-recommends curl && curl -fsSL -o "$tarball" "$url"
fi
echo "$sum  $tarball" | sha256sum -c -
dir=$(mktemp -d)
tar -xzf "$tarball" -C "$dir" antigravity
install -m 755 "$dir/antigravity" /usr/local/bin/agy
rm -r "$dir" "$tarball"
`
