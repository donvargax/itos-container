package command

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/donvargax/itos-container/internal/cli"
	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	manifest "github.com/donvargax/itos-container/internal/engine/manifest/port"
	policy "github.com/donvargax/itos-container/internal/engine/policy/port"
	"github.com/donvargax/itos-container/internal/engine/readiness/port"
	"github.com/donvargax/itos-container/internal/slices/doctor/port/porttest"
)

func TestOrdinaryDoctorUsesReadinessAndPreservesDiagnostics(t *testing.T) {
	for kind := port.Failure(0); kind < 64; kind++ {
		if readinessDiagnostic(port.Issue{Kind: kind, Subject: "requested"}).Rule == "doctor.image.digest" {
			t.Fatalf("failure %d still reports the retired RepoDigests refusal", kind)
		}
	}
	for _, withJSON := range []bool{false, true} {
		var stdout, stderr bytes.Buffer
		r := &porttest.Readiness{Result: port.Result{
			Policy:   &policy.Result{Issues: []policy.Issue{{Kind: policy.Unreadable}}},
			Manifest: &manifest.Result{Path: "worker.json", Issues: []manifest.Issue{{Kind: manifest.Missing}}},
			Issues:   []port.Issue{{Kind: port.ImagePlatform, Subject: "requested"}, {Kind: port.EngineTimeout, Subject: "DOCKER_HOST"}},
		}}
		c := CLI{Readiness: r, JSON: withJSON}
		if code := c.Run(&cli.UI{Stdout: &stdout, Stderr: &stderr}); code != 75 || r.Reads != 1 {
			t.Fatal(code, r.Reads)
		}
		if !strings.Contains(stderr.String(), "worker.json") {
			t.Fatal(stderr.String())
		}
		if withJSON {
			var body struct {
				OK         bool
				Inspection inspectionReport
				Problems   []struct {
					Rule string
					Exit int
				}
				Manifest manifestReport
			}
			if err := json.Unmarshal(stdout.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if body.OK || body.Inspection.Ready || body.Manifest.Valid || len(body.Problems) != 4 || body.Problems[0].Exit != 3 || body.Problems[1].Exit != 2 || body.Problems[2].Exit != 1 || body.Problems[3].Exit != 75 {
				t.Fatal(stdout.String())
			}
		}
	}
}

func TestUnknownReadinessFailureCannotSucceed(t *testing.T) {
	p := readinessDiagnostic(port.Issue{Kind: port.Failure(255), Subject: "inspection"})
	if p.Exit != 70 || p.Rule != "doctor.internal" || p.Field != "inspection" || p.Message == "" || p.Fix == "" {
		t.Fatal(p)
	}
}

func TestReadinessReportsEngineProductAndEscapesPlainText(t *testing.T) {
	for _, withJSON := range []bool{false, true} {
		var stdout, stderr bytes.Buffer
		product := "Custom\nEngine\t\"edition\""
		result := port.Result{Ready: true, Engine: &port.EngineIdentity{
			Endpoint: "unix:///engine.sock", ID: "engine-A", APIVersion: "1.56",
			OS: "linux", Architecture: "amd64", Product: product,
		}}
		if code := presentReadiness(&cli.UI{Stdout: &stdout, Stderr: &stderr}, result, withJSON, nil); code != 0 {
			t.Fatal(code, stderr.String())
		}
		if withJSON {
			var body struct {
				Inspection struct{ Engine map[string]any }
			}
			if err := json.Unmarshal(stdout.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			want := map[string]any{"endpoint": "unix:///engine.sock", "id": "engine-A", "api_version": "1.56", "os": "linux", "architecture": "amd64", "product": product}
			if !reflect.DeepEqual(body.Inspection.Engine, want) {
				t.Fatalf("engine = %#v, want %#v", body.Inspection.Engine, want)
			}
		} else {
			want := "inspection ready\nengine: unix:///engine.sock (engine-A; product: Custom\\nEngine\\t\\\"edition\\\")\nruntime isolation is not established\n"
			if stdout.String() != want {
				t.Fatalf("plain inspection = %q, want %q", stdout.String(), want)
			}
		}
	}
}

func TestReadyDoctorOmitsCredentialFailureGrantList(t *testing.T) {
	var stdout, stderr bytes.Buffer
	r := &porttest.Readiness{Result: port.Result{
		Ready: true,
		Policy: &policy.Result{Policy: &policy.Policy{
			Version: 3,
			Credentials: []policy.Credential{
				{Kind: "claude-token", Source: "/example/claude.json"},
			},
		}},
		Credentials: &port.CredentialResult{},
	}}
	c := CLI{Readiness: r, JSON: true}
	if code := c.Run(&cli.UI{Stdout: &stdout, Stderr: &stderr}); code != 0 {
		t.Fatalf("ready doctor returned exit %d: %s", code, stderr.String())
	}
	var body struct {
		OK          bool
		Problems    []readinessProblem
		Credentials json.RawMessage
	}
	if err := json.Unmarshal(stdout.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if !body.OK || len(body.Problems) != 0 || body.Credentials != nil {
		t.Fatalf("successful inspection must omit the credential failure grant list: %s", stdout.String())
	}
}

func TestUnsupportedHostReadinessDiagnostic(t *testing.T) {
	var stdout, stderr bytes.Buffer
	r := &porttest.Readiness{Result: port.Result{
		Issues: []port.Issue{{Kind: port.HostUnsupported, Subject: "host"}},
	}}
	c := CLI{Readiness: r, JSON: true}
	if code := c.Run(&cli.UI{Stdout: &stdout, Stderr: &stderr}); code != 1 || r.Reads != 1 {
		t.Fatalf("unsupported host returned exit %d after %d inspections", code, r.Reads)
	}
	var body struct {
		Schema     int
		OK         *bool
		Inspection map[string]any
		Problems   []readinessProblem
	}
	if err := json.Unmarshal(stdout.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body.Schema != 1 || body.OK == nil || *body.OK || !reflect.DeepEqual(body.Inspection, map[string]any{"ready": false}) || len(body.Problems) != 1 {
		t.Fatalf("unsupported host must report refusal without uninspected identities: %s", stdout.String())
	}
	p := body.Problems[0]
	if p.Rule != "doctor.host.unsupported" || p.Exit != 1 || p.Field != "host" || p.Path != nil || p.Image != "" || p.Message == "" || p.Fix == "" {
		t.Fatalf("incomplete unsupported-host diagnostic: %+v", p)
	}
}

func TestPlainReadinessRetainsRequestedCredentialsOnFailure(t *testing.T) {
	var stdout, stderr bytes.Buffer
	result := port.Result{
		Credentials: &port.CredentialResult{Issues: []port.CredentialIssue{{Rule: "credential.missing", Index: 0}}},
	}
	report := approval.Report{Status: "unavailable", RequestedText: []string{
		`credentials: claude-token source="/vault/claude" target="/run/itos-container/credentials/claude-token"`,
		`credentials: github-token source="/vault/github" target="/run/itos-container/credentials/github-token"`,
	}}
	code := present(&cli.UI{Stdout: &stdout, Stderr: &stderr}, result, false, &report, nil, nil)
	if code != 3 {
		t.Fatalf("missing credential returned exit %d, want 3", code)
	}
	want := "approval unavailable\nfingerprint: \n\n" +
		"credentials: claude-token source=\"/vault/claude\" target=\"/run/itos-container/credentials/claude-token\"\n" +
		"credentials: github-token source=\"/vault/github\" target=\"/run/itos-container/credentials/github-token\"\n" +
		"runtime isolation is not established\n"
	if stdout.String() != want {
		t.Fatalf("requested grants disappeared or changed on refusal: %q, want %q", stdout.String(), want)
	}
	if !strings.Contains(stderr.String(), `credential.missing "itos-container.yaml/credentials/0/source": Credential source is absent;`) {
		t.Fatalf("missing source lost its diagnostic: %s", stderr.String())
	}
}

func TestOrdinaryDoctorPrintsOneScanCapWarningOnStderrOnly(t *testing.T) {
	for _, withJSON := range []bool{false, true} {
		var plain, capped, stderr bytes.Buffer
		result := port.Result{Ready: true}
		c := CLI{Readiness: &porttest.Readiness{Result: result}, JSON: withJSON}
		if code := c.Run(&cli.UI{Stdout: &plain, Stderr: &bytes.Buffer{}}); code != 0 {
			t.Fatal(code)
		}
		result.ScanCaps, result.ScanRoot = port.ScanEntries, "/checkout"
		c = CLI{Readiness: &porttest.Readiness{Result: result}, JSON: withJSON}
		if code := c.Run(&cli.UI{Stdout: &capped, Stderr: &stderr}); code != 0 {
			t.Fatal(code)
		}
		if want := "itos-container: " + port.ScanCapWarningLine("/checkout", port.ScanEntries) + "\n"; !strings.Contains(stderr.String(), want) || strings.Count(stderr.String(), "scan-cap") != 1 {
			t.Fatalf("json=%t stderr = %q", withJSON, stderr.String())
		}
		if plain.String() != capped.String() {
			t.Fatalf("json=%t stdout changed:\n%s\n%s", withJSON, plain.String(), capped.String())
		}
	}
}

func TestReadinessReportsIgnoredDockerVariablesWithoutChangingTheOutcome(t *testing.T) {
	const notice = "itos-container: notice: Docker contexts are not read; ignored DOCKER_CONTEXT, DOCKER_API_VERSION; the engine is selected by DOCKER_HOST alone\n"
	for _, withJSON := range []bool{false, true} {
		var stdout, stderr bytes.Buffer
		result := port.Result{Ready: true, IgnoredSettings: []string{"DOCKER_CONTEXT", "DOCKER_API_VERSION"}}
		if code := presentReadiness(&cli.UI{Stdout: &stdout, Stderr: &stderr}, result, withJSON, nil); code != 0 {
			t.Fatal(code, stderr.String())
		}
		if !strings.Contains(stderr.String(), notice) || strings.Count(stderr.String(), "notice:") != 1 {
			t.Fatalf("stderr = %q", stderr.String())
		}
		if withJSON {
			var body struct {
				OK       bool
				Ignored  []string `json:"ignored_engine_settings"`
				Problems []any
			}
			if err := json.Unmarshal(stdout.Bytes(), &body); err != nil {
				t.Fatal(err)
			}
			if !body.OK || len(body.Problems) != 0 || !reflect.DeepEqual(body.Ignored, result.IgnoredSettings) {
				t.Fatalf("body = %#v", body)
			}
		}
	}
	var stdout, stderr bytes.Buffer
	presentReadiness(&cli.UI{Stdout: &stdout, Stderr: &stderr}, port.Result{Ready: true}, true, nil)
	if strings.Contains(stdout.String(), "ignored_engine_settings") || strings.Contains(stderr.String(), "notice:") {
		t.Fatalf("nothing set but reported: %q %q", stdout.String(), stderr.String())
	}
}
