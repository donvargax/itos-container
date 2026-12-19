package features

import (
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

func (w *world) sessionLabels() map[string]any {
	return map[string]any{"io.itos-container.intent": w.session.token, "io.itos-container.project": w.approval.project, "io.itos-container.fingerprint": w.approval.fingerprint}
}

func (w *world) sessionRequestProblem(body map[string]any) error {
	if body == nil || body["Image"] != w.doctor.imageID || body["User"] != w.approval.uid+":"+w.approval.gid || !reflect.DeepEqual(body["Labels"], w.sessionLabels()) {
		return fmt.Errorf("create request lacks exact frozen identity")
	}
	if !reflect.DeepEqual(body["Cmd"], []any{"/bin/true"}) || !reflect.DeepEqual(body["Entrypoint"], []any{}) {
		return fmt.Errorf("create request lacks inert command and explicitly empty entrypoint")
	}
	host := object(body["HostConfig"])
	if host["NetworkMode"] != "none" || host["ReadonlyRootfs"] != true || host["PidsLimit"] != float64(4096) || !reflect.DeepEqual(host["CapDrop"], []any{"ALL"}) || !reflect.DeepEqual(host["SecurityOpt"], []any{"no-new-privileges"}) || object(host["RestartPolicy"])["Name"] != "no" {
		return fmt.Errorf("create request lacks minimal hardening")
	}
	for _, key := range []string{"AutoRemove", "Privileged", "PublishAllPorts"} {
		if host[key] != nil && host[key] != false {
			return fmt.Errorf("create request enables %s", key)
		}
	}
	for _, key := range []string{"PidMode", "IpcMode", "UTSMode", "UsernsMode", "CgroupnsMode", "Runtime", "VolumeDriver"} {
		if host[key] != nil && host[key] != "" {
			return fmt.Errorf("create request enables %s", key)
		}
	}
	for _, fields := range []struct {
		object map[string]any
		keys   []string
	}{
		{body, []string{"Volumes", "ExposedPorts", "Env"}},
		{host, []string{"Mounts", "Binds", "Tmpfs", "VolumesFrom", "PortBindings", "CapAdd", "Devices", "DeviceRequests", "ExtraHosts", "Links", "Dns", "DnsSearch", "DnsOptions", "GroupAdd"}},
	} {
		for _, key := range fields.keys {
			value := fields.object[key]
			empty := value == nil
			switch collection := value.(type) {
			case []any:
				empty = len(collection) == 0
			case map[string]any:
				empty = len(collection) == 0
			}
			if !empty {
				return fmt.Errorf("create request supplies %s", key)
			}
		}
	}
	return nil
}

func (w *world) sessionIdentityProblem(container map[string]any, id string) error {
	decoded, err := hex.DecodeString(id)
	if err != nil || len(decoded) != 32 || strings.ToLower(id) != id || container["Id"] != id || container["Name"] != "/itos-container-"+w.session.token || container["Image"] != w.doctor.imageID || !reflect.DeepEqual(object(container["Config"])["Labels"], w.sessionLabels()) {
		return fmt.Errorf("independent container identity differs from frozen intent")
	}
	mounts, _ := container["Mounts"].([]any)
	if len(mounts) != 0 || len(object(object(container["Config"])["Volumes"])) != 0 {
		return fmt.Errorf("independent container observation contains unexpected storage")
	}
	state := object(container["State"])
	if state == nil || state["Status"] != "created" || state["Running"] != false || state["Pid"] != float64(0) || (state["StartedAt"] != "0001-01-01T00:00:00Z" && state["StartedAt"] != "") {
		return fmt.Errorf("independent container observation does not prove never-started state")
	}
	return nil
}

func (w *world) sessionExactRecord(observed sessionRecord, stage, id string) error {
	record, err := sessionDecodeRecord(observed.Bytes)
	if err != nil || !reflect.DeepEqual(record, w.sessionExpectedRecord(stage, id)) {
		return fmt.Errorf("record differs from independent %s bindings", stage)
	}
	if observed.Mode != 0600 || observed.UID != w.approval.uid {
		return fmt.Errorf("intent record lacks private effective-user ownership")
	}
	for _, path := range []string{filepath.Dir(w.sessionRecordPath()), filepath.Dir(filepath.Dir(w.sessionRecordPath()))} {
		info, err := os.Lstat(path)
		if err != nil || !info.IsDir() || info.Mode().Perm() != 0700 {
			return fmt.Errorf("intent directory lacks private permissions")
		}
	}
	return nil
}
