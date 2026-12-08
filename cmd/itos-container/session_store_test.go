package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"

	canonical "github.com/donvargax/itos-container/internal/engine/approval/canonical"
	disk "github.com/donvargax/itos-container/internal/engine/approval/disk"
	ap "github.com/donvargax/itos-container/internal/engine/approval/port"
	aptest "github.com/donvargax/itos-container/internal/engine/approval/port/porttest"
	manifestjson "github.com/donvargax/itos-container/internal/engine/manifest/jsonc"
	mp "github.com/donvargax/itos-container/internal/engine/manifest/port"
	"github.com/donvargax/itos-container/internal/engine/manifest/reference"
	policy "github.com/donvargax/itos-container/internal/engine/policy/port"
	readinessdisk "github.com/donvargax/itos-container/internal/engine/readiness/disk"
	rp "github.com/donvargax/itos-container/internal/engine/readiness/port"
	sc "github.com/donvargax/itos-container/internal/engine/session/codec"
	sd "github.com/donvargax/itos-container/internal/engine/session/disk"
	sp "github.com/donvargax/itos-container/internal/engine/session/port"
	st "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

func sessionStoreFixture(t *testing.T) (sd.Store, ap.Durable, disk.Storage) {
	t.Helper()
	return sessionStoreFixtureWithCredentials(t, nil)
}

func sessionStoreFixtureWithCredentials(t *testing.T, grants []policy.Credential) (sd.Store, ap.Durable, disk.Storage) {
	t.Helper()
	if runtime.GOOS != "linux" || os.Geteuid() == 0 {
		t.Skip("native non-root protected-storage fixture")
	}
	dir := t.TempDir()
	root := filepath.Join(dir, "checkout")
	if err := os.MkdirAll(filepath.Join(root, ".git"), 0700); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{"objects", "refs"} {
		if err := os.Mkdir(filepath.Join(root, ".git", dir), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"HEAD", "config"} {
		if err := os.WriteFile(filepath.Join(root, ".git", name), []byte("fixture"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	identity := rp.CheckoutIdentity{Root: root}
	for _, entry := range []struct {
		path          string
		device, inode *string
	}{{root, &identity.Device, &identity.Inode}, {filepath.Join(root, ".git"), &identity.GitDevice, &identity.GitInode}} {
		info, err := os.Stat(entry.path)
		if err != nil {
			t.Fatal(err)
		}
		stat := reflect.Indirect(reflect.ValueOf(info.Sys()))
		*entry.device = strconv.FormatUint(stat.FieldByName("Dev").Uint(), 10)
		*entry.inode = strconv.FormatUint(stat.FieldByName("Ino").Uint(), 10)
	}
	uid, gid := strconv.Itoa(os.Geteuid()), strconv.Itoa(os.Getegid())
	ready := aptest.Ready()
	ready.Checkout = &identity
	if len(grants) > 0 {
		ready.Policy.Policy.Version = 3
		ready.Policy.Policy.Credentials = grants
	}
	candidate := canonical.JSON{}.Candidate(ready, uid, gid)
	record := ap.Record{Candidate: candidate, Generation: "1"}
	state := filepath.Join(dir, "state")
	snapshot := filepath.Join(state, "itos-container", "snapshots", candidate.Project, "1.json")
	if err := os.MkdirAll(filepath.Dir(snapshot), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(snapshot, canonical.JSON{}.Encode(record), 0600); err != nil {
		t.Fatal(err)
	}
	storage := disk.Storage{Store: disk.Store{StateHome: state}}
	codec := sc.JSON{Approval: canonical.JSON{}, Parser: manifestjson.Parser{}}
	store := sd.Store{Storage: storage, Codec: codec, Host: &aptest.Host{UID: uid, GID: gid}, Checkout: &readinessdisk.Checkout{}, Input: rp.Input{Root: root, OS: "linux", Architecture: "amd64"}}
	return store, ap.Durable{Frozen: ap.Frozen{Project: candidate.Project, Generation: "1", Fingerprint: candidate.Fingerprint, Settings: candidate.Canonical}, Checkout: identity, Reference: snapshot}, storage
}
func TestSessionStoreContracts(t *testing.T) {
	t.Run("disk", func(t *testing.T) {
		st.StoreContract(t, func() (sp.Store, ap.Durable) { store, d, _ := sessionStoreFixture(t); return store, d })
	})
	t.Run("memory", func(t *testing.T) {
		st.StoreContract(t, func() (sp.Store, ap.Durable) { b, store, _ := st.Fixture(); return store, ap.Durable{Frozen: b.Frozen} })
	})
}

type sessionWarningEntry struct {
	Rule       string `json:"rule"`
	Path       string `json:"path"`
	Filesystem string `json:"filesystem"`
}

// Set up the input on both the red and green trees. On red, the test reaches
// the same published-byte assertion even when the warning field is absent.
func setSessionWarnings(target any, entries []sessionWarningEntry, omitted int) {
	list := reflect.ValueOf(target).Elem().FieldByName("CredentialWarnings")
	if !list.IsValid() {
		return
	}
	list.FieldByName("Used").SetInt(int64(len(entries)))
	list.FieldByName("Omitted").SetInt(int64(omitted))
	for i, entry := range entries {
		value := list.FieldByName("Entries").Index(i)
		value.FieldByName("Rule").SetString(entry.Rule)
		value.FieldByName("Path").SetString(entry.Path)
		value.FieldByName("Filesystem").SetString(entry.Filesystem)
	}
}

func TestSessionStoreCredentialWarningPublication(t *testing.T) {
	diskStore, plain, storage := sessionStoreFixtureWithCredentials(t, []policy.Credential{
		{Kind: "claude-token", Source: "/vault/claude-a"},
	})
	project := plain.Frozen.Project
	state := filepath.Join(storage.Store.StateHome, "itos-container")
	snapshotRef := "snapshots/" + project + "/1.json"
	snapshot, err := os.ReadFile(filepath.Join(state, filepath.FromSlash(snapshotRef)))
	if err != nil {
		t.Fatal(err)
	}
	uid, gid := diskStore.Host.Identity()
	memory := &st.Store{
		Codec: diskStore.Codec, Snapshots: map[string][]byte{snapshotRef: snapshot},
		UID: uid, GID: gid, Root: diskStore.Input.Root,
	}
	warned := plain
	const expected = `[{"rule":"credential.filesystem","path":"/vault","filesystem":"fuse.sshfs"}]`
	var entries []sessionWarningEntry
	if err := json.Unmarshal([]byte(expected), &entries); err != nil {
		t.Fatal(err)
	}
	setSessionWarnings(&warned, entries, 0)
	for _, test := range []struct {
		name  string
		store sp.Store
		read  func(string) ([]byte, error)
	}{
		{"disk", diskStore, func(token string) ([]byte, error) {
			return os.ReadFile(filepath.Join(state, "intents", project, token+".json"))
		}},
		{"memory", memory, func(token string) ([]byte, error) {
			return memory.Records[sp.Reference(project, token)], nil
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			for i, publication := range []struct {
				name    string
				publish func(context.Context, ap.Durable, string) (sp.Intent, sp.Outcome)
				durable ap.Durable
				want    []sessionWarningEntry
			}{
				{"new with warning", test.store.New, warned, entries},
				{"prepare with warning", test.store.Prepare, warned, entries},
				{"new without warnings", test.store.New, plain, nil},
				{"prepare without warnings", test.store.Prepare, plain, nil},
			} {
				t.Run(publication.name, func(t *testing.T) {
					token := strings.Repeat(strconv.Itoa(i+1), 64)
					intent, failure := publication.publish(t.Context(), publication.durable, token)
					if failure != "" {
						t.Fatalf("publication refused: %s", failure)
					}
					intent.Close()
					data, err := test.read(token)
					if err != nil {
						t.Fatal(err)
					}
					assertSessionWarningMembers(t, data, publication.want)
					ref := sp.Reference(project, token)
					for _, reopen := range []struct {
						name string
						open func(context.Context, string) (sp.Intent, sp.Outcome)
					}{{"Open", test.store.Open}, {"OpenCleanup", test.store.OpenCleanup}} {
						intent, failure := reopen.open(t.Context(), ref)
						if failure != "" {
							t.Fatalf("%s refused: %s", reopen.name, failure)
						}
						record := intent.Record()
						intent.Close()
						want := record
						if list := reflect.ValueOf(&want).Elem().FieldByName("CredentialWarnings"); list.IsValid() {
							list.SetZero()
						}
						setSessionWarnings(&want, publication.want, 0)
						if record != want {
							t.Errorf("%s returned a different warning list or omitted count", reopen.name)
						}
					}
				})
			}
		})
	}
}

func assertSessionWarningMembers(t *testing.T, data []byte, want []sessionWarningEntry) {
	t.Helper()
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		t.Fatalf("publication did not write one JSON object: %v", err)
	}
	raw, present := object["credential_warnings"]
	if present != (len(want) > 0) {
		t.Fatalf("published credential_warnings present = %v, want %v", present, len(want) > 0)
	}
	if present {
		var got, expected any
		literal, err := json.Marshal(want)
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(literal, &expected); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(raw, &got); err != nil || !reflect.DeepEqual(got, expected) {
			t.Fatalf("published credential_warnings = %s, want %s", raw, literal)
		}
	}
	if _, present := object["credential_warnings_omitted"]; present {
		t.Fatal("publication included an omitted count for a complete warning list")
	}
}

func TestSessionCodecCredentialWarningSize(t *testing.T) {
	b, _, _ := st.Fixture()
	record := st.CredentialIntent(sp.CredentialKinds{Claude: true, GitHub: true})
	record.Egress = st.EgressRecords(st.EgressBinding(b))[7].Egress
	record.Endpoint = "unix:///" + strings.Repeat("&", 107)
	record.ImageReference = "worker.test/" + strings.Repeat("a", 243) + ":" + strings.Repeat("b", 128) + "@sha256:" + strings.Repeat("c", 64)
	if !(reference.References{}).Valid(record.ImageReference) {
		t.Fatal("long image reference is invalid")
	}
	id := strings.Repeat("a", 64)
	record.Home = sp.HomeReference{Scope: id, ID: id, Name: "itos-container-home-" + id, Created: "2026-11-26T12:00:00.123456789Z"}
	record.Anchor.Source = "/proc/4294967295/fd/4294967295"
	record.Anchor.Created = record.Home.Created
	record.Anchor.Device = "18446744073709551615"
	record.Anchor.Inode = record.Anchor.Device
	record.Credentials.Device = record.Anchor.Device
	record.Credentials.Inode = record.Anchor.Inode
	record.Credentials.Stage = "owned"
	for i := range record.Credentials.Files {
		record.Credentials.Files[i] = record.Credentials.Device + ":" + record.Credentials.Inode
	}
	entries := make([]sessionWarningEntry, 8)
	for i := range entries {
		entries[i] = sessionWarningEntry{
			Rule: "credential.filesystem", Path: "/" + strings.Repeat("<", 510) + fmt.Sprint(i+1), Filesystem: strings.Repeat("<", 64),
		}
	}
	setSessionWarnings(&record, entries, 32760)
	codec := sc.JSON{Approval: canonical.JSON{}, Parser: manifestjson.Parser{}}
	data := codec.Encode(record)
	if len(data) > mp.MaxBytes {
		t.Fatalf("maximal intent is %d bytes", len(data))
	}
	var wire struct {
		Warnings []sessionWarningEntry `json:"credential_warnings"`
		Omitted  int                   `json:"credential_warnings_omitted"`
	}
	if err := json.Unmarshal(data, &wire); err != nil || !reflect.DeepEqual(wire.Warnings, entries) || wire.Omitted != 32760 {
		t.Fatalf("maximal intent did not encode all warning evidence: %v", err)
	}
	if got, failure := codec.Decode(data); failure != "" || got != record {
		t.Fatalf("maximal intent failed to round-trip: %s", failure)
	}
}

type sessionOwnerInfo struct {
	os.FileInfo
	metadata any
}

func (i sessionOwnerInfo) Sys() any { return i.metadata }

// Only cmd composes concrete adapters. This unit test exercises the session disk
// store with the real protected file operations, injecting ONLY record metadata.
func TestSessionDiskRecordOwnerMetadata(t *testing.T) {
	store, d, storage := sessionStoreFixture(t)
	token := strings.Repeat("1", 64)
	intent, f := store.New(context.Background(), d, token)
	if f != "" {
		t.Fatal(f)
	}
	intent.Close()
	ref := sp.Reference(d.Frozen.Project, token)
	baseline, f := store.Open(context.Background(), ref)
	if f != "" {
		t.Fatal(f)
	}
	baseline.Close()
	uidBefore, gidBefore := store.Host.Identity()
	recordReached := false
	storage.Stat = func(file *os.File) (os.FileInfo, error) {
		info, err := file.Stat()
		if err != nil {
			return nil, err
		}
		if filepath.Base(file.Name()) != token+".json" {
			return info, nil
		}
		recordReached = true
		original := reflect.Indirect(reflect.ValueOf(info.Sys()))
		metadata := reflect.New(original.Type())
		metadata.Elem().Set(original)
		metadata.Elem().FieldByName("Uid").SetUint(uint64(os.Geteuid() + 1))
		return sessionOwnerInfo{FileInfo: info, metadata: metadata.Interface()}, nil
	}
	store.Storage = storage
	refused, f := store.Open(context.Background(), ref)
	if refused != nil || f != sp.Unsafe || !recordReached {
		t.Fatalf("record owner validation = %v %s (reached %v)", refused, f, recordReached)
	}
	uidAfter, gidAfter := store.Host.Identity()
	if uidBefore != uidAfter || gidBefore != gidAfter {
		t.Fatal("host identity changed")
	}
	// The same actual record and original snapshot remain valid without the seam.
	storage.Stat = nil
	store.Storage = storage
	valid, f := store.Open(context.Background(), ref)
	if f != "" {
		t.Fatal(f)
	}
	valid.Close()
}
func TestSessionDiskRejectsInvalidLookupsAndBinding(t *testing.T) {
	store, d, _ := sessionStoreFixture(t)
	for _, ref := range []string{"../x", "intents/../a.json", "intents/" + d.Frozen.Project + "/../a.json", "intents/" + d.Frozen.Project + "/short.json"} {
		if _, f := store.Open(context.Background(), ref); f != sp.Invalid {
			t.Fatal(ref, f)
		}
	}
	bad := d
	bad.Frozen.Settings = "{}"
	if _, f := store.New(context.Background(), bad, strings.Repeat("1", 64)); f != sp.Invalid {
		t.Fatal(f)
	}
	if _, f := store.New(context.Background(), d, "bad"); f != sp.Invalid {
		t.Fatal(f)
	}
	store.Input.OS = "windows"
	if _, f := store.New(context.Background(), d, strings.Repeat("1", 64)); f != sp.Refused {
		t.Fatal(f)
	}
}

// Slice-87: the snapshot holds no device, so a binding takes both from the run's
// observation and, with none, the root device from the record's anchor.
func TestSessionStoreBindsDevicesFromObservationAndAnchor(t *testing.T) {
	store, d, _ := sessionStoreFixture(t)
	ctx := context.Background()
	token := strings.Repeat("7", 64)
	i, failure := store.Prepare(ctx, d, token)
	if failure != "" {
		t.Fatal("observed prepare", failure)
	}
	if got := i.Binding().Checkout; got != d.Checkout || got.Device == "" || got.GitDevice == "" {
		t.Fatalf("binding checkout = %+v, want the observation %+v", got, d.Checkout)
	}
	next := i.Record()
	next.Schema = 2
	next.Anchor = sp.Anchor{Session: strings.Repeat("a", 64), Name: "itos-container-anchor-" + next.NameToken(), Source: "/proc/1/fd/3", Device: d.Checkout.Device, Inode: d.Checkout.Inode, Stage: "intent"}
	if failure = i.Save(next); failure != "" {
		t.Fatal("anchor intent", failure)
	}
	i.Close()
	ref := sp.Reference(d.Frozen.Project, token)
	for name, open := range map[string]func(context.Context, string) (sp.Intent, sp.Outcome){"cleanup": store.OpenCleanup, "fresh": store.Open} {
		reopened, failure := open(ctx, ref)
		if failure != "" {
			t.Fatal(name, "open without an observation", failure)
		}
		if got := reopened.Binding().Checkout; got.Device != d.Checkout.Device || got.GitDevice != "" || got.Inode != d.Checkout.Inode || got.GitInode != d.Checkout.GitInode {
			t.Fatalf("%s binding checkout = %+v, want the anchor's device only", name, got)
		}
		reopened.Close()
	}
	other := d
	other.Checkout.Inode += "1"
	if _, failure = store.Prepare(ctx, other, strings.Repeat("8", 64)); failure != sp.Invalid {
		t.Fatal("observation of another inode", failure)
	}
}
