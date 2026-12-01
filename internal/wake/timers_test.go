package wake

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func TestTimerFallback(t *testing.T) {
	for _, reason := range []string{"missing", "unreadable", "invalid"} {
		t.Run(reason, func(t *testing.T) {
			local, _, state := startLocal(t)
			if reason != "missing" {
				dir := filepath.Join(state, "policy")
				makeOwnerDirs(t, dir)
				mode := os.FileMode(0600)
				if reason == "unreadable" {
					mode = 0644
				}
				path := filepath.Join(dir, conversation+".json")
				if reason == "unreadable" {
					// An unsafe file: a mode-0644 file on POSIX, an inherited
					// (unprotected) DACL on Windows.
					must(t, os.WriteFile(path, []byte("bad policy"), mode))
				} else {
					must(t, platform.WriteAtomic(path, []byte("bad policy"), mode))
				}
			}
			var log bytes.Buffer
			s := supervisor{conversation: conversation, second: time.Second, local: local, log: &diagnostic{out: &log}}
			if got := s.intervals(nil); got != (intervals{30 * time.Second, 30 * time.Second, 30}) {
				t.Fatal("incorrect fallback timer values")
			}
			s.intervals(nil)
			if strings.Count(log.String(), "\n") != 1 || !strings.Contains(log.String(), "("+reason+")") ||
				!strings.Contains(log.String(), "heartbeat 30 s, readiness 30 s") {
				t.Fatal("fallback did not log the reason exactly once")
			}
		})
	}
}

func TestJoinPolicyOverridesCachedTiming(t *testing.T) {
	local, _, state := startLocal(t)
	f := fakeBus{t: t, state: state}
	f.policy(2, 4)
	var log bytes.Buffer
	s := supervisor{conversation: conversation, second: time.Second, local: local, log: &diagnostic{out: &log}}
	if got := s.intervals(&expiry{3, 6}); got != (intervals{3 * time.Second, 6 * time.Second, 6}) {
		t.Fatal("cached policy overrode the in-hand join policy")
	}
	if got := s.intervals(nil); got != (intervals{2 * time.Second, 4 * time.Second, 4}) || log.Len() != 0 {
		t.Fatal("reconnect did not use cached policy")
	}
}

func TestReadinessTiming(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 4)
	p := startPeer(t, 100*time.Millisecond)
	p.handshake()
	nonce := confirmation(t, p.next())
	f.await("session.refresh", "", 2, time.Second)
	if len(f.requestsFor("observation.report", "wake_readiness")) != 0 {
		t.Fatal("readiness was reported before confirmation")
	}
	start := time.Now()
	runCandidate(t, nonce)
	reports := f.await("observation.report", "wake_readiness", 2, 2*time.Second)
	if first := reports[0].At.Sub(start); first > 360*time.Millisecond {
		t.Fatalf("first readiness was delayed by %v", first)
	}
	if interval := reports[1].At.Sub(reports[0].At); interval < 320*time.Millisecond || interval > 750*time.Millisecond {
		t.Fatalf("readiness interval was %v", interval)
	}
	p.input.Close()
	p.finish(0, f)
	if reports[0].Body["observation_id"] == reports[1].Body["observation_id"] {
		t.Fatal("readiness reused its id")
	}
	for _, report := range reports {
		checkObservation(t, report, "wake_readiness", "ready", 4)
	}
}

func TestAcknowledgementStartsReadinessBeforeHeartbeat(t *testing.T) {
	local, configDir, _ := startLocal(t)
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		peer := mcpPeer{out: make(chan outputLine)}
		reports := make(chan cli.Request, 4)
		policy := object{"digest": digest, "policy": object{"project": "example",
			"role": object{"role": "worker", "instructions": instructionsText}, "expiry": policyFixture(2, 4)}}
		data, err := json.Marshal(joinFixture(scopedIntent, "awaiting_acknowledgement", scopeFixture, nil, policy, nil))
		must(t, err)
		client := wakeTestClient{
			join: func(string, *cli.JoinScope) (cli.Reply, error) {
				return cli.Reply{Code: contract.CodeOK, Data: data}, nil
			},
			call: func(ctx context.Context, req cli.Request) (cli.Reply, error) {
				switch req.Operation {
				case "message.read":
					<-ctx.Done()
				case "observation.report":
					reports <- req
				}
				return cli.Reply{Code: contract.CodeOK}, nil
			},
		}
		s := supervisor{local: local, client: client, conversation: conversation, second: time.Second,
			peer: peer, log: &diagnostic{out: io.Discard}}
		go func() {
			session, _, policy, nonce := s.join(ctx, cli.Conversation{Project: "example", Role: "worker"})
			if ctx.Err() == nil {
				s.live(ctx, session, s.intervals(policy), nonce)
			}
		}()
		line := <-peer.out
		nonce := line.message.Params.(map[string]any)["meta"].(map[string]any)["channel_nonce"].(string)
		close(line.written)
		synctest.Wait()
		if len(reports) != 0 {
			t.Fatal("readiness was reported before acknowledgement")
		}

		// Publish local state in the order used by governance acknowledge.
		must(t, local.WriteNonce(conversation, nonce))
		session := object{"conversation_ref": conversation, "session": sessionID,
			"project": "example", "role": "worker", "bearer": sessionBearer}
		store, err := json.Marshal(object{"schema_version": 1, "origin": "https://bus.example.test", "hat": "example",
			"trust_root_sha256": digest, "operator": nil, "base": nil, "sessions": []object{session}, "pending": []object{}})
		must(t, err)
		makeOwnerDirs(t, configDir)
		must(t, platform.WriteAtomic(filepath.Join(configDir, "bearers.json"), store, 0600))

		time.Sleep(time.Second)
		synctest.Wait()
		if len(reports) != 1 {
			t.Fatal("expected one readiness report within one second of acknowledgement")
		}
		req := <-reports
		var report observation
		must(t, json.Unmarshal(req.Body, &report))
		if req.Conversation != conversation || report.Subject != "wake_readiness" || report.Value != "ready" || report.Interval != 4 {
			t.Fatal("readiness used the wrong conversation, value, or observation interval")
		}
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if len(reports) != 0 {
			t.Fatal("readiness repeated before the observation interval")
		}
		time.Sleep(2 * time.Second)
		synctest.Wait()
		if len(reports) != 1 {
			t.Fatal("readiness did not repeat at the observation interval")
		}
	})
}

var (
	observationID = regexp.MustCompile(`^o-[0-9a-z]{26}$`)
	wireTimestamp = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3}Z$`)
)

func checkObservation(t *testing.T, req busRequest, subject, value string, interval int) {
	t.Helper()
	id, _ := req.Body["observation_id"].(string)
	observed, _ := req.Body["observed_at"].(string)
	if req.Method != "POST" || req.Key != "" || !observationID.MatchString(id) || !wireTimestamp.MatchString(observed) ||
		len(req.Body) != 6 || req.Body["schema_version"] != float64(1) || req.Body["subject"] != subject ||
		req.Body["value"] != value || req.Body["interval_seconds"] != float64(interval) {
		t.Fatal("incorrect observation request")
	}
}

func TestIntentPollDelay(t *testing.T) {
	for _, tc := range []struct {
		name        string
		remaining   time.Duration
		finalPolled bool
		wantDelay   time.Duration
		wantFinal   bool
	}{
		{"heartbeat cap", 30 * time.Minute, false, 30 * time.Second, false},
		{"ten seconds", 10 * time.Second, false, 2500 * time.Millisecond, false},
		{"nominal floor", 3 * time.Second, false, time.Second, false},
		{"near expiry", 600 * time.Millisecond, false, 300 * time.Millisecond, true},
		{"one second intent", time.Second, false, 500 * time.Millisecond, true},
		{"after final poll", 500 * time.Millisecond, true, 500 * time.Millisecond, true},
		{"at deadline", 0, true, 0, true},
		{"past deadline", -time.Second, false, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			delay, final := intentPollDelay(tc.remaining, time.Second, 30*time.Second, tc.finalPolled)
			if delay != tc.wantDelay || final != tc.wantFinal {
				t.Fatalf("delay %v, final %t, want %v, %t", delay, final, tc.wantDelay, tc.wantFinal)
			}
		})
	}
}
