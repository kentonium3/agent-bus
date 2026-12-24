package identity

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func requireRefusal(t *testing.T, err error, code contract.Code) *contract.Refusal {
	t.Helper()
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != code {
		t.Fatalf("want %s refusal, got %v", code, err)
	}
	return refusal
}

func TestLockoutKey(t *testing.T) {
	const peer = "example-peer"
	keys := make(map[string]bool)
	for _, tc := range []struct {
		bearers op.BearerKind
		class   string
	}{
		{op.Operator, "operator"},
		{op.Session, "agent"},
		{op.Base, "agent"},
		{op.Base | op.Session, "agent"},
		{op.Session | op.Operator, "shared"},
		{op.Registration, "registration"},
		{op.Producer, "producer"},
	} {
		got := LockoutKey(peer, tc.bearers)
		want := fmt.Sprintf("%x", sha256.Sum256([]byte(peer+"/"+tc.class)))
		if got != want {
			t.Errorf("bearer mask %v did not map to %s", tc.bearers, tc.class)
		}
		if got == LockoutKey("example-other-peer", tc.bearers) {
			t.Errorf("peers share the %s key", tc.class)
		}
		keys[got] = true
	}
	if len(keys) != 5 || LockoutKey("", op.Operator) != "" {
		t.Fatal("expected five distinct class keys and an empty key for an empty peer")
	}
}

func TestHasAuthFailuresReadsPeerCount(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	s := New(store.Owner("identity"), nil, Deps{})
	const peer = "example-first-peer"
	check := func(want bool) {
		t.Helper()
		if err := store.View(func(tx *storage.Tx) error {
			got, err := s.HasAuthFailures(tx, peer)
			if err != nil {
				return err
			}
			if got != want {
				t.Errorf("peer with failures = %t, want %t", got, want)
			}
			got, err = s.HasAuthFailures(tx, "example-other-peer")
			if got {
				t.Error("another peer's failures appeared on a clean peer")
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	check(false)
	write(t, store, "identity.renew", func(tx *storage.Tx) error {
		return s.RecordAuthFailure(tx, peer)
	})
	check(true)
	write(t, store, "identity.renew", func(tx *storage.Tx) error {
		return s.ClearAuthFailures(tx, peer)
	})
	check(false)
}

func TestLockoutPersistsAndHidesBearerValidity(t *testing.T) {
	const peer, bearer = "example-first-peer", "example-base"
	root := t.TempDir()
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, Families(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if store != nil {
			if err := store.Close(); err != nil {
				t.Error(err)
			}
		}
	})
	s := New(store.Owner("identity"), nil, Deps{})
	write(t, store, "identity.register", func(tx *storage.Tx) error {
		entry, err := newCredential(tx, "c-"+strings.Repeat("1", 26), "base", "a-"+strings.Repeat("1", 26), bearerHash(bearer), "")
		if err != nil {
			return err
		}
		return s.putNewCredential(tx, entry)
	})
	for range 4 {
		write(t, store, "identity.renew", func(tx *storage.Tx) error {
			if err := s.RecordAuthFailure(tx, peer); err != nil {
				return err
			}
			return s.CheckLockout(tx, peer)
		})
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = storage.Open(root, Families(), storage.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s = New(store.Owner("identity"), nil, Deps{})
	// A refused authentication commits its counter independently of the handler.
	err = store.Update(func(tx *storage.Tx) error {
		tx.SetNow(sampleTime)
		tx.Change(storage.Change{By: "command", Name: "identity.renew"})
		if err := s.RecordAuthFailure(tx, peer); err != nil {
			return err
		}
		return unauthenticated().Committing()
	})
	requireRefusal(t, err, contract.CodeUnauthenticated)
	if err := store.View(func(tx *storage.Tx) error {
		tx.SetNow(sampleTime)
		if _, err := s.Issuer().Lookup(tx, op.Base, bearer); err != nil {
			return err
		}
		attempt := func(presented string) error {
			if err := s.CheckLockout(tx, peer); err != nil {
				return err
			}
			_, err := s.Issuer().Lookup(tx, op.Base, presented)
			return err
		}
		var previous []byte
		for _, presented := range []string{bearer, "example-invalid", ""} {
			refusal := requireRefusal(t, attempt(presented), contract.CodeBusy)
			if refusal.RetryAfter != 900 {
				t.Fatalf("retry after = %d, want 900", refusal.RetryAfter)
			}
			body := contract.RefusalEnvelope("identity.renew", refusal)
			if previous != nil && !bytes.Equal(previous, body) {
				t.Fatal("lockout envelope varies with bearer")
			}
			previous = body
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	write(t, store, "identity.renew", func(tx *storage.Tx) error {
		tx.SetNow(sampleTime.Add(time.Minute))
		if err := s.RecordAuthFailure(tx, peer); err != nil {
			return err
		}
		requireRefusal(t, s.ClearAuthFailures(tx, peer), contract.CodeBusy)
		for _, check := range []struct {
			offset time.Duration
			want   int
		}{
			{15*time.Minute - 1500*time.Millisecond, 2},
			{15*time.Minute - time.Millisecond, 1},
		} {
			tx.SetNow(sampleTime.Add(check.offset))
			refusal := requireRefusal(t, s.CheckLockout(tx, peer), contract.CodeBusy)
			if refusal.RetryAfter != check.want {
				t.Errorf("retry after = %d, want %d", refusal.RetryAfter, check.want)
			}
		}
		tx.SetNow(sampleTime.Add(15 * time.Minute))
		return s.CheckLockout(tx, peer)
	})
}

func TestLockoutCountsOnlyUnknownPresentations(t *testing.T) {
	const peer = "example-peer"
	store := storagetest.TempStore(t, Families(), nil)
	s := New(store.Owner("identity"), nil, Deps{})
	write(t, store, "identity.register", func(tx *storage.Tx) error {
		agent := "a-" + strings.Repeat("1", 26)
		now := contract.FormatTime(tx.Now())
		for _, fixture := range []struct {
			idDigit, bearer      string
			revokedAt, expiresAt *string
		}{
			{"1", "example-revoked-base", &now, nil},
			{"2", "example-expired-base", nil, &now},
		} {
			entry, err := newCredential(tx, "c-"+strings.Repeat(fixture.idDigit, 26), "base", agent, bearerHash(fixture.bearer), "")
			if err != nil {
				return err
			}
			entry.RevokedAt, entry.ExpiresAt = fixture.revokedAt, fixture.expiresAt
			if err := s.putNewCredential(tx, entry); err != nil {
				return err
			}
		}
		return nil
	})

	now := sampleTime
	for _, scenario := range []struct {
		name, peer, bearer string
		attempts           int
		known              bool
	}{
		{"revoked", peer, "example-revoked-base", 6, true},
		{"unknown", peer, "example-unknown", 5, false},
		{"expired", "example-second-peer", "example-expired-base", 6, true},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			for attempt := 1; attempt <= scenario.attempts; attempt++ {
				now = now.Add(time.Minute)
				write(t, store, "identity.renew", func(tx *storage.Tx) error {
					tx.SetNow(now)
					if err := s.CheckLockout(tx, scenario.peer); err != nil {
						return err
					}
					_, err := s.Issuer().Lookup(tx, op.Base, scenario.bearer)
					requireRefusal(t, err, contract.CodeUnauthenticated)
					if !errors.Is(err, ErrKnownCredential) {
						if err := s.RecordAuthFailure(tx, scenario.peer); err != nil {
							return err
						}
					}
					record, exists, err := getRecord[lockoutRecord](s.owned.In(tx), "lockouts", scenario.peer)
					if err != nil {
						return err
					}
					if scenario.known {
						if exists {
							t.Fatalf("known presentation %d wrote a failure counter", attempt)
						}
					} else if !exists || record.Failures != attempt {
						t.Fatalf("presentation %d: counter exists = %t, failures = %d", attempt, exists, record.Failures)
					}
					if !scenario.known && attempt == 5 {
						requireRefusal(t, s.CheckLockout(tx, scenario.peer), contract.CodeBusy)
						return nil
					}
					return s.CheckLockout(tx, scenario.peer)
				})
			}
		})
	}
}

func TestClearAuthFailuresIsPeerLocal(t *testing.T) {
	const first, second, bearer = "example-peer", "example-peer-other", "example-operator"
	store := storagetest.TempStore(t, Families(), nil)
	s := New(store.Owner("identity"), nil, Deps{})
	write(t, store, "identity.list", func(tx *storage.Tx) error {
		if _, err := s.CreateOperator(tx, bearerHash(bearer), ""); err != nil {
			return err
		}
		success := func(peer string) error {
			if err := s.CheckLockout(tx, peer); err != nil {
				return err
			}
			if _, err := s.Issuer().Lookup(tx, op.Operator, bearer); err != nil {
				return err
			}
			return s.ClearAuthFailures(tx, peer)
		}
		for range 4 {
			for _, peer := range []string{first, second} {
				if err := s.RecordAuthFailure(tx, peer); err != nil {
					return err
				}
			}
		}
		if err := success(second); err != nil {
			return err
		}
		for _, peer := range []string{first, second} {
			if err := s.RecordAuthFailure(tx, peer); err != nil {
				return err
			}
		}
		// The first peer's four failures survived the second peer's success.
		requireRefusal(t, s.CheckLockout(tx, first), contract.CodeBusy)
		// The second peer reset its own counter and can still authenticate.
		if err := success(second); err != nil {
			return err
		}
		if _, exists, err := getRecord[lockoutRecord](s.owned.In(tx), "lockouts", second); err != nil || exists {
			t.Fatalf("successful authentication left a failure counter: %v", err)
		}
		requireRefusal(t, s.CheckLockout(tx, first), contract.CodeBusy)
		return nil
	})
}

func TestLockoutStartsNewWindow(t *testing.T) {
	const peer = "example-peer"
	for _, expiredLock := range []bool{false, true} {
		name := "window"
		if expiredLock {
			name = "persisted_lock"
		}
		t.Run(name, func(t *testing.T) {
			store := storagetest.TempStore(t, Families(), nil)
			s := New(store.Owner("identity"), nil, Deps{})
			write(t, store, "identity.renew", func(tx *storage.Tx) error {
				if expiredLock {
					raw := []byte(`{"schema_version":1,"failures":5,"window_start":"2000-01-01T00:00:00.000Z","until":"2000-01-01T00:15:00.000Z"}`)
					if err := s.owned.In(tx).Put("lockouts", []any{peer}, raw); err != nil {
						return err
					}
				} else {
					for range 4 {
						if err := s.RecordAuthFailure(tx, peer); err != nil {
							return err
						}
					}
				}
				tx.SetNow(sampleTime.Add(15*time.Minute + time.Second))
				if err := s.CheckLockout(tx, peer); err != nil {
					return err
				}
				if err := s.RecordAuthFailure(tx, peer); err != nil {
					return err
				}
				record, exists, err := getRecord[lockoutRecord](s.owned.In(tx), "lockouts", peer)
				if err != nil || !exists || record.Failures != 1 || record.Until != nil || record.WindowStart != contract.FormatTime(tx.Now()) {
					t.Fatalf("expected a fresh failure window: %v", err)
				}
				return s.CheckLockout(tx, peer)
			})
		})
	}
}

func TestLockoutRejectsEmptyPeer(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	s := New(store.Owner("identity"), nil, Deps{})
	write(t, store, "identity.renew", func(tx *storage.Tx) error {
		for _, call := range []func(*storage.Tx, string) error{s.CheckLockout, s.RecordAuthFailure, s.ClearAuthFailures} {
			err := call(tx, "")
			var refusal *contract.Refusal
			if err == nil || errors.As(err, &refusal) {
				t.Errorf("expected a programming error, got %v", err)
			}
		}
		return nil
	})
}

func TestClearLockoutsClearsOnlyLockouts(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	s := New(store.Owner("identity"), nil, Deps{})
	const bearer = "example-operator"
	write(t, store, "identity.list", func(tx *storage.Tx) error {
		return clearLockouts(s.owned.In(tx))
	})
	var credentialID string
	write(t, store, "identity.list", func(tx *storage.Tx) error {
		var err error
		credentialID, err = s.CreateOperator(tx, bearerHash(bearer), "")
		if err != nil {
			return err
		}
		for _, peer := range []string{"example-first-peer", "example-second-peer", "example-third-peer"} {
			if err := s.RecordAuthFailure(tx, peer); err != nil {
				return err
			}
		}
		return nil
	})
	write(t, store, "identity.list", func(tx *storage.Tx) error {
		return clearLockouts(s.owned.In(tx))
	})
	if err := store.View(func(tx *storage.Tx) error {
		tx.SetNow(sampleTime)
		principal, err := s.Issuer().Lookup(tx, op.Operator, bearer)
		if err != nil || principal.CredentialID != credentialID {
			t.Fatalf("operator credential after clear: ID %q, error %v", principal.CredentialID, err)
		}
		return s.owned.In(tx).Scan("lockouts", nil, func(key []any, _ []byte) error {
			t.Fatalf("lockout survived clear: %v", key)
			return nil
		})
	}); err != nil {
		t.Fatal(err)
	}
}
