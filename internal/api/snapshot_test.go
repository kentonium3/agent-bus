package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

const snapshotPath = "/v1/controller/snapshot"
const snapshotBody = `{"schema_version":1}`

type snapshotData struct {
	Snapshot string
	Manifest migrate.Manifest
}

func readSnapshot(t *testing.T, w *httptest.ResponseRecorder) snapshotData {
	t.Helper()
	if w.Code != 200 {
		t.Fatalf("snapshot returned HTTP %d: %s", w.Code, w.Body)
	}
	var reply struct{ Data snapshotData }
	if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	return reply.Data
}

func TestOnlineSnapshot(t *testing.T) {
	store, app, root := statusRouteFixture(t, nil)
	h := testHandler(store, app)
	before := generation(t, store)
	post := func() *httptest.ResponseRecorder {
		return respond(h, request("POST", snapshotPath, snapshotBody, exampleOperator))
	}
	w := post()
	first := readSnapshot(t, w)
	second := readSnapshot(t, post())
	if first != second || first.Manifest.Generation != before || generation(t, store) != before {
		t.Fatal("snapshot changed the generation or did not reuse the manifest")
	}
	if first.Snapshot != filepath.Base(first.Snapshot) || strings.Contains(w.Body.String(), root) {
		t.Fatal("snapshot returned a path")
	}
	checkControllerSchema(t, "op.controller.snapshot.response:1", w.Body.Bytes())
	for _, name := range []string{first.Snapshot, first.Snapshot + ".manifest.json"} {
		if _, err := os.Stat(filepath.Join(root, "snapshots", name)); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSnapshotSuccessClearsAuthFailures(t *testing.T) {
	store, app, _ := statusRouteFixture(t, nil)
	h := testHandler(store, app)
	before := generation(t, store)
	for i := range 4 {
		w := respond(h, request("POST", snapshotPath, snapshotBody, lockoutUnknown))
		assertRefusal(t, w, "controller.snapshot", contract.Refuse(contract.CodeUnauthenticated))
		if got, want := generation(t, store), before+uint64(i)+1; got != want {
			t.Fatalf("generation after failure = %d, want %d", got, want)
		}
	}
	want := before + 5
	for range 2 {
		w := respond(h, request("POST", snapshotPath, snapshotBody, exampleOperator))
		if got := readSnapshot(t, w).Manifest.Generation; got != want {
			t.Fatalf("snapshot generation = %d, want %d", got, want)
		}
		if got := generation(t, store); got != want {
			t.Fatalf("generation after snapshot = %d, want %d", got, want)
		}
	}
}

func TestSnapshotRefusalClearsAuthFailures(t *testing.T) {
	store, app, _ := statusRouteFixture(t, nil)
	h := testHandler(store, app)
	req := request("POST", snapshotPath, "{", exampleOperator)
	key := seedAuthFailure(t, store, app.Identity, req, op.Operator, time.Now())
	before := generation(t, store)
	assertRefusal(t, respond(h, req), "controller.snapshot", invalid("pointer", "", "not_json"))
	assertAuthFailures(t, store, app.Identity, key, false)
	w := respond(h, request("POST", snapshotPath, snapshotBody, exampleOperator))
	if got := readSnapshot(t, w).Manifest.Generation; got != before+1 {
		t.Fatalf("manifest generation = %d, want %d", got, before+1)
	}
}

func TestOutsideClosesAuthorizingTransaction(t *testing.T) {
	store, app, _ := statusRouteFixture(t, nil)
	var authorizing *storage.Tx
	auth := app.Authenticator
	app.Authenticator = &fakeAuthenticator{LookupFunc: func(tx *storage.Tx, kind op.BearerKind, bearer string) (op.Principal, error) {
		authorizing = tx
		return auth.Lookup(tx, kind, bearer)
	}}
	h := testHandler(store, app).(*handler)
	operation := h.routes[snapshotPath]
	snapshot := operation.Outside
	proceed := make(chan struct{})
	operation.Outside = func(call *op.Call) (contract.Result, error) {
		if call.Tx != nil || call.Principal.Kind != op.Operator || call.Now.IsZero() {
			t.Error("outside call has invalid context")
			return contract.Result{}, contract.Refuse(contract.CodeInternalError)
		}
		if _, err := authorizing.Meta(); err == nil || authorizing.Wrote() {
			t.Error("authorizing transaction was left open or wrote")
			return contract.Result{}, contract.Refuse(contract.CodeInternalError)
		}
		result := make(chan error, 1)
		go func() {
			result <- store.Update(func(tx *storage.Tx) error {
				tx.SetNow(call.Now)
				tx.Change(storage.Change{By: "command", Name: "identity.issue"})
				return writeExample(tx, exampleKey)
			})
		}()
		select {
		case err := <-result:
			if err != nil {
				return contract.Result{}, err
			}
		case <-proceed:
			return contract.Result{}, contract.Refuse(contract.CodeInternalError)
		}
		return snapshot(call)
	}
	h.routes[snapshotPath] = operation
	before := generation(t, store)
	response := make(chan *httptest.ResponseRecorder, 1)
	go func() { response <- respond(h, request("POST", snapshotPath, snapshotBody, exampleOperator)) }()
	defer close(proceed)
	w := receive(t, response)
	if man := readSnapshot(t, w).Manifest; man.Generation != before+1 || generation(t, store) != before+1 {
		t.Fatalf("expected only writer generation %d, got snapshot generation %d", before+1, man.Generation)
	}
}

func TestSnapshotRefusals(t *testing.T) {
	store, app, root := statusRouteFixture(t, nil)
	h := testHandler(store, app)
	for _, tc := range []struct {
		body, bearer, key string
		code              contract.Code
	}{
		{snapshotBody, "", "", contract.CodeUnauthenticated},
		{snapshotBody, "example-base", "", contract.CodeForbidden},
		{snapshotBody, exampleOperator, exampleKey, contract.CodeRequestInvalid},
		{`{"schema_version":1,"extra":true}`, exampleOperator, "", contract.CodeRequestInvalid},
		{`{"schema_version":2}`, exampleOperator, "", contract.CodeVersionUnsupported},
	} {
		req := request("POST", snapshotPath, tc.body, tc.bearer)
		if tc.key != "" {
			req.Header.Set("Idempotency-Key", tc.key)
		}
		w := respond(h, req)
		if w.Code != contract.HTTPStatus(tc.code, 0) || !strings.Contains(w.Body.String(), `"code":"`+string(tc.code)+`"`) {
			t.Errorf("expected %s, got HTTP %d: %s", tc.code, w.Code, w.Body)
		}
	}
	dest := filepath.Join(root, "snapshots")
	if err := os.WriteFile(dest, nil, 0600); err != nil {
		t.Fatal(err)
	}
	w := respond(h, request("POST", snapshotPath, snapshotBody, exampleOperator))
	assertRefusal(t, w, "controller.snapshot", contract.Refuse(contract.CodeStateConflict).WithData(map[string]string{"role": "snapshot_directory"}))
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 || entries[0].Name() != "snapshots" || entries[0].IsDir() {
		t.Fatal("failed publication left an unexpected entry")
	}
}

func TestSnapshotBusyEnvelope(t *testing.T) {
	store, app, _ := statusRouteFixture(t, nil)
	h := testHandler(store, app).(*handler)
	operation := h.routes[snapshotPath]
	busy := contract.Refuse(contract.CodeBusy)
	busy.RetryAfter = 1
	operation.Outside = func(*op.Call) (contract.Result, error) {
		return contract.Result{}, busy
	}
	h.routes[snapshotPath] = operation

	w := respond(h, request("POST", snapshotPath, snapshotBody, exampleOperator))
	assertRefusal(t, w, operation.Name, busy)
	checkControllerSchema(t, "op.controller.snapshot.response:1", w.Body.Bytes())
	if got := w.Header().Get("Retry-After"); got != "1" {
		t.Errorf("Retry-After = %q, want 1", got)
	}
}

// Risk: a snapshot pairs the store with settings it never ran on. An edit of
// the file that the controller has not loaded must not reach the snapshot.
func TestSnapshotHoldsLoadedSettingsNotAnUnappliedEdit(t *testing.T) {
	loaded := settingsWith(t, nil)
	root := physicalTempDir(t)
	store := storagetest.TempStore(t, Families(), nil)
	_, auth := fixture(t)
	app := wire(store, store.Owner("membership"), platform.SystemClock{}, testOrigin, "example", nil, root, Config{settings: loaded})
	app.Authenticator, app.SessionGate = auth.Authenticator, auth.SessionGate
	edited := settingsWith(t, func(file *adminsettings.File) { file.Defaults["join_intent_seconds"]++ }).Bytes()
	if err := os.WriteFile(filepath.Join(root, adminsettings.FileName), edited, 0600); err != nil {
		t.Fatal(err)
	}

	w := respond(testHandler(store, app), request("POST", snapshotPath, snapshotBody, exampleOperator))
	taken := readSnapshot(t, w)
	digest := sha256.Sum256(loaded.Bytes())
	if got := taken.Manifest.AdminSettings; got.SHA256 != hex.EncodeToString(digest[:]) || got.Size != int64(len(loaded.Bytes())) {
		t.Fatalf("manifest binds settings %+v, want the loaded bytes", got)
	}
	_, stored, err := migrate.ReadSnapshot(filepath.Join(root, "snapshots"), taken.Snapshot)
	if err != nil || !bytes.Equal(stored, loaded.Bytes()) || bytes.Equal(stored, edited) {
		t.Fatalf("snapshot settings are not the loaded bytes (error %v)", err)
	}
}
