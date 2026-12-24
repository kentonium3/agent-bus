package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const wpConversation = "example-conversation"

var (
	wpSession = "s-" + strings.Repeat("1", 26)
	wpIntent  = "j-" + strings.Repeat("2", 26)
	wpBase    = "c-" + strings.Repeat("3", 26)
	wpAgent   = "a-" + strings.Repeat("4", 26)
)

func wpFake(t *testing.T, response func(*http.Request) (int, []byte)) tlsFixture {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	ca, _ := testCertificates(t)
	fixture := fileFixture(t, configFixture(), ca)
	previous := writeDial
	writeDial = func(context.Context, target) (net.Conn, error) {
		conn := &memoryConn{}
		conn.write = func(wire []byte) (int, error) {
			req, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(wire)))
			if err != nil {
				t.Fatal(err)
			}
			defer req.Body.Close()
			status, data := response(req)
			conn.reply = strings.NewReader("")
			if status != 0 {
				conn.reply = io.MultiReader(strings.NewReader(fmt.Sprintf("HTTP/1.1 %d Test\r\nContent-Length: %d\r\n\r\n", status, len(data))), bytes.NewReader(data))
			}
			return len(wire), nil
		}
		return conn, nil
	}
	t.Cleanup(func() { writeDial = previous })
	return fixture
}

// wpExpiry is the expiry every ok session.refresh carries (D103).
var wpExpiry = map[string]any{"session_lease_seconds": 90, "heartbeat_seconds": 2, "retirement_seconds": 300,
	"observation_interval_seconds": 2, "handover_lease_seconds": 30, "join_intent_seconds": 90, "launch_join_seconds": 90, "stall_not_begun_seconds": 180}

func wpOK(op string, data any) []byte {
	return contract.Envelope(op, contract.Result{Code: contract.CodeOK, Data: data})
}

func wpRefused(op string, code contract.Code) []byte {
	r := contract.Refuse(code)
	if code == contract.CodeBusy {
		r.RetryAfter = 1
	}
	return contract.RefusalEnvelope(op, r)
}

func wpMain(t *testing.T, stdin string, args ...string) (int, []byte, string) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	return wpRun(t, stdin, args...)
}

// wpRun is wpMain in the home folder that the test already set.
func wpRun(t *testing.T, stdin string, args ...string) (int, []byte, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	exit := Main(append(args, "--json"), strings.NewReader(stdin), &stdout, &stderr)
	return exit, stdout.Bytes(), stderr.String()
}

func wpAttempt(t *testing.T, l *Local, raw []byte) attemptRecord {
	t.Helper()
	var env struct{ Attempt string }
	if err := json.Unmarshal(raw, &env); err != nil || env.Attempt == "" {
		t.Fatal("missing attempt in envelope")
	}
	a, err := l.readAttempt(env.Attempt)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func wpAssertRedacted(t *testing.T, stdout []byte, stderr string, secrets ...string) {
	t.Helper()
	for _, s := range secrets {
		if s != "" && (bytes.Contains(stdout, []byte(s)) || strings.Contains(stderr, s)) {
			t.Error("write output exposed a credential")
		}
	}
}

func TestAttemptRecordReplayAndDiscard(t *testing.T) {
	var requests int
	var firstBody []byte
	var key string
	codes := []contract.Code{contract.CodeForbidden, contract.CodeBusy, contract.CodeCouldNotCheck}
	fixture := wpFake(t, func(r *http.Request) (int, []byte) {
		requests++
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Error(err)
		}
		if requests == 1 {
			firstBody, key = body, r.Header.Get("Idempotency-Key")
			return 201, wpOK("message.send", map[string]any{})
		}
		if !bytes.Equal(firstBody, body) || r.Header.Get("Idempotency-Key") != key {
			t.Error("replay changed the retained request")
		}
		code := codes[requests-2]
		return contract.HTTPStatus(code, 201), wpRefused("message.send", code)
	})
	args := []string{"message", "send", "--conversation", wpConversation, "--kind", "question", "--to", wpSession, "--to", "role:worker", "--body-file", "-"}
	exit, raw, stderr := wpMain(t, "example message", args...)
	a := wpAttempt(t, fixture.local, raw)
	if exit != 3 || a.State != "unknown" || len(a.Ref) != 10 || !attemptRef.Pattern.MatchString(a.Ref) ||
		len(key) != 43 || !retryKey.Pattern.MatchString(key) || key != a.Key || a.Scope.Session == nil {
		t.Fatalf("invalid attempt metadata, exit %d", exit)
	}
	var body map[string]json.RawMessage
	_ = json.Unmarshal(firstBody, &body)
	if fieldString(body, "body") != "example message" || fieldString(body, "session") != *a.Scope.Session ||
		fieldString(body, "project") != "project" {
		t.Fatal("wire intent omitted the body or membership")
	}
	body["to"] = jsonValue([]string{"role:worker", wpSession})
	digest, err := contract.IntentSHA256("message.send", jsonValue(body))
	if err != nil || digest != a.Digest {
		t.Fatal("attempt digest differs from normalized intent")
	}
	wpAssertRedacted(t, raw, stderr, key, "example-session")
	path := fixture.local.attemptFile(a.Ref)
	for path, mode := range map[string]os.FileMode{path: 0600, filepath.Dir(path): 0700} {
		if ownerOnlyMode(path, mode) != nil {
			t.Fatal("attempt path has wrong permissions")
		}
	}
	replay := []string{"message", "send", "--attempt", a.Ref}
	for _, forbidden := range [][]string{{"--kind", "progress"}, {"--retry-key-file", "-"}} {
		if exit, _, _ := wpMain(t, "", append(replay, forbidden...)...); exit != 2 || requests != 1 {
			t.Fatal("invalid replay options reached transport")
		}
	}
	for _, code := range codes {
		exit, raw, stderr := wpMain(t, "", replay...)
		got := wpAttempt(t, fixture.local, raw)
		if exit != contract.ExitCode(code) || got.State != "pending_reconciliation" || got.Key != a.Key ||
			!bytes.Contains(raw, []byte("agent-bus message send --attempt "+a.Ref)) {
			t.Fatalf("failed replay did not keep attempt for %s", code)
		}
		wpAssertRedacted(t, raw, stderr, key, "example-session")
	}
	exit, raw, _ = wpMain(t, "", append(replay, "--discard")...)
	want := wpOK("message.send", map[string]any{"attempt": a.Ref, "effects": []map[string]string{{"kind": "attempt", "target": a.Ref, "result": "applied"}}})
	if exit != 0 || !bytes.Equal(bytes.TrimSpace(raw), want) || requests != 4 {
		t.Fatal("discard failed or sent a request")
	}
	if exit, _, _ := wpMain(t, "", replay...); exit != 2 || requests != 4 {
		t.Fatal("discarded reference remained usable")
	}
}

func TestRetryKeyFile(t *testing.T) {
	const key = "example-key-for-retry"
	var requests int
	fixture := wpFake(t, func(r *http.Request) (int, []byte) {
		requests++
		if r.Header.Get("Idempotency-Key") != key {
			t.Error("wrong retry key")
		}
		return 409, wpRefused("session.refresh", contract.CodeRetryKeyReused)
	})
	path := filepath.Join(t.TempDir(), "key")
	if err := platform.WriteAtomic(path, []byte(key+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	args := []string{"session", "refresh", "--conversation", wpConversation, "--retry-key-file"}
	exit, raw, stderr := wpMain(t, "", append(args, path)...)
	if exit != 2 || !bytes.Contains(raw, []byte("retry_key_reused")) || requests != 1 {
		t.Fatal("valid key did not reach server")
	}
	wpAssertRedacted(t, raw, stderr, key, path, "example-session")
	entries, err := os.ReadDir(filepath.Dir(fixture.local.attemptFile("")))
	if err != nil || len(entries) != 0 {
		t.Fatal("first server refusal left an attempt")
	}
	symlink := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(path, symlink); err == nil {
		if exit, raw, _ := wpMain(t, "", append(args, symlink)...); exit != 2 || !bytes.Contains(raw, []byte("retry_key_file")) {
			t.Fatal("symlink retry key accepted")
		}
	}
	if runtime.GOOS != "windows" {
		if err := os.Chmod(path, 0640); err != nil {
			t.Fatal(err)
		}
		if exit, raw, _ := wpMain(t, "", append(args, path)...); exit != 2 || !bytes.Contains(raw, []byte("retry_key_file")) || requests != 1 {
			t.Fatal("unsafe key reached server")
		}
	}
}

func TestPartialWriteRetainsAttempt(t *testing.T) {
	var committed int
	var key string
	fixture := wpFake(t, func(r *http.Request) (int, []byte) {
		committed++
		key = r.Header.Get("Idempotency-Key")
		return 200, wpOK("session.refresh", map[string]any{"session": wpSessionView(wpSession, "idle"), "expiry": wpExpiry})
	})
	replayDial := writeDial
	conn := &memoryConn{write: func([]byte) (int, error) { return 1, io.ErrUnexpectedEOF }}
	writeDial = conn.dial
	exit, raw, stderr := wpMain(t, "", "session", "refresh", "--conversation", wpConversation)
	a := wpAttempt(t, fixture.local, raw)
	if exit != 3 || a.State != "unknown" || !bytes.Contains(raw, []byte("outcome_unknown")) {
		t.Fatal("partial request lost its attempt")
	}
	wpAssertRedacted(t, raw, stderr, a.Key, "example-session")
	writeDial = replayDial
	exit, raw, stderr = wpMain(t, "", "session", "refresh", "--attempt", a.Ref)
	if exit != 0 || committed != 1 || key != a.Key {
		t.Fatal("partial-write replay did not commit exactly once with the retained key")
	}
	wpAssertRedacted(t, raw, stderr, a.Key, "example-session")
}

func TestConcurrentBearerSweepPreservesJoin(t *testing.T) {
	for _, stage := range []string{"pending", "recorded"} {
		t.Run(stage, func(t *testing.T) {
			var requests int
			fixture := wpFake(t, func(r *http.Request) (int, []byte) {
				requests++
				return 200, wpOK("session.join", wpJoinResult("awaiting_acknowledgement", nil, nil, nil))
			})
			wpSetBase(t, fixture.local, false)
			second := NewLocal(fixture.local.configDir, fixture.local.stateDir)
			swept := false
			crashPoint = func(point string) {
				if point == stage {
					wpAddPending(t, second, "otherjoin")
					swept = true
				}
			}
			t.Cleanup(func() { crashPoint = nil })
			exit, raw, stderr := wpMain(t, "", "session", "join", "--conversation", wpConversation)
			if !swept || exit != 0 || requests != 1 {
				t.Fatalf("join did not succeed after concurrent sweep at %s (exit %d, requests %d)", stage, exit, requests)
			}
			wpAssertRedacted(t, raw, stderr, "example-base")
			entries, err := os.ReadDir(filepath.Dir(fixture.local.attemptFile("")))
			if err != nil || len(entries) != 0 {
				t.Fatal("settlement left an attempt")
			}
			st, err := fixture.local.loadBearers()
			if err != nil || len(st.Pending) != 2 || st.pending("otherjoin") == nil {
				t.Fatal("store lost a conversation's pending credential")
			}
		})
	}
}

// Risk: a second process replays an attempt between the first command's save
// of the record and its send, so the request goes out twice and the first
// command can delete a record the second still needs (agent-bus#283).
func TestConcurrentAttemptWaitsForFirstCommand(t *testing.T) {
	var requests atomic.Int32
	fixture := wpFake(t, func(*http.Request) (int, []byte) {
		requests.Add(1)
		return 200, wpOK("session.refresh", map[string]any{"session": wpSessionView(wpSession, "idle"), "expiry": wpExpiry})
	})
	second := NewLocal(fixture.local.configDir, fixture.local.stateDir)
	done := make(chan struct{})
	var secondErr error
	probed, started := error(nil), false
	crashPoint = func(point string) {
		if point != "recorded" || started {
			return
		}
		started = true
		a := wpSingleAttempt(t, second)
		// The record is visible now, so the first command must already hold its lock.
		var probe func() error
		if probe, probed = platform.LockWithin(filepath.Join(second.stateDir, platform.AttemptLocksDir, a.Ref+platform.AttemptLockSuffix), false, 0); probed == nil {
			_ = probe()
		}
		cmd, _ := commandFor(a.Operation)
		// The second client runs in its own goroutine: in this one it would wait for itself.
		go func() {
			defer close(done)
			_, secondErr = NewClient(second, nil).replay(context.Background(), a.Ref, cmd, false, nil, sessionEntry{})
		}()
	}
	t.Cleanup(func() { crashPoint = nil })
	exit, _, _ := wpMain(t, "", "session", "refresh", "--conversation", wpConversation)
	if !started {
		t.Fatal("the command never published its record")
	}
	<-done
	if exit != 0 || !errors.Is(probed, platform.ErrLockTimeout) {
		t.Fatalf("the first command returned exit %d; its attempt lock at the visible record: %v", exit, probed)
	}
	// The first command settled its record, so the second finds none and sends nothing.
	refusal, _ := errors.AsType[*contract.Refusal](secondErr)
	if refusal == nil || refusal.Code != contract.CodeUsageInvalid || requests.Load() != 1 {
		t.Fatalf("the second client did not run after the first ended: %d requests, error %v", requests.Load(), secondErr)
	}
}

func crashWP12At(t *testing.T, stage string, work func()) {
	t.Helper()
	marker := errors.New("simulated crash")
	crashPoint = func(point string) {
		if point == stage {
			panic(marker)
		}
	}
	defer func() {
		crashPoint = nil
		if recover() != marker {
			t.Fatalf("missed publication %s", stage)
		}
	}()
	work()
}

func TestUnusableSuccessReplaysAndSettles(t *testing.T) {
	view := wpSessionView(wpSession, "idle")
	for _, tc := range []struct {
		name   string
		status int
		body   []byte
		code   contract.Code
	}{
		{"missing-result-fields", 200, wpOK("session.refresh", map[string]any{}), contract.CodeOutcomeUnknown},
		{"wrong-success-status", 201, wpOK("session.refresh", map[string]any{"session": view}), contract.CodeOutcomeUnknown},
		{"wrong-operation", 200, wpOK("session.join", map[string]any{}), contract.CodeOutcomeUnknown},
		{"first-uncertain", 500, wpRefused("session.refresh", contract.CodeInternalError), contract.CodeInternalError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var requests int
			var key string
			f := wpFake(t, func(req *http.Request) (int, []byte) {
				requests++
				if requests == 1 {
					key = req.Header.Get("Idempotency-Key")
					return tc.status, tc.body
				}
				if key != req.Header.Get("Idempotency-Key") {
					t.Error("successful replay used another key")
				}
				return 200, wpOK("session.refresh", map[string]any{"session": view, "expiry": wpExpiry, "addition": "example"})
			})
			exit, raw, stderr := wpMain(t, "", "session", "refresh", "--conversation", wpConversation)
			a := wpAttempt(t, f.local, raw)
			if exit != 3 || a.State != "unknown" || !bytes.Contains(raw, []byte(tc.code)) {
				t.Fatal("unusable or uncertain reply settled")
			}
			wpAssertRedacted(t, raw, stderr, key, "example-session")
			exit, raw, stderr = wpMain(t, "", "session", "refresh", "--attempt", a.Ref)
			if exit != 0 || requests != 2 || !bytes.Contains(raw, []byte("addition")) {
				t.Fatal("usable replay did not retain additive result or settle")
			}
			if _, err := f.local.readAttempt(a.Ref); !os.IsNotExist(err) {
				t.Fatal("successful replay left a record")
			}
			wpAssertRedacted(t, raw, stderr, key, "example-session")
		})
	}
}
