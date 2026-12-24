package api

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/status"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestObserveRequestsAndTransportErrors(t *testing.T) {
	var logs bytes.Buffer
	logger := platform.NewLogger(&logs, platform.SystemClock{}, platform.Registry{
		Components: []string{"api"},
		Events:     []string{"request", "request_panic", "transport_error", "snapshot"},
		Operations: []string{"health.live", "controller.status", "controller.snapshot", "http.unresolved", "message.send"},
		Codes:      []string{"ok", "unauthenticated", "request_invalid", "request_too_large", "not_found", "internal_error"},
	})
	store, app, root := statusRouteFixture(t, logger)
	panicOp := testOp("message.send", "POST", op.Operator)
	panicOp.Shape.Open = true
	panicOp.Policy = keyedPolicy(op.RenewNever)
	const bodyValue = "example-private-body"
	panicOp.Handle = func(*op.Call) (contract.Result, error) { panic(bodyValue) }
	for i, operation := range app.Ops {
		if operation.Name == panicOp.Name {
			app.Ops[i] = panicOp
		}
	}
	h := testHandler(store, app)
	good := request("GET", "/v1/health/live", "", "")
	refused := request("GET", "/v1/controller/status", "", "example-invalid")
	media := request("POST", snapshotPath, snapshotBody, exampleOperator)
	media.Header.Set("Content-Type", "text/plain")
	oversized := request("POST", snapshotPath, "", exampleOperator)
	oversized.ContentLength = bodyLimit + 1
	unknown := request("GET", "/example-private-path", "", "")
	panicking := request("POST", "/v1/message/send", `{"body":"`+bodyValue+`"}`, exampleOperator)
	panicking.Header.Set("Idempotency-Key", exampleKey)
	snapshot := request("POST", snapshotPath, snapshotBody, exampleOperator)
	wantCodes := []contract.Code{
		contract.CodeOK, contract.CodeUnauthenticated, contract.CodeRequestInvalid, contract.CodeRequestTooLarge,
		contract.CodeNotFound, contract.CodeInternalError, contract.CodeOK,
	}
	wantNames := []string{"health.live", "controller.status", "controller.snapshot", "controller.snapshot", "http.unresolved", "message.send", "controller.snapshot"}
	for i, req := range []*http.Request{good, refused, media, oversized, unknown, panicking, snapshot} {
		if w := respond(h, req); w.Code != contract.HTTPStatus(wantCodes[i], 200) {
			t.Fatalf("request %d returned HTTP %d: %s", i, w.Code, w.Body)
		}
	}
	sendInvalidTLS(t, h)
	for _, sample := range []string{exampleOperator, exampleKey, bodyValue, root, "/example-private-path", "wrong"} {
		if strings.Contains(logs.String(), sample) {
			t.Error("log contains private data")
		}
	}
	counts := map[string]status.StatusCounter{"snapshots.taken": 1}
	events := make(map[string]int)
	lines := bufio.NewScanner(&logs)
	i := 0
	for lines.Scan() {
		checkControllerSchema(t, "local.log-line:1", lines.Bytes())
		var line struct{ Event, Operation, Status, Code string }
		if err := json.Unmarshal(lines.Bytes(), &line); err != nil {
			t.Fatal(err)
		}
		events[line.Event]++
		if line.Event != "request" {
			continue
		}
		if i >= len(wantCodes) || line.Code != string(wantCodes[i]) || line.Operation != wantNames[i] || line.Status != contract.Status(wantCodes[i]) {
			t.Fatalf("request log %d: %+v", i, line)
		}
		counts["requests."+line.Status]++
		counts["codes."+line.Code]++
		i++
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	if i != len(wantCodes) || !maps.Equal(events, map[string]int{"request": len(wantCodes), "request_panic": 1, "transport_error": 1, "snapshot": 1}) {
		t.Fatalf("event counts = %v", events)
	}
	if err := store.View(func(tx *storage.Tx) error {
		data, err := app.Status.Status(tx, platform.SystemClock{}.Now(), status.StatusQuery{})
		if err == nil && !maps.Equal(data.Counters, counts) {
			t.Errorf("counter values = %v, want %v", data.Counters, counts)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func TestSweepLogsRepeatedRuleAtEachCommit(t *testing.T) {
	var logs bytes.Buffer
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	clock := &adjustableClock{at: now}
	root := physicalTempDir(t)
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: testOrigin}, Families(), func(store *storage.Store, tx *storage.Tx) error {
		owner := store.Owner("membership")
		for i, deadline := range []time.Time{now.Add(-time.Second), now.Add(-time.Second), now} {
			seedGateSession(t, tx, owner, deadline, "a-"+id26(i+1), "example-conversation", "idle", core.RuleSessionLease)
		}
		return nil
	})
	requireStageB(t, err)
	requireStageB(t, store.Close())
	store = openRestoreStore(t, root)
	app := wire(store, store.Owner("membership"), clock, testOrigin, "example", serverLogger(&logs, clock), root, Config{settings: settingsWith(t, nil)})
	// Each lease expiry of a lead also opens a lead absence, a second distinct
	// rule in the same commit; rule_applied is once per distinct rule per
	// transaction (slice-5 surfaces), so count the session_lease lines.
	count := func() int {
		n := 0
		for _, line := range strings.Split(logs.String(), "\n") {
			if strings.Contains(line, `"event":"rule_applied"`) && strings.Contains(line, `"rule":"session_lease"`) {
				n++
			}
		}
		return n
	}
	beforeWrite := app.Sweeper.BeforeWrite
	writes := 0
	app.Sweeper.BeforeWrite = func(tx *storage.Tx) error {
		if got := count(); got != writes {
			t.Errorf("rule log count before update %d = %d, want %d", writes+1, got, writes)
		}
		writes++
		return beforeWrite(tx)
	}
	if err := app.Sweeper.Sweep(now); err != nil {
		t.Fatal(err)
	}
	if got := count(); writes != 2 || got != 2 {
		t.Fatalf("sweep ran %d updates and logged %d rule applications, want two of each", writes, got)
	}
	if got := strings.Count(logs.String(), `"rule":"session_lease"`); got != 2 {
		t.Fatalf("logged session_lease %d times, want twice", got)
	}
}

func TestRequestFlushAndRuleLoggingFollowCommit(t *testing.T) {
	var logs bytes.Buffer
	logger := platform.NewLogger(&logs, platform.SystemClock{}, platform.Registry{
		Components: []string{"api"}, Events: []string{"request", "rule_applied"},
		Operations: []string{"message.send"}, Rules: []string{"session_lease"},
		Codes: []string{"ok", "internal_error"},
	})
	store, app, _ := statusRouteFixture(t, logger)
	write := testOp("message.send", "POST", op.Operator)
	var rollback bool
	write.Handle = func(c *op.Call) (contract.Result, error) {
		c.Tx.Change(storage.Change{By: "rule", Name: "session_lease"})
		if err := writeExample(c.Tx, exampleKey); err != nil {
			return contract.Result{}, err
		}
		if rollback {
			return contract.Result{}, errors.New("example rollback")
		}
		return contract.Result{Code: contract.CodeOK}, nil
	}
	app.Ops = []op.Op{write}
	h := testHandler(store, app)
	app.Status.Count("requests.ok", 2)
	before := generation(t, store)
	post := func() int {
		return respond(h, request("POST", "/v1/message/send", "{}", exampleOperator)).Code
	}
	rollback = true
	if post() != 500 || generation(t, store) != before || strings.Contains(logs.String(), "rule_applied") {
		t.Fatal("rolled-back request changed storage or logged a rule")
	}
	rollback = false
	if post() != 200 || generation(t, store) != before+1 || strings.Count(logs.String(), `"event":"rule_applied"`) != 1 {
		t.Fatal("committed request did not write exactly one generation and rule log")
	}
	if err := store.View(func(tx *storage.Tx) error {
		page, err := tx.InspectRecords("status/counters", "", 100)
		if err == nil {
			persisted := make(map[string]bool)
			for _, item := range page.Items {
				persisted[item.ID] = true
			}
			if !persisted["requests.ok"] || !persisted["codes.internal_error"] || persisted["codes.ok"] {
				t.Errorf("wrong persisted counters: %v", persisted)
			}
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func sendInvalidTLS(t *testing.T, h http.Handler) {
	t.Helper()
	// Run the real TLS server over in-memory connections.
	listener := &pipeListener{incoming: make(chan net.Conn), closed: make(chan struct{})}
	server := newServer(h, testCertificate(t))
	served := make(chan error, 1)
	go func() { served <- server.ServeTLS(listener, "", "") }()
	defer func() {
		_ = listener.Close()
		if err := receive(t, served); !errors.Is(err, net.ErrClosed) {
			t.Errorf("unexpected TLS server exit: %v", err)
		}
	}()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	conn, err := listener.dial(ctx, "", "")
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		t.Fatal(err)
	}
	if _, err := io.WriteString(conn, "wrong"); err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, conn); err != nil {
		t.Fatal(err)
	}
}

func TestRunStartupAndCarry(t *testing.T) {
	root, _ := controllerFixture(t, nil)
	logFile, err := os.CreateTemp(t.TempDir(), "server-log-")
	requireStageB(t, err)
	defer logFile.Close()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	// A canceled startup reaches Run's shutdown path without opening a socket.
	func() {
		stderr := os.Stderr
		os.Stderr = logFile
		defer func() { os.Stderr = stderr }()
		for range 2 {
			requireStageB(t, Run(ctx, Config{Root: root}))
		}
	}()
	_, err = logFile.Seek(0, io.SeekStart)
	requireStageB(t, err)
	lines := bufio.NewScanner(logFile)
	for _, event := range []string{"start", "shutdown", "start", "shutdown"} {
		if !lines.Scan() || !strings.Contains(lines.Text(), `"event":"`+event+`"`) {
			t.Fatalf("missing %s log event", event)
		}
		checkControllerSchema(t, "local.log-line:1", lines.Bytes())
	}
	if lines.Scan() {
		t.Fatal("unexpected lifecycle log event")
	}
	requireStageB(t, lines.Err())

	raw, err := os.ReadFile(filepath.Join(root, "counters.carry.json"))
	requireStageB(t, err)
	var carry struct{ Counts map[string]uint64 }
	requireStageB(t, json.Unmarshal(raw, &carry))
	if carry.Counts["server.starts"] != 2 {
		t.Fatal("shutdown did not preserve both startup counts")
	}
}

func TestRunWarnsOnceForUnknownCarryCounters(t *testing.T) {
	root, _ := controllerFixture(t, nil)
	const carry = `{"schema_version":1,"batch":"0123456789abcdef0123456789abcdef","counts":{"requests.ok":4,"example.future_one":7,"example.future_two":8}}`
	requireStageB(t, platform.WriteAtomic(filepath.Join(root, "counters.carry.json"), []byte(carry), 0o600))
	logFile, err := os.CreateTemp(t.TempDir(), "server-log-")
	requireStageB(t, err)
	defer logFile.Close()

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	func() {
		stderr := os.Stderr
		os.Stderr = logFile
		defer func() { os.Stderr = stderr }()
		requireStageB(t, Run(ctx, Config{Root: root}))
	}()

	_, err = logFile.Seek(0, io.SeekStart)
	requireStageB(t, err)
	lines := bufio.NewScanner(logFile)
	warnings := 0
	for lines.Scan() {
		var log struct {
			Event, Level, Component string
			Count                   int
		}
		requireStageB(t, json.Unmarshal(lines.Bytes(), &log))
		if log.Level != "warn" {
			continue
		}
		warnings++
		checkControllerSchema(t, "local.log-line:1", lines.Bytes())
		if log.Event != "carry_unknown_counters" || log.Component != "status" || log.Count != 2 {
			t.Fatal("startup logged the wrong warning")
		}
		for _, name := range []string{"requests.ok", "example.future_one", "example.future_two"} {
			if strings.Contains(lines.Text(), name) {
				t.Fatal("startup warning contained a counter name")
			}
		}
	}
	requireStageB(t, lines.Err())
	if warnings != 1 {
		t.Fatalf("got %d startup warnings, want one", warnings)
	}
}

func TestServeJoinsMaintenanceBeforeReturning(t *testing.T) {
	listener := &pipeListener{incoming: make(chan net.Conn), closed: make(chan struct{})}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	started := make(chan struct{})
	sweeperStopped := make(chan struct{})
	maintenanceStopping := make(chan struct{})
	releaseMaintenance := make(chan struct{})
	defer close(releaseMaintenance)

	server := newServer(http.NotFoundHandler(), testCertificate(t))
	maintenanceErr := errors.New("example maintenance failure")
	stopped := make(chan error, 1)
	go func() {
		stopped <- serve(ctx, server, listener, func(ctx context.Context) error {
			<-ctx.Done()
			close(sweeperStopped)
			return ctx.Err()
		}, func(ctx context.Context) error {
			close(started)
			<-ctx.Done()
			close(maintenanceStopping)
			<-releaseMaintenance
			return maintenanceErr
		})
	}()
	receive(t, started)
	cancel()
	receive(t, sweeperStopped)
	receive(t, maintenanceStopping)
	select {
	case <-stopped:
		t.Fatal("serve returned while maintenance could still write")
	default:
	}
	// Release once via a send; the deferred close also releases on failure.
	releaseMaintenance <- struct{}{}
	if err := receive(t, stopped); !errors.Is(err, maintenanceErr) {
		t.Fatal("serve lost the maintenance exit error")
	}
}

func TestRetentionSkipsAndCountsUndecodableReceiptData(t *testing.T) {
	var logs bytes.Buffer
	clock := platform.SystemClock{}
	store := storagetest.TempStore(t, Families(), nil)
	session, err := contract.NewID('s')
	requireStageB(t, err)
	const rule = "settled_reservation"
	service := status.New(store.Owner("status"), clock, status.Deps{
		Ended:  func(*storage.Tx) ([]string, error) { return []string{session}, nil },
		Logger: serverLogger(&logs, clock),
	})
	scope := []any{"session", session}
	now := clock.Now()
	requireStageB(t, store.Update(func(tx *storage.Tx) error {
		tx.SetNow(now.Add(-8 * 24 * time.Hour))
		tx.Change(storage.Change{By: "command", Name: "session.refresh"})
		reservation := storage.Reservation{Operation: "session.refresh", Owner: "membership", IntentSHA256: strings.Repeat("0", 64),
			Result: storage.ReservedResult{Code: "ok", Status: "ok", HTTPStatus: 200}}
		reservation.Result.Data = []byte(`{"session":1}`)
		requireStageB(t, tx.Reserve(scope, "example-bad", reservation))
		reservation.Result.Data, err = json.Marshal(map[string]any{"session": map[string]string{"id": session}})
		requireStageB(t, err)
		return tx.Reserve(scope, "example-good", reservation)
	}))
	requireStageB(t, store.Update(func(tx *storage.Tx) error {
		tx.SetNow(now)
		deleted, err := service.RetainRule(tx, rule, now)
		if err == nil && deleted != 1 {
			t.Errorf("removed %d eligible receipts, want 1", deleted)
		}
		return err
	}))
	requireStageB(t, store.View(func(tx *storage.Tx) error {
		_, bad, err := tx.Reservation(scope, "example-bad")
		requireStageB(t, err)
		_, good, err := tx.Reservation(scope, "example-good")
		if !bad || good {
			t.Error("retention did not preserve only the undecodable receipt")
		}
		return err
	}))
	lines := bufio.NewScanner(&logs)
	if !lines.Scan() {
		t.Fatal("missing retention warning")
	}
	checkControllerSchema(t, "local.log-line:1", lines.Bytes())
	var warning struct {
		Event, Level, Rule, Code string
		Count                    int
	}
	requireStageB(t, json.Unmarshal(lines.Bytes(), &warning))
	if warning.Event != "retention_run" || warning.Level != "warn" || warning.Rule != rule ||
		warning.Code != string(contract.CodeRecordCorrupt) || warning.Count != 1 {
		t.Fatal("retention warning did not count the skipped receipt")
	}
}

// Risk (NFR-003): a timed signal rule is applied and the log names it
// "unregistered", so an operator cannot see which rule told the seats.
func TestSignalRulesAreLoggedByName(t *testing.T) {
	for _, rule := range []string{core.RuleSignalSettled, core.RuleSignalLeadStep, core.RuleSignalExpired} {
		var logs bytes.Buffer
		logRules(serverLogger(&logs, platform.SystemClock{}), status.ComponentSweeper, []string{rule})
		var line struct{ Rule string }
		if err := json.Unmarshal(logs.Bytes(), &line); err != nil {
			t.Fatal(err)
		}
		if line.Rule != rule {
			t.Errorf("logged rule = %q, want %s", line.Rule, rule)
		}
		checkControllerSchema(t, "local.log-line:1", logs.Bytes())
	}
}
