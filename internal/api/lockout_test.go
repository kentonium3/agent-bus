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
	"github.com/kentonium3/agent-bus/internal/storage"
)

const (
	lockoutOperator = "example-lockout-operator"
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
		testOp("test.session", http.MethodGet, op.Session))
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
			w := lockoutRequest(h, path, lockoutPeer+":11000", "")
			if operation.Bearers != 0 {
				assertRefusal(t, w, operation.Name, busy)
			} else if w.Code != http.StatusOK {
				t.Fatalf("health route: HTTP %d, %s", w.Code, w.Body)
			}
		})
	}
	if err := store.View(func(tx *storage.Tx) error {
		tx.SetNow(h.clock.Now())
		peer := fmt.Sprintf("%x", sha256.Sum256([]byte(lockoutPeer)))
		var refusal *contract.Refusal
		if err := h.app.Identity.CheckLockout(tx, peer); !errors.As(err, &refusal) || refusal.Code != contract.CodeBusy {
			t.Fatal("lockout was not stored under the hash of the peer address")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestLockoutFailureClassification(t *testing.T) {
	_, h, _ := lockoutFixture(t)
	addr := lockoutPeer + ":10000"
	unauthenticated := contract.Refuse(contract.CodeUnauthenticated)
	for range 6 {
		assertRefusal(t, lockoutRequest(h, lockoutPath, addr, "Bearer "+lockoutRevoked), "test.operator", unauthenticated)
	}
	// Missing and malformed Authorization count. A forbidden request leaves the counter intact.
	for _, auth := range []string{"", "Basic invalid", "Bearer " + lockoutUnknown} {
		assertRefusal(t, lockoutRequest(h, lockoutPath, addr, auth), "test.operator", unauthenticated)
	}
	assertRefusal(t, lockoutRequest(h, "/v1/test/session", addr, "Bearer "+lockoutOperator), "test.session", forbidden("session"))
	for range 2 {
		assertRefusal(t, lockoutRequest(h, lockoutPath, addr, "Bearer "+lockoutUnknown), "test.operator", unauthenticated)
	}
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
			// Five failures on either read route lock the same peer on every bearer route.
			for range 5 {
				assertRefusal(t, lockoutRequest(h, path, addr, "Bearer "+lockoutUnknown), name, unauthenticated)
			}
			assertRefusal(t, lockoutRequest(h, lockoutPath, lockoutPeer+":11000", "Bearer "+lockoutOperator), "test.operator", busy)
			for route, operation := range h.routes {
				if operation.Bearers != 0 && route != lockoutPath {
					assertRefusal(t, lockoutRequest(h, route, lockoutPeer+":11000", "Bearer "+lockoutOperator), operation.Name, busy)
				}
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
