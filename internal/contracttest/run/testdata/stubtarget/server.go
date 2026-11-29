package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/kentonium3/agent-bus/internal/platform"
	bolt "go.etcd.io/bbolt"
)

const (
	configureOp  = "controller.configure"
	runOp        = "controller.run"
	endpointFile = "endpoint.json"
	storeFile    = "store.db"
	serverName   = "bus.example.test"
	serverHost   = serverName + ":8443"
)

type endpoint struct {
	SchemaVersion      int    `json:"schema_version"`
	Hat                string `json:"hat"`
	Origin             string `json:"origin"`
	Listen             string `json:"listen"`
	TrustRootFile      string `json:"trust_root_file"`
	TLSCertificateFile string `json:"tls_certificate_file"`
	TLSPrivateFile     string `json:"tls_private_file"`
}

type stubServer struct {
	root, origin string
	db           *bolt.DB
}

// A mux-generated redirect or error is not a registered JSON route.
type stubRoute struct{ http.HandlerFunc }

func (s *stubServer) update(fn func(*bolt.Tx) error) error { return s.db.Update(fn) }
func (s *stubServer) view(fn func(*bolt.Tx) error) error   { return s.db.View(fn) }

func init() {
	registerCommand("controller configure", configure)
	registerCommand("controller run", runServer)
	registerRoute("GET /v1/health/ready", healthReady)
	registerMode("bad-health")
	registerMode("no-stop-envelope")
}

func configure(inv *invocation) int {
	opts, valid := options(inv, []string{"root", "hat", "origin", "listen"})
	if !valid || !loopbackListen(opts["listen"]) {
		return reply(inv.Stdout, 2, refused(configureOp, "usage_invalid"))
	}
	root := opts["root"]
	failure := func() int { return reply(inv.Stdout, 1, refused(configureOp, "internal_error")) }
	if err := os.MkdirAll(root, 0700); err != nil {
		return failure()
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return failure()
	}
	// The pinned vectors only configure a fresh root.
	if len(entries) != 0 {
		return reply(inv.Stdout, 2, refused(configureOp, "state_conflict"))
	}
	ep := endpoint{1, opts["hat"], opts["origin"], opts["listen"],
		filepath.Join(root, "trust-root.crt"), filepath.Join(root, "tls-server.crt"),
		filepath.Join(root, "tls-server.private")}
	bearerFile := filepath.Join(root, "operator.bearer")
	var secret [32]byte
	rand.Read(secret[:])
	wire := ep
	wire.TrustRootFile = platform.ToContractPath(ep.TrustRootFile)
	wire.TLSCertificateFile = platform.ToContractPath(ep.TLSCertificateFile)
	wire.TLSPrivateFile = platform.ToContractPath(ep.TLSPrivateFile)
	data, err := json.Marshal(wire)
	if err != nil || newCertificates(ep) != nil ||
		os.WriteFile(bearerFile, []byte(hex.EncodeToString(secret[:])+"\n"), 0600) != nil ||
		os.WriteFile(filepath.Join(root, endpointFile), data, 0600) != nil ||
		createStore(root, ep.Hat, ep.Origin) != nil {
		return failure()
	}
	var id [13]byte
	rand.Read(id[:])
	return reply(inv.Stdout, 0, ok(configureOp, map[string]string{
		"root": root, "hat": ep.Hat, "origin": ep.Origin, "listen": ep.Listen,
		"trust_root_file": ep.TrustRootFile, "operator_bearer_file": bearerFile,
		"endpoint_file": filepath.Join(root, endpointFile), "operator_id": "c-" + hex.EncodeToString(id[:]),
	}))
}

func newCertificates(ep endpoint) error {
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return err
	}
	now := time.Now()
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), NotBefore: now.Add(-time.Hour),
		NotAfter: now.Add(time.Hour), IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	if err != nil {
		return err
	}
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), NotBefore: ca.NotBefore, NotAfter: ca.NotAfter,
		DNSNames: []string{serverName}, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, ca, &leafKey.PublicKey, caKey)
	if err != nil {
		return err
	}
	keyDER, err := x509.MarshalECPrivateKey(leafKey)
	if err != nil {
		return err
	}
	for _, file := range []struct {
		path, kind string
		data       []byte
	}{
		{ep.TrustRootFile, "CERTIFICATE", caDER},
		{ep.TLSCertificateFile, "CERTIFICATE", leafDER},
		{ep.TLSPrivateFile, "EC PRIVATE KEY", keyDER},
	} {
		if err := os.WriteFile(file.path, pem.EncodeToMemory(&pem.Block{Type: file.kind, Bytes: file.data}), 0600); err != nil {
			return err
		}
	}
	return nil
}

func loopbackListen(addr string) bool {
	host, _, err := net.SplitHostPort(addr)
	return err == nil && (host == "localhost" || net.ParseIP(host).IsLoopback())
}

func runServer(inv *invocation) int {
	opts, valid := options(inv, []string{"root"})
	if !valid {
		return reply(inv.Stdout, 2, refused(runOp, "usage_invalid"))
	}
	root := opts["root"]
	missing := func() int {
		e := refused(runOp, "root_not_found")
		e.Scope = map[string]string{"root_sha256": hash([]byte(root))}
		return reply(inv.Stdout, 2, e)
	}
	failure := func() int { return reply(inv.Stdout, 1, refused(runOp, "internal_error")) }
	raw, err := os.ReadFile(filepath.Join(root, endpointFile))
	if errors.Is(err, os.ErrNotExist) {
		return missing()
	}
	var ep endpoint
	if err != nil || json.Unmarshal(raw, &ep) != nil || !loopbackListen(ep.Listen) {
		return failure()
	}
	for _, path := range []*string{&ep.TrustRootFile, &ep.TLSCertificateFile, &ep.TLSPrivateFile} {
		*path, err = platform.FromContractPath(*path)
		if err != nil {
			return missing()
		}
	}
	db, err := bolt.Open(filepath.Join(root, storeFile), 0600, &bolt.Options{
		Timeout: 250 * time.Millisecond,
		OpenFile: func(name string, flags int, mode os.FileMode) (*os.File, error) {
			return os.OpenFile(name, flags&^os.O_CREATE, mode)
		},
	})
	switch {
	case errors.Is(err, os.ErrNotExist):
		return missing()
	case errors.Is(err, bolt.ErrTimeout):
		return reply(inv.Stdout, 2, refused(runOp, "busy"))
	case err != nil:
		return failure()
	}
	serveErr := (&stubServer{root, ep.Origin, db}).serve(ep)
	if closeErr := db.Close(); serveErr != nil || closeErr != nil {
		return failure()
	}
	if modeIs("no-stop-envelope") {
		return 0
	}
	return reply(inv.Stdout, 0, ok(runOp, map[string]string{"root": root}))
}

func (s *stubServer) serve(ep endpoint) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	for _, hook := range startHooks {
		if err := hook(s); err != nil {
			return err
		}
	}
	mux := http.NewServeMux()
	for pattern, route := range routes {
		mux.Handle(pattern, stubRoute{route(s)})
	}
	server := &http.Server{Addr: ep.Listen, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Host != serverHost {
			writeHTTP(w, http.StatusMisdirectedRequest, refused("http.unresolved", "not_found"))
			return
		}
		handler, _ := mux.Handler(r)
		if _, registered := handler.(stubRoute); !registered {
			writeHTTP(w, http.StatusNotFound, refused("http.unresolved", "not_found"))
			return
		}
		mux.ServeHTTP(w, r)
	})}
	// ListenAndServeTLS may return before Shutdown finishes draining requests.
	drained := make(chan error, 1)
	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		err := server.Shutdown(shutdown)
		if err != nil {
			_ = server.Close()
		}
		drained <- err
	}()
	if err := server.ListenAndServeTLS(ep.TLSCertificateFile, ep.TLSPrivateFile); err != http.ErrServerClosed {
		return err
	}
	return <-drained
}

func writeHTTP(w http.ResponseWriter, status int, e envelope) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = writeEnvelope(w, e)
}

func healthReady(s *stubServer) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		var meta struct{ Generation uint64 }
		raw, err := s.readRecord("storage", "meta", "meta")
		if err != nil || json.Unmarshal(raw, &meta) != nil {
			writeHTTP(w, http.StatusInternalServerError, refused("health.ready", "internal_error"))
			return
		}
		state := "ready"
		if modeIs("bad-health") {
			state = "starting"
		}
		e := ok("health.ready", map[string]any{"store": state, "generation": meta.Generation})
		e.Scope = map[string]string{"origin": s.origin}
		writeHTTP(w, http.StatusOK, e)
	}
}
