package cli

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestRootReady(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	for _, tc := range []struct {
		name, data              string
		code                    contract.Code
		wrongOrigin, untrusted  bool
		wrongServerName, closed bool
		ready                   bool
		want                    uint64
	}{
		{name: "ready without client config", ready: true, want: 9007199254740993},
		{name: "zero generation", ready: true},
		{name: "case-sensitive generation", data: `{"store":"ready","generation":7,"Generation":9}`, ready: true, want: 7},
		{name: "wrong origin", wrongOrigin: true},
		{name: "non-ok reply", code: contract.CodeInternalError},
		{name: "wrong store", data: `{"store":"starting","generation":7}`},
		{name: "case-sensitive store", data: `{"store":"starting","generation":7,"Store":"ready"}`},
		{name: "negative generation", data: `{"store":"ready","generation":-1}`},
		{name: "fractional generation", data: `{"store":"ready","generation":1.5}`},
		{name: "missing generation", data: `{"store":"ready"}`},
		{name: "untrusted certificate", untrusted: true},
		{name: "wrong TLS server name", wrongServerName: true},
		{name: "unreachable", closed: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			ca, cert := testCertificates(t)
			if tc.untrusted {
				ca, _ = testCertificates(t)
			}
			listener := listenLoopback(t)
			hostname := "bus.example.test"
			if tc.wrongServerName {
				hostname = "other.example.test"
			}
			_, port, err := net.SplitHostPort(listener.Addr().String())
			if err != nil {
				listener.Close()
				t.Fatal(err)
			}
			host := net.JoinHostPort(hostname, port)
			origin := "https://" + host
			const marker = "sample-response-detail"
			handler := http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
				if req.Method != http.MethodGet || req.URL.RequestURI() != "/v1/health/ready" || req.Host != host ||
					req.TLS.ServerName != hostname || len(req.Header.Values("Authorization")) != 0 {
					t.Error("unexpected readiness request")
				}
				if tc.code != "" {
					w.WriteHeader(contract.HTTPStatus(tc.code, http.StatusOK))
					w.Write(contract.RefusalEnvelope("health.ready", contract.Refuse(tc.code).WithData(map[string]string{"detail": marker})))
					return
				}
				scope := &contract.Scope{Origin: origin}
				if tc.wrongOrigin {
					scope.Origin = "https://other.example.test"
				}
				data := json.RawMessage(tc.data)
				if tc.data == "" {
					data = jsonValue(map[string]any{"store": "ready", "generation": tc.want})
				}
				w.Write(contract.Envelope("health.ready", contract.Result{Code: contract.CodeOK, Scope: scope, Data: data}))
			})
			server := &httptest.Server{
				Listener: listener,
				Config:   &http.Server{Handler: handler, ErrorLog: log.New(io.Discard, "", 0)},
				TLS:      &tls.Config{Certificates: []tls.Certificate{cert}},
			}
			server.StartTLS()
			t.Cleanup(server.Close)
			writeReadyEndpoint(t, root, origin, listener.Addr().String(), ca)
			if tc.closed {
				server.Close()
			}
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			got, err := RootReady(ctx, root)
			if tc.ready {
				if err != nil || got != (Ready{Generation: tc.want, Origin: origin}) {
					t.Fatalf("RootReady = %+v, %v; want generation %d and the endpoint origin", got, err, tc.want)
				}
				return
			}
			if got != (Ready{}) || err == nil || !strings.HasPrefix(err.Error(), "not ready: ") ||
				strings.Contains(err.Error(), marker) || strings.Contains(err.Error(), host) {
				t.Fatal("expected a redacted not-ready error and a zero result")
			}
			if tc.closed && ctx.Err() != nil {
				t.Fatal("unreachable endpoint did not fail before the context deadline")
			}
		})
	}
}

func writeReadyEndpoint(t *testing.T, root, origin, listen string, ca []byte) {
	t.Helper()
	trust := filepath.Join(root, "trust.crt")
	if err := platform.WriteAtomic(trust, ca, 0600); err != nil {
		t.Fatal(err)
	}
	endpoint := jsonValue(map[string]any{
		"schema_version": 1, "hat": "example", "origin": origin, "listen": listen,
		"trust_root_file":      platform.ToContractPath(trust),
		"tls_certificate_file": platform.ToContractPath(filepath.Join(root, "server.crt")),
		"tls_private_file":     platform.ToContractPath(filepath.Join(root, "server.key")),
	})
	if err := platform.WriteAtomic(filepath.Join(root, "endpoint.json"), endpoint, 0600); err != nil {
		t.Fatal(err)
	}
}
