package run

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

const proxyTimeout = 2 * time.Second

type countingProxy struct {
	listener net.Listener
	url      string
	stopped  chan struct{}
	workers  sync.WaitGroup

	mu       sync.Mutex
	count    int
	open     map[net.Conn]struct{}
	barriers map[string]chan int
}

func startProxy() (*countingProxy, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, errors.New("cannot start proxy")
	}
	p := &countingProxy{listener: listener, url: "http://" + listener.Addr().String(),
		stopped: make(chan struct{}), open: make(map[net.Conn]struct{}), barriers: make(map[string]chan int)}
	p.workers.Go(p.accept)
	return p, nil
}

func (p *countingProxy) accept() {
	defer close(p.stopped)
	for {
		conn, err := p.listener.Accept()
		if err != nil {
			return
		}
		p.mu.Lock()
		address := conn.RemoteAddr().String()
		if accepted := p.barriers[address]; accepted != nil {
			delete(p.barriers, address)
			_ = conn.Close()
			accepted <- p.count
			p.mu.Unlock()
			continue
		}
		p.count++
		p.open[conn] = struct{}{}
		p.mu.Unlock()
		p.workers.Go(func() { p.respond(conn) })
	}
}

func (p *countingProxy) respond(conn net.Conn) {
	defer func() {
		_ = conn.Close()
		p.mu.Lock()
		delete(p.open, conn)
		p.mu.Unlock()
	}()
	_ = conn.SetDeadline(time.Now().Add(proxyTimeout))
	if _, err := http.ReadRequest(bufio.NewReaderSize(conn, 8<<10)); err == nil {
		_, _ = io.WriteString(conn, "HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
	}
}

func (p *countingProxy) close() error {
	_ = p.listener.Close()
	<-p.stopped
	p.mu.Lock()
	for conn := range p.open {
		_ = conn.Close()
	}
	p.mu.Unlock()
	p.workers.Wait()
	return nil
}

func (p *countingProxy) assert(ctx context.Context, want int) error {
	ctx, cancel := context.WithTimeout(ctx, proxyTimeout)
	defer cancel()
	timedOut := errors.New("proxy barrier timed out")
	accepted := make(chan int, 1)
	// Hold the lock until the dial's local address is registered. Accept can
	// return before DialContext does, but it cannot classify the socket yet.
	p.mu.Lock()
	conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", p.listener.Addr().String())
	if err != nil {
		p.mu.Unlock()
		return timedOut
	}
	address := conn.LocalAddr().String()
	p.barriers[address] = accepted
	p.mu.Unlock()
	defer conn.Close()

	// Leave canceled markers registered until Accept consumes them.
	// Accept snapshots the count at the marker, after draining earlier connections.
	var got int
	select {
	case got = <-accepted:
		if ctx.Err() != nil {
			return timedOut
		}
	case <-ctx.Done():
		return timedOut
	case <-p.stopped:
		return timedOut
	}
	if got != want {
		return fmt.Errorf("proxy saw %d connection(s), want %d", got, want)
	}
	return nil
}

type proxySlot struct {
	sync.Mutex
	proxy *countingProxy
}

func init() {
	register(registration{name: "proxy_start", handler: handleProxyStart})
	register(registration{name: "proxy_assert", handler: handleProxyAssert})
}

func handleProxyStart(_ context.Context, x *executor, step model.Step, _ []byte, _ string) error {
	var args struct{ Into string }
	if len(step.Harness.Args) != 0 && json.Unmarshal(step.Harness.Args, &args) != nil {
		return errors.New("invalid proxy arguments")
	}
	slot := x.state("proxy", func() any { return &proxySlot{} }).(*proxySlot)
	slot.Lock()
	defer slot.Unlock()
	if slot.proxy != nil {
		return errors.New("proxy already started")
	}
	p, err := startProxy()
	if err != nil {
		return err
	}
	slot.proxy = p
	x.cleanup(p.close)
	return x.bind(args.Into, p.url)
}

func handleProxyAssert(ctx context.Context, x *executor, step model.Step, _ []byte, _ string) error {
	var args struct{ Connections *int }
	if json.Unmarshal(step.Harness.Args, &args) != nil || args.Connections == nil || *args.Connections < 0 {
		return errors.New("invalid proxy arguments")
	}
	slot := x.state("proxy", func() any { return &proxySlot{} }).(*proxySlot)
	slot.Lock()
	p := slot.proxy
	slot.Unlock()
	if p == nil {
		return errors.New("proxy not started")
	}
	return p.assert(ctx, *args.Connections)
}
