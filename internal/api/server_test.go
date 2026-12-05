package api

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"math/big"
	"net"
	"os"
	"slices"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/certs"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestTransportRefusals(t *testing.T) {
	operation := testOp("message.send", "POST", op.Session)
	store, app := fixture(t, operation)
	h := testHandler(store, app)
	for _, path := range []string{"/v1/example-marker?example-query", "/v1/message%2fsend", "/v1//message/send", "/v1/message/send/", "/v1/../v1/message/send"} {
		w := respond(h, request("GET", path, "", ""))
		assertRefusal(t, w, "http.unresolved", contract.Refuse(contract.CodeNotFound))
		if len(w.Header()) != 1 || w.Header().Get("Content-Type") != "application/json" {
			t.Fatalf("unexpected headers: %v", w.Header())
		}
	}
	for _, method := range []string{"GET", "HEAD"} {
		w := respond(h, request(method, "/v1/message/send", "", ""))
		assertRefusal(t, w, operation.Name, contract.Refuse(contract.CodeMethodNotAllowed))
		if w.Header().Get("Allow") != "POST" {
			t.Fatal("missing Allow header")
		}
	}
	for _, media := range []string{"", "text/plain", "application/json; charset=ascii", "application/json; charset=\"\""} {
		req := request("POST", "/v1/message/send", "{}", "example-session")
		req.Header.Set("Content-Type", media)
		assertRefusal(t, respond(h, req), operation.Name, invalid("header", "Content-Type", "content_type"))
	}
	req := request("POST", "/v1/message/send", "{}", "example-session")
	req.Header.Set("Content-Type", "Application/JSON; charset=UTF-8; option=value")
	if w := respond(h, req); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
}

func TestTransportVectorEnvelopes(t *testing.T) {
	raw, err := os.ReadFile("../../docs/design/slice-1-contracts/vectors/http-common.json")
	if err != nil {
		t.Fatal(err)
	}
	var suite struct {
		Vectors []struct {
			ID    string
			Steps []struct {
				Expect struct {
					Status int
					Body   json.RawMessage
				}
			}
		}
	}
	if err := json.Unmarshal(raw, &suite); err != nil {
		t.Fatal(err)
	}
	operation := testOp("message.send", "POST", op.Session)
	store, app := fixture(t, operation)
	handler := newHandler(store, "https://bus.example.test:8443", platform.SystemClock{}, app)
	missingMedia := request("POST", "/v1/message/send", "{}", "")
	missingMedia.Header.Del("Content-Type")
	for _, test := range []struct {
		id           string
		step         int
		method, path string
	}{
		{"hc-unknown-route", 0, "GET", "/v1/example-secret-marker-7q4z"},
		{"hc-method", 0, "GET", "/v1/message/send"},
		{"hc-content-type", 0, "POST", "/v1/message/send"},
		{"hc-health", 0, "GET", "/v1/health/live"},
		{"hc-health", 1, "GET", "/v1/health/ready"},
	} {
		var want bytes.Buffer
		var status int
		for _, vector := range suite.Vectors {
			if vector.ID == test.id {
				expect := vector.Steps[test.step].Expect
				status = expect.Status
				if err := json.Compact(&want, expect.Body); err != nil {
					t.Fatal(err)
				}
				break
			}
		}
		req := request(test.method, test.path, "", "")
		if test.method == "POST" {
			req = missingMedia
		}
		w := respond(handler, req)
		if w.Code != status || !bytes.Equal(w.Body.Bytes(), want.Bytes()) {
			t.Errorf("%s step %d: HTTP %d %s, want %d %s", test.id, test.step, w.Code, w.Body, status, &want)
		}
	}
}

func testCertificate(t *testing.T) tls.Certificate {
	t.Helper()
	key, err := certs.Key()
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1), DNSNames: []string{"bus.example.test"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	der, err := certs.Issue(template, template, key, key)
	if err != nil {
		t.Fatal(err)
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}
}

type testDialer func(context.Context, string, string) (net.Conn, error)

func testListener(t *testing.T) (net.Listener, testDialer) {
	t.Helper()
	listener, err := net.Listen("tcp4", "localhost:0")
	if err == nil {
		t.Cleanup(func() { _ = listener.Close() })
		return listener, (&net.Dialer{}).DialContext
	}
	if !errors.Is(err, syscall.EPERM) && !errors.Is(err, syscall.EACCES) {
		t.Fatal(err)
	}
	// The restricted harness may forbid sockets, including loopback. Use the
	// same server and TLS handshake over in-memory connections in that case.
	t.Log("loopback sockets unavailable, using in-memory TLS connections")
	pipe := &pipeListener{incoming: make(chan net.Conn), closed: make(chan struct{})}
	t.Cleanup(func() { _ = pipe.Close() })
	return pipe, pipe.dial
}

type pipeListener struct {
	incoming chan net.Conn
	closed   chan struct{}
	once     sync.Once
}

func (l *pipeListener) Accept() (net.Conn, error) {
	select {
	case conn := <-l.incoming:
		return conn, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

func (l *pipeListener) Close() error {
	l.once.Do(func() { close(l.closed) })
	return nil
}

type loopbackAddress string

func (a loopbackAddress) Network() string { return "tcp" }
func (a loopbackAddress) String() string  { return string(a) }

func (*pipeListener) Addr() net.Addr { return loopbackAddress("localhost:0") }

func (l *pipeListener) dial(ctx context.Context, _, _ string) (net.Conn, error) {
	client, server := net.Pipe()
	select {
	case l.incoming <- server:
		return client, nil
	case <-l.closed:
		client.Close()
		server.Close()
		return nil, net.ErrClosed
	case <-ctx.Done():
		client.Close()
		server.Close()
		return nil, ctx.Err()
	}
}

func TestTLSTransport(t *testing.T) {
	store, app := fixture(t)
	cert := testCertificate(t)
	leaf, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	if leaf.SerialNumber.Int64() != 1 || leaf.IsCA || leaf.BasicConstraintsValid ||
		!bytes.Equal(leaf.RawIssuer, leaf.RawSubject) || time.Until(leaf.NotAfter) < 59*time.Minute ||
		time.Since(leaf.NotBefore) < time.Hour || !slices.Equal(leaf.ExtKeyUsage, []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}) {
		t.Fatal("API fixture certificate template changed")
	}
	roots := x509.NewCertPool()
	roots.AddCert(leaf)
	server, address, dial, _ := startServer(t, testHandler(store, app), cert)
	if server.ReadTimeout != 30*time.Second || server.ReadHeaderTimeout != 30*time.Second ||
		server.WriteTimeout > 0 && server.WriteTimeout < 75*time.Second {
		t.Fatal("server has incorrect read or write deadlines")
	}
	connect := func(config *tls.Config) (string, error) {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		conn, err := dial(ctx, "tcp", address)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Close()
		client := tls.Client(conn, config)
		err = client.HandshakeContext(ctx)
		return client.ConnectionState().NegotiatedProtocol, err
	}
	old := &tls.Config{MaxVersion: tls.VersionTLS11, MinVersion: tls.VersionTLS11, InsecureSkipVerify: true}
	if _, err := connect(old); err == nil {
		t.Fatal("TLS 1.1 was accepted")
	}
	current := &tls.Config{RootCAs: roots, ServerName: "bus.example.test", NextProtos: []string{"h2", "http/1.1"}}
	if got, err := connect(current); err != nil || got != "http/1.1" {
		t.Fatalf("negotiated %q, %v", got, err)
	}
	wrongHost := current.Clone()
	wrongHost.ServerName = "other.example.test"
	if _, err := connect(wrongHost); !errors.As(err, new(x509.HostnameError)) {
		t.Fatalf("wrong hostname error = %v", err)
	}
}
