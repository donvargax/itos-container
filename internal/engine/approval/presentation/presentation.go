// Package presentation renders safe approval reviews and structured outcomes.
package presentation

import (
	"bufio"
	"encoding/json"
	"fmt"
	"golang.org/x/term"
	"io"
	"os"
	"slices"
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/donvargax/itos-container/internal/engine/approval/domain"
	"github.com/donvargax/itos-container/internal/engine/approval/port"
)

// UI binds host terminal streams and the existing prerequisite classifiers.
type UI struct {
	In       io.Reader
	Out, Err io.Writer
}

func terminal(value any) bool { f, ok := value.(*os.File); return ok && term.IsTerminal(int(f.Fd())) }

// Terminal requires both review descriptors to be terminals.
func (u UI) Terminal() bool { return terminal(u.In) && terminal(u.Out) }
func object(text string) any {
	if text == "" {
		return nil
	}
	var value any
	// Numbers stay their literal text, so a respelled number is a difference.
	decoder := json.NewDecoder(strings.NewReader(text))
	decoder.UseNumber()
	_ = decoder.Decode(&value)
	return value
}
func jsonText(value any) string { data, _ := json.Marshal(value); return terminalText(string(data)) }

// terminalText escapes non-printing Unicode for display only. encoding/json
// already escapes ASCII controls but leaves C1 and bidi controls as literal UTF-8.
// JSON escapes (including surrogate pairs) preserve the decoded values without
// changing the canonical bytes used by approval records and fingerprints.
func terminalText(text string) string {
	var out strings.Builder
	for _, r := range text {
		if unicode.IsPrint(r) {
			out.WriteRune(r)
		} else {
			for _, unit := range utf16.Encode([]rune{r}) {
				_, _ = fmt.Fprintf(&out, `\u%04x`, unit)
			}
		}
	}
	return out.String()
}

// Report computes sorted leaf differences, comparing containerEnv as one map.
func (u UI) Report(v port.View) port.Report {
	report := port.Report{Status: v.Status, Fingerprint: v.Candidate.Fingerprint, Effective: object(v.Candidate.Canonical), Differences: []port.Change{}}
	report.EffectiveText = jsonText(report.Effective)
	report.RequestedText = append(append(devcontainerLines(report.Effective), grantLines(requested(v))...), harnessLines(report.Effective)...)
	if v.Record.Generation != "" {
		g := v.Record.Generation
		report.Generation = &g
		report.Differences = domain.Differences(object(v.Record.Canonical), report.Effective)
	}
	return report
}

// Problems reuses prerequisite rules and maps only approval's typed failures.
func (u UI) Problems(v port.View) []port.Problem { return port.Problems(v) }

// Print emits one JSON object or escaped plain status, never a prompt.
func (u UI) Print(v port.View, withJSON bool) int {
	report, problems := u.Report(v), u.Problems(v)
	code := 0
	for _, p := range problems {
		code = max(code, p.Exit)
		location := p.Rule
		if p.File != "" && p.Path != nil {
			location += " " + jsonText(p.File+*p.Path)
		}
		_, _ = fmt.Fprintf(u.Err, "%s: %s; %s\n", location, p.Message, p.Fix)
	}
	if withJSON {
		type inspectionState struct {
			Ready bool `json:"ready"`
		}
		var inspection *inspectionState
		if v.Inspection.Credentials != nil && len(v.Inspection.Credentials.Issues) > 0 {
			inspection = &inspectionState{Ready: false}
		}
		data, _ := json.Marshal(struct {
			Schema      int                    `json:"schema"`
			OK          bool                   `json:"ok"`
			Problems    []port.Problem         `json:"problems"`
			Approval    port.Report            `json:"approval"`
			Credentials []port.CredentialGrant `json:"credentials,omitempty"`
			Inspection  *inspectionState       `json:"inspection,omitempty"`
		}{1, code == 0, problems, report, requested(v), inspection})
		_, _ = fmt.Fprintln(u.Out, string(data))
	} else {
		_, _ = fmt.Fprintf(u.Out, "approval %s\nfingerprint: %s\n%s\n", report.Status, report.Fingerprint, terminalText(v.Candidate.Canonical))
		if allowlist(report.Effective) != nil {
			u.networkDisclosure(report.Effective)
		}
		u.credentialDisclosure(report.Effective)
		u.homeDisclosure(report.Effective)
		for _, line := range devcontainerLines(report.Effective) {
			_, _ = fmt.Fprintln(u.Out, line)
		}
		for _, line := range grantLines(requested(v)) {
			_, _ = fmt.Fprintln(u.Out, line)
		}
		if report.Status != "matching" {
			_, _ = fmt.Fprintln(u.Out, "Review with itos container approve")
		}
	}
	return code
}

// Review shows all data before accepting only a complete yes line. Display-only
// escaping prevents terminal controls from altering the review or its differences.
func (u UI) Review(v port.View) bool {
	u.Show(v)
	_, _ = fmt.Fprint(u.Out, "Approve these settings? y/N: ")
	line, err := bufio.NewReader(io.LimitReader(u.In, 4097)).ReadString('\n')
	if err != nil {
		return false
	}
	answer := strings.ToLower(strings.TrimSpace(line))
	return answer == "y" || answer == "yes"
}

// Show prints the whole review, every effective setting, the restrictions, what the
// devcontainer CLI contributed and the sorted old-to-new differences, and asks
// nothing: run prints it when no terminal is there to answer.
func (u UI) Show(v port.View) {
	effective := object(v.Candidate.Canonical)
	if allowlist(effective) != nil || open(effective) || len(grants(effective)) > 0 {
		_, _ = fmt.Fprintln(u.Out, "Effective settings:", terminalText(v.Candidate.Canonical))
	} else {
		_, _ = fmt.Fprintln(u.Out, "Effective offline settings:", terminalText(v.Candidate.Canonical))
	}
	if allowlist(effective) != nil {
		u.networkDisclosure(effective)
	} else {
		_, _ = fmt.Fprintln(u.Out, restriction(effective))
	}
	u.credentialDisclosure(effective)
	u.homeDisclosure(effective)
	for _, line := range devcontainerLines(effective) {
		_, _ = fmt.Fprintln(u.Out, line)
	}
	if m := v.Inspection.Manifest; m != nil {
		for _, unused := range append(append([]string{}, m.Unused...), m.Metadata.Unused...) {
			_, _ = fmt.Fprintln(u.Out, "Unused field:", jsonText(unused))
		}
	}
	for _, change := range u.Report(v).Differences {
		_, _ = fmt.Fprintf(u.Out, "%s: %s -> %s\n", terminalText(change.Path), jsonText(change.Before), jsonText(change.After))
	}
}

// allowlist reads only the validated candidate, never a previous approval.
func allowlist(effective any) []any {
	s, _ := effective.(map[string]any)
	if s["profile"] != "allowlist-v1" && s["profile"] != "allowlist-credentials-v1" && s["profile"] != "allowlist-home-v1" && s["profile"] != "allowlist-credentials-home-v1" {
		return nil
	}
	p, _ := s["policy"].(map[string]any)
	n, _ := p["network"].(map[string]any)
	names, _ := n["allow"].([]any)
	return names
}

// open reads only the validated candidate: whether its approved network mode is open, whatever the
// profile's name says of a home or credentials besides.
func open(effective any) bool {
	s, _ := effective.(map[string]any)
	p, _ := s["policy"].(map[string]any)
	n, _ := p["network"].(map[string]any)
	return n["mode"] == "open"
}

func (u UI) homeDisclosure(effective any) {
	s, _ := effective.(map[string]any)
	if s["home"] == nil {
		return
	}
	host, _ := s["host"].(map[string]any)
	_, _ = fmt.Fprintf(u.Out, "Harness home: private volume at /home/itos, mode 0700, owner %s:%s.\n", host["uid"], host["gid"])
	_, _ = fmt.Fprintln(u.Out, "Scoped to this checkout and retained after exit and stop; the host home is never mounted or copied.")
	_, _ = fmt.Fprintln(u.Out, "Contents are hostile worker data reused by the next run. Only a terminal-consented reset or delete discards them; disabling home does not delete it.")
	for _, line := range harnessLines(effective) {
		_, _ = fmt.Fprintln(u.Out, line)
	}
}

// harnessLines state what an approved OpenCode harness binds, from the
// validated candidate: the profile, every environment value, where OpenCode
// keeps its state, who chooses the provider and model, and what it delivers.
func harnessLines(effective any) []string {
	s, _ := effective.(map[string]any)
	home, _ := s["home"].(map[string]any)
	harnesses, _ := home["harnesses"].([]any)
	var lines []string
	if codex, _ := home["harness"].(map[string]any); codex["kind"] == "codex" {
		lines = append(lines, codexLines(codex)...)
	}
	for _, entry := range harnesses {
		harness, _ := entry.(map[string]any)
		if harness["name"] != "opencode" {
			continue
		}
		lines = append(lines, fmt.Sprintf("OpenCode harness: profile %s.", terminalText(fmt.Sprint(harness["profile"]))))
		for _, pair := range port.OpenCodeEnvironment() {
			lines = append(lines, pair[0]+"="+pair[1])
		}
		lines = append(lines, "OpenCode global configuration, data and state live in /home/itos.",
			"The checkout's own opencode.json and .opencode configuration also apply, loaded before this profile, which overrides them where they conflict.",
			"Any managed configuration in the approved image (/etc/opencode) loads after this profile and overrides it.",
			"The image's other OPENCODE_* defaults stay in effect and can redirect or turn off configuration layers (OPENCODE_CONFIG, OPENCODE_CONFIG_DIR, which replaces the global directory, OPENCODE_DISABLE_PROJECT_CONFIG).",
			"The argv and the checkout choose the provider and model; run never does.")
		if networkMode(s) == "offline" {
			lines = append(lines, "No provider is reachable: this policy is offline.")
		} else {
			lines = append(lines, "A provider is reachable only through the approved allowlist.")
		}
		lines = append(lines, "No OpenCode login is delivered by this setting. The profile is no network or credential grant.")
	}
	return lines
}

// codexLines state what the approved Codex default binds, from the validated
// candidate: the seed and where it lands, what it sets, what it leaves to the
// worker, the reserved name and what it does not deliver.
func codexLines(codex map[string]any) []string {
	seed, target := terminalText(fmt.Sprint(codex["seed"])), terminalText(fmt.Sprint(codex["target"]))
	return []string{
		fmt.Sprintf("Codex harness: seed %s at %s.", seed, target),
		fmt.Sprintf("Each run sets CODEX_HOME=%s and rewrites only config.toml there from the fixed %s seed.", target, seed),
		"The seed turns off Codex update checks, analytics and plugins, and Codex's own sandbox; this container is the sandbox.",
		fmt.Sprintf("Codex sessions, history and other files under %s are hostile worker data kept for the next run; run does not read, reset or remove them.", target),
		"CODEX_HOME is reserved: the manifest's containerEnv cannot set it.",
		"No Codex login is delivered by this setting. The seed is no network or credential grant.",
	}
}

func networkMode(s map[string]any) any {
	p, _ := s["policy"].(map[string]any)
	n, _ := p["network"].(map[string]any)
	return n["mode"]
}

func (u UI) networkDisclosure(effective any) {
	_, _ = fmt.Fprintln(u.Out, restriction(effective))
	_, _ = fmt.Fprintln(u.Out, "This profile grants network. The worker can reach only these host names, through an owned proxy, by CONNECT on port 443:")
	for _, name := range allowlist(effective) {
		_, _ = fmt.Fprintln(u.Out, "network.allow:", name)
	}
	_, _ = fmt.Fprintln(u.Out, "No TLS interception: the proxy verifies the CONNECT name and the first ClientHello's SNI.")
	_, _ = fmt.Fprintln(u.Out, "It cannot see the HTTP Host inside TLS or anything after that hello, a second hello after a HelloRetryRequest included, so fronting remains a limit, as does a hello the upstream reads differently, and it cannot stop data sent to an allowed service.")
	_, _ = fmt.Fprintln(u.Out, "Clients that omit SNI or send ECH, and SSH over 443, are refused.")
	_, _ = fmt.Fprintln(u.Out, "The proxy logs each refusal, but a stored log is no proof that every refusal was kept: a log that ends early reads as a complete one.")
}

// devcontainerLines say what the approval binds beyond the policy and the manifest:
// the image tag and the image ID it resolves to, each feature source with the
// digest that pins it or the warning that none does, and the lock file. Each value
// is escaped as the rest of the review. A candidate without the member shows none.
func devcontainerLines(effective any) []string {
	s, _ := effective.(map[string]any)
	member, ok := s["devcontainer"].(map[string]any)
	if !ok {
		return nil
	}
	text := func(value any) string { name, _ := value.(string); return terminalText(name) }
	image, _ := s["image"].(map[string]any)
	lines := []string{"Image: " + text(image["reference"]) + " resolves to " + text(image["id"])}
	features, _ := member["features"].([]any)
	for _, raw := range features {
		feature, _ := raw.(map[string]any)
		id, kind := text(feature["id"]), text(feature["type"])
		switch digest, pinned := feature["digest"].(string); {
		case !pinned:
			lines = append(lines, "Feature: "+id+" ("+kind+") not pinned: its content can change behind this reference")
		case feature["path"] != nil:
			lines = append(lines, "Feature: "+id+" ("+kind+") "+terminalText(digest)+", folder "+text(feature["path"])+" resolves to "+text(feature["resolved"]))
		default:
			lines = append(lines, "Feature: "+id+" ("+kind+") "+terminalText(digest))
		}
	}
	// initializeCommand runs on the host before the container starts, so each command is shown
	// whole, on a line of its own, from the merged configuration: a feature or an image label can add one.
	configuration, _ := member["configuration"].(map[string]any)
	for _, command := range hostCommands(configuration["initializeCommand"]) {
		lines = append(lines, "runs on the host before the container starts: initializeCommand "+terminalText(command))
	}
	if lock, ok := member["lock"].(string); ok {
		return append(lines, "Lock file: "+terminalText(lock))
	}
	return append(lines, "Lock file: none")
}

// hostCommands are the commands an initializeCommand value holds: a string is one command, a list of
// strings is one command's words, and a list of other values or an object is one command for each entry.
func hostCommands(value any) []string {
	switch v := value.(type) {
	case string:
		return []string{v}
	case []any:
		if len(v) == 0 {
			return nil
		}
		words := make([]string, 0, len(v))
		for _, word := range v {
			text, ok := word.(string)
			if !ok {
				words = nil
				break
			}
			words = append(words, text)
		}
		if words != nil {
			return []string{strings.Join(words, " ")}
		}
		var commands []string
		for _, entry := range v {
			commands = append(commands, hostCommands(entry)...)
		}
		return commands
	case map[string]any:
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		var commands []string
		for _, key := range keys {
			commands = append(commands, hostCommands(v[key])...)
		}
		return commands
	}
	return nil
}
