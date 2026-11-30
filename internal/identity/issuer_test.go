package identity

import (
	"bytes"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var opaque401 = &contract.Refusal{
	Code: contract.CodeUnauthenticated, Header: http.Header{"Www-Authenticate": {"Bearer"}},
}

func TestLookup(t *testing.T) {
	store := tempStore(t, Families(), nil)
	service := New(store.Owner("identity"), nil, Deps{})
	agent := "a-" + strings.Repeat("0", 26)
	session := "s-" + strings.Repeat("0", 26)
	base := "c-" + strings.Repeat("0", 26)
	var operator, current, exhausted string
	write(t, store, "identity.register", func(tx *storage.Tx) error {
		var err error
		operator, err = service.CreateOperator(tx, bearerHash("example-operator"), "")
		if err != nil {
			return err
		}
		bucket := service.owned.In(tx)
		for _, fixture := range []struct {
			bearer, status string
			expires        time.Time
			uses           int
		}{
			{"example-revoked", "revoked", sampleTime.Add(time.Hour), 0},
			{"example-expired", "active", sampleTime, 0},
			{"example-exhausted", "active", sampleTime.Add(time.Hour), 1},
		} {
			id, err := contract.NewID('r')
			if err != nil {
				return err
			}
			key := registrationKey{registrationView: registrationView{
				ID: id, Status: fixture.status, ExpiresAt: contract.FormatTime(fixture.expires),
				MaxRegistrations: 1, Uses: fixture.uses,
			}, Hash: bearerHash(fixture.bearer)}
			if err := bucket.PutRecord("registration_keys", []any{id}, key); err != nil {
				return err
			}
			if fixture.uses == 1 {
				exhausted = id
			}
		}
		entry, err := newCredential(tx, base, "base", agent, bearerHash("example-base"), "")
		if err != nil {
			return err
		}
		if err := service.putNewCredential(tx, entry); err != nil {
			return err
		}
		old, err := service.CreateSession(tx, bearerHash("example-old-session"), agent, session)
		if err != nil {
			return err
		}
		current, err = service.ReplaceSession(tx, old, bearerHash("example-session"))
		return err
	})
	check := func(name string, route op.BearerKind, bearer string, want op.Principal, wantErr error, generation uint64) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			if err := store.Update(func(tx *storage.Tx) error {
				tx.SetNow(sampleTime)
				tx.Change(storage.Change{By: "command", Name: "identity.register"})
				principal, err := service.Issuer().Lookup(tx, route, bearer)
				if !reflect.DeepEqual(principal, want) {
					t.Errorf("lookup principal = %+v, want %+v", principal, want)
				}
				if errors.Is(err, ErrRevokedCredential) != (wantErr == ErrRevokedCredential) {
					t.Errorf("lookup error classification = %#v, want %#v", err, wantErr)
				}
				if wantErr == nil {
					if err != nil {
						t.Errorf("lookup: %v", err)
					}
				} else {
					refusal := requireRefusal(t, err, contract.CodeUnauthenticated)
					const operation = "identity.register"
					if !bytes.Equal(contract.RefusalEnvelope(operation, refusal), contract.RefusalEnvelope(operation, opaque401)) {
						t.Error("lookup changed the unauthenticated envelope")
					}
					var gotHeader, wantHeader bytes.Buffer
					if err := refusal.Header.Write(&gotHeader); err != nil {
						t.Fatal(err)
					}
					if err := opaque401.Header.Write(&wantHeader); err != nil {
						t.Fatal(err)
					}
					if !bytes.Equal(gotHeader.Bytes(), wantHeader.Bytes()) {
						t.Error("lookup changed the unauthenticated headers")
					}
				}
				if tx.Generation() != generation {
					t.Error("lookup changed generation")
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
		})
	}
	for _, fixture := range []struct{ name, bearer string }{
		{"operator", "example-operator"}, {"base", "example-base"}, {"session", "example-session"},
		{"unknown", "example-unknown"}, {"expired", "example-expired"},
		{"empty", ""},
	} {
		check(fixture.name, op.Registration, fixture.bearer, op.Principal{}, opaque401, 2)
	}
	check("revoked registration", op.Registration, "example-revoked", op.Principal{}, ErrRevokedCredential, 2)
	check("revoked registration on operator route", op.Operator, "example-revoked", op.Principal{}, ErrRevokedCredential, 2)
	reg := op.Principal{Kind: op.Registration, CredentialID: exhausted}
	check("exhausted", op.Registration, "example-exhausted", reg, nil, 2)
	check("registration on operator route", op.Operator, "example-exhausted", reg, nil, 2)
	check("valid operator", op.Operator, "example-operator", op.Principal{Kind: op.Operator, CredentialID: operator}, nil, 2)
	check("valid base", op.Operator, "example-base", op.Principal{Kind: op.Base, CredentialID: base, AgentID: agent}, nil, 2)
	check("superseded session", op.Operator, "example-old-session", op.Principal{}, ErrRevokedCredential, 2)

	// Agent retirement changes session state through Agents. Its current bearer
	// stays resolvable so the API can pass it to the session gate.
	service.deps.Agents = &fakeAgents{RetireAgentSessionsFunc: func(*storage.Tx, string, time.Time) ([]contract.Effect, error) {
		return nil, nil
	}}
	write(t, store, "identity.revoke", func(tx *storage.Tx) error {
		_, err := service.revokeAgent(&op.Call{Tx: tx, Now: tx.Now()}, agent)
		return err
	})
	check("revoked base", op.Operator, "example-base", op.Principal{}, ErrRevokedCredential, 3)
	check("revoked base on registration route", op.Registration, "example-base", op.Principal{}, ErrRevokedCredential, 3)
	check("departed session", op.Operator, "example-session", op.Principal{
		Kind: op.Session, CredentialID: current, AgentID: agent, SessionID: session,
	}, nil, 3)
	if err := store.View(func(tx *storage.Tx) error {
		for _, bearer := range []string{
			"example-operator", "example-base", "example-session", "example-old-session",
			"example-revoked", "example-expired", "example-exhausted", "example-unknown",
		} {
			taken, err := service.HashTaken(tx, bearerHash(bearer))
			if err != nil || taken != (bearer != "example-unknown") {
				t.Errorf("unexpected HashTaken result: %v, %v", taken, err)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
