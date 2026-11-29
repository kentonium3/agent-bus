package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const endpointFixture = `{
	"schema_version":1, "hat":"example", "origin":"https://bus.example.test", "listen":"localhost:0",
	"trust_root_file":"/C:/example/trust.crt", "tls_certificate_file":"/C:/example/server.crt",
	"tls_private_file":"/C:/example/server.private"
}`

func writeEndpoint(t *testing.T, root, raw string) {
	t.Helper()
	if err := platform.WriteAtomic(filepath.Join(root, "endpoint.json"), []byte(raw), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestReadEndpoint(t *testing.T) {
	root := physicalTempDir(t)
	writeEndpoint(t, root, endpointFixture)
	got, err := readEndpoint(root)
	if err != nil || got.Hat != "example" || got.Origin != testOrigin || got.Listen != "localhost:0" {
		t.Fatalf("endpoint: %+v, %v", got, err)
	}
	for _, tt := range []struct {
		old, replacement string
		code             contract.Code
	}{
		{`"schema_version":1`, `"schema_version":2`, contract.CodeVersionUnsupported},
		{`"hat":"example"`, `"hat":"example","hat":"another"`, contract.CodeRequestInvalid},
		{`"hat":"example"`, `"Hat":"example"`, contract.CodeRequestInvalid},
		{`"hat":"example"`, `"hat":"example","extra":1`, contract.CodeRequestInvalid},
		{`"listen":"localhost:0"`, `"listen":"missing-port"`, contract.CodeRequestInvalid},
		{`"https://bus.example.test"`, `"http://bus.example.test"`, contract.CodeRequestInvalid},
		{`"/C:/example/trust.crt"`, `"relative.crt"`, contract.CodeRequestInvalid},
		{`"trust_root_file":"/C:/example/trust.crt",`, "", contract.CodeRequestInvalid},
	} {
		writeEndpoint(t, root, strings.Replace(endpointFixture, tt.old, tt.replacement, 1))
		_, err := readEndpoint(root)
		var refusal *contract.Refusal
		if !errors.As(err, &refusal) || refusal.Code != tt.code {
			t.Fatalf("invalid endpoint member accepted: %q, %v", tt.old, err)
		}
	}
}

func TestReadEndpointWindowsKeyPair(t *testing.T) {
	root := physicalTempDir(t)
	const cert, key = "/C:/a/b", "/C:/a/c"
	decode := func(path string) (string, error) {
		switch path {
		case cert:
			return `C:\a\b`, nil
		case key:
			return `C:\a\c`, nil
		default:
			return "", errors.New("invalid Windows contract path")
		}
	}
	raw := strings.NewReplacer("/C:/example/server.crt", cert, "/C:/example/server.private", key).Replace(endpointFixture)
	writeEndpoint(t, root, raw)
	got, err := readEndpointWithPath(root, decode)
	if err != nil || got.Certificate != `C:\a\b` || got.PrivateKey != `C:\a\c` {
		t.Fatalf("expected native key pair paths, got %+v, %v", got, err)
	}
	for _, path := range []string{cert, key} {
		writeEndpoint(t, root, strings.Replace(raw, path, "/a/b", 1))
		_, err := readEndpointWithPath(root, decode)
		assertRootNotFound(t, root, err)
	}
}

func TestRootNotFoundScope(t *testing.T) {
	root := filepath.Join(physicalTempDir(t), "missing")
	_, err := readEndpoint(root)
	assertRootNotFound(t, root, err)
}

func assertRootNotFound(t *testing.T, root string, err error) {
	t.Helper()
	var refusal *contract.Refusal
	sum := sha256.Sum256([]byte(root))
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeRootNotFound ||
		refusal.Scope == nil || refusal.Scope.RootSHA256 != hex.EncodeToString(sum[:]) {
		t.Fatalf("root refusal: %v", err)
	}
	raw, err := json.Marshal(refusal)
	if err != nil || strings.Contains(string(raw), root) || strings.Contains(refusal.Error(), root) {
		t.Fatal("root path was exposed")
	}
}
