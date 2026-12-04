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
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

var opaque401 = &contract.Refusal{
	Code: contract.CodeUnauthenticated, Header: http.Header{"Www-Authenticate": {"Bearer"}},
}

func TestLookup(t *testing.T) {
	families := Families()
	for _, family := range families {
		if family.Name == "identity/credentials" {
			// Let this test seed a kind written by an unrecognized producer.
			for i, member := range family.Shape.Members {
				if member.Name == "kind" {
					family.Shape.Members[i].Shape = text
				}
			}
		}
	}
	store := storagetest.TempStore(t, families, nil)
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
			}, Hash: bearerHash(fixture.bearer), Epoch: 1}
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
		if err != nil {
			return err
		}
		for i, fixture := range []struct {
			bearer, kind, subject string
			expired               bool
		}{
			{"example-expired-base", "base", "a-" + strings.Repeat("8", 26), true},
			{"example-bad-subject", "session", agent, false},
			{"example-extra-subject-part", "session", agent + "/" + session + "/extra", false},
			{"example-unknown-kind", "other", agent, false},
		} {
			id := "c-" + strings.Repeat(string(rune('1'+i)), 26)
			entry, err := newCredential(tx, id, fixture.kind, fixture.subject, bearerHash(fixture.bearer), "")
			if err != nil {
				return err
			}
			if fixture.expired {
				expires := contract.FormatTime(tx.Now())
				entry.ExpiresAt = &expires
			}
			if err := service.putNewCredential(tx, entry); err != nil {
				return err
			}
		}
		for _, fixture := range []struct{ bearer, target string }{
			{"example-missing-target", "c-" + strings.Repeat("9", 26)},
			{"example-retired-target", retiredMarker},
		} {
			if err := bucket.PutIndex("credential_by_hash", []any{bearerHash(fixture.bearer)}, fixture.target); err != nil {
				return err
			}
		}
		return nil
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
				if errors.Is(err, ErrKnownCredential) != (wantErr == ErrKnownCredential) {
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
	for _, tc := range []struct {
		name, bearer string
		route        op.BearerKind
		want         error
	}{
		{"operator on registration", "example-operator", op.Registration, ErrKnownCredential},
		{"base on registration", "example-base", op.Registration, ErrKnownCredential},
		{"session on registration", "example-session", op.Registration, ErrKnownCredential},
		{"registration miss", "example-unknown", op.Registration, opaque401},
		{"unknown", "example-unknown", op.Operator, opaque401},
		{"empty", "", op.Registration, opaque401},
		{"expired registration", "example-expired", op.Registration, ErrKnownCredential},
		{"expired registration on operator route", "example-expired", op.Operator, ErrKnownCredential},
		{"revoked registration", "example-revoked", op.Registration, ErrKnownCredential},
		{"revoked registration on operator route", "example-revoked", op.Operator, ErrKnownCredential},
		{"expired credential", "example-expired-base", op.Base, ErrKnownCredential},
		{"malformed session", "example-bad-subject", op.Session, ErrKnownCredential},
		{"extra session subject component", "example-extra-subject-part", op.Session, ErrKnownCredential},
		{"unknown kind", "example-unknown-kind", op.Base, ErrKnownCredential},
		{"missing target", "example-missing-target", op.Base, ErrKnownCredential},
		{"retired target", "example-retired-target", op.Base, ErrKnownCredential},
	} {
		check(tc.name, tc.route, tc.bearer, op.Principal{}, tc.want, 2)
	}
	reg := op.Principal{Kind: op.Registration, CredentialID: exhausted}
	check("exhausted", op.Registration, "example-exhausted", reg, nil, 2)
	check("registration on operator route", op.Operator, "example-exhausted", reg, nil, 2)
	check("valid operator", op.Operator, "example-operator", op.Principal{Kind: op.Operator, CredentialID: operator}, nil, 2)
	check("valid base", op.Operator, "example-base", op.Principal{Kind: op.Base, CredentialID: base, AgentID: agent}, nil, 2)
	check("superseded session", op.Operator, "example-old-session", op.Principal{}, ErrKnownCredential, 2)

	// Agent retirement changes session state through Agents. Its current bearer
	// stays resolvable so the API can pass it to the session gate.
	service.deps.Agents = &fakeAgents{RetireAgentSessionsFunc: func(*storage.Tx, string, time.Time) ([]contract.Effect, error) {
		return nil, nil
	}}
	write(t, store, "identity.revoke", func(tx *storage.Tx) error {
		_, err := service.revokeAgent(&op.Call{Tx: tx, Now: tx.Now()}, agent)
		return err
	})
	check("revoked base", op.Operator, "example-base", op.Principal{}, ErrKnownCredential, 3)
	check("revoked base on registration route", op.Registration, "example-base", op.Principal{}, ErrKnownCredential, 3)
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

func TestStaleEpochRefusals(t *testing.T) {
	const peer, baseBearer, keyBearer = "example-peer", "example-base", "example-registration"
	baseID := "c-" + strings.Repeat("1", 26)
	agentID := "a-" + strings.Repeat("1", 26)
	keyID := "r-" + strings.Repeat("1", 26)
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("identity"), nil, Deps{})
	agentCounter := LockoutKey(peer, op.Base)
	registrationCounter := LockoutKey(peer, op.Registration)
	operatorCounter := LockoutKey(peer, op.Operator)
	write(t, store, "identity.register", func(tx *storage.Tx) error {
		entry, err := newCredential(tx, baseID, "base", agentID, bearerHash(baseBearer), "")
		if err != nil {
			return err
		}
		if err := service.putNewCredential(tx, entry); err != nil {
			return err
		}
		key := registrationKey{registrationView: registrationView{
			ID: keyID, Status: "active", ExpiresAt: contract.FormatTime(sampleTime.Add(time.Hour)),
			MaxRegistrations: 2, Uses: 1,
		}, Hash: bearerHash(keyBearer), Epoch: 1}
		if err := service.owned.In(tx).PutRecord("registration_keys", []any{keyID}, key); err != nil {
			return err
		}
		for _, counter := range []string{agentCounter, registrationCounter, operatorCounter} {
			if err := service.RecordAuthFailure(tx, counter); err != nil {
				return err
			}
		}
		return tx.SetIdentityEpoch(2)
	})

	for _, tc := range []struct {
		name, bearer, counter, operation string
		route                            op.BearerKind
	}{
		{"base", baseBearer, agentCounter, "session.join", op.Base},
		{"wrong kind", baseBearer, operatorCounter, "identity.issue", op.Operator},
		{"registration key", keyBearer, registrationCounter, "identity.register", op.Registration},
		{"renewal bearer", baseBearer, agentCounter, "identity.renew", op.Base | op.Session},
	} {
		t.Run(tc.name, func(t *testing.T) {
			write(t, store, tc.operation, func(tx *storage.Tx) error {
				bucket := service.owned.In(tx)
				before, found, err := bucket.Get("lockouts", []any{tc.counter})
				if err != nil || !found {
					t.Fatalf("missing seeded lockout record: %v", err)
				}
				counter, err := loadLockout(bucket, tc.counter)
				if err != nil || counter.Failures != 1 || counter.Until != nil {
					t.Fatalf("expected one sub-threshold failure: %+v, %v", counter, err)
				}
				generation := tx.Generation()
				principal, err := service.Issuer().Lookup(tx, tc.route, tc.bearer)
				if !reflect.DeepEqual(principal, op.Principal{}) {
					t.Error("stale bearer yielded a principal")
				}
				requireKnownEpochRefusal(t, err)
				if tc.operation == "identity.renew" {
					_, err = service.renew(&op.Call{Tx: tx, Now: tx.Now(),
						Principal: op.Principal{Kind: op.Base, CredentialID: baseID, AgentID: agentID},
						Body:      renewalBody(bearerHash("example-replacement")),
					})
					requireKnownEpochRefusal(t, err)
				}
				after, _, err := bucket.Get("lockouts", []any{tc.counter})
				if err != nil || !bytes.Equal(before, after) || tx.Generation() != generation {
					t.Fatal("stale bearer or renewal changed stored state")
				}
				return nil
			})
		})
	}
}

func requireKnownEpochRefusal(t *testing.T, err error) {
	t.Helper()
	refusal := requireRefusal(t, err, contract.CodeUnauthenticated)
	if !errors.Is(err, ErrKnownCredential) || !reflect.DeepEqual(refusal, opaque401) {
		t.Fatal("stale credential did not produce the opaque known-hash refusal")
	}
}
