// Package canonical implements the specified encoding/json SHA-256 wire format.
package canonical

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/donvargax/itos-container/internal/engine/approval/port"
	manifestport "github.com/donvargax/itos-container/internal/engine/manifest/port"
	policydomain "github.com/donvargax/itos-container/internal/engine/policy/domain"
	policyport "github.com/donvargax/itos-container/internal/engine/policy/port"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
)

// JSON is stateless; encoding never reads checkout files or host environment.
// JSON is the canonical codec. Selected, when set, is the key of the checkout the caller selected
// independently of the settings: a schema-2 record holds no checkout, so a frozen record is held
// to that key. Left empty it holds none (a recovery reads sessions of any project).
type JSON struct{ Selected string }

type host struct {
	UID string `json:"uid"`
	GID string `json:"gid"`
}
type checkout struct {
	Root      string `json:"root"`
	Device    string `json:"device"`
	Inode     string `json:"inode"`
	GitDevice string `json:"git_device"`
	GitInode  string `json:"git_inode"`
}
type engine struct {
	Endpoint     string `json:"endpoint"`
	ID           string `json:"id"`
	OS           string `json:"os"`
	Architecture string `json:"architecture"`
}
type network struct {
	Mode  string   `json:"mode"`
	Allow []string `json:"allow,omitempty"`
}
type proxy struct {
	Image string `json:"image"`
}

// ProxyImage binds the inert proxy root filesystem selected in T-38.
const ProxyImage = "docker.io/library/busybox@sha256:5624bb6777cf469b1fb50ae3f981b15d2715ee2fffaf20b9998cfb7843726835"

type policy struct {
	Version  int     `json:"version"`
	Manifest string  `json:"manifest"`
	Network  network `json:"network"`
}
type manifest struct {
	Name          *string           `json:"name"`
	Image         string            `json:"image"`
	Workspace     string            `json:"workspaceFolder"`
	Env           map[string]string `json:"containerEnv"`
	ContainerUser string            `json:"containerUser"`
	RemoteUser    string            `json:"remoteUser"`
	// Configuration is the whole devcontainer.json as written, every number as its literal text,
	// so the run builds its generated configuration from what the person approved (slice-111).
	// A record written before it has none and compares as changed.
	Configuration json.RawMessage `json:"configuration,omitempty"`
}
type image struct {
	Reference    string `json:"reference"`
	ID           string `json:"id"`
	OS           string `json:"os"`
	Architecture string `json:"architecture"`
}
type settings struct {
	Home    *home  `json:"home,omitempty"`
	Schema  int    `json:"schema"`
	Profile string `json:"profile"`
	Proxy   *proxy `json:"proxy,omitempty"`
	Host    host   `json:"host"`
	// Checkout is a schema 1 member: where the approved checkout was. Schema 2 holds none, so
	// two clones of one project share a fingerprint (slice-102); the project key still names it.
	Checkout    *checkout              `json:"checkout,omitempty"`
	Engine      engine                 `json:"engine"`
	Policy      policy                 `json:"policy"`
	Manifest    manifest               `json:"manifest"`
	Image       image                  `json:"image"`
	Credentials []port.CredentialGrant `json:"credentials,omitempty"`
	// Devcontainer binds the merged configuration, feature sources and lock file the
	// CLI read (slice-97). A record written before it has none and compares as changed.
	Devcontainer *devcontainer `json:"devcontainer,omitempty"`
	// Installs are the programs the product adds to the image for a run's harness, each from its own
	// pinned release, so a product with another pin asks for approval again (slice-109).
	Installs []install `json:"installs,omitempty"`
}

// install is one pinned program: a release named by its SHA-256, or a package named by the
// integrity its registry gives it.
type install struct {
	Name      string `json:"name"`
	Package   string `json:"package,omitempty"`
	Version   string `json:"version"`
	Integrity string `json:"integrity,omitempty"`
	SHA256    string `json:"sha256,omitempty"`
}

// installs are what the product adds beyond the project's own features, in name order: the pinned
// agy for an agy-login grant, the pinned Codex for a codex-login grant whose project lists no codex
// feature, and the pinned pi, for a pi-login grant whose project lists no pi feature.
func installs(grants []port.CredentialGrant, configuration manifestport.Value) []install {
	lists := func(names func(string) bool) bool {
		for key := range configuration.Fields["features"].Fields {
			if names(key) {
				return true
			}
		}
		return false
	}
	var out []install
	if slices.ContainsFunc(grants, isAgyLogin) {
		out = append(out, install{Name: "agy", Version: readiness.AntigravityVersion, SHA256: readiness.AntigravitySHA256})
	}
	if slices.ContainsFunc(grants, isCodexLogin) && !lists(readiness.NamesCodex) {
		out = append(out, install{Name: "codex", Version: readiness.CodexVersion, SHA256: readiness.CodexSHA256})
	}
	if slices.ContainsFunc(grants, isPiLogin) && !lists(readiness.NamesPi) {
		out = append(out, install{Name: "pi", Package: readiness.PiPackage, Version: readiness.PiVersion, Integrity: readiness.PiIntegrity})
	}
	return out
}

// validInstalls accepts each of the product's installs once, only beside the grant that asks for it,
// and requires agy's beside its grant.
func validInstalls(list []install, grants []port.CredentialGrant) bool {
	previous, agy := "", false
	for _, in := range list {
		if in.Version == "" || in.Name <= previous {
			return false
		}
		previous = in.Name
		switch {
		case in.Name == "agy" && slices.ContainsFunc(grants, isAgyLogin),
			in.Name == "codex" && slices.ContainsFunc(grants, isCodexLogin):
			if in.Package != "" || in.Integrity != "" || !sha("sha256:"+in.SHA256) {
				return false
			}
			agy = agy || in.Name == "agy"
		case in.Name == "pi" && slices.ContainsFunc(grants, isPiLogin):
			if in.Package == "" || !strings.HasPrefix(in.Integrity, "sha512-") || in.SHA256 != "" {
				return false
			}
		default:
			return false
		}
	}
	return agy || !slices.ContainsFunc(grants, isAgyLogin)
}

func isAgyLogin(g port.CredentialGrant) bool { return g.Kind == port.AntigravityKind }

func isCodexLogin(g port.CredentialGrant) bool { return g.Kind == policyport.CodexLoginKind }

func isPiLogin(g port.CredentialGrant) bool { return g.Kind == "pi-login" }

type home struct {
	Storage   string        `json:"storage"`
	Target    string        `json:"target"`
	Lifetime  string        `json:"lifetime"`
	Mode      string        `json:"mode"`
	Harness   *codexHarness `json:"harness,omitempty"`
	Harnesses []harness     `json:"harnesses,omitempty"`
}

// codexHarness binds the explicit Codex default to the seed whose bytes the
// approval covers. A different seed needs a new seed ID and a new approval.
type codexHarness struct {
	Kind   string `json:"kind"`
	Seed   string `json:"seed"`
	Target string `json:"target"`
}

func codexDefaults() codexHarness { return codexHarness{"codex", "codex-v1", "/home/itos/.codex"} }

// harness binds one harness name to the profile whose worker environment the
// approval covers. A new environment table needs a new profile ID.
type harness struct {
	Name    string `json:"name"`
	Profile string `json:"profile"`
}

func volumeHome() home {
	return home{Storage: "volume", Target: "/home/itos", Lifetime: "project", Mode: "0700"}
}

// validHome accepts the volume home with no harness or exactly the Codex
// default and exactly the OpenCode one, each alone or together.
func validHome(h home) bool {
	base := volumeHome()
	if h.Storage != base.Storage || h.Target != base.Target || h.Lifetime != base.Lifetime || h.Mode != base.Mode {
		return false
	}
	if h.Harness != nil && *h.Harness != codexDefaults() {
		return false
	}
	return h.Harnesses == nil || len(h.Harnesses) == 1 && h.Harnesses[0] == harness{"opencode", "opencode-v1"}
}

type envelope struct {
	Schema      int      `json:"schema"`
	Project     string   `json:"project"`
	Generation  string   `json:"generation"`
	Fingerprint string   `json:"fingerprint"`
	Settings    settings `json:"settings"`
}

func canonical(v any) []byte {
	raw, _ := json.Marshal(v)
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var obj any
	_ = decoder.Decode(&obj)
	result, _ := json.Marshal(obj)
	return result
}
func digest(data []byte) string { sum := sha256.Sum256(data); return hex.EncodeToString(sum[:]) }

// project is the key of the main clone a caller names, or of the checkout itself: the bytes of
// schema 1's key, which settings schema 2 keeps.
func project(uid string, c checkout) string {
	return digest(canonical(map[string]any{"schema": 1, "uid": uid, "checkout": c}))
}

// Project uses the same identity binding without loading mutable requests.
func (JSON) Project(c readiness.CheckoutIdentity, uid string) string {
	return project(uid, checkout{c.Root, c.Device, c.Inode, c.GitDevice, c.GitInode})
}
func candidate(s settings, key, root string) port.Candidate {
	data := canonical(s)
	return port.Candidate{UID: s.Host.UID, GID: s.Host.GID, Root: root, Project: key, Fingerprint: "sha256:" + digest(data), Canonical: string(data)}
}

// Candidate fills every canonical member, including all effective defaults.
func (JSON) Candidate(r readiness.Result, uid, gid string) port.Candidate {
	c, e, i, m := r.Checkout, r.Engine, r.Image, r.Manifest.Effective
	env := m.ContainerEnv
	if env == nil {
		env = map[string]string{}
	}
	s := settings{Schema: 2, Profile: "offline-v1", Host: host{uid, gid}, Engine: engine{e.Endpoint, e.ID, e.OS, e.Architecture}, Policy: policy{r.Policy.Policy.Version, r.Policy.Policy.Manifest, network{Mode: r.Policy.Policy.Network.Mode}}, Manifest: manifest{m.Name, m.Image, m.WorkspaceFolder, env, uid, uid, configuration(m.Configuration)}, Image: image{i.Reference, i.ID, i.OS, i.Architecture}}
	if s.Policy.Network.Mode == "allowlist" {
		s.Profile = "allowlist-v1"
		s.Policy.Network.Allow = r.Policy.Policy.Network.Allow
		s.Proxy = &proxy{Image: ProxyImage}
	}
	if s.Policy.Network.Mode == "open" {
		// Open binds the mode and the proxy it runs through, as the allowlist does, and no list.
		s.Profile = "open-v1"
		s.Proxy = &proxy{Image: ProxyImage}
	}
	for _, grant := range r.Policy.Policy.Credentials {
		s.Credentials = append(s.Credentials, port.CredentialGrant{Kind: grant.Kind, Source: grant.Source, Target: "/run/itos-container/credentials/" + grant.Kind})
	}
	if len(s.Credentials) > 0 {
		slices.SortFunc(s.Credentials, func(a, b port.CredentialGrant) int { return strings.Compare(a.Kind, b.Kind) })
		s.Profile = strings.TrimSuffix(s.Profile, "-v1") + "-credentials-v1"
	}
	s.Installs = installs(s.Credentials, m.Configuration)
	if r.Policy.Policy.Home != nil {
		h := volumeHome()
		if r.Policy.Policy.Home.Harness == "codex" {
			codex := codexDefaults()
			h.Harness = &codex
		}
		for _, name := range r.Policy.Policy.Home.Harnesses {
			h.Harnesses = append(h.Harnesses, harness{name, name + "-v1"})
		}
		s.Home = &h
		s.Profile = strings.TrimSuffix(s.Profile, "-v1") + "-home-v1"
	}
	s.Devcontainer = member(r.Devcontainer, c.Root, m.WorkspaceFolder)
	named := checkout{c.Root, c.Device, c.Inode, c.GitDevice, c.GitInode}
	if r.Project != nil {
		named = checkout{r.Project.Root, r.Project.Device, r.Project.Inode, r.Project.GitDevice, r.Project.GitInode}
	}
	return candidate(s, project(uid, named), c.Root)
}

// Encode emits compact recursively sorted maps, default HTML escaping, no LF.
func (JSON) Encode(record port.Record) []byte {
	var s settings
	if json.Unmarshal([]byte(record.Canonical), &s) != nil {
		return nil
	}
	return canonical(envelope{1, record.Project, record.Generation, record.Fingerprint, s})
}

// Decode bounds depth before typed decoding; exact re-encoding rejects duplicates,
// equivalent noncanonical escapes, whitespace, omissions and unknown members.
func (JSON) Decode(current port.Candidate, data []byte) (port.Record, port.Failure) {
	invalid := func() (port.Record, port.Failure) { return port.Record{}, "state.invalid" }
	if len(data) == 0 || len(data) > 1024*1024 || !bounded(data) {
		return invalid()
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	var record envelope
	if decoder.Decode(&record) != nil {
		return invalid()
	}
	if !bytes.Equal(data, canonical(record)) {
		return invalid()
	}
	n, err := strconv.ParseUint(record.Generation, 10, 64)
	if err != nil || n == 0 || strconv.FormatUint(n, 10) != record.Generation || record.Schema != 1 {
		return invalid()
	}
	s := record.Settings
	var expected settings
	if json.Unmarshal([]byte(current.Canonical), &expected) != nil {
		return invalid()
	}
	if !valid(s) || s.Host.UID != current.UID {
		return invalid()
	}
	// A schema 1 record names its checkout, and that must be the project's; a schema 2 record is
	// held by its project key alone.
	key, root := record.Project, current.Root
	if s.Checkout != nil {
		key, root = project(s.Host.UID, *s.Checkout), s.Checkout.Root
	}
	c := candidate(s, key, root)
	if record.Project != c.Project || record.Project != current.Project || record.Fingerprint != c.Fingerprint {
		return invalid()
	}
	return port.Record{Candidate: c, Generation: record.Generation}, ""
}
func bounded(data []byte) bool {
	d := json.NewDecoder(bytes.NewReader(data))
	depth := 0
	for {
		token, err := d.Token()
		if err == io.EOF {
			return depth == 0
		}
		if err != nil {
			return false
		}
		if delimiter, ok := token.(json.Delim); ok {
			switch delimiter {
			case '{', '[':
				depth++
				if depth > 32 {
					return false
				}
			case '}', ']':
				depth--
			}
		}
	}
}
func decimal(s string) bool {
	n, err := strconv.ParseUint(s, 10, 64)
	return err == nil && strconv.FormatUint(n, 10) == s
}
func sha(s string) bool {
	return strings.HasPrefix(s, "sha256:") && len(s) == 71 && strings.Trim(s[7:], "0123456789abcdef") == ""
}
func valid(s settings) bool {
	return validCheckout(s) && validProfile(s) && validDevcontainer(s.Devcontainer, s.Schema) && decimal(s.Host.UID) && s.Host.UID != "0" && decimal(s.Host.GID) &&
		s.Engine.Endpoint != "" && s.Engine.ID != "" && s.Engine.OS == "linux" && (s.Engine.Architecture == "amd64" || s.Engine.Architecture == "arm64") &&
		s.Policy.Manifest != "" &&
		s.Manifest.ContainerUser == s.Host.UID && s.Manifest.RemoteUser == s.Host.UID && (s.Manifest.Configuration == nil || object(s.Manifest.Configuration)) && s.Manifest.Env != nil && s.Manifest.Workspace != "" &&
		s.Manifest.Image == s.Image.Reference && sha(s.Image.ID) && s.Image.OS == "linux" && s.Image.Architecture == s.Engine.Architecture
}

// validCheckout is the schema's own rule: schema 1 names its checkout and schema 2 holds none.
func validCheckout(s settings) bool {
	switch s.Schema {
	case 1:
		c := s.Checkout
		return c != nil && c.Root != "" && decimal(c.Device) && decimal(c.Inode) && decimal(c.GitDevice) && decimal(c.GitInode)
	case 2:
		return s.Checkout == nil
	}
	return false
}

func validProfile(s settings) bool {
	n := s.Policy.Network
	profile := s.Profile
	if s.Home != nil {
		if !validHome(*s.Home) || !strings.HasSuffix(profile, "-home-v1") {
			return false
		}
		profile = strings.TrimSuffix(profile, "-home-v1") + "-v1"
	}
	if !validInstalls(s.Installs, s.Credentials) {
		return false
	}
	if len(s.Credentials) > 0 {
		if s.Policy.Version != 3 || !validGrants(s.Credentials) {
			return false
		}
		switch profile {
		case "offline-credentials-v1":
			profile = "offline-v1"
		case "allowlist-credentials-v1":
			profile = "allowlist-v1"
		case "open-credentials-v1":
			profile = "open-v1"
		default:
			return false
		}
	}
	switch profile {
	case "offline-v1":
		return (s.Policy.Version == 1 || s.Policy.Version == 2 || s.Policy.Version == 3) && n.Mode == "offline" && n.Allow == nil && s.Proxy == nil
	case "open-v1":
		return s.Policy.Version == 3 && n.Mode == "open" && n.Allow == nil && validProxy(s.Proxy)
	case "allowlist-v1":
		if (s.Policy.Version != 2 && s.Policy.Version != 3) || n.Mode != "allowlist" || len(n.Allow) == 0 || !validProxy(s.Proxy) {
			return false
		}
		for i, name := range n.Allow {
			if !policydomain.ValidCanonicalHost(name) || (i > 0 && n.Allow[i-1] >= name) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

// validProxy is a proxy image named by a repository and a sha256 digest.
func validProxy(p *proxy) bool {
	if p == nil {
		return false
	}
	name, digest, ok := strings.Cut(p.Image, "@")
	return ok && name != "" && sha(digest)
}

func validGrants(grants []port.CredentialGrant) bool {
	targets := map[string]bool{}
	for i, g := range grants {
		if (g.Kind != "claude-token" && g.Kind != port.AntigravityKind && g.Kind != policyport.CodexLoginKind && g.Kind != "github-token" && g.Kind != "pi-login") || (i > 0 && grants[i-1].Kind >= g.Kind) || !policydomain.ValidCredentialPath(g.Source) || !policydomain.ValidCredentialPath(g.Target) {
			return false
		}
		name, ok := strings.CutPrefix(g.Target, "/run/itos-container/credentials/")
		if !ok || name == "" || strings.Contains(name, "/") || targets[g.Target] {
			return false
		}
		targets[g.Target] = true
	}
	return true
}

// configuration is the file's whole content as JSON with numbers kept as their literal text.
func configuration(v manifestport.Value) json.RawMessage {
	if v.Kind != manifestport.Object {
		return nil
	}
	data, _ := json.Marshal(tree(v)) // the tree holds only strings, numbers, booleans, nulls, lists and maps
	return data
}

func tree(v manifestport.Value) any {
	switch v.Kind {
	case manifestport.Object:
		out := make(map[string]any, len(v.Fields))
		for key, field := range v.Fields {
			out[key] = tree(field)
		}
		return out
	case manifestport.Array:
		out := make([]any, 0, len(v.Elements))
		for _, element := range v.Elements {
			out = append(out, tree(element))
		}
		return out
	case manifestport.String:
		return v.Text
	case manifestport.Number:
		return json.Number(v.Text)
	case manifestport.Boolean:
		return v.Text == "true"
	}
	return nil
}
