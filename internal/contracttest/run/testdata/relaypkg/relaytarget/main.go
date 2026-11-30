// relaytarget is the managed test double for the relay vectors.
package main

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"flag"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/run/testdata/formatstore"
)

const (
	host     = "bus.example.test"
	leafFile = "tls-server.crt"
	keyFile  = "tls-server.private"
)

func main() {
	if len(os.Args) < 2 {
		os.Exit(2)
	}
	args := os.Args[2:]
	command := os.Args[1]
	if command == "controller" && len(args) > 0 {
		command, args = args[0], args[1:]
	}
	flags := flag.NewFlagSet(command, flag.ExitOnError)
	root := flags.String("root", "", "")
	listen := flags.String("listen", "", "")
	connect := flags.String("connect", "", "")
	trust := flags.String("trust", "", "")
	count := flags.Int("count", 1, "")
	flags.Bool("json", false, "")
	flags.String("hat", "", "")
	flags.String("origin", "", "")
	check(flags.Parse(args))
	switch command {
	case "configure":
		configure(*root, *listen)
	case "run":
		serve(*root)
	case "send":
		send(*connect, *trust, *count)
	case "commits":
		data, err := os.ReadFile(filepath.Join(*root, "commits"))
		if !errors.Is(err, os.ErrNotExist) {
			check(err)
		}
		reply(map[string]int{"commits": bytes.Count(data, []byte("\n"))})
	default:
		os.Exit(2)
	}
}

func configure(root, listen string) {
	check(os.MkdirAll(root, 0700))
	check(formatstore.Write(root, 2))
	caPath := filepath.Join(root, "trust-root.crt")
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	check(err)
	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	check(err)
	now := time.Now()
	ca := &x509.Certificate{
		SerialNumber: big.NewInt(1), NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	leaf := &x509.Certificate{
		SerialNumber: big.NewInt(2), NotBefore: ca.NotBefore, NotAfter: ca.NotAfter,
		DNSNames: []string{host}, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	check(err)
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, ca, &leafKey.PublicKey, caKey)
	check(err)
	keyDER, err := x509.MarshalECPrivateKey(leafKey)
	check(err)
	writePEM(caPath, "CERTIFICATE", caDER)
	writePEM(filepath.Join(root, leafFile), "CERTIFICATE", leafDER)
	writePEM(filepath.Join(root, keyFile), "EC PRIVATE KEY", keyDER)
	check(os.WriteFile(filepath.Join(root, "listen"), []byte(listen), 0600))
	reply(map[string]any{"code": "ok", "data": map[string]string{"root": root, "trust_root_file": caPath}})
}

func serve(root string) {
	addr, err := os.ReadFile(filepath.Join(root, "listen"))
	check(err)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/health/ready", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"code":"ok"}`)
	})
	mux.HandleFunc("POST /v1/message/send", func(w http.ResponseWriter, req *http.Request) {
		_, err := io.Copy(io.Discard, req.Body)
		check(err)
		file, err := os.OpenFile(filepath.Join(root, "commits"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		check(err)
		_, err = file.WriteString("commit\n")
		check(err)
		check(file.Close())
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = io.WriteString(w, `{"code":"ok"}`)
	})
	server := &http.Server{Addr: string(addr), Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin)
		stop()
	}()
	go func() {
		<-ctx.Done()
		_ = server.Close()
	}()
	err = server.ListenAndServeTLS(filepath.Join(root, leafFile), filepath.Join(root, keyFile))
	if !errors.Is(err, http.ErrServerClosed) {
		check(err)
	}
}

func send(connect, trust string, count int) {
	data, err := os.ReadFile(trust)
	check(err)
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(data) {
		os.Exit(2)
	}
	transport := &http.Transport{
		TLSClientConfig: &tls.Config{ServerName: host, RootCAs: roots, NextProtos: []string{"http/1.1"}},
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, network, connect)
		},
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 5 * time.Second}
	var body []byte
	for range count {
		res, err := client.Post("https://"+host+":8443/v1/message/send", "application/json", strings.NewReader("{}"))
		if err != nil {
			unknownOutcome()
		}
		body, err = io.ReadAll(res.Body)
		_ = res.Body.Close()
		if err != nil {
			unknownOutcome()
		}
	}
	// Keep the last reply observable, including the redaction control's body.
	reply(json.RawMessage(body))
}

func unknownOutcome() {
	reply(map[string]string{"code": "outcome_unknown"})
	os.Exit(3)
}

func writePEM(path, kind string, der []byte) {
	check(os.WriteFile(path, pem.EncodeToMemory(&pem.Block{Type: kind, Bytes: der}), 0600))
}

func reply(value any) {
	check(json.NewEncoder(os.Stdout).Encode(value))
}

func check(err error) {
	if err != nil {
		os.Exit(2)
	}
}
