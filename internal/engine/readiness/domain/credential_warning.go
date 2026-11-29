package domain

import (
	"slices"

	"github.com/donvargax/itos-container/internal/engine/readiness/port"
)

func credentialWarnings(tables [2][]port.CredentialMount, boundaries [2]credentialProjection, statePaths []string, sources []credentialWalk) port.CredentialWarnings {
	sourceMounts := map[int]bool{}
	for _, source := range sources {
		for _, pin := range source.pins {
			if pin.mapped {
				sourceMounts[pin.descriptor.MountID] = true
			}
		}
	}
	seen := map[port.CredentialWarning]bool{}
	var warnings []port.CredentialWarning
	for i, rows := range tables {
		if !boundaries[i].ok {
			continue
		}
		protected := append([]string{boundaries[i].checkout.visible}, statePaths...)
		for _, row := range rows {
			if !credentialFilesystemNeedsWarning(row.Filesystem) || !sourceMounts[row.ID] && !credentialMountTouches(row.Point, protected) {
				continue
			}
			warning := credentialWarning(row)
			if !seen[warning] {
				seen[warning] = true
				warnings = append(warnings, warning)
			}
		}
	}
	slices.SortFunc(warnings, port.CompareCredentialWarnings)
	var list port.CredentialWarnings
	list.Used = copy(list.Entries[:], warnings)
	list.Omitted = len(warnings) - list.Used
	return list
}

func credentialMountTouches(point string, protected []string) bool {
	for _, path := range protected {
		if credentialDescendant(path, point) || credentialDescendant(point, path) {
			return true
		}
	}
	return false
}

func credentialWarning(row port.CredentialMount) port.CredentialWarning {
	path, fs := row.Point, row.Filesystem
	switch {
	case !port.PrintableCredentialWarningPath(path):
		path = "(unprintable)"
	case len(path) > port.MaxCredentialWarningPath:
		path = "(too long)"
	}
	if !port.PrintableCredentialFilesystem(fs) {
		fs = "(unprintable)"
	}
	return port.CredentialWarning{Rule: port.FilesystemWarningRule, Path: path, Filesystem: fs}
}

// Only these filesystems have been reviewed for backing-alias exclusion.
func credentialFilesystemNeedsWarning(filesystem string) bool {
	return filesystem != "ext4" && filesystem != "btrfs" && filesystem != "xfs"
}
