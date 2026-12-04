//go:build contractclock

package clockwire

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/kentonium3/agent-bus/internal/api"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/wake"
)

// Candidate adds the timing bridge only to a tagged, runner-managed process.
func Candidate(config func(string) api.Config, attach func([]string, io.Reader, io.Writer, io.Writer) int) (
	func(string) api.Config, platform.Clock, func([]string, io.Reader, io.Writer, io.Writer) int,
) {
	wire := Wire(os.Getenv(Env))
	if wire == "" {
		return config, nil, attach
	}
	config = func(root string) api.Config {
		return api.Config{Root: root, Clock: wire, PollClock: contractPollClock(wire), RunSweeper: contractSweeper(wire),
			ProviderProof: func(reference, kind, key string, epoch uint64) bool {
				if !proofReference.MatchString(reference) {
					return false
				}
				switch kind {
				case "provider_received", "provider_rejected", "provider_idempotent":
				default:
					return false
				}
				raw, err := platform.ReadOwnerFile(filepath.Join(string(wire), reference+"."+kind))
				return err == nil && string(raw) == fmt.Sprintf("%s %d", key, epoch)
			},
		}
	}
	var clock platform.Clock = wire
	if os.Getenv(ElapsedEnv) == "1" {
		clock = elapsedClock{wire.Now(), time.Now()}
	}
	attach = func(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
		timing := wake.AttachTiming{Now: wire.Now, Dispatch: fixtureDispatch(os.Getenv("AGENT_BUS_CONTRACT_HANDOVER"))}
		if pulse := os.Getenv(RefreshEnv); pulse != "" && markerName.MatchString(pulse) {
			timing.OnRefresh = func(at time.Time) { _ = wire.Mark(pulse, at) }
		}
		return wake.MainWithTiming(args, stdin, stdout, stderr, timing)
	}
	return config, clock, attach
}

// The consent vectors let the CLI seat waiter reach its controller-issued
// deadline while the original reservation is still live on the controller.
type elapsedClock struct{ at, start time.Time }

func (c elapsedClock) Now() time.Time { return c.at.Add(time.Since(c.start)) }

func fixtureDispatch(endpoint string) wake.ProviderDispatch {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "http" || u.Hostname() != "127.0.0.1" || u.Port() == "" || u.User != nil {
		return nil
	}
	client := &http.Client{Transport: &http.Transport{
		DialContext: (&net.Dialer{Timeout: time.Second}).DialContext,
	}, Timeout: time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	return func(ctx context.Context, delivery, key string, epoch uint64) bool {
		raw, _ := json.Marshal(struct {
			Delivery, Key string
			Epoch         uint64
		}{delivery, key, epoch})
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
		if err != nil {
			return false
		}
		reply, err := client.Do(request)
		if err != nil {
			return false
		}
		_ = reply.Body.Close()
		return reply.StatusCode == http.StatusNoContent
	}
}

var proofReference = regexp.MustCompile(`^example-(job|receipt)-[0-9]+$`)

var markerName = regexp.MustCompile(`^[a-z]+-[0-9]+$`)

type pollClock struct {
	Wire
	id string
}

func contractPollClock(wire Wire) func(*http.Request) platform.PollClock {
	return func(r *http.Request) platform.PollClock {
		id := r.Header.Get(PollHeader)
		if !markerName.MatchString(id) {
			return nil
		}
		return pollClock{Wire: wire, id: id}
	}
}

func (p pollClock) AfterScan(ctx context.Context) error {
	if err := p.Mark(p.id+"-held", p.Now()); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	_, err := p.Wait(ctx, p.id+"-release", time.Time{})
	return err
}

func (p pollClock) WaitUntil(ctx context.Context, deadline time.Time) <-chan error {
	done := make(chan error, 1)
	if err := p.Mark(p.id+"-waiting", deadline); err != nil {
		done <- err
		return done
	}
	go func() {
		_, err := p.Wait(ctx, Time, deadline)
		done <- err
	}()
	return done
}

func (p pollClock) Finished(at time.Time) error {
	return p.Mark(p.id+"-finished", at)
}

func contractSweeper(wire Wire) func(context.Context, func(time.Time) error) error {
	return func(ctx context.Context, sweep func(time.Time) error) error {
		at := wire.Now()
		if err := sweep(at); err != nil {
			return err
		}
		if err := wire.Mark(Swept, at); err != nil {
			return err
		}
		if err := wire.Mark(Controller, at); err != nil {
			return err
		}
		for {
			next, err := wire.Wait(ctx, Sweep, at.Add(time.Nanosecond))
			if err != nil {
				return err
			}
			if err := sweep(next); err != nil {
				return err
			}
			if err := wire.Mark(Swept, next); err != nil {
				return err
			}
			at = next
		}
	}
}
