// Command itos-container counts the lines and words of a file or of
// standard input. It runs alone, as itos-container.
//
// kong declares the command line: the flags and commands are the fields of
// commandLine, each switch with its --no- pair and its environment variable.
// The main output goes to stdout; logs, structured, and errors go to stderr.
//
// main only assembles: the count command is a slice, its kong struct and its
// handler in a package of its own (internal/slices/count/command), and main parses
// the command line, runs the one it names through the UI the slices share
// (internal/cli) and exits with the code that slice returns. A usage error,
// which kong finds before any slice runs, is the one failure main reports
// itself, through that UI; internal/cli's Flags hold kong to the rules on
// flags it does not hold by itself.
package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/alecthomas/kong"
	"golang.org/x/term"

	"github.com/donvargax/itos-container/internal/cli"
	approvalcanonical "github.com/donvargax/itos-container/internal/engine/approval/canonical"
	approvaldisk "github.com/donvargax/itos-container/internal/engine/approval/disk"
	approvaldomain "github.com/donvargax/itos-container/internal/engine/approval/domain"
	approvalhost "github.com/donvargax/itos-container/internal/engine/approval/host"
	approvalport "github.com/donvargax/itos-container/internal/engine/approval/port"
	approvalpresentation "github.com/donvargax/itos-container/internal/engine/approval/presentation"
	socketsdocker "github.com/donvargax/itos-container/internal/engine/checkoutsockets/docker"
	socketsnative "github.com/donvargax/itos-container/internal/engine/checkoutsockets/native"
	socketsport "github.com/donvargax/itos-container/internal/engine/checkoutsockets/port"
	devruncli "github.com/donvargax/itos-container/internal/engine/devrun/cli"
	devrundisk "github.com/donvargax/itos-container/internal/engine/devrun/disk"
	devrundocker "github.com/donvargax/itos-container/internal/engine/devrun/docker"
	devrundomain "github.com/donvargax/itos-container/internal/engine/devrun/domain"
	devrunport "github.com/donvargax/itos-container/internal/engine/devrun/port"
	egresstcp "github.com/donvargax/itos-container/internal/engine/egress/tcp"
	manifestdisk "github.com/donvargax/itos-container/internal/engine/manifest/disk"
	"github.com/donvargax/itos-container/internal/engine/manifest/jsonc"
	"github.com/donvargax/itos-container/internal/engine/manifest/reference"
	"github.com/donvargax/itos-container/internal/engine/policy/disk"
	policyidna "github.com/donvargax/itos-container/internal/engine/policy/idna"
	policyyaml "github.com/donvargax/itos-container/internal/engine/policy/yaml"

	readinessdevcontainer "github.com/donvargax/itos-container/internal/engine/readiness/devcontainer"
	readinessdisk "github.com/donvargax/itos-container/internal/engine/readiness/disk"
	"github.com/donvargax/itos-container/internal/engine/readiness/docker"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/domain"
	readinessexecutable "github.com/donvargax/itos-container/internal/engine/readiness/executable"
	readinessport "github.com/donvargax/itos-container/internal/engine/readiness/port"
	readinessreference "github.com/donvargax/itos-container/internal/engine/readiness/reference"
	readinesssource "github.com/donvargax/itos-container/internal/engine/readiness/source"
	sessioncodec "github.com/donvargax/itos-container/internal/engine/session/codec"
	sessiondisk "github.com/donvargax/itos-container/internal/engine/session/disk"
	sessiondocker "github.com/donvargax/itos-container/internal/engine/session/docker"
	sessiondomain "github.com/donvargax/itos-container/internal/engine/session/domain"
	sessionentropy "github.com/donvargax/itos-container/internal/engine/session/entropy"
	sessionport "github.com/donvargax/itos-container/internal/engine/session/port"
	sessionpresentation "github.com/donvargax/itos-container/internal/engine/session/presentation"
	terminalnative "github.com/donvargax/itos-container/internal/engine/terminal/native"
	approve "github.com/donvargax/itos-container/internal/slices/approve/command"
	"github.com/donvargax/itos-container/internal/slices/count/command"
	countdisk "github.com/donvargax/itos-container/internal/slices/count/disk"
	"github.com/donvargax/itos-container/internal/slices/count/input"
	doctor "github.com/donvargax/itos-container/internal/slices/doctor/command"
	"github.com/donvargax/itos-container/internal/slices/doctor/inspection"
	egressproxy "github.com/donvargax/itos-container/internal/slices/egressproxy/command"
	runcommand "github.com/donvargax/itos-container/internal/slices/run/command"
	rundisk "github.com/donvargax/itos-container/internal/slices/run/disk"
	"github.com/donvargax/itos-container/internal/slices/run/signals"
	statuscommand "github.com/donvargax/itos-container/internal/slices/status/command"
	stopcommand "github.com/donvargax/itos-container/internal/slices/stop/command"
	stopterminal "github.com/donvargax/itos-container/internal/slices/stop/terminal"
	"github.com/donvargax/itos-container/internal/version"
)

// commandLine is the command line: its flags and commands.
type commandLine struct {
	// An action, not a switch: it prints and exits, so it has no --no- pair
	// and no environment variable.
	ShowVersion kong.VersionFlag `name:"version" help:"Print the version and the commit it was built from, and exit."`

	Approve     approve.CLI       `cmd:"" help:"Review and remember exact settings."`
	Count       command.CLI       `cmd:"" help:"Count the lines and words of a file, or of standard input."`
	Doctor      doctor.CLI        `cmd:"" help:"Inspect the policy file and restricted worker manifest."`
	Run         runcommand.CLI    `cmd:"" help:"Run a literal command in an approved offline or allowlist worker."`
	Status      statuscommand.CLI `cmd:"" help:"Inspect owned sessions in the effective project."`
	Stop        stopcommand.CLI   `cmd:"" help:"Stop and clean one registered project session."`
	Version     struct{}          `cmd:"" help:"Print the version and the commit it was built from."`
	Completion  cli.Completion    `cmd:"" help:"Print a shell completion script."`
	EgressProxy egressproxy.CLI   `cmd:"" name:"__egress-proxy" hidden:""`
	Complete    struct{}          `cmd:"" name:"__complete" hidden:""`
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

// run parses args and runs what they name, returning the exit code. With no
// arguments at all there is nothing to run and no implicit action to run in
// its place, so the program says what it can do, on stdout, and succeeds.
//
// kong's own exit is taken over and becomes run's return: --help and
// --version print and ask kong to stop, and a run that returns the code is
// what main exits with, so a test can read what a run printed.
func run(args []string, in io.Reader, stdout, stderr io.Writer, options ...kong.Option) int {
	slog.SetDefault(logger(stderr))
	ui := &cli.UI{In: in, Stdout: stdout, Stderr: stderr, Classify: command.Classify}
	if len(args) == 0 {
		args = []string{"--help"}
	}
	stopped := -1
	var c commandLine
	defaults := append(cli.Flags(),
		kong.Name("itos-container"),
		kong.Description("Count the lines and words of a file, or of standard input."),
		kong.Writers(stdout, stderr),
		kong.Exit(func(code int) { stopped = code }),
		kong.Vars{"version": version.Text("itos-container")},
	)
	parser, err := kong.New(&c, append(defaults, options...)...)
	if err != nil {
		// A model kong refuses is a bug, reported as one.
		return ui.Fail(err, wantsJSON(args))
	}
	if args[0] == "__complete" {
		for _, line := range cli.Complete(parser.Model, args[1:]) {
			_, _ = fmt.Fprintln(stdout, line)
		}
		return 0
	}
	ctx, err := parser.Parse(runOptions(args))
	if stopped >= 0 {
		return stopped
	}
	if err != nil {
		// With --json, the failure's object too.
		if name := commandName(runOptions(args)); name == "status" || name == "stop" {
			return (sessionpresentation.UI{Out: stdout, Err: stderr}).Print(sessionport.RecoveryResult{Failures: []sessionport.RecoveryFailure{{Outcome: sessionport.Usage}}}, recoveryJSON(args))
		}
		return ui.Usage(commandName(args), err, wantsJSON(args))
	}
	c.Count.Files = input.Files{Disk: countdisk.Files{}, In: in}
	switch command, _, _ := strings.Cut(ctx.Command(), " "); command {
	case "__egress-proxy":
		proxyCtx, stopProxy := proxyContext(ownCoverage())
		defer stopProxy()
		return c.EgressProxy.Run(proxyCtx, egresstcp.New(stdout), stderr)
	case "count":
		return c.Count.Run(ui)
	case "doctor":
		named, err := projectIdentity(c.Doctor.Project)
		if err != nil {
			return ui.Usage(commandName(args), err, wantsJSON(args))
		}
		c.Doctor.Policies = doctorPolicies()
		c.Doctor.Manifests = inspection.Manifests{Files: manifestdisk.Files{}, Parser: jsonc.Parser{}, References: reference.References{}}
		service, presentation := approvalServices(command, in, stdout, stderr, named)
		c.Doctor.Readiness = service.Readiness
		c.Doctor.Approval = service
		c.Doctor.Sockets = doctorSockets(service.Readiness.(inspection.Readiness).Input)
		c.Doctor.Presentation = presentation
		root := os.Getenv("ITOS_ROOT")
		if root == "" {
			root, _ = os.Getwd()
		}
		if filepath.IsAbs(root) {
			root = filepath.Clean(root)
		}
		state := readinesssource.SelectedState(os.Getenv("XDG_STATE_HOME"), os.Getenv("HOME"))
		c.Doctor.RootPolicies, c.Doctor.Credentials = credentialInspection(readinessport.CredentialInput{
			Root: root, State: state, OS: runtime.GOOS, Architecture: runtime.GOARCH, UID: int64(os.Geteuid()),
		})
		return c.Doctor.Run(ui)
	case "approve":
		named, err := projectIdentity(c.Approve.Project)
		if err != nil {
			return ui.Usage(commandName(args), err, wantsJSON(args))
		}
		service, presentation := approvalServices(command, in, stdout, stderr, named)
		c.Approve.Service = service
		c.Approve.Presentation = presentation
		return c.Approve.Run(ui)
	case "run":
		input, _ := in.(*os.File)
		output, _ := stdout.(*os.File)
		c.Run.Terminal = terminalnative.NewPair(input, output, runtime.GOOS)
		named, err := projectIdentity(c.Run.Project)
		if err != nil {
			return ui.Usage(commandName(args), err, wantsJSON(args))
		}
		service, presentation := approvalServices(command, in, stdout, stderr, named)
		codec := approvalcanonical.JSON{Selected: selectedProject(service, named)}
		c.Run.Consent = runConsent{UI: presentation, service: service}
		c.Run.Approval = approvaldomain.Preflight{Service: service, Local: service.Readiness.(approvalport.StagedReadiness), Canonical: codec}
		c.Run.Snapshots = approvaldisk.Snapshots{Store: service.Store.(approvaldisk.Store), Records: codec}
		c.Run.Runner = devrundomain.Runner{Files: devrundisk.Files{Root: controlState(service), Digest: readinessdevcontainer.FolderDigest}, CLI: devruncli.CLI{}, Engine: devrundocker.Engine{Coverage: ownCoverage() != ""}, Egress: devrundocker.Egress{Executable: ownExecutable(), Coverage: ownCoverage()}, Entropy: sessionentropy.Random{}, Turn: turnOf(c.Run.Mount, c.Run.Env, os.LookupEnv)}
		interrupts, release := signals.Capture(context.Background(), c.Run.TTY)
		defer release()
		c.Run.Context = interrupts
		c.Run.Results = rundisk.Results{}
		ui.Classify = runcommand.Classify
		c.Run.InheritedJSON = os.Getenv("ITOS_JSON") == "1"
		return c.Run.Run(ui)
	case "status":
		service, _ := approvalServices(command, in, stdout, stderr)
		_, c.Status.Service = sessionServices(service)
		c.Status.HomeService = homeServices(service)
		c.Status.HomePresentation = sessionpresentation.UI{Out: stdout, Err: stderr}
		c.Status.Presentation = sessionpresentation.UI{Out: stdout, Err: stderr, Credentials: approvalpresentation.CredentialLines}
		c.Status.JSON = recoveryJSON(args)
		return c.Status.Run()
	case "stop":
		service, _ := approvalServices(command, in, stdout, stderr)
		_, c.Stop.Service = sessionServices(service)
		c.Stop.Homes = homeServices(service)
		c.Stop.HomePresentation = sessionpresentation.UI{Out: stdout, Err: stderr}
		c.Stop.Consent = stopterminal.Consent{In: in, Err: stderr}
		c.Stop.Presentation = sessionpresentation.UI{Out: stdout, Err: stderr}
		c.Stop.JSON = recoveryJSON(args)
		return c.Stop.Run()
	case "version":
		// What --version prints, as kong prints it.
		_, _ = fmt.Fprintln(stdout, parser.Model.Vars()["version"])
		return 0
	case "completion":
		return c.Completion.Run(ui)
	}
	// A command kong took that has no case here: a bug.
	return ui.Fail(fmt.Errorf("no case runs the command %q", ctx.Command()), wantsJSON(args))
}

func sessionServices(service approvaldomain.Service) (sessiondomain.Runner, sessiondomain.Recovery) {
	source := service.Readiness.(inspection.Readiness)
	codec := sessioncodec.JSON{Approval: approvalcanonical.JSON{}, Parser: jsonc.Parser{}}
	protected := service.Store.(approvaldisk.Store)
	store := sessiondisk.Store{Storage: approvaldisk.Storage{Store: protected}, Codec: codec, Host: service.Host, Checkout: &readinessdisk.Checkout{}, Input: source.Input}
	registry := sessiondisk.Registry{Store: store, Storage: approvaldisk.Registry{Store: protected}, Codec: codec, Identity: approvalcanonical.JSON{}}
	engine := sessiondocker.Engine{Readiness: docker.Engine{}, Selection: source.Input.Host, Executable: ownExecutable()}
	refusals := sessiondisk.RefusalLog{Store: store, Storage: approvaldisk.Registry{Store: protected}}
	homes := homeServices(service)
	stager := sessiondisk.Credentials{OS: runtime.GOOS}
	runner := sessiondomain.Runner{Homes: &homes, Refusals: refusals, Store: store, Registry: registry, Engine: engine, Entropy: sessionentropy.Random{}, Workspace: &sessiondisk.Workspace{},
		Credentials: stager, StagingEntropy: sessionentropy.Random{}}
	return runner, sessiondomain.Recovery{Homes: &homes, Refusals: refusals, Registry: registry, Engine: engine, Credentials: stager}
}

// controlState is the product's own directory in the protected state, outside any checkout.
func controlState(service approvaldomain.Service) string {
	protected := service.Store.(approvaldisk.Store)
	root := protected.StateHome
	if root == "" {
		root = filepath.Join(protected.Home, ".local", "state")
	}
	return filepath.Join(root, "itos-container")
}

func homeServices(service approvaldomain.Service) sessiondomain.Homes {
	protected := service.Store.(approvaldisk.Store)
	source := service.Readiness.(inspection.Readiness)
	root := protected.StateHome
	if root == "" {
		root = filepath.Join(protected.Home, ".local", "state")
	}
	codec := sessioncodec.JSON{Approval: approvalcanonical.JSON{}, Parser: jsonc.Parser{}}
	store := sessiondisk.Homes{Storage: approvaldisk.Catalog{Account: accountLookup, Store: protected}, Codec: codec, Host: service.Host,
		StateRoot: filepath.Join(root, "itos-container"), Locations: approvaldisk.Locations{Store: protected}}
	return sessiondomain.Homes{Store: store, Engine: sessiondocker.Engine{Readiness: docker.Engine{}, Selection: source.Input.Host}, Entropy: sessionentropy.Random{}}
}

// recoveryJSON serves parsed commands and usage refusals alike. Only literal 1
// inherits JSON; Kong's boolean environment decoder accepts other values too.
func recoveryJSON(args []string) bool {
	want := os.Getenv("ITOS_JSON") == "1"
	for _, a := range args {
		switch a {
		case "--json", "--json=true":
			want = true
		case "--no-json", "--json=false":
			want = false
		case "--":
			return want
		}
	}
	return want
}

// commandName is the command args name, the first word that is not a flag
// and not a flag's value, as the person wrote it; "" where the line names
// none, so a usage error about such a line says what was wrong and nothing
// more.
func commandName(args []string) string {
	for i := 0; i < len(args); i++ {
		word := args[i]
		switch {
		case word == "--":
			return ""
		case strings.HasPrefix(word, "-") && word != "-":
			// A flag's value is the next word unless the flag took it as
			// --flag=value, which is one word.
			if !strings.Contains(word, "=") {
				i++
			}
		default:
			return word
		}
	}
	return ""
}

// wantsJSON is whether args ask for --json before any --, as a command line
// kong could not parse is read.
func wantsJSON(args []string) bool {
	json := false
	for _, a := range args {
		switch a {
		case "--":
			return json
		case "--json", "--json=true":
			json = true
		case "--no-json", "--json=false":
			json = false
		}
	}
	return json
}

// logger writes structured logs to w: JSON when w is not a terminal, text
// when it is, warnings and errors only, so a run is quiet by default.
func logger(w io.Writer) *slog.Logger {
	return loggerFor(w, term.IsTerminal)
}

// loggerFor takes terminal detection separately so redirected test runs can
// exercise the same text output as an interactive run.
func loggerFor(w io.Writer, isTerminal func(int) bool) *slog.Logger {
	opts := &slog.HandlerOptions{Level: slog.LevelWarn}
	if f, ok := w.(*os.File); ok {
		if isTerminal(int(f.Fd())) {
			return slog.New(slog.NewTextHandler(w, opts))
		}
	}
	return slog.New(slog.NewJSONHandler(w, opts))
}

// approvalServices assembles shared inspection and approval adapters. Construction
// defers policy, engine and approval inspection until the command requests it.
func approvalServices(command string, in io.Reader, out, errout io.Writer, project ...*readinessport.CheckoutIdentity) (approvaldomain.Service, approvalpresentation.UI) {
	checkout := &readinessdisk.Checkout{}
	root := os.Getenv("ITOS_ROOT")
	if root == "" {
		root, _ = os.Getwd()
	}
	if filepath.IsAbs(root) {
		root = filepath.Clean(root)
	}
	credentialSources := readinesssource.Credentials{FS: &readinessdisk.CredentialFiles{}, Checkout: checkout, Account: accountLookup, Input: readinessport.CredentialInput{Root: root, State: readinesssource.SelectedState(os.Getenv("XDG_STATE_HOME"), os.Getenv("HOME")), UID: int64(os.Geteuid()), OS: runtime.GOOS, Architecture: runtime.GOARCH}}
	source := inspection.Readiness{Inspector: readiness.Inspector{
		AllowVersion3: command == "doctor" || command == "approve" || command == "run", Run: command == "run",
		Sources:     credentialSources,
		Executables: readinessexecutable.Program{}, ProxyImage: approvalcanonical.ProxyImage,
		Checkout: checkout, Policy: policyyaml.Source{Files: disk.Files{OpenRoot: checkout.OpenRoot}}, Names: policyidna.Names{},
		Files: manifestdisk.Files{OpenRoot: checkout.OpenRoot}, Parser: jsonc.Parser{}, References: reference.References{}, Engine: docker.Engine{},
		Digests: readinessreference.Digests{}, Devcontainers: readinessdevcontainer.CLI{},
	}, Input: readinessport.Input{Root: root, Project: namedProject(project), OS: runtime.GOOS, Architecture: runtime.GOARCH,
		Host: os.Getenv("DOCKER_HOST"), Context: os.Getenv("DOCKER_CONTEXT"), TLSVerify: os.Getenv("DOCKER_TLS_VERIFY"), CertPath: os.Getenv("DOCKER_CERT_PATH"), APIVersion: os.Getenv("DOCKER_API_VERSION"),
	}}
	codec := approvalcanonical.JSON{}
	service := approvaldomain.Service{Readiness: source, Host: approvalhost.Process{}, Codec: codec, Store: approvaldisk.Store{StateHome: os.Getenv("XDG_STATE_HOME"), Home: os.Getenv("HOME"), Records: codec}}
	service = coordinatedApproval(service, accountLookup)
	return service, approvalpresentation.UI{In: in, Out: out, Err: errout}
}

// doctorSockets binds doctor's backend detection to the kernel's own Landlock
// query and the runtime lookup of the engine selection doctor validated. Both
// observe afresh on every call; nothing is configurable or persisted.
func doctorSockets(input readinessport.Input) inspection.Sockets {
	return inspection.Sockets{
		Platform: socketsport.Platform{OS: input.OS, Architecture: input.Architecture},
		Kernel:   socketsnative.New(),
		Runtimes: func(checkout string, engine readinessport.EngineIdentity) socketsport.Runtimes {
			return socketsdocker.Runtimes{Readiness: docker.Engine{}, Selection: input.Host, Checkout: checkout, Expected: engine}
		},
	}
}

func doctorPolicies() inspection.Policies {
	return inspection.Policies{Source: policyyaml.Source{Files: disk.Files{}}, Names: policyidna.Names{}}
}

// credentialInspection gives the credentials scope's policy reader and source
// observation one checkout pin. The policy is read only through the root that
// bounds the sources, never from a working directory that names another tree.
func credentialInspection(input readinessport.CredentialInput) (inspection.Policies, inspection.Credentials) {
	pin := &readinessdisk.Checkout{}
	policies := inspection.Policies{Source: policyyaml.Source{Files: disk.Files{OpenRoot: pin.OpenRoot}}, Names: policyidna.Names{}}
	observer := readinesssource.Credentials{FS: &readinessdisk.CredentialFiles{}, Input: input, Account: accountLookup, Checkout: pin}
	return policies, inspection.Credentials{Input: input, Checkout: pin, Observer: observer}
}

// Only cmd binds the session ownership validator to the approval engine's
// account-wide protected storage. Neither engine imports the other's adapter.
func coordinatedApproval(service approvaldomain.Service, account approvalport.Account) approvaldomain.Service {
	protected := service.Store.(approvaldisk.Store)
	protected.Control = nil
	source := service.Readiness.(inspection.Readiness)
	codec := sessioncodec.JSON{Approval: approvalcanonical.JSON{}, Parser: jsonc.Parser{}}
	evidence := sessiondisk.Reservations{
		Locations: approvaldisk.Locations{Store: protected},
		Store:     sessiondisk.Store{Codec: codec, Host: service.Host, Input: source.Input},
		Codec:     codec,
	}
	protected.Control = approvaldisk.Control{Account: account, Store: protected, Reservations: evidence}
	service.Store = protected
	return service
}

var accountLookup approvalport.Account = approvalhost.Process{}

// runConsent is run's way of asking for an approval it found missing or changed: the
// approve command's own review and publication, not a second implementation.
type runConsent struct {
	approvalpresentation.UI
	service approvaldomain.Service
}

// Complete reads the engine and the devcontainer CLI for a refusal that local facts
// alone decided, so the person can review the whole candidate.
func (r runConsent) Complete(ctx context.Context) approvalport.View {
	return r.service.Bounded(ctx).Inspect()
}

func (r runConsent) Approve(ctx context.Context, view approvalport.View) approvalport.View {
	return r.service.Bounded(ctx).Approve(view)
}

// ownExecutable is this program's own file, links resolved: what the egress proxy container binds.
func ownExecutable() string {
	executable, _ := os.Executable()
	executable, _ = filepath.EvalSymlinks(executable)
	return executable
}

// turnOf is what a caller named on run's command line: its mounts, and each --env name that is set in
// run's own environment with its value. A name that is not set passes nothing.
func turnOf(mounts, names []string, lookup func(string) (string, bool)) devrunport.Turn {
	turn := devrunport.Turn{Mounts: mounts}
	for _, name := range names {
		if value, ok := lookup(name); ok {
			turn.Variables = append(turn.Variables, devrunport.Variable{Name: name, Value: value})
		}
	}
	return turn
}
