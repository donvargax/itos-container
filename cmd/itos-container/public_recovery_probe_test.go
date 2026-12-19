package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	approvaldisk "github.com/donvargax/itos-container/internal/engine/approval/disk"
	sessiondisk "github.com/donvargax/itos-container/internal/engine/session/disk"
	sp "github.com/donvargax/itos-container/internal/engine/session/port"
	"github.com/donvargax/itos-container/internal/engine/session/presentation"
	statuscommand "github.com/donvargax/itos-container/internal/slices/status/command"
	stopcommand "github.com/donvargax/itos-container/internal/slices/stop/command"
)

// These seams exist only in the test executable. They change observations at
// adapter boundaries, never command results, ownership decisions or engine data.
type publicProbeRequest struct {
	Args                                                        []string
	LocalMount                                                  string
	Fault, Boundary, ID, Ready, Release, Output, Stdout, Stderr string
}

func TestPublicRecoveryCommand(t *testing.T) {
	path := os.Getenv("SLICE_11_REQUEST")
	if path == "" {
		t.Skip("slice-11 fixture subprocess only")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var request publicProbeRequest
	if err = json.Unmarshal(data, &request); err != nil || len(request.Args) == 0 {
		t.Fatal("invalid recovery probe request", err)
	}
	open := func(path string) *os.File {
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = file.Close() })
		return file
	}
	out, errout := open(request.Stdout), open(request.Stderr)
	service, _ := approvalServices("run", nil, out, errout)
	if home := os.Getenv("SLICE_21_ACCOUNT_HOME"); home != "" {
		host := controlAccountHost{Host: service.Host, home: home}
		service.Host = host
		service = coordinatedApproval(service, host)
	}
	recovery := sessionServices(service)
	registry := recovery.Registry.(sessiondisk.Registry)
	publicStorage := registry.Storage.(approvaldisk.Registry)
	store := registry.Store
	store.Host = service.Host
	intentStorage := store.Storage.(approvaldisk.Storage)
	ioFault := publicProbeIO(request.Fault)
	publicStorage.IO, intentStorage.IO = ioFault, ioFault
	if request.Fault == "atomic publication" {
		publicStorage.Exclusive = func(*os.Root, string, string) error { return errors.New("fixture publication failure") }
	}
	if request.Fault == "record wrong filesystem owner" {
		publicStorage.Stat = func(file *os.File) (os.FileInfo, error) {
			info, err := file.Stat()
			if err != nil || filepath.Base(file.Name()) != "record.json" {
				return info, err
			}
			original := reflect.Indirect(reflect.ValueOf(info.Sys()))
			metadata := reflect.New(original.Type())
			metadata.Elem().Set(original)
			metadata.Elem().FieldByName("Uid").SetUint(uint64(os.Geteuid() + 1))
			return sessionOwnerInfo{FileInfo: info, metadata: metadata.Interface()}, nil
		}
	}
	if request.Fault == "public progress replacement" {
		publicStorage.Stat = publicProgressReplacement(t, publicStorage, request)
	}
	store.Storage = intentStorage
	registry.Store, registry.Storage = store, publicStorage
	recovery.Registry = registry
	if request.Fault == "unclassified adapter failure" {
		recovery.Engine = publicUnknownEngine{}
	}
	var code int
	switch request.Args[0] {
	case "status":
		code = (statuscommand.CLI{Service: recovery, Presentation: presentation.UI{Out: out, Err: errout}, JSON: true}).Run()
	case "stop":
		code = (stopcommand.CLI{Service: recovery, Presentation: presentation.UI{Out: out, Err: errout}, JSON: true, Args: request.Args[1:]}).Run()
	default:
		t.Fatal("unknown recovery probe action")
	}
	writeSessionContract(t, request.Output, code)
}

type publicUnknownEngine struct{}

func (publicUnknownEngine) OpenRun(context.Context, sp.Binding) (sp.RunConnection, sp.Outcome) {
	return nil, "unclassified fixture failure"
}

func publicProbeIO(fault string) approvaldisk.SnapshotIO {
	bad := errors.New("synthetic persistence failure")
	anchorAbsent := func(data []byte) bool {
		var r struct{ Anchor struct{ Stage string } }
		return json.Unmarshal(data, &r) == nil && r.Anchor.Stage == "absent"
	}
	anchorFile := func(file *os.File) bool {
		data, err := os.ReadFile(file.Name())
		return err == nil && anchorAbsent(data)
	}
	state := func(file *os.File) string {
		path := file.Name()
		info, err := file.Stat()
		if err != nil {
			return ""
		}
		if info.IsDir() {
			path = filepath.Join(path, "record.json")
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return ""
		}
		var record struct{ State, Stage string }
		_ = json.Unmarshal(data, &record)
		if record.State != "" {
			return record.State
		}
		return record.Stage
	}
	return approvaldisk.SnapshotIO{
		Write: func(file *os.File, data []byte) (int, error) {
			if fault == "anchor absence short write" && anchorAbsent(data) {
				return 0, io.ErrShortWrite
			}
			if fault == "short record write" && strings.Contains(file.Name(), "/sessions/") {
				return 0, io.ErrShortWrite
			}
			return file.Write(data)
		},
		FileSync: func(file *os.File) error {
			if fault == "anchor absence file fsync" && anchorFile(file) {
				return bad
			}
			public := strings.Contains(file.Name(), "/sessions/")
			if (fault == "record file fsync" && public && state(file) == "preparing") || (fault == "lock object durability" && public && strings.HasSuffix(file.Name(), ".lock")) || (fault == "session completion file fsync" && public && state(file) == "stopped") || (fault == "intent absent publication fsync" && state(file) == "absent") || (fault == "stopping file fsync" && public && state(file) == "stopping") {
				return bad
			}
			return file.Sync()
		},
		Rename: func(root *os.Root, from, to string) error {
			if fault == "atomic publication" && to == "record.json" {
				return bad
			}
			return root.Rename(from, to)
		},
		ParentSync: func(file *os.File) error {
			if fault == "anchor absence parent fsync" {
				entries, _ := os.ReadDir(file.Name())
				for _, entry := range entries {
					data, err := os.ReadFile(filepath.Join(file.Name(), entry.Name()))
					if err == nil && anchorAbsent(data) {
						return bad
					}
				}
			}
			if strings.Contains(file.Name(), "/sessions/") && ((fault == "session directory fsync" && state(file) == "preparing") || (fault == "session completion parent fsync" && state(file) == "stopped")) {
				return bad
			}
			return file.Sync()
		},
	}
}

type publicBarrier struct {
	request publicProbeRequest
	reached bool
}

func (b *publicBarrier) wait(ctx context.Context, boundary string) {
	if b.reached || b.request.Boundary != boundary {
		return
	}
	b.reached = true
	_ = os.WriteFile(b.request.Ready, []byte("ready"), 0600)
	timer := time.NewTicker(5 * time.Millisecond)
	defer timer.Stop()
	for {
		if data, err := os.ReadFile(b.request.Release); err == nil && string(data) == "continue" {
			return
		}
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
	}
}
