package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/run/testdata/formatstore"
)

const timeout = 3 * time.Second

func main() {
	code, status := "ok", 0
	switch os.Args[1] {
	case "controller":
		root := slices.Index(os.Args, "--root")
		if len(os.Args) < 3 || os.Args[2] != "configure" || root < 0 || root+1 >= len(os.Args) ||
			formatstore.Write(os.Args[root+1], 2) != nil {
			code, status = "configure_failed", 3
		}
	case "connect":
		if !connect(os.Args[2]) {
			code, status = "no_reply", 3
		}
	case "honour-env":
		transport := &http.Transport{Proxy: http.ProxyFromEnvironment, DialContext: dialLoopback}
		client := &http.Client{Transport: transport, Timeout: timeout}
		if response, err := client.Get("https://bus.example.test:8443/v1/health/ready"); err == nil {
			_ = response.Body.Close()
		}
	case "ignore-env":
	case "record":
		if err := os.WriteFile(os.Args[2], []byte(os.Args[3]), 0600); err != nil {
			code, status = "write_failed", 3
		}
	default:
		code, status = "unknown_command", 3
	}
	_ = json.NewEncoder(os.Stdout).Encode(map[string]string{"code": code})
	os.Exit(status)
}

func connect(proxyURL string) bool {
	u, err := url.Parse(proxyURL)
	if err != nil {
		return false
	}
	conn, err := dialLoopback(context.Background(), "tcp", u.Host)
	if err != nil {
		return false
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(timeout))
	if _, err := io.WriteString(conn, "CONNECT bus.example.test:8443 HTTP/1.1\r\nHost: bus.example.test:8443\r\n\r\n"); err != nil {
		return false
	}
	_, err = bufio.NewReader(conn).ReadString('\n')
	return err == nil
}

func dialLoopback(ctx context.Context, network, address string) (net.Conn, error) {
	host, _, err := net.SplitHostPort(address)
	if err != nil || host != "127.0.0.1" {
		return nil, errors.New("expected a loopback proxy")
	}
	return (&net.Dialer{Timeout: timeout}).DialContext(ctx, network, address)
}
