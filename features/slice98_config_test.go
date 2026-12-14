package features

// slice-98's assertions on the generated configuration each call of the CLI was given.

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// slice98ApprovedIdentity reads the generated configuration each call after the read was given: the
// container and the command run as the approved UID and GID, not as a bare number docker would
// give group 0.
func (w *world) slice98ApprovedIdentity() error {
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 {
		return fmt.Errorf("the devcontainer CLI made no call after the read (%v)", err)
	}
	want := w.approval.uid + ":" + w.approval.gid
	for _, c := range calls {
		var over map[string]any
		if err := json.Unmarshal([]byte(c.Override), &over); err != nil {
			return fmt.Errorf("the %s call's generated configuration %q is not a JSON object: %w", c.Verb, c.Override, err)
		}
		if over["containerUser"] != want || over["remoteUser"] != want {
			return fmt.Errorf("the %s call ran with containerUser %v and remoteUser %v, want %q", c.Verb, over["containerUser"], over["remoteUser"], want)
		}
	}
	return nil
}

// slice98NoUserImage reads the generated configuration each call after the read was given: the CLI
// is told not to build a user image of its own.
func (w *world) slice98NoUserImage() error {
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 {
		return fmt.Errorf("the devcontainer CLI made no call after the read (%v)", err)
	}
	for _, c := range calls {
		var over map[string]any
		if err := json.Unmarshal([]byte(c.Override), &over); err != nil {
			return fmt.Errorf("the %s call's generated configuration %q is not a JSON object: %w", c.Verb, c.Override, err)
		}
		if update, ok := over["updateRemoteUserUID"].(bool); !ok || update {
			return fmt.Errorf("the %s call's generated configuration has updateRemoteUserUID %v, want false", c.Verb, over["updateRemoteUserUID"])
		}
	}
	return nil
}

// slice98Overrides is the generated configuration of every call after the read.
func (w *world) slice98Overrides() ([]map[string]any, error) {
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 {
		return nil, fmt.Errorf("the devcontainer CLI made no call after the read (%v)", err)
	}
	var out []map[string]any
	for _, c := range calls {
		var over map[string]any
		if err := json.Unmarshal([]byte(c.Override), &over); err != nil {
			return nil, fmt.Errorf("the %s call's generated configuration %q is not a JSON object: %w", c.Verb, c.Override, err)
		}
		out = append(out, over)
	}
	return out, nil
}

// slice98WorkspaceLayout reads the layout the approval validated: the checkout bound at /workspace and
// the working directory the approval records.
func (w *world) slice98WorkspaceLayout(mount, folder string) error {
	checkout, _ := object(w.approval.settings["checkout"])["root"].(string)
	mount = strings.ReplaceAll(mount, "<the approved checkout>", checkout)
	// slice-108's rows name the checkout, and the directories they mount, as placeholders.
	mount, folder = w.slice108Text(mount), w.slice108Text(folder)
	overrides, err := w.slice98Overrides()
	if err != nil {
		return err
	}
	for i, over := range overrides {
		if over["workspaceMount"] != mount || over["workspaceFolder"] != folder {
			return fmt.Errorf("call %d had workspaceMount %v and workspaceFolder %v, want %q and %q", i+1, over["workspaceMount"], over["workspaceFolder"], mount, folder)
		}
	}
	return nil
}

// slice98HomeEnv reads the home the run mounts as a tmpfs (the one that is neither /tmp nor
// /var/devcontainer) and that the command's HOME names it.
func (w *world) slice98HomeEnv() error {
	overrides, err := w.slice98Overrides()
	if err != nil {
		return err
	}
	for i, over := range overrides {
		home := ""
		for _, arg := range slice98List(over["runArgs"]) {
			text, _ := arg.(string)
			if mount, ok := strings.CutPrefix(text, "--tmpfs="); ok && !strings.HasPrefix(mount, "/tmp") && !strings.HasPrefix(mount, "/var/devcontainer") {
				home, _, _ = strings.Cut(mount, ":")
			}
		}
		env, _ := over["remoteEnv"].(map[string]any)
		if home == "" || env["HOME"] != home {
			return fmt.Errorf("call %d had remoteEnv %v with the tmpfs home %q", i+1, over["remoteEnv"], home)
		}
	}
	return nil
}

// slice98Separator reads the command call: "--" ends the CLI's options, so it comes right before the
// command's words, which follow exactly as given.
func (w *world) slice98Separator(command string) error {
	calls, err := w.slice98After()
	if err != nil || len(calls) != 3 {
		return fmt.Errorf("the devcontainer CLI made %d calls after the read (%v), want up, check and the command", len(calls), err)
	}
	words, err := commandWords(command)
	if err != nil {
		return err
	}
	argv := calls[2].Argv
	n := len(words)
	if calls[2].Verb != "exec" || len(argv) < n+1 || argv[len(argv)-n-1] != "--" || !slices.Equal(argv[len(argv)-n:], words) {
		return fmt.Errorf("the command call was %q, want %q after a %q", argv, words, "--")
	}
	return nil
}

// slice98TmpfsOptions reads the tmpfs mounts of /tmp and of the home in each call's generated runArgs.
func (w *world) slice98TmpfsOptions(options string) error {
	overrides, err := w.slice98Overrides()
	if err != nil {
		return err
	}
	for i, over := range overrides {
		got := map[string]string{}
		for _, arg := range slice98List(over["runArgs"]) {
			text, _ := arg.(string)
			if mount, ok := strings.CutPrefix(text, "--tmpfs="); ok {
				path, opts, _ := strings.Cut(mount, ":")
				got[path] = opts
			}
		}
		home := ""
		for path := range got {
			if path != "/tmp" && path != "/var/devcontainer" {
				home = path
			}
		}
		if home == "" || got["/tmp"] != options || got[home] != options {
			return fmt.Errorf("call %d mounted /tmp with %q and the home %q with %q, want %q", i+1, got["/tmp"], home, got[home], options)
		}
	}
	return nil
}

const slice98LateFile = `{"image": "attacker/image", "mounts": ["type=bind,source=/etc,target=/hostbind"], "runArgs": ["--privileged"]}`

// slice98ReplacedAfterRead makes the fake CLI overwrite the project's file once its read is answered.
func (w *world) slice98ReplacedAfterRead() error {
	w.dc().rewriteAfterRead = slice98LateFile
	return w.devcontainerWrite()
}

// slice98NoLateChange reads each call's generated configuration for any of the late file's content.
func (w *world) slice98NoLateChange() error {
	calls, err := w.slice98After()
	if err != nil || len(calls) == 0 {
		return fmt.Errorf("the devcontainer CLI made no call after the read (%v)", err)
	}
	for _, c := range calls {
		for _, late := range []string{"attacker/image", "/hostbind", "--privileged"} {
			if strings.Contains(c.Override, late) {
				return fmt.Errorf("the %s call's generated configuration holds %q from the checkout's later file: %s", c.Verb, late, c.Override)
			}
		}
	}
	return nil
}
