package devcontainer

import (
	"reflect"
	"testing"
)

// The places a run argument names for the docker client or the engine to read, spelled as they reach
// the engine: cleaned for a device alone or with its permissions, raw beside a place in the container,
// decoded from a socket address, and none for a value that names no place.
func TestHostPlacesAreWhatTheClientAndTheEngineRead(t *testing.T) {
	for _, test := range []struct {
		flag, value string
		want        []string
	}{
		{"--env-file", "/a/../b", []string{"/a/../b"}},
		{"--label-file", "l.txt", []string{"l.txt"}},
		{"--env-file", "", nil},
		{"--security-opt", "seccomp=/p/s.json", []string{"/p/s.json"}},
		{"--security-opt", "seccomp:/p/s.json", []string{"/p/s.json"}},
		{"--security-opt", "seccomp:/p/a=b.json", nil},
		{"--security-opt", "seccomp=unconfined", nil},
		{"--security-opt", "seccomp=builtin", nil},
		{"--security-opt", "seccomp=", nil},
		{"--security-opt", "apparmor=docker-default", nil},
		{"--security-opt", "no-new-privileges", nil},
		{"--device", "/d/../x", []string{"/x"}},
		{"--device", "/d/../x:r", []string{"/x"}},
		{"--device", "/d/../x:/in", []string{"/d/../x"}},
		{"--device", "/d/../x:/in:rw", []string{"/d/../x"}},
		{"--device", "/d/x:/in:rw:z", nil},
		{"--device", ":/in", nil},
		{"--device", "vendor.example/gpu=0", nil},
		{"--blkio-weight-device", "/dev/../x:100", []string{"/dev/../x"}},
		{"--device-read-bps", "/dev/x:1mb", []string{"/dev/x"}},
		{"--device-read-iops", "/dev/x:5", []string{"/dev/x"}},
		{"--device-write-bps", "/dev/x:1mb", []string{"/dev/x"}},
		{"--device-write-iops", "/dev/x:5", []string{"/dev/x"}},
		{"--device-write-iops", ":5", nil},
		{"--log-opt", "syslog-tls-ca-cert=/t/ca", []string{"/t/ca"}},
		{"--log-opt", "syslog-tls-cert=/t/c", []string{"/t/c"}},
		{"--log-opt", "syslog-tls-key=/t/k", []string{"/t/k"}},
		{"--log-opt", "splunk-capath=/t/s", []string{"/t/s"}},
		{"--log-opt", "tag=/t/s", nil},
		{"--log-opt", "syslog-address=unix:///s/a%20b?x=1#y", []string{"/s/a b"}},
		{"--log-opt", "syslog-address=UNIXGRAM://h/s/x", []string{"/s/x"}},
		{"--log-opt", "syslog-address=Unix:/s/x", []string{"/s/x"}},
		{"--log-opt", "syslog-address=unix:/s/%zz", nil},
		{"--log-opt", "syslog-address=unix:/s/%4", nil},
		{"--log-opt", "syslog-address=unix:rel", nil},
		{"--log-opt", "syslog-address=unix://host", nil},
		{"--log-opt", "syslog-address=unix", nil},
		{"--log-opt", "syslog-address=tcp://h:514", nil},
		{"--log-opt", "fluentd-address=unix:///f/x", []string{"/f/x"}},
		{"--log-opt", "fluentd-address=unix:/f/x", nil},
		{"--log-opt", "fluentd-address=localhost:24224", nil},
		{"--log-opt", "other-address=unix:///f/x", nil},
		{"--log-opt", "tag", nil},
		{"--mount", "type=volume,source=v,target=/t,volume-opt=type=none,volume-opt=o=bind,volume-opt=device=/h/d", []string{"/h/d"}},
		{"--mount", "TYPE=VOLUME,VOLUME-DRIVER=local,Volume-Opt=Type=ext4,Volume-Opt=device=/h/d", []string{"/h/d"}},
		{"--mount", "source=v,target=/t,volume-opt=device=/h/d", []string{"/h/d"}},
		{"--mount", "type=volume,volume-opt=type=nfs,volume-opt=device=/h/d", nil},
		{"--mount", "type=volume,volume-opt=type=nfs4,volume-opt=device=/h/d", nil},
		{"--mount", "type=volume,volume-opt=type=cifs,volume-opt=device=/h/d", nil},
		{"--mount", "type=volume,volume-driver=other,volume-opt=device=/h/d", nil},
		{"--mount", "type=bind,source=/s,target=/t,volume-opt=device=/h/d", nil},
		{"--mount", "type=volume,volume-opt=device=tmpfs", nil},
		{"--mount", "type=volume,flag,volume-opt=device=/h/d", []string{"/h/d"}},
		{"--volume", "/a:/b", nil},
	} {
		if got := hostPlaces(test.flag, test.value); !reflect.DeepEqual(got, test.want) {
			t.Errorf("%s %q: %q, want %q", test.flag, test.value, got, test.want)
		}
	}
	for _, name := range []string{"--env-file", "--label-file", "--security-opt", "--device", "--log-opt", "--mount", "--device-read-bps"} {
		if !hostPlaceFlag(name) {
			t.Errorf("%s is no flag of a host place", name)
		}
	}
	if hostPlaceFlag("--volume") || hostPlaceFlag("--cidfile") {
		t.Error("a flag that holds no input is one of a host place")
	}
}

// A path of a socket address is read from %XX in either case of its digits, and a "%" without two
// digits after it is no path; the permissions of a device are r, w and m, each once; a mount that is no
// CSV record holds no device.
func TestHostPlacesReadHexDigitsPermissionsAndMountRecords(t *testing.T) {
	for raw, want := range map[string]string{"/a%2fb": "/a/b", "/a%2Fb": "/a/b", "%41": "A", "%4a%4A": "JJ", "%aF": "\xaf", "%00": "\x00", "/%65nd": "/end", "": ""} {
		if got, ok := unescapePath(raw); !ok || got != want {
			t.Errorf("unescapePath(%q) = %q, %v; want %q", raw, got, ok, want)
		}
	}
	for _, raw := range []string{"%", "%4", "/a%", "/a%4", "%zz", "%4g", "%g4", "%4/", "%@1", "%`1", "%1G", "%1g", "%:1"} {
		if got, ok := unescapePath(raw); ok {
			t.Errorf("unescapePath(%q) = %q, want no path", raw, got)
		}
	}
	for text, want := range map[string]bool{"": false, "r": true, "rw": true, "rwm": true, "mwr": true, "rr": false, "x": false, "rx": false, "R": false} {
		if got := deviceMode(text); got != want {
			t.Errorf("deviceMode(%q) = %v, want %v", text, got, want)
		}
	}
	if got := volumeDevice(""); got != "" {
		t.Errorf("an empty mount holds the device %q", got)
	}
	if got := volumeDevice("type=volume,volume-opt=device=/h/d"); got != "/h/d" {
		t.Errorf("volumeDevice = %q", got)
	}
}
