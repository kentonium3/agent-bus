package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const testOrigin = "https://bus.example.test"
const exampleKey = "example-retry-key"

func fixture(t *testing.T, ops ...op.Op) (*storage.Store, *components) {
	t.Helper()
	store := tempStore(t, nil, nil)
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
	store, app := fixture(t, join, status)
	gate := app.SessionGate.(*fakeSessionGate)
	for _, state := range []string{"idle", "left", "retired", "gone"} {
		gate.StateFunc = func(*storage.Tx, string) (string, bool, error) { return state, true, nil }
		h := testHandler(store, app)
		w := respond(h, request("POST", "/v1/session/join", "{}", "example-session"))
		if state == "gone" {
			if w.Code != 200 {
				t.Fatalf("gone join: %s", w.Body)
			}
		} else {
			assertRefusal(t, w, join.Name, forbidden("base"))
		}
	}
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
			export["schema_version"] = 2
			if effect == "allow" {
				export["roles"].([]core.RoleEntry)[0].Grants = []string{}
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
				assertRefusal(t, send(bearer, session, peer, "active"), "message.send", contract.Refuse(contract.CodeAcknowledgementRequired))
			} else {
				assertRefusal(t, send(bearer, session, peer, "expired"), "message.send", contract.Refuse(contract.CodeAcknowledgementRequired))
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
