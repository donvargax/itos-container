package tcp

import (
	"context"
	"io"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/donvargax/itos-container/internal/engine/egress/port"
	"github.com/donvargax/itos-container/internal/engine/egress/port/porttest"
)

// recordingDial sends every dial to one listener and keeps the addresses it was asked for.
type recordingDial struct {
	mu        sync.Mutex
	addresses []string
	to        string
}

func (r *recordingDial) dial(ctx context.Context, _ *net.Dialer, address string) (*net.TCPConn, error) {
	r.mu.Lock()
	r.addresses = append(r.addresses, address)
	r.mu.Unlock()
	return dial4(ctx, &net.Dialer{}, r.to)
}

func (r *recordingDial) asked() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.addresses...)
}

// echoServer answers each connection with what it reads, upper-cased by a prefix so a loop is no echo.
func echoServer(t *testing.T) string {
	t.Helper()
	l, err := listen4("127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer func() { _ = c.Close() }()
				buf := make([]byte, 5)
				if _, err := io.ReadFull(c, buf); err == nil {
					_, _ = c.Write(append([]byte("echo:"), buf...))
				}
			}()
		}
	}()
	return l.Addr().String()
}

func TestOpenForwardsAnyHostOnPort443WithNoHello(t *testing.T) {
	for _, c := range []struct{ name, target, dialed string }{
		{"a host name, dialed as an absolute name", "api.example.com", "api.example.com.:443"},
		{"an absolute name, whose root dot is not doubled", "api.example.com.", "api.example.com.:443"},
		{"a private IPv4 address", "10.0.0.5", "10.0.0.5:443"},
		{"a loopback IPv4 address", "127.0.0.1", "127.0.0.1:443"},
		{"an IPv6 address", "[::1]", "[::1]:443"},
		{"localhost", "localhost", "localhost.:443"},
	} {
		t.Run(c.name, func(t *testing.T) {
			dials := &recordingDial{to: echoServer(t)}
			h := startOpen(t, withDial(dials.dial))
			conn := h.dialClient()
			// what follows the head is not a TLS hello: an open run does not look at it, and it must arrive
			if _, err := conn.Write(append(connectHead(c.target), "ping!"...)); err != nil {
				t.Fatal(err)
			}
			readEstablished(t, conn)
			got := make([]byte, len("echo:ping!"))
			_ = conn.SetReadDeadline(time.Now().Add(testWait))
			if _, err := io.ReadFull(conn, got); err != nil || string(got) != "echo:ping!" {
				t.Fatalf("read %q, %v; want the bytes sent after the head to reach the upstream", got, err)
			}
			if asked := dials.asked(); len(asked) != 1 || asked[0] != c.dialed {
				t.Errorf("dialed %q; want %q", asked, c.dialed)
			}
		})
	}
}

func TestOpenRefusesWhatIsNot443AndNeverDials(t *testing.T) {
	for _, c := range []struct {
		name  string
		input string
		field [3]string
		why   port.Reason
	}{
		{"port 80", "CONNECT api.example.com:80 HTTP/1.1\r\n\r\n", [3]string{"CONNECT", "api.example.com", "80"}, port.Port},
		{"port 22 on an address", "CONNECT 10.0.0.5:22 HTTP/1.1\r\n\r\n", [3]string{"CONNECT", "10.0.0.5", "22"}, port.Port},
		{"a method other than CONNECT", "GET http://api.example.com:443/ HTTP/1.1\r\n\r\n", [3]string{"GET", "", ""}, port.NotConnect},
		{"no port", "CONNECT api.example.com HTTP/1.1\r\n\r\n", [3]string{"CONNECT", "", ""}, port.Malformed},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := startOpen(t)
			conn := h.dialClient()
			_, _ = conn.Write([]byte(c.input))
			answer, _ := readUntilClosed(t, conn)
			if string(answer) != want403 {
				t.Fatalf("answer = %q; want exactly the 403", answer)
			}
			records := h.records(2)
			wantRecord(t, records[1], 2, port.Refused, c.why, c.field[0], c.field[1], c.field[2])
			if h.dials.Load() != 0 {
				t.Errorf("a refused head dialed %d times", h.dials.Load())
			}
		})
	}
}

func TestOpenAnswers502WhenTheUpstreamCannotBeReached(t *testing.T) {
	refuse := func(context.Context, *net.Dialer, string) (*net.TCPConn, error) {
		return nil, &net.OpError{Op: "dial", Err: io.ErrClosedPipe}
	}
	h := startOpen(t, withDial(refuse))
	conn := h.dialClient()
	_, _ = conn.Write(connectHead("api.example.com"))
	answer, _ := readUntilClosed(t, conn)
	if want := "HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\nConnection: close\r\n\r\n"; string(answer) != want {
		t.Fatalf("answer = %q; want the 502", answer)
	}
	records := h.records(2)
	if records[1].Event != port.UpstreamFailed || records[1].Reason != port.Connect {
		t.Errorf("record = %+v; want upstream-failed connect", records[1])
	}
}

func TestOpenDialClassification(t *testing.T) {
	for _, c := range []struct {
		name   string
		answer dnsAnswer
		host   string
		event  port.Event
		reason port.Reason
	}{
		{"no such host", func(uint16) (uint16, []net.IP) { return 3, nil }, "gone.example", port.UpstreamFailed, port.DNS},
		{"an address that refuses the dial", nil, "127.0.0.1", port.UpstreamFailed, port.Connect},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := loopback()
			s.dialWait = time.Second
			if c.answer != nil {
				s.resolver = fakeDNS(t, c.answer)
			}
			s.dial = func(ctx context.Context, d *net.Dialer, address string) (*net.TCPConn, error) {
				if c.answer == nil {
					return nil, &net.OpError{Op: "dial", Err: io.ErrClosedPipe}
				}
				return dial4(ctx, d, address)
			}
			conn, event, reason := newWith(porttest.NewLog(), s).connectOpen(context.Background(), c.host)
			if conn != nil || event != c.event || reason != c.reason {
				t.Errorf("connectOpen = %v %s %s; want nil %s %s", conn, event, reason, c.event, c.reason)
			}
		})
	}
}

func TestServeTakesOpenAsTheOnlyArgumentOfTheOpenMode(t *testing.T) {
	for _, names := range [][]string{{port.OpenMode, "listed.example"}, {"listed.example", port.OpenMode}, {}} {
		s := loopback()
		if err := serveWithin(t, newWith(porttest.NewLog(), s), names); err != port.ListInvalid {
			t.Errorf("Serve(%q) = %v; want %v", names, err, port.ListInvalid)
		}
	}
}

func TestOpenRecordsAnUpstreamThatTakesNoBytes(t *testing.T) {
	closed := func(ctx context.Context, d *net.Dialer, address string) (*net.TCPConn, error) {
		conn, err := dial4(ctx, d, echoServer(t))
		if err == nil {
			_ = conn.Close() // connected, then gone: the bytes after the head cannot be written
		}
		return conn, err
	}
	h := startOpen(t, withDial(closed))
	conn := h.dialClient()
	_, _ = conn.Write(append(connectHead("api.example.com"), "ping!"...))
	records := h.records(2)
	if records[1].Event != port.UpstreamFailed || records[1].Reason != port.Connect || records[1].Target != "api.example.com" {
		t.Errorf("record = %+v; want upstream-failed connect for the target", records[1])
	}
}
