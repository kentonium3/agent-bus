package cli

import (
	"bufio"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const sigTime = "2026-01-01T00:00:00.000Z"

var (
	sigProducer = "c-" + strings.Repeat("5", 26)
	sigSecret   = strings.Repeat("P", 43)
	sigIssue    = []string{"signal", "issue", "--name", "ups", "--type", "power", "--secret-out"}
)

func sigProducerView(valid bool, reason any) map[string]any {
	return map[string]any{"id": sigProducer, "name": "ups", "types": []string{"power"}, "issued_at": sigTime, "valid": valid, "reason": reason}
}

func sigEmitted(code contract.Code, level string) []byte {
	return contract.Envelope("signal.emit", contract.Result{Code: code, Data: map[string]any{
		"signal": map[string]any{"type": "power", "level": level, "reported": level, "episode": 1,
			"deadline": nil, "expires_at": nil, "settling": nil},
		"effect": "none", "short_warning": false,
	}})
}

// sigHookHome is the hook's account: a client configuration and the CA file,
// with no bearer store and no state folder. The bus is a TLS listener on
// loopback.
func sigHookHome(t *testing.T, handler http.HandlerFunc) *Local {
	t.Helper()
	listener := listenLoopback(t)
	ca, cert := testCertificates(t)
	server := &httptest.Server{Listener: listener, Config: &http.Server{Handler: handler},
		TLS: &tls.Config{Certificates: []tls.Certificate{cert}}}
	server.StartTLS()
	t.Cleanup(server.Close)
	localFixture(t)
	local, err := DefaultLocal()
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	cfg := configFixture()
	cfg.Connect, cfg.ResponseTimeoutSeconds = &addr, 1
	cfg.Origin += fmt.Sprintf(":%d", listener.Addr().(*net.TCPAddr).Port)
	cfg.TrustRootFile = filepath.Join(t.TempDir(), "trust.crt")
	if err := errors.Join(os.WriteFile(cfg.TrustRootFile, ca, 0600), local.WriteConfig(cfg, ca)); err != nil {
		t.Fatal(err)
	}
	return local
}

func sigCredentialFile(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "producer")
	if err := platform.WriteAtomic(path, []byte(sigSecret+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func sigRun(t *testing.T, clock platform.Clock, args ...string) (int, string, string) {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	var stdout, stderr bytes.Buffer
	exit := MainWithClock(args, strings.NewReader(""), &stdout, &stderr, nil, clock)
	return exit, stdout.String(), stderr.String()
}

func sigCode(t *testing.T, stdout string) contract.Code {
	t.Helper()
	var envelope struct{ Code contract.Code }
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil {
		t.Fatalf("stdout is not one envelope: %v", err)
	}
	return envelope.Code
}

// Risk: the producer's secret is printed, is sent to the bus, or is left
// somewhere other than the one owner-only file the admin named.
func TestSignalIssueWritesTheSecretOnce(t *testing.T) {
	var hash string
	f := wpFake(t, func(r *http.Request) (int, []byte) {
		body := wpBody(t, r)
		hash = fieldString(body, "bearer_sha256")
		var types []string
		_ = json.Unmarshal(body["types"], &types)
		if r.URL.Path != "/v1/signal/issue" || r.Header.Get("Authorization") != "Bearer example-operator" ||
			r.Header.Get("Idempotency-Key") == "" || fieldString(body, "name") != "ups" || !slices.Equal(types, []string{"power"}) || len(body) != 4 {
			t.Error("signal issue sent the wrong route, credential, key or body")
		}
		return 201, wpOK("signal.issue", map[string]any{"producer": sigProducerView(true, nil)})
	})
	path := filepath.Join(t.TempDir(), "producer")
	exit, stdout, stderr := wpMain(t, "", append(slices.Clone(sigIssue), path)...)
	data, err := platform.ReadOwnerFile(path)
	secret := strings.TrimSuffix(string(data), "\n")
	if exit != 0 || err != nil || !retryKey.Pattern.MatchString(secret) || sha256Hex([]byte(secret)) != hash {
		t.Fatalf("exit %d, read error %v: the file does not hold the secret whose hash was sent", exit, err)
	}
	wpAssertRedacted(t, stdout, stderr, secret)
	st, err := f.local.loadBearers()
	entries, listErr := os.ReadDir(filepath.Dir(f.local.attemptFile("")))
	if err != nil || listErr != nil || len(entries) != 0 || len(st.Pending) != 0 {
		t.Fatal("a finished issue left a copy of the secret or an attempt behind")
	}
}

// Risk: a refused issue leaves a secret file that looks installed, and a lost
// answer loses the only copy of a secret the bus accepted.
func TestSignalIssueRefusedAndLostAnswer(t *testing.T) {
	requests := 0
	var first map[string]json.RawMessage
	var key string
	answer := func(r *http.Request) (int, []byte) { return 403, wpRefused("signal.issue", contract.CodeForbidden) }
	f := wpFake(t, func(r *http.Request) (int, []byte) { requests++; return answer(r) })
	path := filepath.Join(t.TempDir(), "producer")
	args := append(slices.Clone(sigIssue), path)

	exit, _, _ := wpMain(t, "", args...)
	st, err := f.local.loadBearers()
	if _, missing := os.Lstat(path); exit != 2 || !errors.Is(missing, os.ErrNotExist) || err != nil || len(st.Pending) != 0 {
		t.Fatalf("refused issue: exit %d, file error %v, %d pending secrets", exit, missing, len(st.Pending))
	}

	answer = func(r *http.Request) (int, []byte) {
		first, key = wpBody(t, r), r.Header.Get("Idempotency-Key")
		return 0, nil
	}
	exit, raw, stderr := wpMain(t, "", args...)
	a := wpAttempt(t, f.local, raw)
	if _, missing := os.Lstat(path); exit != 3 || sigCode(t, string(raw)) != contract.CodeOutcomeUnknown || !errors.Is(missing, os.ErrNotExist) {
		t.Fatalf("lost answer: exit %d, file error %v", exit, missing)
	}
	st, _ = f.local.loadBearers()
	if len(st.Pending) != 1 {
		t.Fatal("the lost answer did not keep the secret for recovery")
	}
	wpAssertRedacted(t, raw, stderr, st.Pending[0].Bearer)

	answer = func(r *http.Request) (int, []byte) {
		if r.Header.Get("Idempotency-Key") != key || fieldString(wpBody(t, r), "bearer_sha256") != fieldString(first, "bearer_sha256") {
			t.Error("the recovery changed the retry key or the secret")
		}
		return 201, wpOK("signal.issue", map[string]any{"producer": sigProducerView(true, nil)})
	}
	exit, raw, stderr = wpMain(t, "", "signal", "issue", "--attempt", a.Ref)
	data, err := platform.ReadOwnerFile(path)
	secret := strings.TrimSuffix(string(data), "\n")
	if exit != 0 || err != nil || sha256Hex([]byte(secret)) != fieldString(first, "bearer_sha256") || requests != 3 {
		t.Fatalf("recovery: exit %d, read error %v, %d requests", exit, err, requests)
	}
	wpAssertRedacted(t, raw, stderr, secret)
}

// Risk: --secret-out names a file in the client's own folders and the new
// secret replaces the admin's credentials.
func TestSignalIssueRefusesClientFolder(t *testing.T) {
	for name, path := range map[string]func(*Local) string{
		"client folder": func(l *Local) string { return l.bearerFile() },
		"seat profile": func(*Local) string {
			return wpPlant(t, filepath.Join(wpHome(t), ".ab-tmux", "agent-x", "agent-bus", "bearers.json"))
		},
	} {
		t.Run(name, func(t *testing.T) {
			requests := 0
			f := wpFake(t, func(*http.Request) (int, []byte) { requests++; return 0, nil })
			out := path(f.local)
			before := wpClientFiles(t, f.local)
			exit, raw, _ := wpRun(t, "", append(slices.Clone(sigIssue), out)...)
			if exit != 2 || sigCode(t, string(raw)) != contract.CodeUnsafeLocation || requests != 0 || !maps.Equal(before, wpClientFiles(t, f.local)) {
				t.Fatalf("exit %d, %d requests: a secret file inside a client folder was not refused cleanly", exit, requests)
			}
		})
	}
}

// Risk: the revoke names the wrong member, or goes out without a retry key.
func TestSignalRevoke(t *testing.T) {
	wpFake(t, func(r *http.Request) (int, []byte) {
		body := wpBody(t, r)
		if r.URL.Path != "/v1/signal/revoke" || r.Header.Get("Authorization") != "Bearer example-operator" ||
			r.Header.Get("Idempotency-Key") == "" || fieldString(body, "producer") != sigProducer || len(body) != 2 {
			t.Error("signal revoke sent the wrong route, credential, key or body")
		}
		return 200, wpOK("signal.revoke", map[string]any{"producer": sigProducerView(false, "revoked"),
			"effects": []map[string]string{{"kind": "credential", "target": sigProducer, "result": "applied"}}})
	})
	if exit, raw, _ := wpMain(t, "", "signal", "revoke", "--producer", sigProducer); exit != 0 || sigCode(t, string(raw)) != contract.CodeOK {
		t.Fatalf("exit %d: %s", exit, raw)
	}
}

// Risk: the hook's account needs more than its own secret (FR-001): emit reads
// the admin's credential store, sends an operator or agent credential, or
// leaves a file behind in an account that should hold nothing.
func TestSignalEmitNeedsOnlyConfigurationAndCredentialFile(t *testing.T) {
	for _, stored := range []bool{false, true} {
		t.Run(fmt.Sprintf("store=%t", stored), func(t *testing.T) {
			requests := 0
			local := sigHookHome(t, func(w http.ResponseWriter, r *http.Request) {
				requests++
				body := wpBody(t, r)
				var seconds int
				_ = json.Unmarshal(body["deadline_seconds"], &seconds)
				if r.Method != post || r.URL.Path != "/v1/signal/emit" || r.Header.Get("Authorization") != "Bearer "+sigSecret ||
					r.Header.Get("Idempotency-Key") != "" || fieldString(body, "type") != "power" || fieldString(body, "level") != "urgent" ||
					fieldString(body, "observed_at") != sigTime || seconds != 600 || len(body) != 5 {
					t.Error("signal emit sent the wrong route, credential, header or body")
				}
				_, _ = w.Write(sigEmitted(contract.CodeOK, "urgent"))
			})
			if stored {
				cfg, _ := local.ReadConfig()
				ca, _ := os.ReadFile(cfg.TrustRootFile)
				if err := local.updateBearers(func(st *bearerStore) error {
					st.Origin, st.Hat, st.TrustRootSHA256 = cfg.Origin, cfg.Hat, sha256Hex(ca)
					st.Operator = &operatorEntry{Bearer: "example-operator"}
					st.Base = &baseEntry{wpBase, wpAgent, "example-base"}
					return nil
				}); err != nil {
					t.Fatal(err)
				}
			}
			credential := sigCredentialFile(t)
			before := wpClientFiles(t, local, filepath.Dir(credential))
			clock := &waitClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
			exit, stdout, stderr := sigRun(t, clock, "signal", "emit", "--type", "power", "--level", "urgent",
				"--deadline-seconds", "600", "--credential-file", credential, "--json")
			if exit != 0 || requests != 1 || sigCode(t, stdout) != contract.CodeOK {
				t.Fatalf("exit %d, %d requests: %s", exit, requests, stdout)
			}
			wpAssertRedacted(t, []byte(stdout), stderr, sigSecret)
			if !maps.Equal(before, wpClientFiles(t, local, filepath.Dir(credential))) {
				t.Error("signal emit created or changed a file")
			}
			if _, err := os.Lstat(local.bearerFile()); !stored && !errors.Is(err, os.ErrNotExist) {
				t.Error("signal emit created a credential store")
			}
		})
	}
}

// Risk: a secret file that other accounts can read is used anyway, or a bad
// file's content reaches the output (NFR-004).
func TestSignalEmitRefusesUnsafeCredentialFile(t *testing.T) {
	requests := 0
	sigHookHome(t, func(http.ResponseWriter, *http.Request) { requests++ })
	dir := t.TempDir()
	files := map[string]string{"missing": "", "not a secret": "short\n"}
	if runtime.GOOS != "windows" {
		files["readable by others"] = sigSecret + "\n"
	}
	for name, content := range files {
		path := filepath.Join(dir, strings.ReplaceAll(name, " ", "-"))
		if content != "" {
			mode := os.FileMode(0600)
			if name == "readable by others" {
				mode = 0644
			}
			if err := errors.Join(os.WriteFile(path, []byte(content), mode), os.Chmod(path, mode)); err != nil {
				t.Fatal(err)
			}
		}
		exit, stdout, stderr := sigRun(t, nil, "signal", "emit", "--type", "power", "--level", "clear", "--credential-file", path, "--json")
		if exit != 2 || sigCode(t, stdout) != contract.CodeCredentialMissing || requests != 0 {
			t.Errorf("%s: exit %d, %d requests: %s", name, exit, requests, stdout)
		}
		wpAssertRedacted(t, []byte(stdout), stderr, sigSecret, "short")
	}
}

// Risk: a report the bus must refuse (a missing or unwanted deadline, an
// unknown level) is sent and retried instead of failing at once.
func TestSignalEmitGrammar(t *testing.T) {
	for _, tc := range []struct {
		options string
		valid   bool
	}{
		{"--level urgent --deadline-seconds 600", true},
		{"--level notice", true},
		{"--level clear", true},
		{"--level urgent", false},
		{"--level notice --deadline-seconds 600", false},
		{"--level clear --deadline-seconds 600", false},
		{"--level unknown", false},
		{"--level urgent --deadline-seconds soon", false},
		{"--deadline-seconds 600", false},
	} {
		args := append([]string{"signal", "emit", "--type", "power", "--credential-file", "example"}, strings.Fields(tc.options)...)
		_, refusal := parseArgs(args)
		if tc.valid != (refusal == nil) || refusal != nil && (refusal.Code != contract.CodeUsageInvalid || refusal.Command != "agent-bus signal emit --help") {
			t.Errorf("%q: valid = %t, want %t", tc.options, refusal == nil, tc.valid)
		}
	}
}

// sigFlakyBus is a bus that the fake dialer reaches as script says: "refuse"
// the connection, "drop" the answer after applying the report, or "answer".
// A report it has already applied is answered unchanged, as the bus does.
type sigFlakyBus struct {
	script  func(try int) string
	answer  func() (int, []byte)
	tries   int
	reports [][]byte
	applied int
}

func (b *sigFlakyBus) install(t *testing.T) *waitClock {
	t.Helper()
	clock := &waitClock{now: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	dial, pause := readDial, emitPause
	t.Cleanup(func() { readDial, emitPause = dial, pause })
	emitPause = func(_ context.Context, wait time.Duration) {
		if wait != 2*time.Second {
			t.Errorf("waited %s between tries, want 2s", wait)
		}
		clock.now = clock.now.Add(wait)
	}
	readDial = func(context.Context, target) (net.Conn, error) {
		b.tries++
		step := b.script(b.tries)
		if step == "refuse" {
			return nil, errors.New("connection refused")
		}
		conn := &memoryConn{}
		conn.write = func(wire []byte) (int, error) {
			req, err := http.ReadRequest(bufio.NewReader(bytes.NewReader(wire)))
			if err != nil {
				t.Fatal(err)
			}
			report, _ := io.ReadAll(req.Body)
			status, body := 200, sigEmitted(contract.CodeUnchanged, "notice")
			if b.answer != nil {
				status, body = b.answer()
			} else if !slices.ContainsFunc(b.reports, func(old []byte) bool { return bytes.Equal(old, report) }) {
				b.applied++
				body = sigEmitted(contract.CodeOK, "notice")
			}
			b.reports = append(b.reports, report)
			conn.reply = strings.NewReader("")
			if step == "answer" {
				conn.reply = io.MultiReader(strings.NewReader(fmt.Sprintf("HTTP/1.1 %d Test\r\nContent-Length: %d\r\n\r\n", status, len(body))), bytes.NewReader(body))
			}
			return len(wire), nil
		}
		return conn, nil
	}
	return clock
}

// Risk: a retry stamps a new observed time, so one outage report becomes two
// changes, or a repeat of an old report lands after a newer one (FR-005).
func TestSignalEmitRetriesTheSameReport(t *testing.T) {
	sigHookHome(t, nil)
	bus := &sigFlakyBus{script: func(try int) string { return []string{"refuse", "drop", "answer"}[try-1] }}
	clock := bus.install(t)
	start := clock.now
	exit, stdout, _ := sigRun(t, clock, "signal", "emit", "--type", "power", "--level", "notice", "--credential-file", sigCredentialFile(t), "--json")
	if exit != 0 || sigCode(t, stdout) != contract.CodeUnchanged || bus.tries != 3 || bus.applied != 1 || clock.now.Sub(start) != 4*time.Second {
		t.Fatalf("exit %d after %d tries and %s, %d changes applied: %s", exit, bus.tries, clock.now.Sub(start), bus.applied, stdout)
	}
	var report struct {
		Observed string `json:"observed_at"`
	}
	if len(bus.reports) != 2 || !bytes.Equal(bus.reports[0], bus.reports[1]) ||
		json.Unmarshal(bus.reports[0], &report) != nil || report.Observed != contract.FormatTime(start) {
		t.Errorf("the retry did not repeat the first report: %q", bus.reports)
	}
}

// Risk: emit retries a refusal, so a hook hammers the bus, or it retries
// without end and the hook never returns.
func TestSignalEmitRetryBounds(t *testing.T) {
	conflict := contract.RefusalEnvelope("signal.emit", contract.Refuse(contract.CodeStateConflict).WithData(map[string]string{"reason": "out_of_date"}))
	for _, tc := range []struct {
		name   string
		step   string
		answer func() (int, []byte)
		tries  int
		exit   int
		code   contract.Code
	}{
		{"unreachable for a minute", "refuse", nil, 30, 3, contract.CodeBusUnreachable},
		{"no answer for a minute", "drop", nil, 30, 3, contract.CodeBusUnreachable},
		{"out of date", "answer", func() (int, []byte) { return 409, conflict }, 1, 2, contract.CodeStateConflict},
		{"locked out", "answer", func() (int, []byte) { return 429, wpRefused("signal.emit", contract.CodeBusy) }, 1, 2, contract.CodeBusy},
		{"unusable answer", "answer", func() (int, []byte) { return 200, []byte("{}") }, 1, 3, contract.CodeResponseInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sigHookHome(t, nil)
			bus := &sigFlakyBus{script: func(int) string { return tc.step }, answer: tc.answer}
			clock := bus.install(t)
			start := clock.now
			exit, stdout, _ := sigRun(t, clock, "signal", "emit", "--type", "power", "--level", "notice", "--credential-file", sigCredentialFile(t), "--json")
			if exit != tc.exit || sigCode(t, stdout) != tc.code || bus.tries != tc.tries || clock.now.Sub(start) != time.Duration(tc.tries-1)*2*time.Second {
				t.Errorf("exit %d after %d tries and %s: %s", exit, bus.tries, clock.now.Sub(start), stdout)
			}
		})
	}
}

// Risk: a hook started with no home directory fails with nothing that says
// what to set.
func TestSignalEmitWithoutHomeSaysWhatToSet(t *testing.T) {
	if runtime.GOOS == "windows" || runtime.GOOS == "plan9" {
		t.Skip("the home folder comes from another variable here")
	}
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_STATE_HOME"} {
		t.Setenv(name, "")
	}
	var stdout, stderr bytes.Buffer
	exit := Main([]string{"signal", "emit", "--type", "power", "--level", "clear", "--credential-file", "example"}, nil, &stdout, &stderr)
	if exit != 2 || !strings.Contains(stderr.String(), "HOME") || !strings.Contains(stderr.String(), "XDG_CONFIG_HOME") {
		t.Errorf("exit %d, stderr %q", exit, stderr.String())
	}
}

// Risk: the admin reads a healthy-looking status while the hook's credential
// no longer works, or can't tell which lead has not acknowledged (FR-022).
func TestSignalStatusTable(t *testing.T) {
	session := func(n string) string { return "s-" + strings.Repeat(n, 26) }
	told := func(n string, acknowledged bool) map[string]any {
		return map[string]any{"session": session(n), "delivery": "d-" + strings.Repeat(n, 26), "acknowledged": acknowledged}
	}
	valid := sigProducerView(true, nil)
	valid["id"] = "c-" + strings.Repeat("4", 26)
	data := map[string]any{
		"producers": []any{valid, sigProducerView(false, "restored")},
		"types": []any{map[string]any{"type": "power", "notice": map[string]any{"deliver": "leads"},
			"urgent": map[string]any{"deliver": "leads_then_seats", "lead_step_seconds": 120}}},
		"signals": []any{map[string]any{
			"type": "power", "episode": 2, "level": "urgent", "reported": "clear", "observed_at": sigTime, "raised_at": sigTime,
			"deadline": "2026-01-01T00:10:00.000Z", "sent_deadline": "2026-01-01T00:10:00.000Z", "short_warning": true,
			"expires_at": "2026-01-01T00:25:00.000Z", "settling": map[string]any{"level": "clear", "due_at": "2026-01-01T00:03:00.000Z"},
			"projects": []any{
				map[string]any{"project": "alpha", "stage": "lead_told", "lead_step_ends": "2026-01-01T00:02:00.000Z",
					"lead": map[string]any{"session": session("1"), "delivery": "d-" + strings.Repeat("1", 26)},
					"told": []any{told("1", false)}},
				map[string]any{"project": "beta", "stage": "seats_told", "lead_step_ends": nil, "lead": nil,
					"told": []any{told("2", true), told("3", false), told("6", true)}},
			},
		}},
	}
	envelope := contract.Envelope("signal.status", contract.Result{Code: contract.CodeOK, Data: data})
	startTLSFixture(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != get || r.URL.Path != "/v1/signal/status" || r.Header.Get("Authorization") != "Bearer example-operator" {
			t.Error("signal status sent the wrong route or credential")
		}
		_, _ = w.Write(envelope)
	}))
	exit, stdout, _ := sigRun(t, nil, "signal", "status")
	want := strings.Join([]string{
		"ok: " + contract.Message(contract.CodeOK),
		"Producers",
		"  " + sigProducer + "  ups  power  NOT VALID: restored  issued " + sigTime,
		"  c-" + strings.Repeat("4", 26) + "  ups  power  valid  issued " + sigTime,
		"Types",
		"  power  notice: leads  urgent: leads_then_seats, lead step 120 s",
		"Signals",
		"  power  urgent  settling to clear at 2026-01-01T00:03:00.000Z  episode 2  deadline 2026-01-01T00:10:00.000Z  expires 2026-01-01T00:25:00.000Z  short warning",
		"    alpha  lead_told  lead step ends 2026-01-01T00:02:00.000Z  told 1  not acknowledged: " + session("1"),
		"    beta  seats_told  told 3  not acknowledged: " + session("3"),
		"",
	}, "\n")
	if exit != 0 || stdout != want {
		t.Errorf("exit %d, table:\n%s\nwant:\n%s", exit, stdout, want)
	}
	if exit, stdout, _ := sigRun(t, nil, "signal", "status", "--json"); exit != 0 || strings.TrimSpace(stdout) != string(bytes.TrimSpace(envelope)) {
		t.Errorf("--json: exit %d, printed %s", exit, stdout)
	}
}

// Risk: with nothing reported and no credential, the table prints nothing and
// looks like a failure.
func TestSignalStatusTableWhenEmpty(t *testing.T) {
	var out bytes.Buffer
	writeSignalStatus(&out, []byte(`{"signals":[],"producers":[],"types":[]}`))
	if got, want := out.String(), "Producers\n  none\nTypes\n  none\nSignals\n  none\n"; got != want {
		t.Errorf("empty table = %q, want %q", got, want)
	}
}
