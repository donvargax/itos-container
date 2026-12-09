package canonical

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"

	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
)

// feature is one feature set the CLI resolved. digest is the content the entry
// binds and is null where the CLI reports none; path and resolved are a local
// feature folder as the CLI named it and with its links resolved.
type feature struct {
	ID       string  `json:"id"`
	Type     string  `json:"type"`
	Digest   *string `json:"digest"`
	Path     *string `json:"path"`
	Resolved *string `json:"resolved"`
}

// devcontainer is the member slice-97 adds: the merged configuration with every
// number as its literal text, one entry per feature set, and the lock file's digest.
type devcontainer struct {
	Configuration json.RawMessage `json:"configuration"`
	Features      []feature       `json:"features"`
	Lock          *string         `json:"lock"`
}

// member is the candidate's devcontainer member, or none when no CLI was read.
func member(read *readiness.Devcontainer) *devcontainer {
	if read == nil {
		return nil
	}
	features := make([]feature, 0, len(read.Features))
	for _, f := range read.Features {
		features = append(features, feature{ID: f.ID, Type: f.Type, Digest: f.Digest, Path: f.Path, Resolved: f.Resolved})
	}
	return &devcontainer{Configuration: json.RawMessage(read.Configuration), Features: features, Lock: read.Lock}
}

// validDevcontainer accepts a record's member only in the shape the product writes.
func validDevcontainer(d *devcontainer) bool {
	if d == nil {
		return true
	}
	if !object(d.Configuration) || d.Features == nil || (d.Lock != nil && !sha(*d.Lock)) {
		return false
	}
	for i, f := range d.Features {
		if i > 0 && compareFeatures(d.Features[i-1], f) > 0 {
			return false
		}
		switch f.Type {
		case "oci":
			if f.Digest == nil || !sha(*f.Digest) || f.Path != nil || f.Resolved != nil {
				return false
			}
		case "file-path":
			if f.Digest == nil || !sha(*f.Digest) || !cleanAbsolute(f.Path) || !cleanAbsolute(f.Resolved) {
				return false
			}
		case "direct-tarball", "github-repo", "local-cache":
			if f.Digest != nil || f.Path != nil || f.Resolved != nil {
				return false
			}
		default:
			return false
		}
	}
	return true
}

// object is whether the text is a JSON object.
func object(raw json.RawMessage) bool {
	text := bytes.TrimSpace(raw)
	return len(text) > 1 && text[0] == '{' && json.Valid(text)
}

func cleanAbsolute(path *string) bool {
	return path != nil && filepath.IsAbs(*path) && filepath.Clean(*path) == *path
}

// compareFeatures is the canonical order: id, then type, then digest (null
// first), then path, all by bytes.
func compareFeatures(a, b feature) int {
	if c := strings.Compare(a.ID, b.ID); c != 0 {
		return c
	}
	if c := strings.Compare(a.Type, b.Type); c != 0 {
		return c
	}
	if c := compareOptional(a.Digest, b.Digest); c != 0 {
		return c
	}
	return compareOptional(a.Path, b.Path)
}

// compareOptional puts none before every text.
func compareOptional(a, b *string) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	}
	return strings.Compare(*a, *b)
}
