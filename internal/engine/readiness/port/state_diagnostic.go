package port

import (
	"strconv"
	"strings"
)

// StateDiagnostic is shared by credential readiness and protected approval state.
func StateDiagnostic(rule, field string) Problem {
	p := Problem{Rule: "approval." + rule, Exit: 1, Message: "Approval was refused", Fix: "inspect with itos container doctor and run itos container approve after resolving the problem", Field: field}
	switch rule {
	case "state.location":
		p.Exit = 2
		p.Message = "Host state location must be absolute, valid UTF-8 and at most 4095 bytes"
		p.Fix = "set an absolute XDG_STATE_HOME, or an absolute HOME for its fallback, whose selected state path including /itos-container is valid UTF-8 and at most 4095 bytes"
	case "state.exposed":
		p.Message = "Control state is exposed to an outstanding worker checkout"
		p.Fix = "choose a state location outside worker checkouts or finish recovery from the blocking worker’s original checkout; reapproval alone cannot fix exposure"
		p.Field = "state"
	case "state.path":
		p.Message = "Approval state path is unsafe or was substituted"
		p.Fix = "use a stable state tree outside the checkout; a symbolic link above itos-container in the selected state path or in the account home's .local/state path is resolved once per command, but no link may lie at or below itos-container, dangle, loop or name a file"
	case "state.unsafe":
		p.Message = "Approval state ownership, permissions or file type is unsafe"
		p.Fix = "have the host user inspect the state; managed directories must be owned mode 0700 and regular records mode 0600"
	case "state.invalid":
		p.Message = "Active approval record is invalid"
		p.Fix = "have the host user inspect the invalid state before requesting fresh approval"
	case "state.unavailable":
		p.Exit = 3
		p.Message = "Approval state is unavailable"
		p.Fix = "resolve the cause and inspect again with itos container doctor; approve cannot clear it. The effective user needs a local /etc/passwd entry with an existing absolute home directory, so LDAP or SSSD-only accounts are refused. " +
			"A state location the catalog retains may be missing or unreadable, which refuses every selection on the account until the host user restores the original directory or removes its record under the account home's .local/state/itos-container/coordination after confirming no worker uses it. " +
			"Admission, session or intent records with no catalog beside them refuse the selection that holds them, and every selection when they are in the account home's .local/state/itos-container, so choosing another XDG_STATE_HOME does not help there; the host user moves those directories out of the tree after confirming no worker uses them"
	case "state.busy":
		p.Exit = 75
		p.Message = "Approval state lock wait exceeded the call budget"
		p.Fix = "retry after the other control-state operation completes"
	case "state.write":
		p.Exit = 75
		p.Message = "Approval publication could not be confirmed durable"
		p.Fix = "inspect actual state with itos container doctor before retrying approval"
	}
	if p.Field == "" {
		p.Field = "approval"
	}
	return p
}

// quoteState quotes a path and escapes each semicolon, so a path holding "; "
// cannot start another field in the plain "message; fix" line.
func quoteState(s string) string {
	return strings.ReplaceAll(strconv.Quote(s), ";", `\x3b`)
}

// StatePathDiagnostic is state.path for a catalog identity mismatch: it names the
// changed directory, the entry the person moves aside to repair it, and the
// location whose catalog record that is. An empty location means the repair
// entry is the fixed state tree. Paths are quoted so a control character cannot
// start another output line; a semicolon in a path is escaped, so the plain line splits only where the diagnostic does.
func StatePathDiagnostic(field, changed, repair, location string) Problem {
	p := StateDiagnostic("state.path", field)
	p.Message = "Approval state path " + quoteState(changed) + " no longer has the identity the control-state catalog recorded"
	p.Fix = "restore the original directory at " + quoteState(changed) + ", or, after confirming no worker runs on this account, move " + quoteState(repair) + " aside; then inspect again with itos container doctor"
	if location != "" {
		p.Fix = "restore the original directory at " + quoteState(changed) + ", or, after confirming no worker uses state recorded under " + quoteState(location) +
			", move its catalog record " + quoteState(repair) + " out of the coordination directory; then inspect again with itos container doctor"
	}
	p.Path = &changed
	return p
}
