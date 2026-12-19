package features

import (
	"net/http"
)

type anchorOracleTransport func(*http.Request) (*http.Response, error)

func (f anchorOracleTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
