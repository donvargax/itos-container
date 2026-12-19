package features

import (
	"io"
	"net/http"
	"strings"
	"testing"
)

func anchorDiagnosticReason(message string) string {
	switch {
	case message == "":
		return "none"
	case message == offlineCreateExpired:
		return "create-allowance-expired"
	case strings.Contains(message, "is in use"):
		return "in-use"
	case strings.Contains(message, "device or resource busy"):
		return "busy"
	case strings.Contains(message, "context deadline exceeded"):
		return "deadline"
	case strings.Contains(message, "context canceled"):
		return "cancelled"
	case message == "recorder refused unsafe request":
		return "recorder-refusal"
	case message == "recorder injected removal fault":
		return "injected-removal-fault"
	default:
		return "unclassified"
	}
}

func TestAnchorCleanupConflictDiagnostics(t *testing.T) {
	for _, tc := range []struct{ message, reason string }{
		{"volume private-volume is in use - [private-container]", "in-use"},
		{"remove private-path: device or resource busy", "busy"},
		{"private unrecognized engine response", "unclassified"},
	} {
		t.Run(tc.reason, func(t *testing.T) {
			deletes := 0
			v := &anchorVolume{name: "private-volume", labels: map[string]any{}, options: map[string]any{}}
			client := &http.Client{Transport: anchorOracleTransport(func(r *http.Request) (*http.Response, error) {
				status, body := 200, `{"Name":"private-volume","Driver":"local","Scope":"local","CreatedAt":"now","Labels":{},"Options":{}}`
				if r.Method == "DELETE" {
					deletes++
					status, body = 409, string(approvalJSON(map[string]any{"message": tc.message}))
				}
				return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}, nil
			})}
			w := &world{doctor: &doctorWorld{real: &doctorReal{client: client}}}
			a := &offlineAPI{w: w, volumes: map[string]*anchorVolume{v.name: v}}
			err := a.cleanupAnchorVolumes(t.Context())
			if err == nil || !strings.Contains(err.Error(), "HTTP 409 reason="+tc.reason) || strings.Contains(err.Error(), "private") {
				t.Fatalf("cleanup lost its safe conflict reason: %v", err)
			}
			if deletes != 1 || len(a.requests) != 0 {
				t.Fatalf("diagnosis retried cleanup or added product evidence: deletes=%d requests=%d", deletes, len(a.requests))
			}
		})
	}
}
