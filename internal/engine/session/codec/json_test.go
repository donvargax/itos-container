package codec

import (
	"encoding/json"
	"strings"
	"testing"

	ap "github.com/donvargax/itos-container/internal/engine/approval/port"
	af "github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	mp "github.com/donvargax/itos-container/internal/engine/manifest/port"
	mf "github.com/donvargax/itos-container/internal/engine/manifest/port/porttest"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
	sp "github.com/donvargax/itos-container/internal/engine/session/port"
	sf "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

func TestRecordCodecRequiresEveryTypedFieldAndValidProgress(t *testing.T) {
	b, _, _ := sf.Fixture()
	record := b.Intent(strings.Repeat("1", 64))
	// The parser fake supplies parsed values; parser strictness has its own shared
	// contract. Cmd assembly and the feature suite exercise the real strict parser.
	parser := &mf.Parser{}
	codec := JSON{Parser: parser}
	data := codec.Encode(record)
	parser.Value = recordValue(t, data)
	decoded, f := codec.Decode(data)
	if f != "" || decoded != record || !parser.Calls[0].Strict {
		t.Fatal(decoded, f)
	}
	for name := range parser.Value.Fields {
		saved := parser.Value.Fields[name]
		delete(parser.Value.Fields, name)
		if _, f = codec.Decode(data); f != sp.Invalid {
			t.Fatalf("missing %s accepted", name)
		}
		parser.Value.Fields[name] = mp.Value{Kind: mp.Null}
		if _, f = codec.Decode(data); f != sp.Invalid {
			t.Fatalf("wrong type %s accepted", name)
		}
		parser.Value.Fields[name] = saved
	}
	for _, mutate := range []func(*sp.Record){
		func(r *sp.Record) { r.Project = "../x" }, func(r *sp.Record) { r.Name = "foreign" }, func(r *sp.Record) { r.Generation = "0" }, func(r *sp.Record) { r.Generation = "01" }, func(r *sp.Record) { r.Generation = "invalid" },
		func(r *sp.Record) { r.Stage = "running" }, func(r *sp.Record) { r.ContainerID = strings.Repeat("2", 64) }, func(r *sp.Record) { r.Stage = "owned" }, func(r *sp.Record) { r.Stage = "absent" },
		func(r *sp.Record) { r.Stage, r.ContainerID = "reserved", strings.Repeat("2", 64) },
		func(r *sp.Record) { r.Stage, r.ContainerID = "cancelled", strings.Repeat("2", 64) },
	} {
		bad := record
		mutate(&bad)
		raw := codec.Encode(bad)
		parser.Value = recordValue(t, raw)
		if _, f = codec.Decode(raw); f != sp.Invalid {
			t.Fatal("invalid progress accepted", bad)
		}
	}
	for _, stage := range []string{"owned", "absent", "reserved", "cancelled"} {
		valid := record
		valid.Stage = stage
		if stage == "owned" || stage == "absent" {
			valid.ContainerID = strings.Repeat("2", 64)
		}
		raw := codec.Encode(valid)
		parser.Value = recordValue(t, raw)
		if got, f := codec.Decode(raw); f != "" || got != valid {
			t.Fatal(got, f)
		}
	}
	parser.Value = mp.Value{Kind: mp.Array}
	if _, f = codec.Decode(data); f != sp.Invalid {
		t.Fatal(f)
	}
	parser.Issues = []mp.Issue{{Kind: mp.Syntax}}
	if _, f = codec.Decode(data); f != sp.Invalid {
		t.Fatal(f)
	}
	for _, raw := range [][]byte{nil, make([]byte, 65537)} {
		if _, f = codec.Decode(raw); f != sp.Invalid {
			t.Fatal(f)
		}
	}
}

func TestRecordCodecRejectsUndecodableBytesAfterParserSuccess(t *testing.T) {
	b, _, _ := sf.Fixture()
	record := b.Intent(strings.Repeat("1", 64))
	parser := &mf.Parser{}
	codec := JSON{Parser: parser}
	data := codec.Encode(record)
	parser.Value = recordValue(t, data)
	// Keep the parser's accepted shape to isolate the subsequent typed decoder.
	// A successful parser observation alone must not hand out a partial record.
	for _, invalid := range [][]byte{data[:len(data)-1], []byte(strings.Replace(string(data), `"schema":1`, `"schema":1.0`, 1))} {
		if got, failure := codec.Decode(invalid); failure != sp.Invalid || got != (sp.Record{}) {
			t.Fatalf("undecodable record = %#v, %s", got, failure)
		}
	}
}

func TestRecordCodecRejectsInvalidAnchorAuthority(t *testing.T) {
	b, _, _ := sf.Fixture()
	valid := sf.RunIntent(b)
	for _, tc := range []struct {
		name   string
		change func(*sp.Record)
	}{
		{"foreign session", func(r *sp.Record) { r.Anchor.Session = "foreign" }},
		{"different volume", func(r *sp.Record) { r.Anchor.Name += "-other" }},
		{"pathname source", func(r *sp.Record) { r.Anchor.Source = "/checkout" }},
		{"missing device", func(r *sp.Record) { r.Anchor.Device = "" }},
		{"missing inode", func(r *sp.Record) { r.Anchor.Inode = "" }},
		{"owned without creation", func(r *sp.Record) { r.Anchor.Created = "" }},
		{"intent with creation", func(r *sp.Record) { r.Anchor.Stage = "intent" }},
		{"unknown anchor stage", func(r *sp.Record) { r.Anchor.Stage = "future" }},
		{"worker intent before anchor ownership", func(r *sp.Record) { r.Anchor.Stage, r.Anchor.Created = "intent", "" }},
		{"worker intent after anchor release", func(r *sp.Record) { r.Anchor.Stage = "absent" }},
		{"owned worker after anchor release", func(r *sp.Record) {
			r.Stage, r.ContainerID, r.Anchor.Stage = "owned", strings.Repeat("3", 64), "absent"
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := valid
			tc.change(&r)
			data := (JSON{}).Encode(r)
			codec := JSON{Parser: &mf.Parser{Value: recordValue(t, data)}}
			if got, failure := codec.Decode(data); failure != sp.Invalid || got != (sp.Record{}) {
				t.Fatal("invalid anchor acquired authority", got, failure)
			}
		})
	}
	for _, stage := range []string{"reserved", "intent", "owned", "absent", "cancelled"} {
		t.Run("valid "+stage, func(t *testing.T) {
			r := valid
			r.Stage = stage
			if stage == "owned" || stage == "absent" {
				r.ContainerID = strings.Repeat("3", 64)
			}
			if stage == "reserved" {
				r.Anchor.Stage, r.Anchor.Created = "intent", ""
			}
			if stage == "absent" || stage == "cancelled" {
				r.Anchor.Stage = "absent"
			}
			data := (JSON{}).Encode(r)
			codec := JSON{Parser: &mf.Parser{Value: recordValue(t, data)}}
			if got, failure := codec.Decode(data); failure != "" || got != r {
				t.Fatal("valid anchor record did not round trip", got, failure)
			}
		})
	}
}

func TestRecordCodecRejectsUnknownOrMistypedAnchorFields(t *testing.T) {
	b, _, _ := sf.Fixture()
	for _, schema := range []int{1, 2} {
		r := b.Intent(strings.Repeat("1", 64))
		if schema == 2 {
			r = sf.RunIntent(b)
		}
		data := (JSON{}).Encode(r)
		parser := &mf.Parser{Value: recordValue(t, data)}
		parser.Value.Fields["unknown"] = mp.Value{Kind: mp.String}
		if got, failure := (JSON{Parser: parser}).Decode(data); failure != sp.Invalid || got != (sp.Record{}) {
			t.Fatalf("schema %d accepted unknown field: %#v, %s", schema, got, failure)
		}
	}
	data := (JSON{}).Encode(sf.RunIntent(b))
	for _, field := range []string{"session", "name", "source", "device", "inode", "created", "stage"} {
		for _, fault := range []string{"missing", "wrong type", "replaced"} {
			t.Run(field+"/"+fault, func(t *testing.T) {
				parser := &mf.Parser{Value: recordValue(t, data)}
				fields := parser.Value.Fields["anchor"].Fields
				switch fault {
				case "missing":
					delete(fields, field)
				case "wrong type":
					fields[field] = mp.Value{Kind: mp.Null}
				case "replaced":
					delete(fields, field)
					fields["unknown"] = mp.Value{Kind: mp.String}
				}
				if got, failure := (JSON{Parser: parser}).Decode(data); failure != sp.Invalid || got != (sp.Record{}) {
					t.Fatal("malformed anchor acquired authority", got, failure)
				}
			})
		}
	}
}

func TestFrozenAndSnapshotRequireValidatedApprovalEnvelope(t *testing.T) {
	b, _, _ := sf.Fixture()
	settings, err := json.Marshal(map[string]any{
		"checkout": map[string]string{"root": b.Checkout.Root, "device": "1", "inode": "2", "git_device": "1", "git_inode": "3"},
		"engine":   map[string]string{"endpoint": b.Endpoint, "id": b.EngineID},
		"image":    map[string]string{"reference": b.ImageReference, "id": b.ImageID},
	})
	if err != nil {
		t.Fatal(err)
	}
	b.Frozen.Settings = string(settings)
	b.Checkout.Device, b.Checkout.Inode, b.Checkout.GitDevice, b.Checkout.GitInode = "1", "2", "1", "3"
	record := ap.Record{Candidate: ap.Candidate{Project: b.Frozen.Project, Fingerprint: b.Frozen.Fingerprint, Canonical: b.Frozen.Settings, UID: b.UID, GID: b.GID, Root: b.Checkout.Root}, Generation: b.Frozen.Generation}
	data, err := json.Marshal(map[string]any{"schema": 1, "project": b.Frozen.Project, "generation": b.Frozen.Generation, "fingerprint": b.Frozen.Fingerprint, "settings": json.RawMessage(settings)})
	if err != nil {
		t.Fatal(err)
	}
	approval := af.FrozenRecords{Values: map[ap.Frozen]ap.Record{b.Frozen: record}, Bytes: map[ap.Record]string{record: string(data)}}
	codec := JSON{Approval: approval}
	if got, failure := codec.Frozen(b.Frozen); failure != "" || got != b {
		t.Fatalf("valid frozen binding = %#v, %s", got, failure)
	}
	if got, failure := codec.Snapshot(data); failure != "" || got != b {
		t.Fatalf("valid snapshot binding = %#v, %s", got, failure)
	}
	invalid := b.Frozen
	invalid.Fingerprint = "wrong"
	if got, failure := codec.Frozen(invalid); failure != sp.Invalid || got != (sp.Binding{}) {
		t.Fatalf("invalid frozen binding = %#v, %s", got, failure)
	}
	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"malformed JSON", []byte("{")},
		{"oversize envelope", make([]byte, 1024*1024+1)},
		{"invalid frozen binding", []byte(strings.Replace(string(data), b.Frozen.Fingerprint, "wrong", 1))},
		{"noncanonical envelope", append(append([]byte{}, data...), '\n')},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got, failure := codec.Snapshot(tc.data); failure != sp.Invalid || got != (sp.Binding{}) {
				t.Fatalf("invalid snapshot binding = %#v, %s", got, failure)
			}
		})
	}
}

func TestFrozenHomeDoesNotInventCredentialNetworkAuthority(t *testing.T) {
	for _, home := range []bool{false, true} {
		for _, mode := range []string{"none", "allowlist"} {
			for _, credential := range []bool{false, true} {
				b, _, _ := sf.Fixture()
				grants := []ap.CredentialGrant{}
				if credential {
					grants = append(grants, ap.CredentialGrant{Kind: "git", Source: "/synthetic/credential", Target: "/run/credentials/git"})
				}
				profile := "offline-v1"
				if mode == "allowlist" {
					profile = "allowlist-v1"
				}
				settings := map[string]any{"profile": profile, "credentials": grants, "policy": map[string]any{"network": map[string]any{"mode": mode, "allow": []string{"example.test"}}}}
				if home {
					settings["profile"] = strings.Replace(profile, "-v1", "-home-v1", 1)
					settings["home"] = map[string]string{"storage": "volume"}
				}
				data, err := json.Marshal(settings)
				if err != nil {
					t.Fatal(err)
				}
				b.Frozen.Settings = string(data)
				r := ap.Record{Candidate: ap.Candidate{Project: b.Frozen.Project, Fingerprint: b.Frozen.Fingerprint, Canonical: string(data), UID: b.UID, GID: b.GID}, Generation: b.Frozen.Generation}
				codec := JSON{Approval: af.FrozenRecords{Values: map[ap.Frozen]ap.Record{b.Frozen: r}}}
				got, failure := codec.Frozen(b.Frozen)
				if failure != "" || got.Home != home || got.CredentialNetwork != (mode == "allowlist" && credential) {
					t.Fatalf("home %v, network %s, credential %v: %+v / %s", home, mode, credential, got, failure)
				}
				for i, grant := range got.Credentials {
					want := ap.CredentialGrant{}
					if i == 0 && credential {
						want = grants[0]
					}
					if grant != want {
						t.Fatal("frozen binding changed an approved grant", grant, want)
					}
				}
			}
		}
	}
}

func recordValue(t *testing.T, data []byte) mp.Value {
	t.Helper()
	var values map[string]json.RawMessage
	if err := json.Unmarshal(data, &values); err != nil {
		t.Fatal(err)
	}
	result := mp.Value{Kind: mp.Object, Fields: map[string]mp.Value{}}
	for name, raw := range values {
		switch name {
		case "schema":
			result.Fields[name] = mp.Value{Kind: mp.Number, Text: string(raw)}
		case "anchor", "home", "checkout":
			result.Fields[name] = recordValue(t, raw)
		default:
			var text string
			if err := json.Unmarshal(raw, &text); err != nil {
				t.Fatal(err)
			}
			result.Fields[name] = mp.Value{Kind: mp.String, Text: text}
		}
	}
	return result
}

func TestRecordHomeRequiresExactTypedOwnership(t *testing.T) {
	b, _, _ := sf.Fixture()
	b.Home = true
	r := b.Intent(strings.Repeat("1", 64))
	r.Stage = "reserved"
	r.Home = sp.HomeReference{Scope: strings.Repeat("a", 64), ID: strings.Repeat("b", 64), Name: "itos-container-home-" + strings.Repeat("b", 64)}
	parser := &mf.Parser{}
	codec := JSON{Parser: parser}
	data := codec.Encode(r)
	parser.Value = recordValue(t, data)
	if got, f := codec.Decode(data); f != "" || got != r {
		t.Fatal(got, f)
	}
	for _, field := range []string{"id", "name", "scope", "created"} {
		parser.Value = recordValue(t, data)
		home := parser.Value.Fields["home"]
		home.Fields[field] = mp.Value{Kind: mp.Number, Text: "1"}
		if _, f := codec.Decode(data); f != sp.Invalid {
			t.Fatal("untyped home accepted", field, f)
		}
	}
	for _, kind := range []mp.Kind{mp.Null, mp.Array, mp.String} {
		parser.Value = recordValue(t, data)
		parser.Value.Fields["home"] = mp.Value{Kind: kind}
		if _, f := codec.Decode(data); f != sp.Invalid {
			t.Fatal(f)
		}
	}
	parser.Value = recordValue(t, data)
	delete(parser.Value.Fields["home"].Fields, "created")
	if _, f := codec.Decode(data); f != sp.Invalid {
		t.Fatal(f)
	}
	r.Home.Scope = "invalid"
	data = codec.Encode(r)
	parser.Value = recordValue(t, data)
	if _, f := codec.Decode(data); f != sp.Invalid {
		t.Fatal(f)
	}
}

func TestFrozenEveryAllowlistProfileCarriesTheEgressNames(t *testing.T) {
	for _, tc := range []struct {
		profile string
		want    string
	}{
		{"offline-v1", ""}, {"offline-credentials-v1", ""}, {"offline-home-v1", ""},
		{"allowlist-v1", "a.test\nb.test"}, {"allowlist-credentials-v1", "a.test\nb.test"},
		{"allowlist-home-v1", "a.test\nb.test"}, {"allowlist-credentials-home-v1", "a.test\nb.test"},
	} {
		b, _, _ := sf.Fixture()
		data, err := json.Marshal(map[string]any{"profile": tc.profile, "policy": map[string]any{"network": map[string]any{"allow": []string{"a.test", "b.test"}}}})
		if err != nil {
			t.Fatal(err)
		}
		b.Frozen.Settings = string(data)
		r := ap.Record{Candidate: ap.Candidate{Project: b.Frozen.Project, Fingerprint: b.Frozen.Fingerprint, Canonical: string(data), UID: b.UID, GID: b.GID}, Generation: b.Frozen.Generation}
		got, failure := JSON{Approval: af.FrozenRecords{Values: map[ap.Frozen]ap.Record{b.Frozen: r}}}.Frozen(b.Frozen)
		if failure != "" || got.Egress.Names != tc.want {
			t.Errorf("profile %s: egress names %q (%s), want %q", tc.profile, got.Egress.Names, failure, tc.want)
		}
	}
}

func TestFrozenBindingKnowsWhetherTheApprovalWasMadeOnTheCLIPath(t *testing.T) {
	for _, cli := range []bool{false, true} {
		b, _, _ := sf.Fixture()
		settings := map[string]any{"profile": "offline-credentials-v1", "policy": map[string]any{"network": map[string]any{"mode": "none"}}}
		if cli {
			settings["devcontainer"] = map[string]any{"configuration": map[string]any{}}
		}
		data, err := json.Marshal(settings)
		if err != nil {
			t.Fatal(err)
		}
		b.Frozen.Settings = string(data)
		r := ap.Record{Candidate: ap.Candidate{Project: b.Frozen.Project, Fingerprint: b.Frozen.Fingerprint, Canonical: string(data), UID: b.UID, GID: b.GID}, Generation: b.Frozen.Generation}
		got, failure := (JSON{Approval: af.FrozenRecords{Values: map[ap.Frozen]ap.Record{b.Frozen: r}}}).Frozen(b.Frozen)
		if failure != "" || got.CredentialCLI != cli {
			t.Errorf("devcontainer member %v: CredentialCLI %v, failure %q", cli, got.CredentialCLI, failure)
		}
	}
}

// Settings schema 2 holds no checkout: the binding takes the checkout the run inspected.
func TestFrozenBindsTheInspectedCheckoutWhenSettingsHoldNone(t *testing.T) {
	settings := `{"schema":2,"engine":{"endpoint":"unix:///e.sock","id":"E"}}`
	checkout := readiness.CheckoutIdentity{Root: "/clone", Device: "1", Inode: "2", GitDevice: "1", GitInode: "3"}
	f := ap.Frozen{Project: "p", Generation: "1", Fingerprint: "f", Settings: settings, Checkout: checkout}
	record := ap.Record{Candidate: ap.Candidate{Project: "p", Fingerprint: "f", Canonical: settings, UID: "1000", GID: "1000"}, Generation: "1"}
	data := `{"schema":1}`
	codec := JSON{Approval: af.FrozenRecords{Values: map[ap.Frozen]ap.Record{f: record}, Bytes: map[ap.Record]string{record: data}}}
	got, failure := codec.Frozen(f)
	if failure != "" || got.Checkout != checkout || got.Endpoint != "unix:///e.sock" {
		t.Fatalf("binding = %#v, %s", got, failure)
	}
}

// A run's record keeps the identity of the checkout it inspected, which the shared snapshot does not.
func TestRecordKeepsTheRunsInspectedCheckoutAndRejectsAMalformedOne(t *testing.T) {
	b, _, _ := sf.Fixture()
	b.Frozen.Checkout = readiness.CheckoutIdentity{Root: "/clone", Device: "1", Inode: "2", GitDevice: "1", GitInode: "3"}
	record := b.Intent(strings.Repeat("1", 64))
	if record.Checkout != b.Frozen.Checkout {
		t.Fatalf("record checkout = %#v", record.Checkout)
	}
	parser := &mf.Parser{}
	codec := JSON{Parser: parser}
	data := codec.Encode(record)
	parser.Value = recordValue(t, data)
	if got, f := codec.Decode(data); f != "" || got != record {
		t.Fatal(got, f)
	}
	for _, key := range []string{"Root", "Device", "Inode", "GitDevice", "GitInode"} {
		saved := parser.Value.Fields["checkout"].Fields[key]
		delete(parser.Value.Fields["checkout"].Fields, key)
		if _, f := codec.Decode(data); f != sp.Invalid {
			t.Errorf("record without checkout %s decoded", key)
		}
		parser.Value.Fields["checkout"].Fields[key] = saved
		empty := saved
		empty.Text = ""
		parser.Value.Fields["checkout"].Fields[key] = empty
		if _, f := codec.Decode(data); f != sp.Invalid {
			t.Errorf("record with an empty checkout %s decoded", key)
		}
		parser.Value.Fields["checkout"].Fields[key] = saved
	}
	// A binding read from a snapshot takes the record's checkout and then compares as the run's.
	located := sp.Binding{Frozen: ap.Frozen{Project: "p"}, UID: "1"}.Located(record.Checkout)
	if located.Checkout != record.Checkout || located.Frozen.Checkout != record.Checkout {
		t.Fatalf("located = %#v", located)
	}
	if kept := b.Located(readiness.CheckoutIdentity{Root: "/other"}); kept.Checkout != b.Checkout {
		t.Fatal("a binding that holds its checkout was moved")
	}
}
