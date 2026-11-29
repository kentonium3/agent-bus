package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestTrustAndOriginBinding(t *testing.T) {
	for _, change := range []string{"new CA", "new origin", "invalid CA"} {
		t.Run(change, func(t *testing.T) {
			ca, _ := testCertificates(t)
			f := fileFixture(t, configFixture(), ca)
			cfg := f.config
			switch change {
			case "new CA":
				ca, _ = testCertificates(t)
			case "new origin":
				cfg.Origin = "https://other.example.test"
			case "invalid CA":
				ca = []byte("invalid certificate")
				if err := f.local.updateBearers(func(st *bearerStore) error {
					st.TrustRootSHA256 = sha256Hex(ca)
					return nil
				}); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(cfg.TrustRootFile, ca, 0600); err != nil {
				t.Fatal(err)
			}
			if err := f.local.WriteConfig(cfg, ca); err != nil {
				t.Fatal(err)
			}
			_, err := NewClient(f.local, nil).Call(context.Background(), Request{Operation: "session.status"})
			wantRefusal(t, err, contract.CodeInsecureEndpoint, "")
		})
	}
}

func TestRootNotFoundScope(t *testing.T) {
	ca, _ := testCertificates(t)
	fileFixture(t, configFixture(), ca)
	path := filepath.Join(t.TempDir(), "unverified-path")
	var stdout, stderr bytes.Buffer
	if exit := Main([]string{"session", "status", "--project", "project", "--root", path, "--json"}, nil, &stdout, &stderr); exit != 2 {
		t.Fatalf("exit %d, want root_not_found", exit)
	}
	if strings.Contains(stdout.String()+stderr.String(), "unverified-path") {
		t.Fatal("unverified root was echoed")
	}
	var out decodedReply
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Code != contract.CodeRootNotFound || out.Scope == nil ||
		*out.Scope != (contract.Scope{RootSHA256: sha256Hex([]byte(path))}) {
		t.Fatalf("unexpected refusal %v", out.Code)
	}
}

func TestReadEndpointWindowsTrustRoot(t *testing.T) {
	root := t.TempDir()
	for _, path := range []string{"/C:/a/b", "/a/b"} {
		raw := `{"schema_version":1,"hat":"example","origin":"https://bus.example.test","listen":"localhost:443",` +
			`"trust_root_file":"` + path + `","tls_certificate_file":"/C:/a/c","tls_private_file":"/C:/a/d"}`
		if err := platform.WriteAtomic(filepath.Join(root, "endpoint.json"), []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := readEndpointWithPath(root, func(path string) (string, error) {
			if path == "/C:/a/b" {
				return `C:\a\b`, nil
			}
			return "", errors.New("invalid Windows contract path")
		})
		if path == "/a/b" {
			refusal := wantRefusal(t, err, contract.CodeRootNotFound, "")
			if got != nil || refusal.Scope == nil || refusal.Scope.RootSHA256 != sha256Hex([]byte(root)) {
				t.Fatalf("expected scoped root refusal, got %+v, %v", got, err)
			}
		} else if err != nil || got == nil || got.TrustRootFile != `C:\a\b` {
			t.Fatalf("expected native trust root path, got %+v, %v", got, err)
		}
	}
}

func TestRootSelectsEndpoint(t *testing.T) {
	f := startTLSFixture(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write(contract.Envelope("session.status", contract.Result{Code: contract.CodeOK, Data: map[string]any{"sessions": []string{}}}))
	}))
	root := t.TempDir()
	path := platform.ToContractPath(f.config.TrustRootFile)
	doc := map[string]any{"schema_version": 1, "origin": f.config.Origin, "hat": f.config.Hat,
		"listen": *f.config.Connect, "trust_root_file": path,
		"tls_certificate_file": path, "tls_private_file": path}
	putEndpoint := func() {
		data, err := json.Marshal(doc)
		if err != nil {
			t.Fatal(err)
		}
		if err := platform.WriteAtomic(filepath.Join(root, "endpoint.json"), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	putEndpoint()
	closed := "localhost:1"
	f.config.Connect = &closed
	if err := f.local.WriteConfig(f.config, f.ca); err != nil {
		t.Fatal(err)
	}
	args := []string{"session", "status", "--project", "project", "--root", root, "--json"}
	var out bytes.Buffer
	if exit := Main(args, nil, &out, io.Discard); exit != 0 {
		t.Fatalf("exit = %d: %s", exit, out.Bytes())
	}
	doc["hat"] = "other"
	putEndpoint()
	out.Reset()
	if exit := Main(args, nil, &out, io.Discard); exit != 2 || !bytes.Contains(out.Bytes(), []byte(`"code":"insecure_endpoint"`)) {
		t.Fatalf("endpoint hat must match, got exit %d: %s", exit, out.Bytes())
	}
}
