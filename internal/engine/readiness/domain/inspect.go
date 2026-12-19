// Package domain checks read-only readiness without granting permission to run.
package domain

import (
	"slices"
	"strconv"
	"strings"
	"time"

	manifest "github.com/donvargax/itos-container/internal/engine/manifest/domain"
	manifestport "github.com/donvargax/itos-container/internal/engine/manifest/port"
	policy "github.com/donvargax/itos-container/internal/engine/policy/domain"
	policyport "github.com/donvargax/itos-container/internal/engine/policy/port"
	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

// Inspector's file readers must use the checkout pin established by Pin.
// Assembly binds that capability; file-only inspection does not depend on it.
type Inspector struct {
	// AllowVersion3 admits version-3 policies and observes their credential
	// sources: doctor, approve and run set it.
	AllowVersion3 bool
	// Run marks run's inspection. It refuses a github-token request and keeps the
	// Codex home gate, neither of which doctor or approve apply.
	Run         bool
	Sources     port.CredentialObserver
	Executables port.Executables
	ProxyImage  string
	Checkout    port.Checkout
	Policy      policyport.Source
	Names       policyport.Names
	Files       manifestport.Files
	Parser      manifestport.Parser
	References  manifestport.References
	Digests     port.Digests
	// Devcontainers reads the merged devcontainer configuration once the other
	// checks have passed; nil leaves the approval without that member.
	Devcontainers port.Devcontainers
	Engine        port.Engine
}

// Inspect stops at unsafe prerequisites and retains only facts actually read.
func (i Inspector) Inspect(input port.Input) port.Result { return i.InspectBeforeEngine(input, nil) }

// InspectBeforeEngine retains the checkout pin across the local checkpoint and
// every subsequent engine observation. A refusal never opens an engine session.
func (i Inspector) InspectBeforeEngine(input port.Input, check func(port.Result) bool) (result port.Result) {
	result = port.Result{IgnoredSettings: ignoredSettings(input)}
	if i.AllowVersion3 && len(input.Root) > 4095 {
		result.Issues = []port.Issue{{Kind: port.CheckoutRoot, Subject: input.Root}}
		return result
	}
	if failure := i.Checkout.Pin(input.Root); failure != port.None {
		result.Issues = []port.Issue{{Kind: failure, Subject: input.Root}}
		return result
	}
	defer i.Checkout.Close()
	defer func() {
		if reporter, ok := i.Checkout.(port.ScanCapReporter); ok {
			if caps := reporter.ScanCaps(); caps != 0 {
				result.ScanCaps, result.ScanRoot = caps, input.Root
			}
		}
	}()
	p := policy.Inspect(i.Policy, i.Names)
	if p.Policy != nil && p.Policy.Version != 1 && p.Policy.Version != 2 && (p.Policy.Version != 3 || !i.AllowVersion3) {
		p = policyport.Result{Issues: []policyport.Issue{{Kind: policyport.Version, Path: []string{"version"}, Version: p.Policy.Version}}}
	}
	if index := githubToken(p.Policy); i.Run && index >= 0 {
		// GitHub credentials stay on the host, so run never stages one.
		path := []string{"credentials", strconv.Itoa(index), "kind"}
		p = policyport.Result{Issues: []policyport.Issue{{Kind: policyport.CredentialKindGated, Path: path, Version: p.Policy.Version}}}
	}
	if p.Policy != nil && p.Policy.Home != nil && p.Policy.Home.Harness != "" && i.Run {
		// Run cannot seed a Codex home yet, so it never starts a worker for one.
		// Inspection and approval opt in and show what the selection requests.
		p = policyport.Result{Issues: []policyport.Issue{{Kind: policyport.HomeHarnessGated, Path: []string{"home", "harness"}, Version: p.Policy.Version}}}
	}
	result.Policy = &p
	if p.Policy == nil || len(p.Issues) != 0 {
		return result
	}
	if i.AllowVersion3 {
		observation := port.CredentialResult{Issues: []port.CredentialIssue{{Rule: "state.unavailable", Index: -1}}}
		if i.Sources != nil {
			observation = i.Sources.Boundary()
		}
		result.Credentials = &observation
		if len(observation.Issues) > 0 {
			return result
		}
		observation = i.Sources.Inspect(p.Policy.Credentials)
		result.Credentials = &observation
		// Everything after the first observation sees the expanded sources, and
		// the later observation expands nothing.
		if len(observation.Grants) != 0 && len(observation.Grants) == len(p.Policy.Credentials) {
			expanded := *p.Policy
			expanded.Credentials = observation.Grants
			p.Policy = &expanded
		}
		if len(observation.Issues) > 0 {
			return result
		}
	}
	m := manifest.Inspect(p.Policy.Manifest, i.Files, i.Parser, i.References, p.Policy.ReservedEnvironment()...)
	result.Manifest = &m
	if m.Effective == nil || len(m.Issues) != 0 {
		return result
	}
	if input.OS != "linux" || !port.AcceptedArchitecture(input.Architecture) {
		result.Issues = []port.Issue{{Kind: port.HostUnsupported, Subject: "host"}}
		return result
	}
	checkout, failure := i.Checkout.Inspect()
	if failure != port.None {
		result.Issues = []port.Issue{{Kind: failure, Subject: input.Root}}
		return result
	}
	result.Checkout, result.Project = &checkout, input.Project
	if check != nil && !check(result) {
		return result
	}
	const engineBudget = 5 * time.Second
	session, failure := i.Engine.Open(input.Host, checkout.Root, engineBudget)
	if failure != port.None {
		result.Issues = []port.Issue{{Kind: failure, Subject: "DOCKER_HOST"}}
		return result
	}
	defer session.Close()
	result.EngineDeadline = session.Deadline()
	i.inspectEngine(&result, session)
	if i.AllowVersion3 {
		observation := i.Sources.Inspect(p.Policy.Credentials)
		result.Credentials = &observation
		if len(observation.Issues) > 0 {
			return result
		}
	}
	if i.Devcontainers != nil && len(result.Issues) == 0 && len(result.Manifest.Issues) == 0 {
		// Last of the checks: the CLI is slow, so it runs only for a checkout the other
		// checks passed, and the unchanged check below covers its whole call.
		started := time.Now()
		read, issue := i.Devcontainers.Read(port.DevcontainerRequest{Root: checkout.Root, Manifest: p.Policy.Manifest, Endpoint: session.Endpoint(), Additional: harnessFeature(p.Policy, m.Effective)})
		// Doctor's later engine observations keep the time they had: the CLI's own
		// call is not engine time.
		result.EngineDeadline = result.EngineDeadline.Add(time.Since(started))
		if issue.Kind != port.None {
			result.Issues = append(result.Issues, issue)
		} else {
			result.Devcontainer = &read
		}
	}
	if !i.Checkout.Unchanged() {
		kind := port.CheckoutChanged
		if reporter, ok := i.Checkout.(port.ScanLimitReporter); ok && reporter.ScanLimited() {
			kind = port.CheckoutUnavailable
		}
		result.Issues = append(result.Issues, port.Issue{Kind: kind, Subject: checkout.Root})
	}
	result.Ready = len(result.Issues) == 0 && len(result.Manifest.Issues) == 0
	return result
}

// harnessFeature is the feature the product adds for the run's harness: Claude Code's, for a
// claude-token grant whose project lists no feature of that name under any tag or digest. "" adds none.
func harnessFeature(p *policyport.Policy, settings *manifestport.Settings) string {
	if p == nil || settings == nil || !slices.ContainsFunc(p.Credentials, func(c policyport.Credential) bool { return c.Kind == "claude-token" }) {
		return ""
	}
	for key := range settings.Configuration.Fields["features"].Fields {
		if port.NamesClaudeCode(key) {
			return ""
		}
	}
	return port.ClaudeCodeKey
}

// githubToken is the written index of the first github-token request, or -1.
func githubToken(p *policyport.Policy) int {
	if p == nil {
		return -1
	}
	for index, credential := range p.Credentials {
		if credential.Kind == "github-token" {
			return index
		}
	}
	return -1
}

// ignoredSettings names, in a fixed order, the Docker variables that are set but
// never read: DOCKER_HOST alone selects the engine. Values are not kept.
func ignoredSettings(input port.Input) []string {
	var names []string
	for _, setting := range []struct{ key, value string }{
		{"DOCKER_CONTEXT", input.Context}, {"DOCKER_TLS_VERIFY", input.TLSVerify},
		{"DOCKER_CERT_PATH", input.CertPath}, {"DOCKER_API_VERSION", input.APIVersion},
	} {
		if setting.value != "" {
			names = append(names, setting.key)
		}
	}
	return names
}

func (i Inspector) inspectEngine(result *port.Result, session port.Session) {
	fail := func(kind port.Failure) {
		result.Issues = append(result.Issues, port.Issue{Kind: kind, Subject: "DOCKER_HOST"})
	}
	version, failure := session.Version()
	if failure != port.None {
		fail(failure)
		return
	}
	if !compatibleAPI(version) {
		fail(port.EngineAPI)
		return
	}
	info, failure := session.Info()
	if failure != port.None {
		fail(failure)
		return
	}
	if failure = engineFailure(version, info); failure != port.None {
		fail(failure)
		return
	}
	if routed(result.Policy.Policy.Network.Mode) && !egressVersion(version) {
		fail(port.EgressEngine)
		return
	}
	result.Engine = &port.EngineIdentity{Endpoint: session.Endpoint(), ID: info.ID, APIVersion: version.Negotiated, OS: info.OS, Architecture: architecture(info.Architecture), Product: engineProduct(version, info)}
	request := result.Manifest.Effective
	image, failure := i.lookupImage(session, request.Image)
	if failure == port.None && (!validImageID(image.ID) || !image.ConfigPresent) {
		failure = port.ImageInspect
	}
	if failure != port.None {
		result.Issues = append(result.Issues, port.Issue{Kind: failure, Subject: request.Image})
		return
	}
	result.Image = &port.ImageIdentity{Reference: request.Image, ID: image.ID, OS: image.OS, Architecture: image.Architecture}
	result.Issues = append(result.Issues, i.imageIssues(image, *request, architecture(info.Architecture))...)
	validated := manifest.WithMetadata(*result.Manifest, image.Label, i.Parser)
	result.Manifest = &validated
	if len(result.Issues) == 0 && len(validated.Issues) == 0 && routed(result.Policy.Policy.Network.Mode) {
		i.inspectProxy(result, session)
	}
	if !session.Unchanged() {
		fail(port.EngineChanged)
		return
	}
	current, failure := session.Info()
	if failure != port.None {
		fail(failure)
		return
	}
	if current.ID != info.ID || !session.Unchanged() {
		fail(port.EngineChanged)
	}
}

func engineFailure(version port.Version, info port.Info) port.Failure {
	if strings.TrimSpace(info.ID) == "" {
		return port.EngineIdentityMissing
	}
	if version.OS != "linux" || info.OS != "linux" || !port.AcceptedArchitecture(architecture(version.Architecture)) || architecture(version.Architecture) != architecture(info.Architecture) {
		return port.EnginePlatform
	}
	return port.None
}

func engineProduct(version port.Version, info port.Info) string {
	for _, known := range []struct{ match, name string }{
		{"docker desktop", "Docker Desktop"}, {"rancher", "Rancher Desktop"}, {"podman", "Podman"},
	} {
		if strings.Contains(strings.ToLower(version.Product), known.match) || strings.Contains(strings.ToLower(info.OperatingSystem), known.match) {
			return known.name
		}
	}
	if product := strings.TrimSpace(version.Product); product != "" {
		return product
	}
	return "unknown"
}

func architecture(value string) string {
	switch value {
	case "x86_64":
		return "amd64"
	case "aarch64":
		return "arm64"
	}
	return value
}

// ValidateEngine applies the same negotiated-API/native-platform rules for
// recovery as readiness, without re-reading mutable startup configuration.
func ValidateEngine(version port.Version, info port.Info) port.Failure {
	if !compatibleAPI(version) {
		return port.EngineAPI
	}
	return engineFailure(version, info)
}
