package features

// slice-106's real-engine rows (egress.feature, ID-EGRESS-28 to 30): the real pinned devcontainer CLI
// and the host's Docker, in the CI engine tier. A row approves an open policy through the product at
// a terminal that answers yes, then runs a probe in the workload. The "allowed host" is a throwaway
// server container publishing 443 (and, for the refusal rows, 80 and 8443) on the default bridge's
// gateway address: a container on the default bridge is not reachable from a user-defined network,
// but a port published on its gateway is. A port that cannot be bound fails the step in its setup,
// naming the port; that is neither red evidence nor a pass.

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/cucumber/godog"
)

// slice106Source is the one program both sides use: "serve" is the server, the rest are the
// workload's probe. It is compiled by the harness and runs only as explicit argv.
const slice106Source = `package main

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"strings"
	"time"
)

func serve(ports []string) {
	key, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	template := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "slice-106"}, NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}, IPAddresses: []net.IP{net.IPv4(127, 0, 0, 1)}}
	der, _ := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	cert := tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
	for _, port := range ports {
		listener, err := net.Listen("tcp", ":"+port)
		if err != nil {
			fmt.Println("listen-failed:" + port)
			os.Exit(1)
		}
		go func(port string, listener net.Listener) {
			for {
				conn, err := listener.Accept()
				if err != nil {
					return
				}
				fmt.Println("conn:" + port)
				if port != "443" {
					_ = conn.Close()
					continue
				}
				go func() {
					tlsConn := tls.Server(conn, &tls.Config{Certificates: []tls.Certificate{cert}})
					defer tlsConn.Close()
					reader := bufio.NewReader(tlsConn)
					if _, err := http.ReadRequest(reader); err != nil {
						return
					}
					_, _ = io.WriteString(tlsConn, "HTTP/1.1 200 OK\r\nContent-Length: 14\r\nConnection: close\r\n\r\nopen-egress-ok")
				}()
			}
		}(port, listener)
	}
	fmt.Println("ready")
	select {}
}

func main() {
	if len(os.Args) < 2 {
		os.Exit(99)
	}
	switch os.Args[1] {
	case "serve":
		serve(os.Args[2:])
	case "https":
		client := &http.Client{Timeout: 10 * time.Second, Transport: &http.Transport{Proxy: http.ProxyFromEnvironment, TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}}
		response, err := client.Get("https://" + os.Args[2] + "/")
		if err != nil {
			fmt.Println("error:" + strings.ReplaceAll(err.Error(), "\n", " "))
			return
		}
		body, _ := io.ReadAll(response.Body)
		fmt.Println("body:" + string(body))
	case "connect":
		proxy := strings.TrimPrefix(os.Getenv("HTTPS_PROXY"), "http://")
		conn, err := net.DialTimeout("tcp", proxy, 5*time.Second)
		if err != nil {
			fmt.Println("error:proxy " + err.Error())
			return
		}
		_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
		_, _ = io.WriteString(conn, "CONNECT "+os.Args[2]+" HTTP/1.1\r\nHost: "+os.Args[2]+"\r\n\r\n")
		line, err := bufio.NewReader(conn).ReadString('\n')
		if err != nil && line == "" {
			fmt.Println("status:closed")
			return
		}
		fmt.Println("status:" + strings.TrimSpace(line))
	case "raw":
		// each argument is name|head: the head's request line goes to the proxy as written, then
		// the empty line; a line ending in <eof> goes without it and the sending side is closed
		proxy := strings.TrimPrefix(os.Getenv("HTTPS_PROXY"), "http://")
		for _, arg := range os.Args[2:] {
			name, line, _ := strings.Cut(arg, "|")
			conn, err := net.DialTimeout("tcp", proxy, 5*time.Second)
			if err != nil {
				fmt.Println("raw:" + name + ":proxy " + err.Error())
				continue
			}
			_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
			if bare, partial := strings.CutSuffix(line, "<eof>"); partial {
				_, _ = io.WriteString(conn, bare+"\r\n")
				_ = conn.(*net.TCPConn).CloseWrite()
			} else {
				_, _ = io.WriteString(conn, line+"\r\n\r\n")
			}
			answer, _ := bufio.NewReader(conn).ReadString('\n')
			_ = conn.Close()
			fields := strings.Fields(answer)
			if len(fields) < 2 {
				fmt.Println("raw:" + name + ":closed")
				continue
			}
			fmt.Println("raw:" + name + ":" + fields[1])
		}
	case "gateway":
		// the host's address on the workload's own network: the first address of the subnet its
		// connected route names, which holds no gateway of its own on an internal network
		data, _ := os.ReadFile("/proc/net/route")
		address := ""
		for _, line := range strings.Split(string(data), "\n")[1:] {
			fields := strings.Fields(line)
			if len(fields) < 8 || fields[2] != "00000000" || fields[7] == "00000000" {
				continue
			}
			var d [4]byte
			for i := 0; i < 4; i++ {
				fmt.Sscanf(fields[1][(3-i)*2:(3-i)*2+2], "%x", &d[i]) // the route file writes the address little-endian
			}
			address = net.IPv4(d[0], d[1], d[2], d[3]+1).String()
		}
		if address == "" {
			fmt.Println("gateway:noroute")
			return
		}
		conn, err := net.DialTimeout("tcp", address+":"+os.Args[2], 5*time.Second)
		if err != nil {
			fmt.Println("gateway:failed")
			return
		}
		_ = conn.Close()
		fmt.Println("gateway:connected")
	case "direct":
		conn, err := net.DialTimeout("tcp", os.Args[2], 5*time.Second)
		if err != nil {
			fmt.Println("direct:failed")
			return
		}
		_ = conn.Close()
		fmt.Println("direct:connected")
	}
}
`

// slice106Host is the engine's inspection of the workload's container and its network.
type slice106Host struct {
	HostConfig struct {
		ReadonlyRootfs bool
		CapDrop        []string
		SecurityOpt    []string
		NetworkMode    string
		PidsLimit      *int64
	}
	NetworkSettings struct {
		Networks map[string]struct{ NetworkID string }
	}
}

type slice106Real struct {
	server   string // the server container's ID
	gateway  string
	ports    []string
	workload slice106Host
	internal struct {
		Internal bool
		Labels   map[string]string
	}
	port string // the port the row's attempt named
	// service is a listener of the test process on every address, which a workload can reach only
	// through its network's own host address; seen counts the connections it took.
	service net.Listener
	seen    atomic.Int32
	// labeled is how many containers carried the run's label when the workload was inspected, and
	// proxies the labels of those carrying the proxy label then.
	labeled int
	proxies []map[string]string
	heads   []slice106Head
}

func (w *world) slice106Real() *slice106Real {
	if w.slice106().real == nil {
		w.slice106().real = &slice106Real{}
	}
	return w.slice106().real
}

func (w *world) slice106EngineSteps(sc *godog.ScenarioContext) {
	sc.Step(`^an engine approval checkout on the native engine requesting open at policy version "([^"]*)"$`, func(version string) error {
		if err := w.devcontainerEngineCheckout(); err != nil {
			return err
		}
		policy := "version: " + version + "\nmanifest: .devcontainer/devcontainer.json\nnetwork:\n  mode: open\n"
		return os.WriteFile(filepath.Join(w.doctor.checkout, "itos-container.yaml"), []byte(policy), 0o600)
	})
	sc.Step(`^an HTTPS server container publishing ports? ([0-9, and]+) on the default bridge's gateway address$`, func(list string) error {
		return w.slice106Server(strings.Fields(strings.NewReplacer(",", " ", "and", " ").Replace(list)))
	})
	sc.Step(`^a service on the host listening on every address$`, w.slice106HostService)
	sc.Step(`^the product runs the open egress probe through the devcontainer CLI for (.+)$`, w.slice106Attempt)
	w.slice106HeadSteps(sc)
	sc.Step(`^the product runs the open isolation probe through the devcontainer CLI$`, func() error {
		return w.slice106Probe(slice98Script)
	})
	sc.Step(`^the probe's HTTPS request through the proxy answers with the server's body$`, func() error {
		if !slice98Lines(w.stdout)["body:open-egress-ok"] {
			return fmt.Errorf("the probe's report lacks the line \"body:open-egress-ok\"\n%s", w.report())
		}
		return nil
	})
	sc.Step(`^the engine inspects the container as joined to one internal network of the run and no other$`, func() error {
		r := w.slice106Real()
		if len(r.workload.NetworkSettings.Networks) != 1 || !r.internal.Internal || r.internal.Labels[slice106Key] == "" {
			return fmt.Errorf("the workload is joined to %d networks, the last internal %v with labels %v; want one internal network of the run", len(r.workload.NetworkSettings.Networks), r.internal.Internal, r.internal.Labels)
		}
		return nil
	})
	sc.Step(`^the one container carrying the run's label is the workload, and the proxy carries only the proxy label$`, func() error {
		r := w.slice106Real()
		if r.labeled != 1 {
			return fmt.Errorf("%d containers carried the run's label, want the workload alone; the devcontainer CLI takes any of them for its container", r.labeled)
		}
		if len(r.proxies) != 1 {
			return fmt.Errorf("%d containers carried the proxy label, want one", len(r.proxies))
		}
		if _, ok := r.proxies[0][slice106Key]; ok {
			return fmt.Errorf("the proxy container carries the run's label too: %v", r.proxies[0])
		}
		return nil
	})
	sc.Step(`^the engine inspects the workload's container with ReadonlyRootfs, CapDrop ALL, no-new-privileges and a PidsLimit of 4096$`, func() error {
		h := w.slice106Real().workload.HostConfig
		okCap := len(h.CapDrop) == 1 && strings.EqualFold(h.CapDrop[0], "ALL")
		okOpt := false
		for _, o := range h.SecurityOpt {
			okOpt = okOpt || strings.HasPrefix(o, "no-new-privileges")
		}
		if !h.ReadonlyRootfs || !okCap || !okOpt || h.PidsLimit == nil || *h.PidsLimit != 4096 {
			return fmt.Errorf("the container's host config is %+v", h)
		}
		return nil
	})
	sc.Step(`^the probe reports (the proxy's refusal and no connection to the server|a failed connection and no connection to the server|a failed connection to the network's host address and no connection to the service|a failed connection)$`, w.slice106Report)
	sc.Step(`^the product returns zero and no container, no network carries the run's label$`, func() error {
		if err := w.exitsWith(0); err != nil {
			return err
		}
		return w.slice106NothingLeft()
	})
}

// slice106Server starts the throwaway server, published on each port of the default bridge's gateway.
func (w *world) slice106Server(ports []string) error {
	r := w.slice106Real()
	var bridge struct {
		IPAM struct{ Config []struct{ Gateway string } }
	}
	if err := w.doctor.real.read("/networks/bridge", &bridge, 200); err != nil || len(bridge.IPAM.Config) == 0 || bridge.IPAM.Config[0].Gateway == "" {
		return fmt.Errorf("the default bridge's gateway: %v", err)
	}
	r.gateway, r.ports = bridge.IPAM.Config[0].Gateway, ports
	dir, err := os.MkdirTemp("", "itos-container-s106-")
	if err != nil {
		return err
	}
	w.doctor.cleanup = append(w.doctor.cleanup, func() { _ = os.RemoveAll(dir) })
	if err := os.Chmod(dir, 0o755); err != nil {
		return err
	}
	if err := recoveryBuildHelper(w.root, filepath.Join(dir, "probe"), slice106Source); err != nil {
		return err
	}
	bindings := map[string]any{}
	exposed := map[string]any{}
	for _, port := range ports {
		bindings[port+"/tcp"] = []map[string]string{{"HostIp": r.gateway, "HostPort": port}}
		exposed[port+"/tcp"] = map[string]any{}
	}
	body, _ := json.Marshal(map[string]any{"Image": w.doctor.imageID, "Cmd": append([]string{"/srv/probe", "serve"}, ports...), "ExposedPorts": exposed, "HostConfig": map[string]any{"Binds": []string{dir + ":/srv:ro"}, "PortBindings": bindings}})
	var created struct {
		ID string `json:"Id"`
	}
	if err := w.slice111Engine("POST", "/containers/create", body, 201, &created); err != nil {
		return fmt.Errorf("creating the server container: %w", err)
	}
	r.server = created.ID
	w.doctor.cleanup = append(w.doctor.cleanup, func() { _, _ = w.slice98Call("DELETE", "/containers/"+created.ID+"?force=1") })
	if err := w.slice111Engine("POST", "/containers/"+created.ID+"/start", nil, 204, nil); err != nil {
		return fmt.Errorf("starting the server container, which publishes %s on %s (is a port already bound?): %w", strings.Join(ports, ", "), r.gateway, err)
	}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		if slice98Lines(w.slice106Logs())["ready"] {
			return nil
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("the server container never reported ready\n%s", w.slice106Logs())
}

// slice106Logs is the server's standard output, its multiplexed frames joined; empty when it cannot be read.
func (w *world) slice106Logs() string {
	out, _ := w.slice106LogsRead()
	return out
}

// slice106LogsRead is the same, and an error for a log that could not be fetched or read to its end.
func (w *world) slice106LogsRead() (string, error) {
	response, err := w.doctor.real.client.Get("http://engine/containers/" + w.slice106Real().server + "/logs?stdout=1&stderr=1")
	if err != nil {
		return "", err
	}
	defer func() { _ = response.Body.Close() }()
	if response.StatusCode != 200 {
		return "", fmt.Errorf("the engine answered %d", response.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return "", err
	}
	var out strings.Builder
	for len(data) >= 8 {
		size := int(binary.BigEndian.Uint32(data[4:8]))
		data = data[8:]
		if size > len(data) {
			out.Write(data)
			return out.String(), fmt.Errorf("the log ends inside a frame")
		}
		out.Write(data[:size])
		data = data[size:]
	}
	if len(data) != 0 {
		return out.String(), fmt.Errorf("the log ends inside a frame header")
	}
	return out.String(), nil
}

// slice106Attempt names what the probe tries, as the row words it.
func (w *world) slice106Attempt(attempt string) error {
	r := w.slice106Real()
	address := func(port string) string { r.port = port; return r.gateway + ":" + port }
	var args string
	switch {
	case attempt == "that server's address and port 443":
		args = "https " + address("443")
	case strings.HasPrefix(attempt, "the server's address and port ") && strings.HasSuffix(attempt, " through the proxy"):
		args = "connect " + address(strings.TrimSuffix(strings.TrimPrefix(attempt, "the server's address and port "), " through the proxy"))
	case attempt == "the server's address and port 443 without the proxy":
		args = "direct " + address("443")
	case attempt == "the workload's network gateway and that service's port":
		_, port, _ := net.SplitHostPort(r.service.Addr().String())
		args = "gateway " + port
	case attempt == "a host name no resolver answers, through the proxy":
		args = "https no-such-host.invalid:443"
	default:
		return fmt.Errorf("unknown attempt %q", attempt)
	}
	return w.slice106Probe("while [ ! -e go ]; do sleep 0.1; done\n./slice-106-probe " + args)
}

// slice106Probe approves the open policy through the product, runs the script in the workload, reads the
// workload's container and its network from outside while it waits for the file "go", then releases it.
func (w *world) slice106Probe(script string) error {
	if err := w.installNativeProbe("slice-106-probe", func(path string) error { return recoveryBuildHelper(w.root, path, slice106Source) }); err != nil {
		return err
	}
	if err := w.slice98Approved(); err != nil {
		return err
	}
	if w.exit != 0 {
		return fmt.Errorf("the person's approval of the open policy failed\n%s", w.report())
	}
	p, err := w.slice98Start("run", "--", "sh", "-c", script)
	if err != nil {
		return err
	}
	deadline := time.Now().Add(90 * time.Second)
	r := w.slice106Real()
	for {
		select {
		case <-p.done:
			w.slice98Finish(p)
			return fmt.Errorf("the run ended before its container could be inspected\n%s", w.report())
		default:
		}
		ids, err := w.slice98Labeled()
		if err != nil {
			p.cancel()
			return err
		}
		found := false
		for _, id := range ids {
			var host slice106Host
			if err := w.doctor.real.read("/containers/"+id+"/json", &host, 200); err != nil {
				continue
			}
			if len(host.NetworkSettings.Networks) != 1 {
				continue // the proxy container is on two networks; the workload is on one
			}
			r.workload, found = host, true
			for _, n := range host.NetworkSettings.Networks {
				if err := w.doctor.real.read("/networks/"+n.NetworkID, &r.internal, 200); err != nil {
					p.cancel()
					return err
				}
			}
		}
		if found {
			r.labeled = len(ids)
			filters := url.QueryEscape(`{"label":["` + slice106ProxyKey + `"]}`)
			var list []struct{ Labels map[string]string }
			if err := w.doctor.real.read("/containers/json?all=1&filters="+filters, &list, 200); err != nil {
				p.cancel()
				return err
			}
			for _, c := range list {
				r.proxies = append(r.proxies, c.Labels)
			}
			break
		}
		if time.Now().After(deadline) {
			p.cancel()
			return fmt.Errorf("no workload container joined to one network carried the run's label within 90 seconds; %d labeled containers", len(ids))
		}
		time.Sleep(500 * time.Millisecond)
	}
	if err := os.WriteFile(filepath.Join(w.doctor.checkout, "go"), nil, 0o600); err != nil {
		p.cancel()
		return err
	}
	w.slice98Finish(p)
	return nil
}

func (w *world) slice106Report(what string) error {
	lines := slice98Lines(w.stdout)
	r := w.slice106Real()
	switch what {
	case "the proxy's refusal and no connection to the server":
		var status string
		for line := range lines {
			if strings.HasPrefix(line, "status:") {
				status = line
			}
		}
		if status == "" || strings.HasPrefix(status, "status:HTTP/1.1 2") || strings.HasPrefix(status, "status:HTTP/1.0 2") {
			return fmt.Errorf("the probe saw %q, not a refusal\n%s", status, w.report())
		}
	case "a failed connection to the network's host address and no connection to the service":
		if !lines["gateway:failed"] {
			return fmt.Errorf("the probe's report lacks the line \"gateway:failed\"\n%s", w.report())
		}
		if n := r.seen.Load(); n != 0 {
			return fmt.Errorf("the host service took %d connections from the workload", n)
		}
		return nil
	case "a failed connection and no connection to the server":
		if !lines["direct:failed"] {
			return fmt.Errorf("the probe's report lacks the line \"direct:failed\"\n%s", w.report())
		}
	default:
		failed := false
		for line := range lines {
			failed = failed || strings.HasPrefix(line, "error:")
		}
		if !failed {
			return fmt.Errorf("the probe's report holds no \"error:\" line\n%s", w.report())
		}
		return nil
	}
	if slice98Lines(w.slice106Logs())["conn:"+r.port] {
		return fmt.Errorf("the server saw a connection on port %s\n%s", r.port, w.slice106Logs())
	}
	return nil
}

// slice106NothingLeft is no container and no network carrying the run label's key.
func (w *world) slice106NothingLeft() error {
	ids, err := w.slice98Labeled()
	if err != nil {
		return err
	}
	if len(ids) != 0 {
		return fmt.Errorf("the containers %v still carry the run's label", ids)
	}
	for _, key := range []string{slice106Key, slice106ProxyKey} {
		filters := url.QueryEscape(`{"label":["` + key + `"]}`)
		var containers []struct{ ID string }
		if err := w.doctor.real.read("/containers/json?all=1&filters="+filters, &containers, 200); err != nil {
			return err
		}
		if len(containers) != 0 {
			return fmt.Errorf("%d containers still carry the label %s", len(containers), key)
		}
		var networks []struct{ ID string }
		if err := w.doctor.real.read("/networks?filters="+filters, &networks, 200); err != nil {
			return err
		}
		if len(networks) != 0 {
			return fmt.Errorf("%d networks still carry the label %s", len(networks), key)
		}
	}
	return nil
}

// slice106HostService listens on every address of the host and counts what connects, after a control
// connection from the host itself shows it answers.
func (w *world) slice106HostService() error {
	r := w.slice106Real()
	listener, err := net.Listen("tcp4", "0.0.0.0:0")
	if err != nil {
		return err
	}
	r.service = listener
	w.doctor.cleanup = append(w.doctor.cleanup, func() { _ = listener.Close() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			r.seen.Add(1)
			_ = conn.Close()
		}
	}()
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	control, err := net.DialTimeout("tcp", "127.0.0.1:"+port, 5*time.Second)
	if err != nil {
		return fmt.Errorf("the host service does not answer the host itself: %w", err)
	}
	_ = control.Close()
	deadline := time.Now().Add(5 * time.Second)
	for r.seen.Load() == 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	r.seen.Store(0)
	return nil
}
