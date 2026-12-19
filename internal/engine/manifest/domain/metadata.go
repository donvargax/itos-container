package domain

import (
	"strconv"

	"github.com/donvargax/itos-container/internal/engine/manifest/port"
)

// WithMetadata validates supplied inspection data without merging effective
// settings. A failed file inspection never starts label validation.
func WithMetadata(result port.Result, label port.Label, parser port.Parser) port.Result {
	if result.Effective == nil || len(result.Issues) != 0 {
		return result
	}
	result.Metadata = port.Metadata{Checked: true, Present: &label.Present}
	if !label.Present {
		return result
	}
	// Reject before copying caller-supplied text into parser-owned bytes.
	if len(label.Text) > port.MaxBytes {
		result.Issues = []port.Issue{{Kind: port.MetadataFailure}}
		result.Effective = nil
		return result
	}
	value, issues := parser.Parse([]byte(label.Text), true)
	if len(issues) == 0 {
		if value.Kind != port.Array {
			issues = []port.Issue{{Kind: port.MetadataFailure}}
		} else {
			for i, entry := range value.Elements {
				issues = append(issues, metadataEntry(entry, []string{strconv.Itoa(i)})...)
			}
		}
	}
	for i := range issues {
		issues[i].Kind = port.MetadataFailure
	}
	sortIssues(issues)
	result.Issues = issues
	if len(issues) != 0 {
		result.Effective = nil
	}
	return result
}

// metadataEntry accepts an entry of any keys: the merged configuration the approval binds
// already holds what the label contributes.
func metadataEntry(value port.Value, path []string) []port.Issue {
	if value.Kind != port.Object {
		return []port.Issue{{Kind: port.MetadataFailure, Path: path}}
	}
	return nil
}
