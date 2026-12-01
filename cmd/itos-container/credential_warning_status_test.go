package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	af "github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	au "github.com/donvargax/itos-container/internal/engine/approval/presentation"
	mp "github.com/donvargax/itos-container/internal/engine/manifest/port"
	pp "github.com/donvargax/itos-container/internal/engine/policy/port"
	sp "github.com/donvargax/itos-container/internal/engine/session/port"
	su "github.com/donvargax/itos-container/internal/engine/session/presentation"
	status "github.com/donvargax/itos-container/internal/slices/status/command"
)

func TestCredentialWarningsThroughStatus(t *testing.T) {
	const warningsKey = "credential_warnings"
	const omittedKey = "credential_warnings_omitted"
	ready := af.Ready()
	ready.Policy.Policy.Version = 3
	ready.Policy.Policy.Credentials = []pp.Credential{{Kind: "claude-token", Source: "/vault/source"}}
	m := publicMemoryWithReadiness(t, ready)
	id, worker := m.seed("a")
	delete(m.e.Resources, worker)
	public := m.files.Sessions[m.index().Project+"/"+id]
	record, failure := m.registry.Codec.DecodePublic(public.Data)
	if failure != "" {
		t.Fatal(failure)
	}
	record.State = "stopped"
	public.Data = m.registry.Codec.EncodePublic(record)
	token := strings.Repeat("a", 63) + "1"
	intent := m.b.Intent(token)
	intent.ContainerID, intent.Stage = worker, "absent"
	files := m.storage.Directories["intents/"+m.c.Project].Files
	name := token + ".json"
	path := "/" + strings.Repeat("<", 510)
	warnings := make([]map[string]string, 8)
	for i := range warnings {
		warnings[i] = map[string]string{"rule": "credential.filesystem", "path": path + fmt.Sprint(i+1), "filesystem": strings.Repeat("<", 64)}
	}
	wire, err := json.Marshal(struct {
		sp.Record
		Warnings []map[string]string `json:"credential_warnings"`
		Omitted  int                 `json:"credential_warnings_omitted"`
	}{intent, warnings, 32760})
	if err != nil {
		t.Fatal(err)
	}
	atLimit := append(bytes.Clone(wire[:len(wire)-1]), strings.Repeat(" ", mp.MaxBytes-len(wire))+"}"...)
	files[name] = atLimit
	report := publicMemoryCommand(t, m.service(), "status", "", 0)
	if len(report.Sessions) != 1 || len(report.Sessions[0].Credentials) != 1 || report.Sessions[0].Credentials[0].Source != "/vault/source" {
		t.Fatalf("status lost frozen authority: %+v", report)
	}
	var plain bytes.Buffer
	ui := su.UI{Out: &plain, Err: &plain, Credentials: au.CredentialLines}
	if code := (status.CLI{Service: m.service(), Presentation: ui}).Run(); code != 0 {
		t.Fatal(code, plain.String())
	}
	header := "session " + id + " warning credential.filesystem"
	first := fmt.Sprintf("%s %q on %q: credential exposure through filesystems other than ext4, btrfs and xfs was not checked", header, warnings[0]["path"], warnings[0]["filesystem"])
	grantAt, warningAt := strings.Index(plain.String(), "/vault/source"), strings.Index(plain.String(), first)
	if grantAt < 0 || warningAt < grantAt || strings.Count(plain.String(), header) != 9 ||
		!strings.Contains(plain.String(), header+": 32760 more filesystem warnings omitted") || !bytes.Equal(files[name], atLimit) {
		t.Fatal("status lost, misordered, or rewrote historical warnings")
	}
	var reported map[string]json.RawMessage
	projected, _ := json.Marshal(report.Sessions[0])
	_ = json.Unmarshal(projected, &reported)
	var entries []map[string]string
	_ = json.Unmarshal(reported[warningsKey], &entries)
	if !reflect.DeepEqual(entries, warnings) || string(reported[omittedKey]) != "32760" {
		t.Fatal("status JSON changed recorded warnings")
	}
	for nameOfDefect, bad := range map[string][]byte{
		"one byte over":  append(bytes.Clone(atLimit), ' '),
		"exponent count": bytes.Replace(wire, []byte(`"credential_warnings_omitted":32760`), []byte(`"credential_warnings_omitted":3276e1`), 1),
		"zero count":     bytes.Replace(wire, []byte(`"credential_warnings_omitted":32760`), []byte(`"credential_warnings_omitted":0`), 1),
		"relative path":  bytes.Replace(wire, []byte(`"path":"/`), []byte(`"path":"`), 1),
		"unknown field":  bytes.Replace(wire, []byte(`"rule":"credential.filesystem"`), []byte(`"rule":"credential.filesystem","extra":""`), 1),
		"wrong rule":     bytes.Replace(wire, []byte(`"rule":"credential.filesystem"`), []byte(`"rule":"credential.location"`), 1),
	} {
		t.Run(nameOfDefect, func(t *testing.T) {
			files[name] = bad
			report := publicMemoryCommand(t, m.service(), "status", "", 2)
			if len(report.Sessions) != 0 || len(report.Problems) != 1 || report.Problems[0].Rule != "recovery.invalid-state" {
				t.Fatal("status recovered a malformed warning record")
			}
		})
	}
}

func TestStatusRejectsCredentialWarningsWithoutFrozenGrant(t *testing.T) {
	m := publicMemoryFixture(t)
	id, _ := m.seed("a")
	control := publicMemoryCommand(t, m.service(), "status", "", 0)
	if len(control.Sessions) != 1 || control.Sessions[0].ID != id || len(control.Sessions[0].Credentials) != 0 {
		t.Fatal("warning-free session did not recover without credentials")
	}
	name := strings.Repeat("a", 63) + "1.json"
	files := m.storage.Directories["intents/"+m.c.Project].Files
	var intent map[string]json.RawMessage
	if err := json.Unmarshal(files[name], &intent); err != nil {
		t.Fatal(err)
	}
	intent["credential_warnings"] = json.RawMessage(`[{"rule":"credential.filesystem","path":"/vault","filesystem":"overlay"}]`)
	data, err := json.Marshal(intent)
	if err != nil {
		t.Fatal(err)
	}
	if _, failure := m.registry.Store.Codec.Decode(data); failure != "" {
		t.Fatalf("fixture warning record must decode before the frozen grant check: %s", failure)
	}
	files[name] = data
	report := publicMemoryCommand(t, m.service(), "status", "", 2)
	if len(report.Sessions) != 0 || len(report.Problems) != 1 || report.Problems[0].Rule != "recovery.invalid-state" {
		t.Fatal("status recovered warnings without a frozen credential grant")
	}
}
