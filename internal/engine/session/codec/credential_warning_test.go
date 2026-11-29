package codec

import (
	"bytes"
	"strconv"
	"testing"

	manifest "github.com/donvargax/itos-container/internal/engine/manifest/port/porttest"
	readiness "github.com/donvargax/itos-container/internal/engine/readiness/port"
	"github.com/donvargax/itos-container/internal/engine/session/port"
	session "github.com/donvargax/itos-container/internal/engine/session/port/porttest"
)

func TestCredentialWarningDecodeAcceptsOneOmittedWarning(t *testing.T) {
	record := session.CredentialIntent(port.CredentialKinds{Claude: true})
	warnings := &record.CredentialWarnings
	warnings.Used = len(warnings.Entries)
	warnings.Omitted = 1
	for i := range warnings.Entries {
		warnings.Entries[i] = readiness.CredentialWarning{
			Rule: readiness.FilesystemWarningRule, Path: "/mount/" + strconv.Itoa(i), Filesystem: "overlay",
		}
	}
	parser := &manifest.Parser{}
	codec := JSON{Parser: parser}
	data := codec.Encode(record)
	parser.Value = credentialValue(t, data)
	if got, outcome := codec.Decode(data); outcome != "" || got != record {
		t.Fatalf("record with one omitted warning failed to round trip with outcome %q", outcome)
	}
}

func TestCredentialWarningDecodeRejectsInvalidUTF8(t *testing.T) {
	record := session.CredentialIntent(port.CredentialKinds{Claude: true})
	record.CredentialWarnings.Used = 1
	record.CredentialWarnings.Entries[0] = readiness.CredentialWarning{
		Rule: readiness.FilesystemWarningRule, Path: "/warning-path", Filesystem: "overlay",
	}
	parser := &manifest.Parser{}
	codec := JSON{Parser: parser}
	data := codec.Encode(record)
	parser.Value = credentialValue(t, data)
	if got, outcome := codec.Decode(data); outcome != "" || got != record {
		t.Fatalf("valid warning record failed to round trip with outcome %q", outcome)
	}

	// The shape has passed the parser. The codec must reject the original
	// bytes before JSON decoding can replace the invalid byte with U+FFFD.
	invalid := bytes.Replace(data, []byte("/warning-path"), []byte("/warning-\xffpath"), 1)
	if got, outcome := codec.Decode(invalid); outcome != port.Invalid || got != (port.Record{}) {
		t.Fatalf("invalid UTF-8 in warning path returned outcome %q, want %q", outcome, port.Invalid)
	}
}
