package port

import (
	"fmt"
	"strings"
)

const FilesystemWarningRule = "credential.filesystem"
const MaxCredentialWarnings = 8
const MaxCredentialWarningsOmitted = 2*16384 - MaxCredentialWarnings
const MaxCredentialWarningPath = 512

type CredentialWarning struct {
	Rule       string `json:"rule"`
	Path       string `json:"path"`
	Filesystem string `json:"filesystem"`
}

type CredentialWarnings struct {
	Entries [MaxCredentialWarnings]CredentialWarning
	Used    int
	Omitted int
}

func (w CredentialWarnings) Values() []CredentialWarning {
	if w.Used == 0 {
		return nil
	}
	return w.Entries[:w.Used]
}

func (w CredentialWarnings) Valid() bool {
	if w.Used < 0 || w.Used > len(w.Entries) || w.Omitted < 0 || w.Omitted > MaxCredentialWarningsOmitted ||
		w.Omitted > 0 && w.Used != len(w.Entries) {
		return false
	}
	for i, entry := range w.Entries {
		if i >= w.Used {
			if entry != (CredentialWarning{}) {
				return false
			}
		} else if !entry.Valid() || i > 0 && CompareCredentialWarnings(w.Entries[i-1], entry) >= 0 {
			return false
		}
	}
	return true
}

func CompareCredentialWarnings(a, b CredentialWarning) int {
	if order := strings.Compare(a.Path, b.Path); order != 0 {
		return order
	}
	return strings.Compare(a.Filesystem, b.Filesystem)
}

func (w CredentialWarning) Valid() bool {
	if w.Rule != FilesystemWarningRule || !PrintableCredentialFilesystem(w.Filesystem) {
		return false
	}
	if w.Path == "(unprintable)" || w.Path == "(too long)" || w.Path == "/" {
		return true
	}
	if len(w.Path) > MaxCredentialWarningPath || !PrintableCredentialWarningPath(w.Path) || !strings.HasPrefix(w.Path, "/") {
		return false
	}
	for component := range strings.SplitSeq(w.Path[1:], "/") {
		if component == "" || component == "." || component == ".." {
			return false
		}
	}
	return true
}

func PrintableCredentialWarningPath(path string) bool {
	return strings.ToValidUTF8(path, "") == path && strings.IndexFunc(path, func(r rune) bool {
		return r < 0x20 || r == 0x7f
	}) < 0
}

func PrintableCredentialFilesystem(filesystem string) bool {
	return len(filesystem) > 0 && len(filesystem) <= 64 && strings.IndexFunc(filesystem, func(r rune) bool {
		return r < 0x21 || r > 0x7e
	}) < 0
}

// Lines supplies the common warning text for live observation and history.
func CredentialWarningLines(entries []CredentialWarning, omitted int, conclusion string) []string {
	var lines []string
	for _, entry := range entries {
		lines = append(lines, fmt.Sprintf("warning %s %q on %q: credential exposure through filesystems other than ext4, btrfs and xfs %s", entry.Rule, entry.Path, entry.Filesystem, conclusion))
	}
	if omitted > 0 {
		lines = append(lines, fmt.Sprintf("warning %s: %d more filesystem warnings omitted", FilesystemWarningRule, omitted))
	}
	return lines
}
