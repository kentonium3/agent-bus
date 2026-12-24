package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

// The emit and status handlers come with later work, so these tests reach
// the producer checks through an operation declared the way signal.emit is.
const (
	producerPath         = "/v1/test/producer"
	producerName         = "test.producer"
	producerBearer       = "example-producer-bearer"
	producerOperator     = "example-producer-operator"
	producerSession      = "example-producer-session"
	producerBase         = "example-producer-base"
	producerRegistration = "example-producer-registration"
	producerUnknown      = "example-producer-unknown"
	controllerAddr       = "192.0.2.10:8443" // the private address the controller listens on
	hostPeer             = "192.0.2.10:40000"
	remotePeer           = "192.0.2.15:40000"
)

type connAddr string

func (a connAddr) Network() string { return "tcp" }
func (a connAddr) String() string  { return string(a) }

// onConnection gives a request the addresses of an accepted connection: the
// peer's, and the connection's own local one (none when local is empty).
func onConnection(r *http.Request, peer, local string) *http.Request {
	r.RemoteAddr = peer
	if local == "" {
		return r
	}
	return r.WithContext(context.WithValue(r.Context(), http.LocalAddrContextKey, connAddr(local)))
}

type producerFixture struct {
	t        *testing.T
	store    *storage.Store
	h        *handler
	logs     *bytes.Buffer
	lookups  *int
	producer identity.ProducerView
}

func newProducerFixture(t *testing.T) producerFixture {
	t.Helper()
	clock := fixedClock(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	logs := &bytes.Buffer{}
	logger := serverLogger(logs, clock)
	store := storagetest.TempStore(t, Families(), nil)
	app := wire(store, store.Owner("membership"), clock, testOrigin, "example", logger, t.TempDir(), Config{settings: settingsWith(t, nil)})
	emit := testOp(producerName, http.MethodPost, op.Producer)
	emit.LocalOnly = true
	app.Ops = append(app.Ops, emit, testOp("test.operator", http.MethodGet, op.Operator),
		testOp("test.session", http.MethodGet, op.Session), testOp("test.shared", http.MethodGet, op.Session|op.Operator))
	logger.SetOperations(logOperations(app.Ops))
	app.SessionGate = &fakeSessionGate{
		StateFunc: func(*storage.Tx, string) (string, bool, error) { return "idle", true, nil },
		AuthorizeFunc: func(*storage.Tx, string, time.Time) (core.SessionView, error) {
			return core.SessionView{}, nil
		},
		RenewFunc:  func(*storage.Tx, string, time.Time) (core.SessionView, error) { return core.SessionView{}, nil },
		GrantsFunc: func(*storage.Tx, string) ([]string, error) { return nil, nil },
	}
	lookups := new(int)
	app.Authenticator = &fakeAuthenticator{LookupFunc: func(tx *storage.Tx, route op.BearerKind, bearer string) (op.Principal, error) {
		*lookups++
		return app.Identity.Issuer().Lookup(tx, route, bearer)
	}}
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(clock.Now())
		tx.Change(storage.Change{By: "command", Name: "test.seed"})
		if _, err := app.Identity.CreateOperator(tx, wiringHash(producerOperator), testOrigin); err != nil {
			return err
		}
		_, err := app.Identity.CreateSession(tx, wiringHash(producerSession), "a-"+id26(1), "s-"+id26(2))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	f := producerFixture{t: t, store: store, h: newHandler(store, testOrigin, clock, app).(*handler), logs: logs, lookups: lookups}
	// The registration key and the base credential come through their own
	// operations, and the producer credential through signal.issue.
	f.ok(f.post("/v1/identity/issue", producerOperator, "issue-key", `{"schema_version":1,"bearer_sha256":"`+wiringHash(producerRegistration)+
		`","max_registrations":2,"expires_in_seconds":600}`), http.StatusCreated, nil)
	f.ok(f.post("/v1/identity/register", producerRegistration, "register", `{"schema_version":1,"bearer_sha256":"`+wiringHash(producerBase)+
		`","machine":"example-workstation","provider":"codex","model":"example-model","capabilities_declared":[]}`), http.StatusCreated, nil)
	var data struct{ Producer identity.ProducerView }
	f.ok(f.issue("ups", producerBearer, "issue-producer"), http.StatusCreated, &data)
	f.producer = data.Producer
	return f
}

func (f producerFixture) post(path, bearer, key, body string) *httptest.ResponseRecorder {
	r := onConnection(request(http.MethodPost, path, body, bearer), hostPeer, controllerAddr)
	if key != "" {
		r.Header.Set("Idempotency-Key", "example-producer-"+key)
	}
	return respond(f.h, r)
}

func (f producerFixture) issue(name, secret, key string) *httptest.ResponseRecorder {
	return f.post("/v1/signal/issue", producerOperator, key,
		fmt.Sprintf(`{"schema_version":1,"name":%q,"types":["power"],"bearer_sha256":%q}`, name, wiringHash(secret)))
}

func (f producerFixture) revoke(id, key string) *httptest.ResponseRecorder {
	return f.post("/v1/signal/revoke", producerOperator, key, `{"schema_version":1,"producer":"`+id+`"}`)
}

func (f producerFixture) ok(w *httptest.ResponseRecorder, status int, data any) {
	f.t.Helper()
	wiringFixture{t: f.t}.ok(w, status, data)
}

// emit presents a bearer to the producer route from a peer.
func (f producerFixture) emit(peer, bearer string) *httptest.ResponseRecorder {
	return respond(f.h, onConnection(request(http.MethodPost, producerPath, "{}", bearer), peer, controllerAddr))
}

// counted reports whether the peer has a counted failure in the class of a route.
func (f producerFixture) counted(peer string, bearers op.BearerKind) bool {
	f.t.Helper()
	var counted bool
	if err := f.store.View(func(tx *storage.Tx) (err error) {
		counted, err = f.h.app.Identity.HasAuthFailures(tx, identity.LockoutKey(peerKey(&http.Request{RemoteAddr: peer}), bearers))
		return err
	}); err != nil {
		f.t.Fatal(err)
	}
	return counted
}

var notLocal = contract.Refuse(contract.CodeForbidden).WithData(map[string]string{"reason": "not_local"})

// Security test 1. Risk: a stolen producer secret can do something other
// than report its signal. Every route that takes a credential refuses it,
// from the controller's host and from elsewhere. The loop reads the whole
// route table, so a route added later is covered. The two health routes
// take no credential and are the only exemption.
func TestProducerRefusedOnEveryOtherRoute(t *testing.T) {
	f := newProducerFixture(t)
	before := generation(t, f.store)
	var public []string
	checked := 0
	for path, operation := range f.h.routes {
		if path == "/" { // the status page, served by controller.status
			continue
		}
		if operation.Bearers == 0 {
			public = append(public, operation.Name)
			continue
		}
		if operation.Bearers&op.Producer != 0 {
			if path != producerPath && path != "/v1/signal/emit" {
				t.Errorf("%s accepts a producer credential", operation.Name)
			}
			continue
		}
		var want *contract.Refusal
		switch {
		case operation.Bearers == op.Registration:
			want = contract.Refuse(contract.CodeUnauthenticated)
		case operation.Bearers&op.Base != 0:
			want = forbidden("base")
		case operation.Bearers&op.Session != 0:
			want = forbidden("session")
		default:
			want = forbidden("operator")
		}
		body := ""
		if operation.Method == http.MethodPost {
			body = `{"schema_version":1}`
		}
		for _, peer := range []string{hostPeer, remotePeer} {
			r := onConnection(request(operation.Method, path, body, producerBearer), peer, controllerAddr)
			r.Header.Set("Idempotency-Key", "example-producer-every-route")
			if w := respond(f.h, r); w.Code != contract.HTTPStatus(want.Code, 0) || !bytes.Equal(w.Body.Bytes(), contract.RefusalEnvelope(operation.Name, want)) {
				t.Errorf("%s from %s: HTTP %d, %s", operation.Name, peer, w.Code, w.Body)
			}
		}
		checked++
	}
	slices.Sort(public)
	if !slices.Equal(public, []string{"health.live", "health.ready"}) {
		t.Errorf("routes that take no credential = %v", public)
	}
	if checked < 60 {
		t.Errorf("only %d routes were checked", checked)
	}
	if w := f.h.routes["/"]; w.Bearers == 0 || w.Bearers&op.Producer != 0 {
		t.Error("the status page is open to a producer")
	}
	if got := generation(t, f.store); got != before {
		t.Errorf("refused producer requests changed the store generation from %d to %d", before, got)
	}
	for _, peer := range []string{hostPeer, remotePeer} {
		for _, bearers := range []op.BearerKind{op.Operator, op.Session, op.Session | op.Operator, op.Registration, op.Producer} {
			if f.counted(peer, bearers) {
				t.Errorf("a refused producer request counted against %s in class %v", peer, bearers)
			}
		}
	}
	// The credential still works where it belongs.
	f.ok(f.emit(hostPeer, producerBearer), http.StatusOK, nil)
}

// Security test 2. Risk: another kind of credential reports a signal. The
// refusal names the kind the route wants.
func TestOtherCredentialsRefusedOnProducerRoute(t *testing.T) {
	f := newProducerFixture(t)
	key := seedAuthFailure(t, f.store, f.h.app.Identity, &http.Request{RemoteAddr: hostPeer}, op.Producer, f.h.clock.Now())
	before := generation(t, f.store)
	for _, bearer := range []string{producerOperator, producerSession, producerBase, producerRegistration} {
		assertRefusal(t, f.emit(hostPeer, bearer), producerName, forbidden("producer"))
	}
	// A valid credential of the wrong kind neither changes the store nor
	// clears the class's counter.
	if got := generation(t, f.store); got != before {
		t.Errorf("wrong-kind requests changed the store generation from %d to %d", before, got)
	}
	assertAuthFailures(t, f.store, f.h.app.Identity, key, true)
	f.ok(f.emit(hostPeer, producerBearer), http.StatusOK, nil)
	assertAuthFailures(t, f.store, f.h.app.Identity, key, false)
}

// Security test 4. Risk: a caller on another machine reports a signal, or
// raises the producer lockout so that the host's own hook is refused. It is
// refused before the lockout check and before any credential is looked up,
// and it leaves no record.
func TestRemotePeerRefusedBeforeLockoutAndCredential(t *testing.T) {
	f := newProducerFixture(t)
	before, lookups := generation(t, f.store), *f.lookups
	for _, auth := range []string{producerUnknown, producerUnknown, producerUnknown, producerUnknown, producerUnknown, producerUnknown, producerBearer, producerOperator, ""} {
		r := onConnection(request(http.MethodPost, producerPath, "{", auth), remotePeer, controllerAddr)
		// No header makes a peer local.
		r.Header.Set("X-Forwarded-For", "127.0.0.1")
		r.Header.Set("Forwarded", "for=127.0.0.1")
		r.Header.Set("X-Real-IP", "192.0.2.10")
		assertRefusal(t, respond(f.h, r), producerName, notLocal)
	}
	if *f.lookups != lookups {
		t.Errorf("a remote peer's credential was looked up %d times", *f.lookups-lookups)
	}
	if got := generation(t, f.store); got != before {
		t.Errorf("remote requests changed the store generation from %d to %d", before, got)
	}
	if f.counted(remotePeer, op.Producer) {
		t.Error("a remote peer left a producer lockout record")
	}
	// Were a lockout stored for that peer, it would still hear not_local.
	for range 5 {
		seedAuthFailure(t, f.store, f.h.app.Identity, &http.Request{RemoteAddr: remotePeer}, op.Producer, f.h.clock.Now())
	}
	assertRefusal(t, f.emit(remotePeer, producerBearer), producerName, notLocal)
	// A connection whose own address cannot be read is refused too.
	assertRefusal(t, respond(f.h, onConnection(request(http.MethodPost, producerPath, "{}", producerBearer), hostPeer, "")), producerName, notLocal)
	// The host itself is unaffected, on its private address and on loopback.
	for _, peer := range []string{hostPeer, "127.0.0.1:40000", "[::1]:40000"} {
		f.ok(f.emit(peer, producerBearer), http.StatusOK, nil)
	}
	// Steps 1 and 2 of the pipeline still answer first.
	r := onConnection(request(http.MethodGet, producerPath, "", producerBearer), remotePeer, controllerAddr)
	if w := respond(f.h, r); w.Code != http.StatusMethodNotAllowed {
		t.Fatalf("wrong method from a remote peer: HTTP %d, %s", w.Code, w.Body)
	}
}

// Security test 5. Risk: a broken hook locks every agent on the host out of
// the bus, or the operator; or failing agents silence the power signal.
func TestProducerLockoutClassIsolation(t *testing.T) {
	probes := []struct {
		path, bearer string
		bearers      op.BearerKind
	}{
		{producerPath, producerBearer, op.Producer},
		{"/v1/test/session", producerSession, op.Session},
		{"/v1/test/operator", producerOperator, op.Operator},
		{"/v1/test/shared", producerOperator, op.Session | op.Operator},
	}
	busy := contract.Refuse(contract.CodeBusy)
	busy.RetryAfter = 900
	for _, locked := range probes {
		t.Run(locked.path, func(t *testing.T) {
			f := newProducerFixture(t)
			send := func(path, bearer string) *httptest.ResponseRecorder {
				operation := f.h.routes[path]
				body := ""
				if operation.Method == http.MethodPost {
					body = "{}"
				}
				return respond(f.h, onConnection(request(operation.Method, path, body, bearer), hostPeer, controllerAddr))
			}
			for range 5 {
				assertRefusal(t, send(locked.path, producerUnknown), f.h.routes[locked.path].Name, contract.Refuse(contract.CodeUnauthenticated))
			}
			for _, probe := range probes {
				w := send(probe.path, probe.bearer)
				if probe.path == locked.path {
					assertRefusal(t, w, f.h.routes[probe.path].Name, busy)
				} else if w.Code != http.StatusOK {
					t.Errorf("%s after locking %s: HTTP %d, %s", probe.path, locked.path, w.Code, w.Body)
				}
				if got := f.counted(hostPeer, probe.bearers); got != (probe.path == locked.path) {
					t.Errorf("class of %s counted = %t after locking %s", probe.path, got, locked.path)
				}
			}
		})
	}
}

// Security test 6, over HTTP. Risk: a revoked producer credential still
// reports, or a hook that keeps retrying with one locks the host's producer
// class and so silences a newly issued credential.
func TestRevokedProducerRefusedWithoutLockout(t *testing.T) {
	f := newProducerFixture(t)
	var second struct{ Producer identity.ProducerView }
	f.ok(f.issue("ups", "example-producer-second", "issue-second"), http.StatusCreated, &second)
	f.ok(f.revoke(f.producer.ID, "revoke"), http.StatusOK, nil)
	for range 7 {
		assertRefusal(t, f.emit(hostPeer, producerBearer), producerName, contract.Refuse(contract.CodeUnauthenticated))
	}
	if f.counted(hostPeer, op.Producer) {
		t.Error("a revoked credential counted toward the producer lockout")
	}
	f.ok(f.emit(hostPeer, "example-producer-second"), http.StatusOK, nil)
}

// Risk: the two signal operations are wired, keyed and answer what the
// contract fixes, through the real pipeline.
func TestSignalIssueAndRevokeOverHTTP(t *testing.T) {
	f := newProducerFixture(t)
	if want := (identity.ProducerView{ID: f.producer.ID, Name: "ups", Types: []string{"power"}, IssuedAt: "2026-01-01T00:00:00.000Z", Valid: true}); !strings.HasPrefix(f.producer.ID, "c-") ||
		!slices.Equal(f.producer.Types, want.Types) || f.producer.Name != want.Name || f.producer.IssuedAt != want.IssuedAt || !f.producer.Valid || f.producer.Reason != nil {
		t.Fatalf("issued producer = %+v", f.producer)
	}
	assertRefusal(t, f.issue("ups", "example-producer-other", ""), "signal.issue", invalid("header", "Idempotency-Key", "missing"))
	assertRefusal(t, f.issue("other", producerBearer, "reused-hash"), "signal.issue", contract.Refuse(contract.CodeStateConflict))
	assertRefusal(t, f.post("/v1/signal/issue", producerOperator, "bad-type", `{"schema_version":1,"name":"ups","types":["other"],"bearer_sha256":"`+wiringHash("example-producer-other")+`"}`),
		"signal.issue", invalid("pointer", "/types/0", "format"))
	for _, bearer := range []string{producerSession, producerBase, producerBearer} {
		assertRefusal(t, f.post("/v1/signal/issue", bearer, "wrong-kind", "{"), "signal.issue", forbidden("operator"))
		assertRefusal(t, f.post("/v1/signal/revoke", bearer, "wrong-kind", "{"), "signal.revoke", forbidden("operator"))
	}
	// Both operations work from any host the operator works from.
	r := onConnection(request(http.MethodPost, "/v1/signal/revoke", `{"schema_version":1,"producer":"c-`+id26(9)+`"}`, producerOperator), remotePeer, controllerAddr)
	r.Header.Set("Idempotency-Key", "example-producer-not-found")
	assertRefusal(t, respond(f.h, r), "signal.revoke", contract.Refuse(contract.CodeNotFound))

	type revoked struct {
		Producer identity.ProducerView
		Effects  []contract.Effect
	}
	var first, replay, repeat revoked
	w := f.revoke(f.producer.ID, "revoke")
	f.ok(w, http.StatusOK, &first)
	if first.Producer.Valid || first.Producer.Reason == nil || *first.Producer.Reason != "revoked" ||
		!slices.Equal(first.Effects, []contract.Effect{{Kind: "credential", Target: f.producer.ID, Result: "applied"}}) {
		t.Fatalf("revoke = %s", w.Body)
	}
	f.ok(f.revoke(f.producer.ID, "revoke"), http.StatusOK, &replay)
	w = f.revoke(f.producer.ID, "revoke-again")
	f.ok(w, http.StatusOK, &repeat)
	var envelope struct{ Code contract.Code }
	if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil || envelope.Code != contract.CodeUnchanged ||
		repeat.Effects == nil || len(repeat.Effects) != 0 || repeat.Producer.Valid || len(replay.Effects) != 1 {
		t.Fatalf("repeated revoke = %s", w.Body)
	}
}

// Security test 7. Risk: the producer's secret, or the hash that stands for
// it, leaks through an answer, a header or the service log.
func TestProducerSecretAndHashAppearNowhere(t *testing.T) {
	f := newProducerFixture(t)
	var seen bytes.Buffer
	record := func(w *httptest.ResponseRecorder) *httptest.ResponseRecorder {
		_ = w.Header().Write(&seen)
		seen.Write(w.Body.Bytes())
		return w
	}
	const secret = "example-producer-watched"
	var issued struct{ Producer identity.ProducerView }
	f.ok(record(f.issue("ups", secret, "watched")), http.StatusCreated, &issued)
	f.ok(record(f.issue("ups", secret, "watched")), http.StatusCreated, nil) // the saved answer of a retry
	record(f.issue("ups", secret, "watched-reused"))                         // state_conflict
	record(f.post("/v1/signal/issue", producerOperator, "watched", `{"schema_version":1,"name":"other","types":["power"],"bearer_sha256":"`+wiringHash(secret)+`"}`))
	f.ok(record(f.emit(hostPeer, secret)), http.StatusOK, nil)
	record(f.emit(remotePeer, secret))
	record(respond(f.h, onConnection(request(http.MethodGet, producerPath, "", secret), hostPeer, controllerAddr)))
	record(respond(f.h, onConnection(request(http.MethodPost, producerPath, `{"extra":1}`, secret), hostPeer, controllerAddr)))
	for path, operation := range f.h.routes {
		body := ""
		if operation.Method == http.MethodPost {
			body = "{"
		}
		record(respond(f.h, onConnection(request(operation.Method, path, body, secret), hostPeer, controllerAddr)))
	}
	record(respond(f.h, onConnection(request(http.MethodGet, "/v1/identity/list", "", producerOperator), hostPeer, controllerAddr)))
	f.ok(record(f.revoke(issued.Producer.ID, "watched-revoke")), http.StatusOK, nil)
	f.ok(record(f.revoke(issued.Producer.ID, "watched-revoke-again")), http.StatusOK, nil)
	record(f.emit(hostPeer, secret))
	if err := f.store.View(func(tx *storage.Tx) error {
		tx.SetNow(f.h.clock.Now())
		producers, err := f.h.app.Identity.Producers(tx)
		if err != nil {
			return err
		}
		_, lookupErr := f.h.app.Identity.Issuer().Lookup(tx, op.Producer, secret)
		return json.NewEncoder(&seen).Encode(map[string]any{"producers": producers, "error": fmt.Sprint(lookupErr)})
	}); err != nil {
		t.Fatal(err)
	}
	seen.Write(f.logs.Bytes())
	// The watch is live: it saw the credential's id in answers and requests in the log.
	if !bytes.Contains(seen.Bytes(), []byte(issued.Producer.ID)) || !bytes.Contains(f.logs.Bytes(), []byte(producerName)) ||
		!bytes.Contains(f.logs.Bytes(), []byte("signal.issue")) {
		t.Fatal("the answers and the log were not captured")
	}
	for name, value := range map[string]string{"secret": secret, "hash": wiringHash(secret)} {
		if bytes.Contains(bytes.ToLower(seen.Bytes()), []byte(value)) {
			t.Errorf("the producer's %s appears in an answer, a header or the log", name)
		}
	}
}
