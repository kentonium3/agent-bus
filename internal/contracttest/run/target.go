package run

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
)

func (x *executor) setupTarget(opts Options) (func(), error) {
	host := opts.ListenHost
	if host == "" {
		host = "localhost"
	}
	seeds := make(map[string]match.Value)
	put := func(key, value string) { seeds[key] = match.Value{V: value} }
	x.pathVars = make(map[string]bool)
	for name, file := range map[string]string{
		"root": "root", "missing.root": "missing", "loose.root": "loose",
		"workspace.dir":   "workspace",
		"launch.wakefile": filepath.Join("launch", "wake.json"),
		"worker.keyfile":  "worker-key", "worker.keyfile2": "worker-key2",
		"worker4.regfile": "worker4-registration",
	} {
		put(name, filepath.Join(x.tmp, file))
		x.pathVars[name] = true
	}
	put("provider.program", x.providerPath())
	x.pathVars["provider.program"] = true
	if err := x.workspace.Mkdir("workspace", 0700); err != nil {
		return nil, errors.New("cannot create workspace directory")
	}
	addresses := []string{"other.listen", "closed.addr"}
	if x.cli != "" {
		addresses = append(addresses, "server.listen")
	} else {
		u, err := url.Parse(opts.Server)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.Port() == "" {
			return nil, errors.New("invalid external server URL")
		}
		put("server.listen", u.Host)
	}
	// Hold the reservations together until the relay has its own listener.
	managed := x.cli != ""
	for _, name := range addresses {
		reservation, err := listenTarget(net.JoinHostPort(host, "0"), managed)
		if err != nil {
			return nil, fmt.Errorf("cannot reserve target ports: %w", err)
		}
		defer reservation.Close()
		_, port, _ := net.SplitHostPort(reservation.Addr().String())
		put(name, net.JoinHostPort(host, port))
	}
	relayAddr := net.JoinHostPort(host, "0")
	if preset, ok := opts.Preset["relay.connect"].V.(string); ok {
		relayAddr = preset
	}
	listener, err := listenTarget(relayAddr, managed)
	if err != nil {
		return nil, fmt.Errorf("cannot listen for relay connections: %w", err)
	}
	_, port, _ := net.SplitHostPort(listener.Addr().String())
	put("relay.connect", net.JoinHostPort(host, port))
	for name, value := range opts.Preset {
		// Keep preset values in the same JSON kinds as decoded responses.
		raw, err := json.Marshal(value.V)
		if err != nil {
			listener.Close()
			return nil, errors.New("preset variable is not JSON")
		}
		value.V, err = match.Decode(raw)
		if err != nil {
			listener.Close()
			return nil, errors.New("preset variable is not JSON")
		}
		if name == "trust_root_file" {
			// Only the caller's explicit CA preset is trusted outside the workspace.
			path, ok := value.V.(string)
			if !ok {
				listener.Close()
				return nil, errors.New("invalid trust root preset")
			}
			data, err := os.ReadFile(path)
			if err != nil || x.workspace.WriteFile("preset-ca.pem", data, 0600) != nil {
				listener.Close()
				return nil, errors.New("cannot import trust root preset")
			}
			value.V = filepath.Join(x.tmp, "preset-ca.pem")
		}
		seeds[name] = value
	}
	x.vars.seed(seeds)
	if managed {
		x.startManagedRelay(listener)
		// The managed relay is cleaned up through the part registry. The
		// returned hook keeps the runner's server and HTTP teardown active.
		return func() {}, nil
	}
	return startRelay(listener, x.vars.storedString("server.listen")), nil
}

func listenTarget(addr string, managed bool) (net.Listener, error) {
	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return nil, errors.New("TCP listen failed")
	}
	if managed {
		tcp, ok := listener.Addr().(*net.TCPAddr)
		if !ok || !tcp.IP.IsLoopback() {
			_ = listener.Close()
			return nil, errors.New("managed listener must bind to loopback")
		}
	}
	return listener, nil
}

func startRelay(listener net.Listener, upstream string) func() {
	ctx, cancel := context.WithCancel(context.Background())
	var active sync.WaitGroup
	active.Go(func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			active.Go(func() { pipeConnection(ctx, conn, upstream) })
		}
	})
	return func() {
		cancel()
		listener.Close()
		active.Wait()
	}
}

func pipeConnection(ctx context.Context, client net.Conn, upstream string) {
	defer client.Close()
	dialer := net.Dialer{Timeout: 5 * time.Second}
	server, err := dialer.DialContext(ctx, "tcp", upstream)
	if err != nil {
		return
	}
	defer server.Close()
	stop := context.AfterFunc(ctx, func() {
		client.Close()
		server.Close()
	})
	defer stop()
	var flow sync.WaitGroup
	copyHalf := func(dst, src net.Conn) {
		_, _ = io.Copy(dst, src)
		_ = dst.(*net.TCPConn).CloseWrite()
	}
	flow.Go(func() { copyHalf(server, client) })
	copyHalf(client, server)
	flow.Wait()
}
