package command

import (
	"fmt"
	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	"slices"
	"strconv"
	"strings"

	"github.com/donvargax/itos-container/internal/cli"
	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

type checkoutReport struct {
	Root      string `json:"root"`
	Device    string `json:"device"`
	Inode     string `json:"inode"`
	GitDevice string `json:"git_device"`
	GitInode  string `json:"git_inode"`
}
type engineReport struct {
	Endpoint     string `json:"endpoint"`
	ID           string `json:"id"`
	APIVersion   string `json:"api_version"`
	OS           string `json:"os"`
	Architecture string `json:"architecture"`
	Product      string `json:"product"`
}
type imageReport struct {
	Reference    string `json:"reference"`
	ID           string `json:"id"`
	OS           string `json:"os"`
	Architecture string `json:"architecture"`
}
type inspectionReport struct {
	Ready    bool            `json:"ready"`
	Checkout *checkoutReport `json:"checkout,omitempty"`
	Engine   *engineReport   `json:"engine,omitempty"`
	Image    *imageReport    `json:"image,omitempty"`
	// CheckoutSockets is the detected backend, or unknown when detection did not finish.
	CheckoutSockets *socketsReport `json:"checkout_sockets,omitempty"`
}
type readinessProblem = port.Problem

func presentReadiness(u *cli.UI, result port.Result, withJSON bool, sockets *socketsOutcome) int {
	return present(u, result, withJSON, nil, nil, sockets)
}

func presentApprovalReadiness(u *cli.UI, view approval.View, presentation approval.Presentation, withJSON bool, sockets *socketsOutcome) int {
	report := presentation.Report(view)
	var problems []approval.Problem
	if view.Failure != "" {
		problems = presentation.Problems(view)
	}
	return present(u, view.Inspection, withJSON, &report, problems, sockets)
}

func present(u *cli.UI, result port.Result, withJSON bool, approvalReport *approval.Report, approvalProblems []approval.Problem, sockets *socketsOutcome) int {
	inspection := inspectionReport{Ready: result.Ready}
	if c := result.Checkout; c != nil {
		inspection.Checkout = &checkoutReport{c.Root, c.Device, c.Inode, c.GitDevice, c.GitInode}
	}
	if e := result.Engine; e != nil {
		inspection.Engine = &engineReport{e.Endpoint, e.ID, e.APIVersion, e.OS, e.Architecture, e.Product}
	}
	if i := result.Image; i != nil {
		inspection.Image = &imageReport{i.Reference, i.ID, i.OS, i.Architecture}
	}
	problems := []any{}
	code := 0
	scope := ""
	if result.Policy != nil {
		for _, issue := range result.Policy.Issues {
			scope = "policy"
			p := policyDiagnostic(issue)
			problems = append(problems, p)
			code = max(code, p.Exit)
			u.Line(printable(p.File+p.Path) + ": " + p.Message + "; " + p.Fix)
		}
	}
	var manifest *manifestReport
	if result.Manifest != nil {
		view := manifestView(*result.Manifest)
		manifest = &view
		for _, issue := range result.Manifest.Issues {
			scope = "manifest"
			p := manifestDiagnostic(*result.Manifest, issue)
			problems = append(problems, p)
			code = max(code, p.Exit)
			u.Line(printable(p.File+p.Path) + ": " + p.Message + "; " + p.Fix)
		}
	}
	for _, issue := range result.Issues {
		p := readinessDiagnostic(issue)
		problems = append(problems, p)
		code = max(code, p.Exit)
		u.Line(p.Message + "; " + p.Fix)
	}
	if sockets != nil {
		inspection.CheckoutSockets = sockets.report
	}
	var requested []credentialGrant
	if result.Credentials != nil && len(result.Credentials.Issues) > 0 {
		for _, issue := range result.Credentials.Issues {
			p := port.CredentialDiagnostic(issue)
			problems = append(problems, p)
			code = max(code, p.Exit)
			location := p.Rule
			if p.Path != nil {
				location += " " + strconv.Quote(p.File+*p.Path)
			}
			u.Line(location + ": " + p.Message + "; " + p.Fix)
		}
		if result.Policy != nil && result.Policy.Policy != nil {
			for _, g := range result.Policy.Policy.Credentials {
				requested = append(requested, credentialGrant{g.Kind, g.Source, "/run/itos-container/credentials/" + g.Kind})
			}
			slices.SortFunc(requested, func(a, b credentialGrant) int { return strings.Compare(a.Kind, b.Kind) })
		}
	}
	warnings := result.Credentials.FilesystemWarnings()
	printCredentialWarnings(u, warnings)
	if line := result.Credentials.ExtraFilesWarning(); line != "" {
		_, _ = fmt.Fprintln(u.Stderr, line) // a warning line of its own, with no program name
	}
	if line := result.ScanCapWarning(); line != "" {
		u.Line(line)
	}
	for _, p := range approvalProblems {
		problems = append(problems, p)
		code = max(code, p.Exit)
		u.Line(p.Rule + ": " + p.Message + "; " + p.Fix)
	}
	if len(result.IgnoredSettings) > 0 {
		u.Line("notice: Docker contexts are not read; ignored " + strings.Join(result.IgnoredSettings, ", ") + "; the engine is selected by DOCKER_HOST alone")
	}
	if approvalReport != nil && approvalReport.Status != "matching" {
		u.Line("Review with itos container approve")
	}
	if withJSON {
		u.JSON(struct {
			Approval        *approval.Report  `json:"approval,omitempty"`
			Schema          int               `json:"schema"`
			Scope           string            `json:"scope,omitempty"`
			OK              bool              `json:"ok"`
			Problems        []any             `json:"problems"`
			Inspection      inspectionReport  `json:"inspection"`
			Manifest        *manifestReport   `json:"manifest,omitempty"`
			Credentials     []credentialGrant `json:"credentials,omitempty"`
			IgnoredSettings []string          `json:"ignored_engine_settings,omitempty"`
			credentialWarningReport
		}{approvalReport, 1, scope, inspection.Ready && code == 0, problems, inspection, manifest, requested, result.IgnoredSettings, warningReport(warnings)})
	} else {
		if inspection.Ready {
			_, _ = fmt.Fprintln(u.Stdout, "inspection ready")
		}
		if c := inspection.Checkout; c != nil {
			_, _ = fmt.Fprintf(u.Stdout, "checkout: %s\n", printable(c.Root))
		}
		if e := inspection.Engine; e != nil {
			_, _ = fmt.Fprintf(u.Stdout, "engine: %s (%s; product: %s)\n", printable(e.Endpoint), printable(e.ID), printable(e.Product))
		}
		if i := inspection.Image; i != nil {
			_, _ = fmt.Fprintf(u.Stdout, "image: %s (%s)\n", printable(i.Reference), printable(i.ID))
		}
		if sockets != nil {
			_, _ = fmt.Fprintln(u.Stdout, sockets.line)
		}
		if approvalReport != nil {
			_, _ = fmt.Fprintf(u.Stdout, "approval %s\nfingerprint: %s\n", approvalReport.Status, approvalReport.Fingerprint)
			_, _ = fmt.Fprintln(u.Stdout, approvalReport.EffectiveText)
		}
		if approvalReport != nil {
			for _, line := range approvalReport.RequestedText {
				_, _ = fmt.Fprintln(u.Stdout, line)
			}
		}
		if p := result.Policy; p != nil && p.Policy != nil && p.Policy.Network.Mode == "allowlist" {
			_, _ = fmt.Fprintln(u.Stdout, "allowlist-v1: CONNECT on port 443 without TLS interception; isolated internal network")
			for _, name := range p.Policy.Network.Allow {
				_, _ = fmt.Fprintln(u.Stdout, "network.allow:", name)
			}
			if result.ProxyImage != nil {
				_, _ = fmt.Fprintln(u.Stdout, "proxy image:", printable(result.ProxyImage.Reference))
			}
		}
		_, _ = fmt.Fprintln(u.Stdout, "runtime isolation is not established")
		u.Line("for scripts, use --json")
	}
	return code
}

func readinessDiagnostic(issue port.Issue) readinessProblem { return port.Diagnostic(issue) }
