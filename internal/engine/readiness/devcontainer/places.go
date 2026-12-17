package devcontainer

import (
	"encoding/csv"
	"path"
	"strings"
)

// hostPlaceFlag is whether a run argument's value is, or may hold, a place on the host the docker
// client or the engine reads.
func hostPlaceFlag(name string) bool {
	switch name {
	case "--env-file", "--label-file", "--security-opt", "--device", "--log-opt", "--mount":
		return true
	}
	return deviceLimit(name)
}

// deviceLimit is whether a flag limits a device: its value is the device's place, a colon and the limit.
func deviceLimit(name string) bool {
	switch name {
	case "--blkio-weight-device", "--device-read-bps", "--device-read-iops", "--device-write-bps", "--device-write-iops":
		return true
	}
	return false
}

// hostPlaces are the places a run argument names for the docker client or the engine to read, as
// the client passes them on. A value that names none gives none.
func hostPlaces(name, value string) []string {
	var places []string
	switch {
	case value == "":
	case name == "--env-file", name == "--label-file":
		places = append(places, value)
	case name == "--security-opt":
		if _, profile, ok := seccompProfile(value); ok {
			places = append(places, profile)
		}
	case name == "--device":
		if place := devicePlace(value); place != "" {
			places = append(places, place)
		}
	case deviceLimit(name):
		if place, _, _ := strings.Cut(value, ":"); place != "" {
			places = append(places, place)
		}
	case name == "--log-opt":
		key, option, found := strings.Cut(value, "=")
		switch {
		case found && logFileKeys[key]:
			places = append(places, option)
		case found:
			if _, raw, _, ok := socketAddress(key, option); ok {
				if decoded, ok := unescapePath(raw); ok {
					places = append(places, decoded)
				}
			}
		}
	case name == "--mount":
		if place := volumeDevice(value); place != "" {
			places = append(places, place)
		}
	}
	return places
}

// devicePlace is the host place a --device value reaches the engine with. The docker client cleans the
// place of a value that holds only it, or it and the permissions, and keeps it as written beside a
// place in the container. A vendor name (a CDI name) is no place.
func devicePlace(value string) string {
	if strings.Contains(value, "=") && !strings.HasPrefix(value, "/") || strings.Count(value, ":") > 2 {
		return ""
	}
	split := strings.SplitN(value, ":", 3)
	if split[0] == "" {
		return ""
	}
	if len(split) == 1 || len(split) == 2 && deviceMode(split[1]) {
		return path.Clean(split[0])
	}
	return split[0]
}

// deviceMode is whether text is a set of the permissions r, w and m, each at most once.
func deviceMode(text string) bool {
	if text == "" {
		return false
	}
	seen := map[rune]bool{}
	for _, c := range text {
		if c != 'r' && c != 'w' && c != 'm' || seen[c] {
			return false
		}
		seen[c] = true
	}
	return true
}

// seccompProfile is the profile file of a --security-opt value that names one: the docker client
// splits at the first "=" and, with none, at the first ":", and reads a file for any seccomp value
// other than the built-in names.
func seccompProfile(option string) (head, profile string, ok bool) {
	key, value, found := strings.Cut(option, "=")
	head = key + "="
	if !found {
		key, value, found = strings.Cut(option, ":")
		head = key + ":"
	}
	if !found || key != "seccomp" || value == "" || value == "unconfined" || value == "builtin" {
		return "", "", false
	}
	return head, value, true
}

// logFileKeys are the log options whose value is a file the engine reads.
var logFileKeys = map[string]bool{"syslog-tls-ca-cert": true, "syslog-tls-cert": true, "syslog-tls-key": true, "splunk-capath": true}

// socketAddress splits the value of a log option that may name a Unix socket: its head (the scheme and
// the authority), the raw path as the URL holds it, and the rest from a "?" or "#", which the engine
// does not read. The options and schemes are those whose driver reads the path of the URL: syslog-address
// with unix or unixgram, fluentd-address with unix.
func socketAddress(key, value string) (head, raw, tail string, ok bool) {
	var schemes []string
	switch key {
	case "syslog-address":
		schemes = []string{"unix", "unixgram"}
	case "fluentd-address":
		schemes = []string{"unix"}
	}
	for _, scheme := range schemes {
		// the URL reader folds the case of the scheme, and takes a path after a colon alone as well,
		// which the syslog driver reads and the fluentd driver, which wants "://", does not
		if len(value) <= len(scheme) || !strings.EqualFold(value[:len(scheme)], scheme) || value[len(scheme)] != ':' {
			continue
		}
		rest := value[len(scheme)+1:]
		if cut := strings.IndexAny(rest, "?#"); cut >= 0 {
			rest, tail = rest[:cut], rest[cut:]
		}
		if after, found := strings.CutPrefix(rest, "//"); found {
			authority := strings.IndexByte(after, '/')
			if authority < 0 {
				return "", "", "", false
			}
			return value[:len(scheme)+3] + after[:authority], after[authority:], tail, true
		}
		if key == "syslog-address" && (strings.HasPrefix(rest, "/")) {
			return value[:len(scheme)+1], rest, tail, true
		}
		return "", "", "", false
	}
	return "", "", "", false
}

// unescapePath is a URL path with each "%XX" read as the byte it stands for, and false where one is
// not well formed.
func unescapePath(raw string) (string, bool) {
	var out strings.Builder
	for i := 0; i < len(raw); i++ {
		if raw[i] != '%' {
			out.WriteByte(raw[i])
			continue
		}
		if i+2 >= len(raw) {
			return "", false
		}
		high, okHigh := hexValue(raw[i+1])
		low, okLow := hexValue(raw[i+2])
		if !okHigh || !okLow {
			return "", false
		}
		out.WriteByte(high<<4 | low)
		i += 2
	}
	return out.String(), true
}

func hexValue(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	}
	return 0, false
}

// volumeDevice is the host place of the device option of a --mount of a volume of the local driver, whose
// value is a place when it starts with "/" and the file system is not a remote one (nfs, cifs).
func volumeDevice(value string) string {
	reader := csv.NewReader(strings.NewReader(value))
	reader.LazyQuotes, reader.FieldsPerRecord = true, -1
	fields, err := reader.Read()
	if err != nil {
		return ""
	}
	kind, driver, system, device := "volume", "", "", ""
	for _, field := range fields {
		key, option, ok := strings.Cut(field, "=")
		if !ok {
			continue
		}
		switch strings.ToLower(key) { // the docker client folds the case of a mount's keys
		case "type":
			kind = strings.ToLower(option)
		case "volume-driver":
			driver = option
		case "volume-opt":
			name, setting, _ := strings.Cut(option, "=")
			switch name {
			case "type":
				system = setting
			case "device":
				device = setting
			}
		}
	}
	if kind != "volume" || driver != "" && driver != "local" || strings.HasPrefix(system, "nfs") || system == "cifs" || !strings.HasPrefix(device, "/") {
		return ""
	}
	return device
}
