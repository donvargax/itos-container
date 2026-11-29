package codec

import (
	"encoding/json"
	"strconv"
	"unicode/utf8"

	manifest "github.com/donvargax/itos-container/internal/engine/manifest/port"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
)

type credentialWarning readiness.CredentialWarning

type credentialWarningFields struct {
	Entries []credentialWarning `json:"credential_warnings,omitempty"`
	Omitted int                 `json:"credential_warnings_omitted,omitempty"`
}

func warningFields(w readiness.CredentialWarnings) credentialWarningFields {
	fields := credentialWarningFields{Omitted: w.Omitted}
	for _, entry := range w.Values() {
		fields.Entries = append(fields.Entries, credentialWarning(entry))
	}
	return fields
}

func checkCredentialWarningFields(fields map[string]manifest.Value) (int, bool) {
	warnings, present := fields["credential_warnings"]
	omitted, hasOmitted := fields["credential_warnings_omitted"]
	if !present {
		return 0, !hasOmitted
	}
	if warnings.Kind != manifest.Array || len(warnings.Elements) == 0 || len(warnings.Elements) > readiness.MaxCredentialWarnings {
		return 0, false
	}
	for _, entry := range warnings.Elements {
		if entry.Kind != manifest.Object || len(entry.Fields) != 3 ||
			entry.Fields["rule"].Kind != manifest.String || entry.Fields["path"].Kind != manifest.String ||
			entry.Fields["filesystem"].Kind != manifest.String {
			return 0, false
		}
	}
	if !hasOmitted {
		return 1, true
	}
	count, err := strconv.Atoi(omitted.Text)
	if omitted.Kind != manifest.Number || len(warnings.Elements) != readiness.MaxCredentialWarnings ||
		err != nil || count < 1 || count > readiness.MaxCredentialWarningsOmitted || strconv.Itoa(count) != omitted.Text {
		return 0, false
	}
	return 2, true
}

func decodeCredentialWarnings(data []byte) (readiness.CredentialWarnings, bool) {
	var fields credentialWarningFields
	if !utf8.Valid(data) || json.Unmarshal(data, &fields) != nil {
		return readiness.CredentialWarnings{}, false
	}
	warnings := readiness.CredentialWarnings{Used: len(fields.Entries), Omitted: fields.Omitted}
	for i, entry := range fields.Entries {
		warnings.Entries[i] = readiness.CredentialWarning(entry)
	}
	return warnings, warnings.Valid()
}
