package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const (
	lockoutOperator = "example-lockout-operator"
	lockoutSession  = "example-lockout-session"
	lockoutRevoked  = "example-lockout-revoked"
	lockoutUnknown  = "example-lockout-unknown"
	lockoutPeer     = "192.0.2.15"
	lockoutPath     = "/v1/test/operator"
)

func lockoutFixture(t *testing.T) (*storage.Store, *handler, time.Time) {
	t.Helper()
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	clock := fixedClock(now)
	store := tempStore(t, Families(), nil)
	app := wire(store, clock, testOrigin, "example", nil, t.TempDir())
	app.Ops = append(app.Ops, testOp("test.operator", http.MethodGet, op.Operator),
		testOp("test.session", http.MethodGet, op.Session),
		testOp("test.shared", http.MethodGet, op.Session|op.Operator))
	app.SessionGate = &fakeSessionGate{
		StateFunc: func(*storage.Tx, string) (string, bool, error) { return "idle", true, nil },
		AuthorizeFunc: func(*storage.Tx, string, time.Time) (core.SessionView, error) {
			return core.SessionView{}, nil
		},
		RenewFunc:  func(*storage.Tx, string, time.Time) (core.SessionView, error) { return core.SessionView{}, nil },
		GrantsFunc: func(*storage.Tx, string) ([]string, error) { return nil, nil },
	}
	hash := func(secret string) string {
		sum := sha256.Sum256([]byte(secret))
		return hex.EncodeToString(sum[:])
	}
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(now)
		tx.Change(storage.Change{By: "command", Name: "test.seed"})
		if _, err := app.Identity.CreateOperator(tx, hash(lockoutOperator), testOrigin); err != nil {
			return err
		}
		if _, err := app.Identity.CreateSession(tx, hash(lockoutSession), "a-"+id26(1), "s-"+id26(2)); err != nil {
			return err
		}
		id, err := app.Identity.CreateSession(tx, hash(lockoutRevoked), "a-"+id26(1), "s-"+id26(1))
		if err != nil {
			return err
		}
		return app.Identity.RevokeSession(tx, id)
	}); err != nil {
		t.Fatal(err)
	}
	return store, newHandler(store, testOrigin, clock, app).(*handler), now
}

func lockoutRequest(h *handler, path, remoteAddr, authorization string) *httptest.ResponseRecorder {
	r := request(h.routes[path].Method, path, "", "")
	r.RemoteAddr = remoteAddr
	r.Header.Set("X-Forwarded-For", "192.0.2.99")
	if authorization != "" {
		r.Header.Set("Authorization", authorization)
	}
	return respond(h, r)
}

func TestLockoutAcrossConnectionsAndRoutes(t *testing.T) {
	store, h, _ := lockoutFixture(t)
	for i := range 5 {
		w := lockoutRequest(h, lockoutPath, lockoutPeer+":"+strconv.Itoa(10000+i), "Bearer "+lockoutUnknown+strconv.Itoa(i))
		assertRefusal(t, w, "test.operator", contract.Refuse(contract.CodeUnauthenticated))
	}
	busy := contract.Refuse(contract.CodeBusy)
	busy.RetryAfter = 900
	var first []byte
	for _, auth := range []string{"Bearer " + lockoutOperator, "Bearer " + lockoutUnknown, "Bearer " + lockoutRevoked, "Basic invalid", ""} {
		w := lockoutRequest(h, lockoutPath, lockoutPeer+":11000", auth)
		assertRefusal(t, w, "test.operator", busy)
		var body struct {
			RetryAfter int `json:"retry_after_seconds"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil || w.Header().Get("Retry-After") != strconv.Itoa(body.RetryAfter) {
			t.Fatalf("retry hint differs between header and body: HTTP %d", w.Code)
		}
		if first != nil && !bytes.Equal(first, w.Body.Bytes()) {
			t.Fatal("busy response changed with the authorization header")
		}
		first = w.Body.Bytes()
	}
	if w := lockoutRequest(h, lockoutPath, "192.0.2.16:11000", "Bearer "+lockoutOperator); w.Code != http.StatusOK {
		t.Fatalf("second peer: HTTP %d, %s", w.Code, w.Body)
	}
	for path, operation := range routes(append(healthOps(), h.app.Ops...)) {
		t.Run(operation.Name, func(t *testing.T) {
			w := lockoutRequest(h, path, lockoutPeer+":11000", "Bearer "+lockoutRevoked)
			switch operation.Bearers {
			case op.Operator:
				assertRefusal(t, w, operation.Name, busy)
			case 0:
				if w.Code != http.StatusOK {
					t.Fatalf("health route: HTTP %d, %s", w.Code, w.Body)
				}
			default:
				assertRefusal(t, w, operation.Name, contract.Refuse(contract.CodeUnauthenticated))
			}
		})
	}
	if err := store.View(func(tx *storage.Tx) error {
		tx.SetNow(h.clock.Now())
		peer := fmt.Sprintf("%x", sha256.Sum256([]byte(lockoutPeer)))
		key := identity.LockoutKey(peer, op.Operator)
		var refusal *contract.Refusal
		if err := h.app.Identity.CheckLockout(tx, key); !errors.As(err, &refusal) || refusal.Code != contract.CodeBusy {
			t.Fatal("lockout was not stored under the peer's operator class key")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestLockoutClassIsolation(t *testing.T) {
	probes := []struct{ path, bearer string }{
		{lockoutPath, lockoutOperator},
		{"/v1/test/session", lockoutSession},
		{"/v1/test/shared", lockoutOperator},
	}
	for _, locked := range probes {
		t.Run(locked.path, func(t *testing.T) {
			_, h, _ := lockoutFixture(t)
			addr := lockoutPeer + ":11000"
			for range 5 {
				w := lockoutRequest(h, locked.path, addr, "Bearer "+lockoutUnknown)
				assertRefusal(t, w, h.routes[locked.path].Name, contract.Refuse(contract.CodeUnauthenticated))
			}
			for _, probe := range probes {
				w := lockoutRequest(h, probe.path, addr, "Bearer "+probe.bearer)
				if probe.path == locked.path {
					busy := contract.Refuse(contract.CodeBusy)
					busy.RetryAfter = 900
					assertRefusal(t, w, h.routes[probe.path].Name, busy)
				} else if w.Code != http.StatusOK {
					t.Fatalf("%s after locking %s: HTTP %d, %s", probe.path, locked.path, w.Code, w.Body)
				}
			}
		})
	}
}

func TestLockoutFailureClassification(t *testing.T) {
	_, h, _ := lockoutFixture(t)
	addr := lockoutPeer + ":10000"
	unauthenticated := contract.Refuse(contract.CodeUnauthenticated)
	for range 6 {
		assertRefusal(t, lockoutRequest(h, lockoutPath, addr, "Bearer "+lockoutRevoked), "test.operator", unauthenticated)
	}
	// Missing and malformed Authorization count. A wrong-kind forbidden request leaves the counter intact.
	for _, auth := range []string{"", "Basic invalid", "Bearer " + lockoutUnknown, "Bearer " + lockoutUnknown} {
		assertRefusal(t, lockoutRequest(h, lockoutPath, addr, auth), "test.operator", unauthenticated)
	}
	assertRefusal(t, lockoutRequest(h, lockoutPath, addr, "Bearer "+lockoutSession), "test.operator", forbidden("operator"))
	assertRefusal(t, lockoutRequest(h, lockoutPath, addr, "Bearer "+lockoutUnknown), "test.operator", unauthenticated)
	busy := contract.Refuse(contract.CodeBusy)
	busy.RetryAfter = 900
	assertRefusal(t, lockoutRequest(h, lockoutPath, addr, "Bearer "+lockoutOperator), "test.operator", busy)
}

func TestReadRouteFailuresLockPeer(t *testing.T) {
	unauthenticated := contract.Refuse(contract.CodeUnauthenticated)
	busy := contract.Refuse(contract.CodeBusy)
	busy.RetryAfter = 900
	for _, path := range []string{"/v1/controller/status", snapshotPath} {
		t.Run(path, func(t *testing.T) {
			store, h, _ := lockoutFixture(t)
			name := h.routes[path].Name
			addr := lockoutPeer + ":10000"
			before := generation(t, store)
			for range 6 {
				assertRefusal(t, lockoutRequest(h, path, addr, "Bearer "+lockoutRevoked), name, unauthenticated)
			}
			if got := generation(t, store); got != before {
				t.Fatalf("revoked bearer changed generation from %d to %d", before, got)
			}
			// Both read routes share the operator class with writable operator routes.
			for range 5 {
				assertRefusal(t, lockoutRequest(h, path, addr, "Bearer "+lockoutUnknown), name, unauthenticated)
			}
			assertRefusal(t, lockoutRequest(h, lockoutPath, lockoutPeer+":11000", "Bearer "+lockoutOperator), "test.operator", busy)
			for route, operation := range h.routes {
				if operation.Bearers == op.Operator && route != lockoutPath {
					assertRefusal(t, lockoutRequest(h, route, lockoutPeer+":11000", "Bearer "+lockoutOperator), operation.Name, busy)
				}
			}
		})
	}
}

func seedAuthFailure(t *testing.T, store *storage.Store, service *identity.Service, req *http.Request, bearers op.BearerKind, at time.Time) string {
	t.Helper()
	key := identity.LockoutKey(peerKey(req), bearers)
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(at)
		tx.Change(storage.Change{By: "command", Name: "test.seed"})
		return service.RecordAuthFailure(tx, key)
	}); err != nil {
		t.Fatal(err)
	}
	return key
}

func assertAuthFailures(t *testing.T, store *storage.Store, service *identity.Service, key string, want bool) {
	t.Helper()
	if err := store.View(func(tx *storage.Tx) error {
		got, err := service.HasAuthFailures(tx, key)
		if err == nil && got != want {
			t.Errorf("stored failures = %t, want %t", got, want)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func TestLockoutClearSurvivesInvalidQuery(t *testing.T) {
	for _, path := range []string{lockoutPath, "/v1/controller/status"} {
		t.Run(path, func(t *testing.T) {
			store, h, _ := lockoutFixture(t)
			addr := lockoutPeer + ":10000"
			name := h.routes[path].Name
			for range 4 {
				assertRefusal(t, lockoutRequest(h, path, addr, "Bearer "+lockoutUnknown), name, contract.Refuse(contract.CodeUnauthenticated))
			}
			before := generation(t, store)
			req := request(http.MethodGet, path+"?x=1&x=2", "", lockoutOperator)
			req.RemoteAddr = addr
			assertRefusal(t, respond(h, req), name, invalid("pointer", "/x", "duplicate_member"))
			key := identity.LockoutKey(peerKey(req), h.routes[path].Bearers)
			assertAuthFailures(t, store, h.app.Identity, key, false)
			if got := generation(t, store); got != before+1 {
				t.Fatalf("invalid query advanced the generation by %d, want 1", got-before)
			}
			assertRefusal(t, lockoutRequest(h, path, addr, "Bearer "+lockoutUnknown), name, contract.Refuse(contract.CodeUnauthenticated))
			if w := lockoutRequest(h, path, addr, "Bearer "+lockoutOperator); w.Code != http.StatusOK {
				t.Fatalf("valid probe: HTTP %d, %s", w.Code, w.Body)
			}
		})
	}
}

func TestStaleStatusAttemptsDiscardLockoutClear(t *testing.T) {
	store, h, now := lockoutFixture(t)
	const path = "/v1/controller/status"
	operation := h.routes[path]
	handle := operation.Handle
	attempts := 0
	operation.Handle = func(call *op.Call) (contract.Result, error) {
		attempts++
		h.app.Status.Count("requests.ok", 1)
		if err := store.Update(func(tx *storage.Tx) error {
			if err := h.app.beforeWrite(tx); err != nil {
				return err
			}
			tx.SetNow(now)
			tx.Change(storage.Change{By: "command", Name: "test.seed"})
			return h.app.Identity.RecordAuthFailure(tx, identity.LockoutKey("other-peer", op.Operator))
		}); err != nil {
			return contract.Result{}, err
		}
		return handle(call)
	}
	h.routes[path] = operation
	req := request(http.MethodGet, path, "", lockoutOperator)

	// The handler writes while CounterView holds a read transaction, so a bbolt
	// remap would wait on that same read. Free a 4 MiB overflow span to cover
	// the three small writes even on 16 KiB pages. The seed write below starts
	// without readers and moves the deleted pages onto the allocatable freelist.
	padding := store.Owner("storage")
	paddingKey := []any{"test-mmap-padding"}
	change := storage.Change{By: "command", Name: "test.seed"}
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(now)
		tx.Change(change)
		return padding.In(tx).Put("retry_keys", paddingKey, make([]byte, 4<<20))
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(now)
		tx.Change(change)
		return padding.In(tx).Delete("retry_keys", paddingKey)
	}); err != nil {
		t.Fatal(err)
	}
	key := seedAuthFailure(t, store, h.app.Identity, req, op.Operator, now)
	busy := contract.Refuse(contract.CodeBusy)
	busy.RetryAfter = 1
	assertRefusal(t, respond(h, req), operation.Name, busy)
	if attempts != 3 {
		t.Fatalf("status ran %d times, want 3", attempts)
	}
	assertAuthFailures(t, store, h.app.Identity, key, true)
}

func TestWritableLockoutClearOnHandlerError(t *testing.T) {
	for _, tc := range []struct {
		name    string
		err     error
		code    contract.Code
		cleared bool
	}{
		{"refusal", contract.Refuse(contract.CodeStateConflict), contract.CodeStateConflict, true},
		{"plain error", errors.New("test handler failed"), contract.CodeInternalError, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store, h, now := lockoutFixture(t)
			operation := testOp("test.write", http.MethodPost, op.Operator)
			handlerCalls := 0
			operation.Handle = func(c *op.Call) (contract.Result, error) {
				handlerCalls++
				if err := writeExample(c.Tx, exampleKey); err != nil {
					t.Error(err)
				}
				return contract.Result{}, tc.err
			}
			const path = "/v1/test/write"
			h.routes[path] = operation
			req := request(http.MethodPost, path, "{}", lockoutOperator)
			key := seedAuthFailure(t, store, h.app.Identity, req, op.Operator, now)
			before := generation(t, store)
			assertRefusal(t, respond(h, req), operation.Name, contract.Refuse(tc.code))
			want := before
			if tc.cleared {
				want++
			}
			if got := generation(t, store); got != want || handlerCalls != 1 {
				t.Fatalf("generation %d, want %d, handler calls %d, want 1", got, want, handlerCalls)
			}
			assertAuthFailures(t, store, h.app.Identity, key, !tc.cleared)
			if err := store.View(func(tx *storage.Tx) error {
				_, found, err := tx.Reservation([]any{"operator", "example-credential"}, exampleKey)
				if found {
					t.Error("request left a retry receipt after rollback")
				}
				return err
			}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestLockoutExpiry(t *testing.T) {
	_, h, now := lockoutFixture(t)
	addr := lockoutPeer + ":10000"
	for range 5 {
		assertRefusal(t, lockoutRequest(h, lockoutPath, addr, "Bearer "+lockoutUnknown), "test.operator",
			contract.Refuse(contract.CodeUnauthenticated))
	}
	h.clock = fixedClock(now.Add(15 * time.Minute))
	if w := lockoutRequest(h, lockoutPath, addr, "Bearer "+lockoutOperator); w.Code != http.StatusOK {
		t.Fatalf("expired lockout: HTTP %d, %s", w.Code, w.Body)
	}
}

func TestLockoutPeerNormalization(t *testing.T) {
	for _, group := range [][]string{
		{"192.0.2.15:1", "[::ffff:192.0.2.15]:2"},
		{"[fe80::abcd%en0]:1", "[fe80::102%en1]:2"},
		{"[fe80:0:0:1::abcd]:1"},
		{"", "invalid", "/tmp/local.sock"},
	} {
		first := peerKey(&http.Request{RemoteAddr: group[0]})
		for _, addr := range group[1:] {
			if got := peerKey(&http.Request{RemoteAddr: addr}); got != first {
				t.Errorf("%q and %q received different keys", group[0], addr)
			}
		}
	}
	if peerKey(&http.Request{RemoteAddr: "[fe80::1]:1"}) == peerKey(&http.Request{RemoteAddr: "[fe80:0:0:1::1]:1"}) {
		t.Fatal("different IPv6 prefixes share a key")
	}
}
