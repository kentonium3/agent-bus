package identity

import (
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

var sampleTime = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

func write(t *testing.T, store *storage.Store, name string, fn func(*storage.Tx) error) {
	t.Helper()
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(sampleTime)
		tx.Change(storage.Change{By: "command", Name: name})
		return fn(tx)
	}); err != nil {
		t.Fatal(err)
	}
}

func TestBaseExists(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("identity"), nil, Deps{})
	const agent = "a-00000000000000000000000001"
	const active = "c-00000000000000000000000001"
	const revoked = "c-00000000000000000000000002"
	const absent = "c-00000000000000000000000003"
	var operator string
	write(t, store, "identity.register", func(tx *storage.Tx) error {
		revokedAt := contract.FormatTime(sampleTime)
		for _, id := range []string{active, revoked} {
			entry, err := newCredential(tx, id, "base", agent, bearerHash(id), "")
			if err != nil {
				return err
			}
			if id == revoked {
				entry.RevokedAt = &revokedAt
			}
			if err := service.putNewCredential(tx, entry); err != nil {
				return err
			}
		}
		var err error
		operator, err = service.CreateOperator(tx, bearerHash("example-operator"), "")
		return err
	})
	for _, tc := range []struct {
		name, id string
		want     bool
	}{
		{"active", active, true},
		{"revoked", revoked, true},
		{"wrong_kind", operator, false},
		{"absent", absent, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if err := store.View(func(tx *storage.Tx) error {
				got, err := service.BaseExists(tx, tc.id)
				if err != nil || got != tc.want {
					t.Errorf("BaseExists = %v, %v, want %v, nil", got, err, tc.want)
				}
				return nil
			}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestOperatorIDAndSessionRevocation(t *testing.T) {
	var operatorID, sessionCredentialID string
	var service *Service
	store := storagetest.TempStore(t, Families(), func(store *storage.Store, tx *storage.Tx) error {
		service = New(store.Owner("identity"), nil, Deps{})
		var err error
		operatorID, err = service.CreateOperator(tx, bearerHash("example-operator"), "https://bus.example.test")
		return err
	})
	if err := store.View(func(tx *storage.Tx) error {
		id, err := service.OperatorID(tx)
		if id != operatorID || err != nil {
			t.Fatalf("operator id = %q, %v", id, err)
		}
		if tx.Generation() != 1 {
			t.Fatalf("initial generation = %d", tx.Generation())
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	write(t, store, "governance.acknowledge", func(tx *storage.Tx) error {
		var err error
		sessionCredentialID, err = service.CreateSession(tx, bearerHash("example-session"), "a-"+strings.Repeat("0", 26), "s-"+strings.Repeat("0", 26))
		return err
	})
	write(t, store, "identity.revoke", func(tx *storage.Tx) error {
		if err := service.RevokeSession(tx, sessionCredentialID); err != nil {
			return err
		}
		generation := tx.Generation()
		if err := service.RevokeSession(tx, sessionCredentialID); err != nil {
			return err
		}
		if tx.Generation() != generation {
			t.Error("idempotent revoke changed generation")
		}
		return nil
	})
}

func TestReplaceSession(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("identity"), nil, Deps{})
	agent := "a-" + strings.Repeat("0", 26)
	session := "s-" + strings.Repeat("0", 26)
	oldHash, newHash := bearerHash("example-old"), bearerHash("example-new")
	var oldID, newID string
	write(t, store, "governance.acknowledge", func(tx *storage.Tx) error {
		var err error
		oldID, err = service.CreateSession(tx, oldHash, agent, session)
		return err
	})
	write(t, store, "governance.acknowledge", func(tx *storage.Tx) error {
		if err := tx.SetIdentityEpoch(2); err != nil {
			return err
		}
		before := tx.Generation()
		for _, attempt := range []func() (string, error){
			func() (string, error) { return service.CreateSession(tx, oldHash, agent, session) },
			func() (string, error) { return service.ReplaceSession(tx, oldID, oldHash) },
		} {
			if _, err := attempt(); !reflect.DeepEqual(err, contract.Refuse(contract.CodeStateConflict)) {
				t.Fatalf("duplicate session hash returned %v", err)
			}
			if tx.Generation() != before {
				t.Fatal("duplicate session hash changed generation")
			}
		}
		var err error
		newID, err = service.ReplaceSession(tx, oldID, newHash)
		return err
	})
	if err := store.View(func(tx *storage.Tx) error {
		bucket := service.owned.In(tx)
		for _, want := range []struct {
			hash, id string
			revoked  bool
			epoch    uint64
		}{{oldHash, oldID, true, 1}, {newHash, newID, false, 2}} {
			index, exists, err := getRecord[credentialIndex](bucket, "credential_by_hash", want.hash)
			if err != nil || !exists || index.Target != want.id {
				t.Fatalf("wrong session credential index: %+v, %v, %v", index, exists, err)
			}
			entry, exists, err := getRecord[credential](bucket, "credentials", want.id)
			if err != nil || !exists {
				t.Fatalf("session credential missing: %v", err)
			}
			if entry.Kind != "session" || entry.Subject != agent+"/"+session || entry.Hash != want.hash || entry.Epoch != want.epoch ||
				entry.ExpiresAt != nil || (entry.RevokedAt != nil) != want.revoked ||
				entry.IssuedAt != contract.FormatTime(sampleTime) || !reflect.DeepEqual(entry.Capabilities, []string{}) ||
				entry.Audience != (audience{Origin: "https://bus.example.test", Hat: "example"}) {
				t.Error("wrong session credential fields")
			}
			if want.revoked && entry.RevokedAt != nil && *entry.RevokedAt != contract.FormatTime(sampleTime) {
				t.Error("wrong session revocation timestamp")
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
