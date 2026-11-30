// Command fakecli is the contract runner's process and TLS test double.
package main

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"syscall"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/run/testdata/formatstore"
)

const origin = "https://bus.example.test:8443"

// The counting test sets this filename when building its private fake CLI.
var probeCountFile string

func main() {
	args := os.Args[1:]
	switch args[0] {
	case "controller":
		root := option(args, "--root")
		if args[1] == "configure" {
			if probeCountFile != "" && option(args, "--hat") == "format-probe" {
				countProbe()
			}
			check(formatstore.Write(root, 2))
			configure(root, option(args, "--listen"))
		} else {
			serve(root)
		}
	case "install":
		config := map[string]string{
			"connect": option(args, "--connect"), "trust_root_file": option(args, "--trust-root-file"),
		}
		writeJSON(configFile(), config)
		reply(map[string]string{"code": "ok"})
	case "probe":
		probe()
	case "send":
		var random [20]byte
		rand.Read(random[:])
		key := hex.EncodeToString(random[:])
		record := map[string]string{"attempt": "a-" + key[:12], "state": "sent", "retry_key": key}
		writeJSON(filepath.Join(os.Getenv("XDG_STATE_HOME"), "agent-bus", "attempts", "record.json"), record)
		if path := option(args, "--copy"); path != "" {
			writeJSON(path, record)
		}
		if slices.Contains(args, "--leak") {
			fmt.Fprintln(os.Stderr, "private diagnostic "+key)
		}
		reply(map[string]string{"code": "ok"})
	case "exit":
		code, err := strconv.Atoi(args[1])
		check(err)
		reply(map[string]string{"code": "example-exit"})
		os.Exit(code)
	case "touch":
		write(args[1], nil)
		reply(map[string]string{"code": "ok"})
	case "write-marker":
		write(args[1], []byte(args[2]))
		reply(map[string]string{"code": "ok"})
	case "wait-for-signal":
		signals := make(chan os.Signal, 1)
		signal.Notify(signals, syscall.SIGTERM)
		<-signals
		reply(map[string]string{"code": "ok"})
	case "log-on-eof":
		_, _ = io.Copy(io.Discard, os.Stdin)
		fmt.Fprintln(os.Stderr, "synthetic-log-marker")
	case "hold-child":
		signal.Ignore(syscall.SIGTERM)
		write(args[1], []byte(strconv.Itoa(os.Getpid())))
		for {
			time.Sleep(time.Hour)
		}
	case "stdin":
		data, err := io.ReadAll(os.Stdin)
		check(err)
		reply(map[string]string{"input": string(data)})
	case "echo-arg":
		reply(map[string]string{"value": args[1]})
	default:
		os.Exit(98)
	}
}

func countProbe() {
	binary, err := os.Executable()
	check(err)
	path := filepath.Join(filepath.Dir(binary), probeCountFile)
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	check(err)
	_, err = file.WriteString("probe\n")
	check(err)
	check(file.Close())
}

func check(err error) {
	if err != nil {
		os.Exit(99)
	}
}

func option(args []string, name string) string {
	if i := slices.Index(args, name); i >= 0 && i+1 < len(args) {
		return args[i+1]
	}
	return ""
}

func reply(value any) { check(json.NewEncoder(os.Stdout).Encode(value)) }

func configFile() string {
	return filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "agent-bus", "client.json")
}

func write(path string, content []byte) {
	check(os.MkdirAll(filepath.Dir(path), 0700))
	check(os.WriteFile(path, content, 0600))
}

func writeJSON(path string, value any) {
	data, err := json.Marshal(value)
	check(err)
	write(path, data)
}

func read(path string) []byte {
	data, err := os.ReadFile(path)
	check(err)
	return data
}

func configure(root, listen string) {
	caPath := filepath.Join(root, "ca.pem")
	leafPath := filepath.Join(root, "leaf.pem")
	keyPath := filepath.Join(root, "leaf-key.pem")
	newCertificates(caPath, leafPath, keyPath)
	write(filepath.Join(root, "tls-server.crt"), read(leafPath))
	write(filepath.Join(root, "tls-server.private"), read(keyPath))
	bearer := filepath.Join(root, "operator")
	write(bearer, []byte("unit-test-operator\n"))
	endpoint := filepath.Join(root, "endpoint")
	write(endpoint, []byte(listen))
	reply(map[string]any{"code": "ok", "data": map[string]string{
		"trust_root_file": caPath, "operator_bearer_file": bearer, "endpoint_file": endpoint,
		"listen": listen, "root": root, "operator_id": "c-unittest",
	}})
}

func newCertificates(caPath, leafPath, keyPath string) {
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	check(err)
	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	check(err)
	now := time.Now()
	ca := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Runner test CA"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, ca, ca, &caKey.PublicKey, caKey)
	check(err)
	leaf := &x509.Certificate{
		SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: "bus.example.test"},
		NotBefore: ca.NotBefore, NotAfter: ca.NotAfter,
		DNSNames: []string{"bus.example.test"}, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leaf, ca, &leafKey.PublicKey, caKey)
	check(err)
	keyDER, err := x509.MarshalECPrivateKey(leafKey)
	check(err)
	write(caPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER}))
	write(leafPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leafDER}))
	write(keyPath, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}))
}

func serve(root string) {
	holding := filepath.Join(root, "holding.pid")
	server := http.Server{
		Addr: string(read(filepath.Join(root, "endpoint"))),
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/test/hold" || r.URL.Path == "/test/hold-group" {
				if r.URL.Path == "/test/hold-group" {
					exe, err := os.Executable()
					check(err)
					child := exec.Command(exe, "hold-child", filepath.Join(root, "held-child.pid"))
					check(child.Start())
					go func() { _ = child.Wait() }()
				}
				write(holding, []byte(strconv.Itoa(os.Getpid())))
				<-r.Context().Done()
				return
			}
			if r.URL.Path != "/v1/health/ready" || r.Host != "bus.example.test:8443" {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{"code":"ok"}`)
		}),
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		_, _ = io.Copy(io.Discard, os.Stdin)
		if _, err := os.Stat(holding); os.IsNotExist(err) {
			stop()
		}
	}()
	go func() {
		<-ctx.Done()
		_ = server.Close()
	}()
	err := server.ListenAndServeTLS(filepath.Join(root, "leaf.pem"), filepath.Join(root, "leaf-key.pem"))
	if err != http.ErrServerClosed {
		check(err)
	}
	if data, err := os.ReadFile(filepath.Join(root, "shutdown-log")); err == nil {
		_, _ = os.Stderr.Write(data)
	}
}

func probe() {
	var config map[string]string
	check(json.Unmarshal(read(configFile()), &config))
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(read(config["trust_root_file"])) {
		os.Exit(97)
	}
	client := &http.Client{
		Timeout: 3 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{RootCAs: roots, ServerName: "bus.example.test"},
			DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
				return (&net.Dialer{}).DialContext(ctx, network, config["connect"])
			},
		},
	}
	resp, err := client.Get(origin + "/v1/health/ready")
	check(err)
	defer resp.Body.Close()
	var envelope map[string]string
	check(json.NewDecoder(resp.Body).Decode(&envelope))
	reply(envelope)
}
