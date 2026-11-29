//go:build wpgate

package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestRegistrationOpaque401(t *testing.T) {
	const origin = "https://bus.example.test"
	const hat = "example"
	clock := platform.SystemClock{}
	operator := "example-operator"
	base := "example-base"
	session := "example-session"
	registration := "example-registration"
	hash := func(value string) string {
		sum := sha256.Sum256([]byte(value))
		return hex.EncodeToString(sum[:])
	}
	var app *components
	store, err := storage.Create(t.TempDir(), storage.Meta{Hat: hat, BusOrigin: origin}, Families(), func(store *storage.Store, tx *storage.Tx) error {
		app = wire(store, clock, origin, hat)
		_, err := app.Identity.CreateOperator(tx, hash(operator), origin)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	handler := newHandler(store, origin, clock, app)
	post := func(path, bearer, key string, body any) *httptest.ResponseRecorder {
		t.Helper()
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		req := httptest.NewRequest(http.MethodPost, origin+"/v1/"+path, bytes.NewReader(raw))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+bearer)
		req.Header.Set("Idempotency-Key", key)
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}
	issue := post("identity/issue", operator, "example-key-for-issue", map[string]any{
		"schema_version": 1, "bearer_sha256": hash(registration), "max_registrations": 4, "expires_in_seconds": 600,
	})
	if issue.Code != http.StatusCreated {
		t.Fatalf("issue returned HTTP %d: %s", issue.Code, issue.Body)
	}
	var issued struct {
		Data struct{ Registration struct{ ID string } }
	}
	if err := json.Unmarshal(issue.Body.Bytes(), &issued); err != nil || issued.Data.Registration.ID == "" {
		t.Fatalf("could not read issued registration key id: %v", err)
	}
	registrationBody := func(bearer string) map[string]any {
		return map[string]any{
			"schema_version": 1, "bearer_sha256": hash(bearer), "machine": "example-workstation",
			"provider": "claude_code", "model": "example-model", "capabilities_declared": []string{},
		}
	}
	register := post("identity/register", registration, "example-key-for-register", registrationBody(base))
	if register.Code != http.StatusCreated {
		t.Fatalf("register returned HTTP %d: %s", register.Code, register.Body)
	}
	var registered struct {
		Data struct{ Agent struct{ ID string } }
	}
	if err := json.Unmarshal(register.Body.Bytes(), &registered); err != nil || registered.Data.Agent.ID == "" {
		t.Fatalf("could not read registered agent id: %v", err)
	}
	sessionID, err := contract.NewID('s')
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(time.Now())
		tx.Change(storage.Change{By: "command", Name: "governance.acknowledge"})
		_, err := app.Identity.CreateSession(tx, hash(session), registered.Data.Agent.ID, sessionID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.View(func(tx *storage.Tx) error {
		tx.SetNow(clock.Now())
		for _, credential := range []struct {
			bearer string
			kind   op.BearerKind
		}{{operator, op.Operator}, {base, op.Base}, {session, op.Session}, {registration, op.Registration}} {
			principal, err := app.Authenticator.Lookup(tx, credential.kind, credential.bearer)
			if err != nil {
				return err
			}
			if principal.Kind != credential.kind {
				t.Errorf("seeded bearer kind = %v, want %v", principal.Kind, credential.kind)
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seeded bearer lookup: %v", err)
	}

	revoke := post("identity/revoke", operator, "example-key-for-revoke", map[string]any{
		"schema_version": 1, "registration_key": issued.Data.Registration.ID,
	})
	if revoke.Code != http.StatusOK {
		t.Fatalf("revoke returned HTTP %d: %s", revoke.Code, revoke.Body)
	}
	generation := func() uint64 {
		t.Helper()
		var value uint64
		if err := store.View(func(tx *storage.Tx) error {
			value = tx.Generation()
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		if value == 0 {
			t.Fatal("store generation is zero")
		}
		return value
	}
	before := generation()
	want := contract.RefusalEnvelope("identity.register", contract.Refuse(contract.CodeUnauthenticated))
	for _, tt := range []struct{ name, bearer string }{
		{"operator", operator},
		{"base", base},
		{"session", session},
		{"unknown", "example-unknown"},
		{"revoked", registration},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rec := post("identity/register", tt.bearer, "example-key-for-"+tt.name, registrationBody("example-proposed"))
			if rec.Code != http.StatusUnauthorized || rec.Header().Get("WWW-Authenticate") != "Bearer" ||
				!bytes.Equal(rec.Body.Bytes(), want) {
				t.Fatalf("HTTP %d, WWW-Authenticate: %q, body %s", rec.Code, rec.Header().Get("WWW-Authenticate"), rec.Body)
			}
			if got := generation(); got != before {
				t.Fatalf("generation changed from %d to %d", before, got)
			}
		})
	}
}
