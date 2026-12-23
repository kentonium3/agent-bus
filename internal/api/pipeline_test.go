package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/kentonium3/agent-bus/internal/governance"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestWorkspaceApprovalBindsPendingReference(t *testing.T) {
	f := newWiringFixture(t)
	f.join("example-first", "example-mapped")
	const bearer = "example-pending"
	join := func(key, ref string) core.IntentView {
		t.Helper()
		var data struct {
			Intent  core.IntentView
			Choices []struct{ Command string }
		}
		f.ok(f.post("session/join", wiringBase, key, map[string]any{
			"conversation_ref": bearer, "project": wiringProject, "role": "worker",
			"workspace_ref": ref, "bearer_sha256": wiringHash(bearer),
		}), 200, &data)
		command := "agent-bus project configure --project " + wiringProject + " --approve-workspace " + data.Intent.ID
		if data.Intent.State != "choosing_workspace" || len(data.Choices) == 0 || data.Choices[0].Command != command {
			t.Fatalf("workspace choice = %+v", data)
		}
		return data.Intent
	}
	old := join("clone-b", "example-clone-b")
	if repeated := join("clone-b-again", "example-clone-b"); repeated.ID != old.ID {
		t.Fatalf("same reference changed intent from %s to %s", old.ID, repeated.ID)
	}
	replacement := join("clone-c", "example-clone-c")
	before := generation(t, f.store)
	assertRefusal(t, f.post("project/configure", wiringOperator, "old-approval", map[string]any{
		"action": "approve_workspace", "project": wiringProject, "intent": old.ID,
	}), "project.configure", contract.Refuse(contract.CodeStateConflict))
	if replacement.ID == old.ID || generation(t, f.store) != before {
		t.Fatalf("replacement reused %s or stale approval changed the store", old.ID)
	}
	for _, ref := range []string{"example-clone-b", "example-clone-c"} {
		if probe := f.join("probe-"+ref, ref); probe.State != "choosing_workspace" {
			t.Fatalf("clone %s was already mapped: %+v", ref, probe)
		}
	}
	f.approveWorkspace(replacement)
	if mapped := f.join("example-new-c", "example-clone-c"); mapped.State != "awaiting_acknowledgement" {
		t.Fatalf("clone C was not mapped: %+v", mapped)
	}
	if unmapped := f.join("example-new-b", "example-clone-b"); unmapped.State != "choosing_workspace" {
		t.Fatalf("clone B was mapped: %+v", unmapped)
	}
}

func TestCancelledWorkspaceIntentCannotReuseHash(t *testing.T) {
	f := newWiringFixture(t)
	f.join("example-first", "example-mapped")
	const bearer = "example-pending"
	intent := f.join(bearer, "example-clone-b")
	f.ok(f.post("session/cancel", wiringBase, "cancel", map[string]any{"intent": intent.ID}), 200, nil)
	before := generation(t, f.store)
	body := map[string]any{
		"conversation_ref": bearer, "project": wiringProject, "role": "worker",
		"workspace_ref": "example-clone-c", "bearer_sha256": wiringHash(bearer),
	}
	cancelled := intent
	cancelled.State = "cancelled"
	assertRefusal(t, f.post("session/join", wiringBase, "cancelled-hash", body), "session.join",
		contract.Refuse(contract.CodeStateConflict).WithData(map[string]any{"intent": cancelled}).
			WithCommand("agent-bus session join --conversation "+bearer))
	assertRefusal(t, f.post("governance/acknowledge", wiringBase, "cancelled-ack", map[string]any{
		"intent": intent.ID, "digest": f.digest,
	}), "governance.acknowledge", contract.Refuse(contract.CodeStateConflict).
		WithData(map[string]any{"intent": cancelled}).WithCommand("agent-bus session join --conversation "+bearer))
	if generation(t, f.store) != before {
		t.Fatal("cancelled hash changed the store")
	}
	body["bearer_sha256"] = wiringHash("example-replacement")
	var next struct{ Intent core.IntentView }
	f.ok(f.post("session/join", wiringBase, "fresh-hash", body), 200, &next)
	if next.Intent.State != "choosing_workspace" || next.Intent.ID == intent.ID {
		t.Fatalf("fresh hash did not start a new workspace intent: %+v", next)
	}
}

func TestPipelineRepublicationRemovesRoles(t *testing.T) {
	f := newWiringFixture(t)
	publication, _ := f.publication(1)
	export := publication["export"].(map[string]any)
	roles := export["roles"].([]governance.PolicyRole)
	roles = append(roles,
		governance.PolicyRole{Role: "reviewer", Instructions: "Review.", Grants: []string{"send"}},
		governance.PolicyRole{Role: "unused", Instructions: "Wait.", Grants: []string{}},
	)
	publish := func(previous int, entries []governance.PolicyRole) {
		t.Helper()
		export["roles"] = entries
		var plan struct {
			ProjectDigest string `json:"project_digest"`
		}
		f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
		publication["approved_digest"], publication["expected_revision"] = plan.ProjectDigest, previous
		f.ok(f.post("governance/publish", wiringOperator, fmt.Sprintf("roles-%d", previous), publication), 200, nil)
	}
	publish(1, roles)
	mint := func(role, bearer string) string {
		t.Helper()
		var join struct {
			Intent core.IntentView
			Policy struct{ Digest string }
		}
		f.ok(f.post("session/join", wiringBase, bearer, map[string]any{
			"conversation_ref": bearer, "project": wiringProject, "role": role,
			"workspace_ref": "example-mapped", "bearer_sha256": wiringHash(bearer),
		}), 200, &join)
		f.digest = join.Policy.Digest
		return f.mint(join.Intent, bearer)
	}
	const workerBearer, reviewerBearer = "example-worker", "example-reviewer"
	worker, reviewer := mint("worker", workerBearer), mint("reviewer", reviewerBearer)
	send := func(bearer, sender, recipient, key string) *httptest.ResponseRecorder {
		return f.post("message/send", bearer, key, map[string]any{
			"kind": "question", "body": "Example question", "session": sender,
			"project": wiringProject, "to": []string{recipient},
		})
	}
	f.ok(send(workerBearer, worker, reviewer, "before-removal"), 201, nil)
	check := func(session, bearer, wantStanding string, wantNotices int) {
		t.Helper()
		if err := f.store.View(func(tx *storage.Tx) error {
			standing, _, _, err := f.h.app.Membership.Standing(tx, session, "project")
			if standing != wantStanding {
				t.Errorf("standing = %q, want %q", standing, wantStanding)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
		var inbox struct {
			Items []struct{ Message struct{ Body string } }
		}
		f.ok(respond(f.h, request("GET", "/v1/message/read?kind=instruction_changed", "", bearer)), 200, &inbox)
		if len(inbox.Items) != wantNotices {
			t.Errorf("notices = %d, want %d", len(inbox.Items), wantNotices)
		}
		if wantNotices != 0 && len(inbox.Items) != 0 {
			digest := wiringHash("agent-bus: role removed")
			if !strings.Contains(inbox.Items[0].Message.Body, "(digest "+digest+")") {
				t.Errorf("role removal notice = %q", inbox.Items[0].Message.Body)
			}
		}
	}
	publish(2, roles[1:])
	check(worker, workerBearer, "stale", 1)
	check(reviewer, reviewerBearer, "current", 0)
	publish(3, roles[1:2])
	check(worker, workerBearer, "stale", 1)
	check(reviewer, reviewerBearer, "current", 0)

	assertRefusal(t, send(workerBearer, worker, reviewer, "before-removal"), "message.send", forbidden("send"))
	f.ok(send(reviewerBearer, reviewer, worker, "after-removal"), 201, nil)
	// Fresh writes check effective grants before acknowledgement, and the removed role has no grants.
	assertRefusal(t, send(workerBearer, worker, reviewer, "after-removal"), "message.send",
		contract.Refuse(contract.CodeForbidden).WithData(map[string]string{"capability": "send"}))
}

// Risk: an obsolete member is hidden behind another fault, reaches the
// handler, or is reported before authorization (FR-023, FR-024). And a publish
// that committed before the cutover and is retried after it must be refused,
// not replayed: its saved result would tell the operator that a policy with
// timers in it is in force.
func TestObsoleteMembersRefusedBeforeShapeAndReplay(t *testing.T) {
	obsolete := contract.Refuse(contract.CodeAdminSettingInExport).WithData(map[string]any{"members": []string{"/old"}})
	handled := 0
	before := testOp("governance.publish", "POST", op.Operator)
	before.Policy = keyedPolicy(op.RenewNever)
	before.Shape = &contract.Shape{Kind: contract.Any}
	before.Handle = func(*op.Call) (contract.Result, error) {
		handled++
		return contract.Result{Code: contract.CodeOK}, nil
	}
	after := before
	after.Shape = &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{{Name: "new", Shape: &contract.Shape{Kind: contract.String}}}}
	after.Obsolete = func(body any) *contract.Refusal {
		if request, _ := body.(*contract.Object); request != nil && request.Has("old") {
			return obsolete
		}
		return nil
	}
	store, app := fixture(t, before)
	post := func(operation op.Op, body, bearer, key string) *httptest.ResponseRecorder {
		app.Ops = []op.Op{operation}
		req := request("POST", "/v1/governance/publish", body, bearer)
		if key != "" {
			req.Header.Set("Idempotency-Key", key)
		}
		return respond(testHandler(store, app), req)
	}
	const committed = `{"old":1}`
	if w := post(before, committed, "example-operator", exampleKey); w.Code != http.StatusOK || handled != 1 {
		t.Fatalf("publish before the cutover: HTTP %d, handled %d: %s", w.Code, handled, w.Body)
	}
	if w := post(before, committed, "example-operator", exampleKey); w.Code != http.StatusOK || handled != 1 {
		t.Fatalf("control, the same build replays its own result: HTTP %d, handled %d: %s", w.Code, handled, w.Body)
	}
	for _, tt := range []struct {
		name, body, bearer, key string
		want                    *contract.Refusal
	}{
		{"committed publish retried after the cutover", committed, "example-operator", exampleKey, obsolete},
		{"obsolete before the shape's own fault", `{"old":1,"unknown":2,"new":3}`, "example-operator", "example-retry-key-2", obsolete},
		{"obsolete before the missing key", `{"old":1}`, "example-operator", "", obsolete},
		{"authorization before obsolete", `{"old":1}`, "example-session", exampleKey, forbidden("operator")},
		{"syntax before obsolete", `{"old":1`, "example-operator", exampleKey, invalid("pointer", "", "not_json")},
		{"duplicate member before obsolete", `{"old":1,"old":1}`, "example-operator", exampleKey, invalid("pointer", "", "duplicate_member")},
		{"shape still checked without obsolete members", `{"unknown":2}`, "example-operator", exampleKey, invalid("pointer", "", "unknown_member")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			assertRefusal(t, post(after, tt.body, tt.bearer, tt.key), after.Name, tt.want)
		})
	}
	if handled != 1 {
		t.Fatalf("the handler ran %d times, want only the publish before the cutover", handled)
	}
	if w := post(after, `{"new":"value"}`, "example-operator", "example-retry-key-3"); w.Code != http.StatusOK || handled != 2 {
		t.Fatalf("a request without obsolete members: HTTP %d, handled %d: %s", w.Code, handled, w.Body)
	}
}

const testOrigin = "https://bus.example.test"
const exampleKey = "example-retry-key"

func fixture(t *testing.T, ops ...op.Op) (*storage.Store, *components) {
	t.Helper()
	store := storagetest.TempStore(t, nil, nil)
	app := &components{
		Ops:      ops,
		Notifier: &pollNotifier{changed: make(chan struct{})},
		Authenticator: &fakeAuthenticator{LookupFunc: func(_ *storage.Tx, _ op.BearerKind, bearer string) (op.Principal, error) {
			switch bearer {
			case "example-operator":
				return op.Principal{Kind: op.Operator, CredentialID: "example-credential"}, nil
			case "example-registration":
				return op.Principal{Kind: op.Registration}, nil
			case "example-session":
				return op.Principal{Kind: op.Session, SessionID: "example-session"}, nil
			case "example-base":
				return op.Principal{Kind: op.Base, AgentID: "example-agent"}, nil
			default:
				return op.Principal{}, contract.Refuse(contract.CodeUnauthenticated)
			}
		}},
		SessionGate: &fakeSessionGate{
			StateFunc: func(*storage.Tx, string) (string, bool, error) { return "idle", true, nil },
			AuthorizeFunc: func(*storage.Tx, string, time.Time) (core.SessionView, error) {
				return core.SessionView{}, nil
			},
			RenewFunc: func(*storage.Tx, string, time.Time) (core.SessionView, error) {
				return core.SessionView{Project: "example"}, nil
			},
			GrantsFunc: func(*storage.Tx, string) ([]string, error) { return []string{"send"}, nil },
		},
	}
	return store, app
}

func testOp(name, method string, kind op.BearerKind) op.Op {
	return op.Op{
		Name: name, Method: method, Bearers: kind, OK: http.StatusOK, Owner: "messaging",
		Shape: &contract.Shape{Kind: contract.ObjectKind},
		Handle: func(*op.Call) (contract.Result, error) {
			return contract.Result{Code: contract.CodeOK}, nil
		},
	}
}

func request(method, path, body, bearer string) *http.Request {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if method == http.MethodPost {
		req.Header.Set("Content-Type", "application/json")
	}
	if bearer != "" {
		req.Header.Set("Authorization", "bEaReR "+bearer)
	}
	return req
}

func respond(h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func testHandler(store *storage.Store, app *components) http.Handler {
	return newHandler(store, testOrigin, platform.SystemClock{}, app)
}

func assertRefusal(t *testing.T, w *httptest.ResponseRecorder, name string, want *contract.Refusal) {
	t.Helper()
	if w.Code != contract.HTTPStatus(want.Code, 0) || !bytes.Equal(w.Body.Bytes(), contract.RefusalEnvelope(name, want)) {
		t.Fatalf("HTTP %d: %s", w.Code, w.Body)
	}
	if w.Code == http.StatusUnauthorized && w.Header().Get("WWW-Authenticate") != "Bearer" {
		t.Fatal("401 lacks Bearer challenge")
	}
}

func TestPipelineOrder(t *testing.T) {
	operation := testOp("message.send", "POST", op.Session)
	operation.Policy = keyedPolicy(op.RenewNever)
	operation.Shape.Members = []contract.Member{{Name: "to", Shape: &contract.Shape{
		Kind: contract.Array, Unique: true, Items: &contract.Shape{Kind: contract.String},
	}}}
	store, app := fixture(t, operation)
	gate := app.SessionGate.(*fakeSessionGate)
	expired := contract.Refuse(contract.CodeSessionExpired).WithCommand("agent-bus session join")
	for _, tt := range []struct {
		name, body, bearer, media string
		expired                   bool
		want                      *contract.Refusal
	}{
		{"media before size", strings.Repeat(" ", bodyLimit+1), "", "text/plain", false, invalid("header", "Content-Type", "content_type")},
		{"size before auth", strings.Repeat(" ", bodyLimit+1), "", "application/json", false, tooLarge(bodyLimit)},
		{"auth before body", "{", "", "application/json", false, contract.Refuse(contract.CodeUnauthenticated)},
		{"kind before state", "{", "example-registration", "application/json", true, forbidden("session")},
		{"kind before decode", "{", "example-operator", "application/json", true, forbidden("session")},
		{"state before decode", "{", "example-session", "application/json", true, expired},
		{"decode before key", "{", "example-session", "application/json", false, invalid("pointer", "", "not_json")},
		{"unknown member", `{"extra":1}`, "example-session", "application/json", false, invalid("pointer", "", "unknown_member")},
		{"case folded", `{"To":[]}`, "example-session", "application/json", false, invalid("pointer", "", "case_folded")},
		{"duplicate member", `{"to":[],"to":[]}`, "example-session", "application/json", false, invalid("pointer", "", "duplicate_member")},
		{"duplicate item", `{"to":["one","one"]}`, "example-session", "application/json", false, invalid("pointer", "/to/1", "duplicate_item")},
		{"key missing", "{}", "example-session", "application/json", false, invalid("header", "Idempotency-Key", "missing")},
	} {
		t.Run(tt.name, func(t *testing.T) {
			gate.AuthorizeFunc = func(*storage.Tx, string, time.Time) (core.SessionView, error) {
				if tt.expired {
					return core.SessionView{}, expired
				}
				return core.SessionView{}, nil
			}
			req := request("POST", "/v1/message/send", tt.body, tt.bearer)
			req.Header.Set("Content-Type", tt.media)
			assertRefusal(t, respond(testHandler(store, app), req), operation.Name, tt.want)
		})
	}
}

func TestJoinBearerAndGETAuthorization(t *testing.T) {
	join := testOp("session.join", "POST", op.Base|op.Session)
	status := testOp("session.status", "GET", op.Session|op.Operator)
	status.Handle = func(c *op.Call) (contract.Result, error) {
		if c.Renewed == nil || c.Renewed.Project != "example" {
			return contract.Result{}, errors.New("missing renewed project")
		}
		return contract.Result{Code: contract.CodeOK}, nil
	}
	_, app := fixture(t, join, status)
	store := storagetest.TempStore(t, identity.Families(), nil)
	app.Identity = identity.New(store.Owner("identity"), nil, identity.Deps{})
	gate := app.SessionGate.(*fakeSessionGate)
	// Risk (D109, A-6): the widened join gate admits a live or left session,
	// keeps an away, gone or retired one from its join handler, or hides the
	// session_retired tag behind forbidden(base).
	expired := contract.Refuse(contract.CodeSessionExpired)
	retired := contract.Refuse(contract.CodeNotMember).WithData(map[string]any{"reason": "session_retired"}).
		WithCommand("agent-bus enroll advance --conversation example --project example --role worker")
	for _, tc := range []struct {
		state        string
		authorizeErr error
		want         *contract.Refusal // nil: the join handler ran
	}{
		{"idle", nil, forbidden("base")}, {"working", nil, forbidden("base")}, {"left", nil, forbidden("base")},
		// Stored live, lease lapsed and unswept: admission applies the lapse
		// first, so the caller is judged away, not live (review r1).
		{"idle", expired, nil}, {"working", expired, nil},
		{"gone", expired, nil}, {"away", expired, nil}, {"retired", expired, nil},
		{"retired", contract.Refuse(contract.CodeNotMember).Committing(), forbidden("base")},
		{"retired", retired, retired},
	} {
		state := tc.state
		gate.Kinds = nil
		gate.AuthorizeFunc = func(*storage.Tx, string, time.Time) (core.SessionView, error) {
			return core.SessionView{}, tc.authorizeErr
		}
		gate.StateFunc = func(*storage.Tx, string) (string, bool, error) { return state, true, nil }
		h := testHandler(store, app)
		req := request("POST", "/v1/session/join", "{}", "example-session")
		key := seedAuthFailure(t, store, app.Identity, req, join.Bearers, time.Now())
		w := respond(h, req)
		if tc.want == nil {
			if w.Code != 200 || !slices.Equal(gate.Kinds, []membership.Admission{membership.JoinAdmission}) {
				t.Fatalf("%s join (%v): admission kinds %v, %s", state, tc.authorizeErr, gate.Kinds, w.Body)
			}
		} else {
			assertRefusal(t, w, join.Name, tc.want)
		}
		assertAuthFailures(t, store, app.Identity, key, tc.want != nil)
	}
	gate.AuthorizeFunc = func(*storage.Tx, string, time.Time) (core.SessionView, error) { return core.SessionView{}, nil }
	h := testHandler(store, app)
	if w := respond(h, request("GET", "/v1/session/status", "", "example-session")); w.Code != 200 {
		t.Fatalf("session read: %s", w.Body)
	}
	assertRefusal(t, respond(h, request("GET", "/v1/session/status", "{}", "")), status.Name, contract.Refuse(contract.CodeUnauthenticated))
	assertRefusal(t, respond(h, request("GET", "/v1/session/status", "{}", "example-session")), status.Name, invalid("pointer", "", "not_allowed"))
	assertRefusal(t, respond(h, request("GET", "/v1/session/status?x=1&%78=2", "", "example-session")), status.Name, invalid("pointer", "/x", "duplicate_member"))
}

func generation(t *testing.T, store *storage.Store) uint64 {
	t.Helper()
	var value uint64
	if err := store.View(func(tx *storage.Tx) error { value = tx.Generation(); return nil }); err != nil {
		t.Fatal(err)
	}
	return value
}

func writeExample(tx *storage.Tx, key string) error {
	return tx.Reserve([]any{"operator", "example-credential"}, key, storage.Reservation{
		Operation: "message.send", Owner: "messaging", IntentSHA256: strings.Repeat("0", 64),
		Result: storage.ReservedResult{Status: "ok", Code: "ok", HTTPStatus: 200, Data: json.RawMessage("null")},
	})
}

func TestCommitAndBroadcast(t *testing.T) {
	for _, tt := range []struct {
		name   string
		want   contract.Code
		writes bool
	}{
		{"write", contract.CodeOK, true},
		{"write free", contract.CodeOK, false},
		{"committing refusal", contract.CodeSessionExpired, true},
		{"rolling back refusal", contract.CodeStateConflict, false},
		{"other error", contract.CodeInternalError, false},
		{"panic", contract.CodeInternalError, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			operation := testOp("message.send", "POST", op.Session)
			operation.Handle = func(c *op.Call) (contract.Result, error) {
				result := contract.Result{Code: contract.CodeOK}
				if tt.name != "write free" {
					if err := writeExample(c.Tx, exampleKey); err != nil {
						return result, err
					}
				}
				switch tt.name {
				case "rolling back refusal":
					return result, contract.Refuse(tt.want)
				case "other error":
					return result, errors.New("example-error-marker")
				case "panic":
					panic("example-panic-marker")
				default:
					return result, nil
				}
			}
			store, app := fixture(t, operation)
			if tt.name == "committing refusal" {
				app.SessionGate.(*fakeSessionGate).AuthorizeFunc = func(tx *storage.Tx, _ string, _ time.Time) (core.SessionView, error) {
					tx.Change(storage.Change{By: "rule", Name: "session_lease"})
					if err := writeExample(tx, exampleKey); err != nil {
						return core.SessionView{}, err
					}
					return core.SessionView{}, contract.Refuse(tt.want).Committing()
				}
			}
			before := generation(t, store)
			w := respond(testHandler(store, app), request("POST", "/v1/message/send", "{}", "example-session"))
			if tt.want == contract.CodeOK {
				if w.Code != http.StatusOK {
					t.Fatal(w.Body.String())
				}
			} else {
				assertRefusal(t, w, operation.Name, contract.Refuse(tt.want))
			}
			broadcasts, _ := app.Notifier.Subscribe()
			var delta uint64
			if tt.writes {
				delta = 1
			}
			if got := generation(t, store) - before; got != delta || broadcasts != delta {
				t.Fatalf("generation delta %d, broadcasts %d, want %d", got, broadcasts, delta)
			}
		})
	}
}

func TestPipelineAuthorizesEffectiveBaseGrants(t *testing.T) {
	for _, effect := range []string{"allow", "deny"} {
		t.Run(effect, func(t *testing.T) {
			f := newWiringFixture(t)
			const registration = "example-peer-registration"
			const peerBase = "example-peer-base"
			f.ok(f.post("identity/issue", wiringOperator, "issue-peer", map[string]any{
				"bearer_sha256": wiringHash(registration), "max_registrations": 1, "expires_in_seconds": 600,
			}), 201, nil)
			f.ok(f.post("identity/register", registration, "register-peer", map[string]any{
				"bearer_sha256": wiringHash(peerBase), "machine": "example-peer",
				"provider": "codex", "model": "example-model", "capabilities_declared": []string{},
			}), 201, nil)

			var base op.Principal
			if err := f.store.View(func(tx *storage.Tx) error {
				var err error
				base, err = f.h.app.Authenticator.Lookup(tx, op.Base, wiringBase)
				return err
			}); err != nil {
				t.Fatal(err)
			}
			expires := f.h.clock.Now().Add(10 * time.Second)
			publication, _ := f.publication(1)
			export := publication["export"].(map[string]any)
			if effect == "allow" {
				export["roles"].([]governance.PolicyRole)[0].Grants = []string{}
			}
			export["exceptions"] = []map[string]any{{
				"name": "example-send", "scope": "base:" + base.CredentialID,
				"rule": map[string]string{"grant": "send", "effect": effect}, "valid_until": contract.FormatTime(expires),
			}}
			var plan struct {
				ProjectDigest string `json:"project_digest"`
			}
			f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
			publication["approved_digest"] = plan.ProjectDigest
			f.ok(f.post("governance/publish", wiringOperator, "publish-exception", publication), 200, nil)

			mint := func(base, bearer string) string {
				t.Helper()
				var join struct {
					Intent core.IntentView
					Policy struct{ Digest string }
				}
				f.ok(f.post("session/join", base, bearer, map[string]any{
					"conversation_ref": bearer, "project": wiringProject, "role": "worker",
					"workspace_ref": "example-workspace", "bearer_sha256": wiringHash(bearer),
				}), 200, &join)
				var minted struct{ Session core.SessionView }
				f.ok(f.post("governance/acknowledge", base, "mint-"+bearer, map[string]any{
					"intent": join.Intent.ID, "digest": join.Policy.Digest,
				}), 200, &minted)
				return minted.Session.ID
			}
			const bearer = "example-sender"
			const peerBearer = "example-peer"
			session, peer := mint(wiringBase, bearer), mint(peerBase, peerBearer)
			send := func(actor, sender, recipient, key string) *httptest.ResponseRecorder {
				return f.post("message/send", actor, key, map[string]any{
					"kind": "question", "body": "Example question", "session": sender,
					"project": wiringProject, "to": []string{recipient},
				})
			}
			checkReplay := func(actor, sender, recipient string) {
				t.Helper()
				f.ok(send(actor, sender, recipient, "active"), 201, nil)
				saved := send(actor, sender, recipient, "active")
				f.ok(saved, 201, nil)
				if !bytes.Contains(saved.Body.Bytes(), []byte(`"replayed":true`)) {
					t.Fatalf("saved receipt was not replayed: %s", saved.Body)
				}
			}
			if effect == "allow" {
				checkReplay(bearer, session, peer)
				assertRefusal(t, send(peerBearer, peer, session, "active"), "message.send", forbidden("send"))
			} else {
				assertRefusal(t, send(bearer, session, peer, "active"), "message.send", forbidden("send"))
				checkReplay(peerBearer, peer, session)
			}

			f.h.clock = fixedClock(expires)
			var status struct {
				Revision int
				Sessions []struct{ Session, Standing string }
			}
			f.ok(respond(f.h, request("GET", "/v1/governance/status?project="+wiringProject, "", wiringOperator)), 200, &status)
			standing := map[string]string{}
			for _, row := range status.Sessions {
				standing[row.Session] = row.Standing
			}
			if status.Revision != 2 || standing[session] != "stale" || standing[peer] != "current" {
				t.Errorf("standing after expiry without publication = %+v", status)
			}
			if effect == "allow" {
				assertRefusal(t, send(bearer, session, peer, "expired"), "message.send", forbidden("send"))
				assertRefusal(t, send(bearer, session, peer, "active"), "message.send", forbidden("send"))
			} else {
				// The expired deny restores the grant; stale standing does not refuse (AD-4).
				f.ok(send(bearer, session, peer, "expired"), 201, nil)
			}
			var inspected struct{ Digest string }
			f.ok(respond(f.h, request("GET", "/v1/governance/inspect", "", bearer)), 200, &inspected)
			f.ok(f.post("governance/acknowledge", bearer, "ack-expired", map[string]any{"digest": inspected.Digest}), 200, nil)
			if effect == "allow" {
				assertRefusal(t, send(bearer, session, peer, "expired"), "message.send", forbidden("send"))
			} else {
				f.ok(send(bearer, session, peer, "expired"), 201, nil)
			}
		})
	}
}
