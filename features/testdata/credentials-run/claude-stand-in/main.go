// A trusted stand-in for headless Claude Code, used by the native credential
// run scenarios. It authenticates one request with the token the wrapper
// exports, sends it through the run's proxy to the plan's endpoint, and never
// prints or stores the token.
package main

import (
	"bufio"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type plan struct {
	URL, Certificate, Nonce string
}

func main() {
	if len(os.Args) != 3 || os.Args[1] != "-p" || os.Args[2] == "" {
		os.Exit(2)
	}
	data, err := os.ReadFile("/workspace/claude-stand-in.json")
	var p plan
	if err != nil || json.Unmarshal(data, &p) != nil || p.URL == "" || p.Certificate == "" || p.Nonce == "" {
		os.Exit(2)
	}
	token := os.Getenv("CLAUDE_CODE_OAUTH_TOKEN")
	switch {
	case token == "":
		os.Exit(3)
	case strings.ContainsAny(token, "\r\n"):
		os.Exit(4)
	}
	proxy, err := url.Parse(os.Getenv("HTTPS_PROXY"))
	if err != nil || proxy.Host == "" {
		os.Exit(5)
	}
	input := bufio.NewScanner(os.Stdin)
	if !input.Scan() || input.Text() != "network-ready" {
		os.Exit(2)
	}
	status, reply, err := request(p, token, proxy)
	if err != nil || status != http.StatusOK {
		os.Exit(9)
	}
	out := json.NewEncoder(os.Stdout)
	first := map[string]any{"nonce": p.Nonce, "phase": "first", "status": status, "reply": reply, "proxy": proxy.Host}
	if out.Encode(first) != nil {
		os.Exit(2)
	}
	for input.Scan() {
		code, ok := strings.CutPrefix(input.Text(), "exit ")
		n, err := strconv.Atoi(code)
		if !ok || err != nil || n < 0 || n > 255 || out.Encode(map[string]any{"nonce": p.Nonce, "phase": "final"}) != nil {
			os.Exit(2)
		}
		os.Exit(n)
	}
	os.Exit(2)
}

func request(p plan, token string, proxy *url.URL) (int, string, error) {
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM([]byte(p.Certificate)) {
		return 0, "", fmt.Errorf("plan certificate is not PEM")
	}
	client := &http.Client{Timeout: 20 * time.Second, Transport: &http.Transport{
		Proxy:             http.ProxyURL(proxy),
		TLSClientConfig:   &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: roots},
		DisableKeepAlives: true,
	}}
	req, err := http.NewRequest(http.MethodPost, p.URL, nil)
	if err != nil {
		return 0, "", err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := client.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4096))
	return resp.StatusCode, string(body), err
}
