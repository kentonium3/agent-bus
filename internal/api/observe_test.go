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
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/status"
	"github.com/kentonium3/agent-bus/internal/storage"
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
