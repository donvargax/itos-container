// Package codec validates session records and reuses approval's frozen codec.
package codec

import (
	"bytes"
	"encoding/json"
	"strconv"
	"strings"

	approval "github.com/donvargax/itos-container/internal/engine/approval/port"
	manifest "github.com/donvargax/itos-container/internal/engine/manifest/port"
	"github.com/donvargax/itos-container/internal/engine/session/port"
)

type JSON struct {
	Approval approval.FrozenRecords
	Parser   manifest.Parser
}

func (JSON) Encode(r port.Record) []byte {
	data, _ := json.Marshal(struct {
		port.Record
		credentialWarningFields
	}{r, warningFields(r.CredentialWarnings)})
	return data
}
func (j JSON) Decode(data []byte) (port.Record, port.Outcome) {
	bad := func() (port.Record, port.Outcome) { return port.Record{}, port.Invalid }
	if len(data) == 0 || len(data) > 65536 {
		return bad()
	}
	value, issues := j.Parser.Parse(data, true)
	if len(issues) != 0 || value.Kind != manifest.Object {
		return bad()
	}
	for _, name := range []string{"project", "generation", "fingerprint", "snapshot", "uid", "gid", "engine_endpoint", "engine_id", "name", "image_reference", "image_id", "container_id", "stage"} {
		if value.Fields[name].Kind != manifest.String {
			return bad()
		}
	}
	if value.Fields["schema"].Kind != manifest.Number {
		return bad()
	}
	homeFields := 0
	if h, exists := value.Fields["home"]; exists {
		homeFields = 1
		if h.Kind != manifest.Object || len(h.Fields) != 4 {
			return bad()
		}
		for _, key := range []string{"id", "scope", "name", "created"} {
			if h.Fields[key].Kind != manifest.String {
				return bad()
			}
		}
	}
	checkoutFields := 0
	if c, exists := value.Fields["checkout"]; exists {
		checkoutFields = 1
		if c.Kind != manifest.Object || len(c.Fields) != 5 {
			return bad()
		}
		for _, key := range []string{"Root", "Device", "Inode", "GitDevice", "GitInode"} {
			if c.Fields[key].Kind != manifest.String || c.Fields[key].Text == "" {
				return bad()
			}
		}
	}
	warningCount, valid := checkCredentialWarningFields(value.Fields)
	if !valid {
		return bad()
	}
	switch value.Fields["schema"].Text {
	case "1":
		if len(value.Fields) != 14+homeFields+checkoutFields+warningCount {
			return bad()
		}
	case "2", "3", "4":
		a := value.Fields["anchor"]
		count := 15
		if value.Fields["schema"].Text == "3" {
			count = 16
			if !egressFields(value.Fields["egress"]) {
				return bad()
			}
		}
		if value.Fields["schema"].Text == "4" {
			count = 16
			if !credentialFields(value.Fields["credentials"]) {
				return bad()
			}
			if e, ok := value.Fields["egress"]; ok {
				count++
				if !egressFields(e) {
					return bad()
				}
			}
		}
		if len(value.Fields) != count+homeFields+checkoutFields+warningCount || a.Kind != manifest.Object || len(a.Fields) != 7 {
			return bad()
		}
		for _, k := range []string{"session", "name", "source", "device", "inode", "created", "stage"} {
			if a.Fields[k].Kind != manifest.String {
				return bad()
			}
		}
	default:
		return bad()
	}
	var record port.Record
	if json.Unmarshal(data, &record) != nil {
		return bad()
	}
	if warningCount != 0 {
		warnings, ok := decodeCredentialWarnings(data)
		if !ok {
			return bad()
		}
		record.CredentialWarnings = warnings
	}
	if !port.HexID(record.Project) || !port.HexID(record.NameToken()) {
		return bad()
	}
	if homeFields != 0 && !record.Home.Valid() {
		return bad()
	}
	if record.Schema >= 2 {
		b := port.Binding{}
		b.Checkout.Device, b.Checkout.Inode = record.Anchor.Device, record.Anchor.Inode
		if !record.ValidAnchor(b) || !record.ValidEgressShape() || !record.CredentialShape() {
			return bad()
		}
		if (record.Stage == "intent" || record.Stage == "owned") && record.Anchor.Stage != "owned" {
			return bad()
		}
	}
	n, err := strconv.ParseUint(record.Generation, 10, 64)
	if err != nil || n == 0 || strconv.FormatUint(n, 10) != record.Generation {
		return bad()
	}
	switch record.Stage {
	case "intent", "reserved", "cancelled":
		if record.ContainerID != "" {
			return bad()
		}
	case "owned", "absent":
		if !port.HexID(record.ContainerID) {
			return bad()
		}
	default:
		return bad()
	}
	return record, ""
}
func (j JSON) Frozen(f approval.Frozen) (port.Binding, port.Outcome) {
	record, failure := j.Approval.FrozenRecord(f)
	if failure != "" {
		return port.Binding{}, port.Invalid
	}
	return binding(record, f), ""
}
func (j JSON) Snapshot(data []byte) (port.Binding, port.Outcome) {
	var envelope struct {
		Project, Generation, Fingerprint string
		Settings                         json.RawMessage
	}
	if len(data) > 1024*1024 || json.Unmarshal(data, &envelope) != nil {
		return port.Binding{}, port.Invalid
	}
	f := approval.Frozen{Project: envelope.Project, Generation: envelope.Generation, Fingerprint: envelope.Fingerprint, Settings: string(envelope.Settings)}
	record, failure := j.Approval.FrozenRecord(f)
	if failure != "" || !bytes.Equal(j.Approval.Encode(record), data) {
		return port.Binding{}, port.Invalid
	}
	return binding(record, f), ""
}
func binding(r approval.Record, f approval.Frozen) port.Binding {
	var settings struct {
		Credentials []approval.CredentialGrant
		Checkout    struct {
			Root, Device, Inode string
			GitDevice           string `json:"git_device"`
			GitInode            string `json:"git_inode"`
		}
		Engine   struct{ Endpoint, ID string }
		Image    struct{ Reference, ID string }
		Manifest struct {
			WorkspaceFolder string          `json:"workspaceFolder"`
			ContainerEnv    json.RawMessage `json:"containerEnv"`
		}
		Profile      string
		Devcontainer *struct{}
		Home         *struct {
			Storage   string
			Harnesses []struct{ Name string }
		}
		Policy struct {
			Network struct {
				Mode  string
				Allow []string
			}
		}
	}
	_ = json.Unmarshal([]byte(r.Canonical), &settings)
	b := port.Binding{Frozen: f, UID: r.UID, GID: r.GID, Endpoint: settings.Engine.Endpoint, EngineID: settings.Engine.ID, ImageReference: settings.Image.Reference, ImageID: settings.Image.ID}
	copy(b.Credentials[:], settings.Credentials)
	b.CredentialNetwork = settings.Policy.Network.Mode == "allowlist" && len(settings.Credentials) > 0
	b.CredentialCLI = settings.Devcontainer != nil
	b.Checkout.Root, b.Checkout.Device, b.Checkout.Inode = settings.Checkout.Root, settings.Checkout.Device, settings.Checkout.Inode
	b.Checkout.GitDevice, b.Checkout.GitInode = settings.Checkout.GitDevice, settings.Checkout.GitInode
	if settings.Checkout.Root == "" {
		// Settings schema 2 holds no checkout: the run binds the checkout it inspected.
		c := f.Checkout
		b.Checkout.Root, b.Checkout.Device, b.Checkout.Inode, b.Checkout.GitDevice, b.Checkout.GitInode = c.Root, c.Device, c.Inode, c.GitDevice, c.GitInode
	}
	b.Workspace, b.Environment = settings.Manifest.WorkspaceFolder, string(settings.Manifest.ContainerEnv)
	b.Home = settings.Home != nil
	// FrozenRecord has already refused any harness but the approved OpenCode one.
	b.OpenCode = settings.Home != nil && len(settings.Home.Harnesses) > 0
	// Every allowlist profile, with or without credentials or a home, needs the proxy.
	if strings.HasPrefix(settings.Profile, "allowlist-") {
		b.Egress.Names = strings.Join(settings.Policy.Network.Allow, "\n")
	}
	return b
}
