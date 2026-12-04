package identity

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestResetAllAndMintOperator(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	s := New(store.Owner("identity"), nil, Deps{})
	fixtures := []struct {
		route          op.BearerKind
		bearer         string
		alreadyRevoked bool
	}{
		{op.Operator, "example-operator", false},
		{op.Base, "example-base-one", false},
		{op.Base, "example-base-two", false},
		{op.Session, "example-session-one", false},
		{op.Session, "example-session-two", false},
		{op.Session, "example-prior-revocation", true},
		{op.Registration, "example-registration-key", false},
		{op.Registration, "example-revoked-key", true},
	}
	setupChange := storage.Change{By: "command", Name: "identity.register"}
	restoreChange := storage.Change{By: "rule", Name: "restore"}
	write(t, store, setupChange.Name, func(tx *storage.Tx) error {
		for i, fixture := range fixtures {
			agent := "a-" + strings.Repeat(string(rune('0'+i%2)), 26)
			if err := seedResetBearer(s, tx, fixture.route, fixture.bearer, agent, fixture.alreadyRevoked); err != nil {
				return errors.New("could not seed reset fixture")
			}
			if fixture.alreadyRevoked {
				assertResetRefusal(t, s, tx, fixture.route, fixture.bearer)
				continue
			}
			p, err := s.Issuer().Lookup(tx, fixture.route, fixture.bearer)
			if err != nil || p.Kind != fixture.route {
				t.Fatal("active reset fixture could not authenticate")
			}
		}
		return nil
	})

	resetAt := sampleTime.Add(time.Minute)
	var id, secret string
	write(t, store, "example.command", func(tx *storage.Tx) error {
		tx.SetNow(resetAt)
		actor := "example"
		previous := storage.Change{By: "command", Name: "example.command", Actor: &actor}
		tx.Change(previous)
		counts, err := s.ResetAll(tx)
		if err != nil || counts != (ResetCounts{Credentials: 5, RegistrationKeys: 1}) {
			t.Fatalf("ResetAll counts = %+v, success = %t", counts, err == nil)
		}
		for _, fixture := range fixtures {
			assertResetRefusal(t, s, tx, fixture.route, fixture.bearer)
		}
		counts, err = s.ResetAll(tx)
		if err != nil || counts != (ResetCounts{}) || tx.CurrentChange() != previous {
			t.Fatal("repeated reset changed counts or leaked attribution")
		}
		id, secret, err = s.MintOperator(tx)
		if err != nil || tx.CurrentChange() != previous {
			t.Fatal("mint failed or leaked attribution")
		}
		return nil
	})

	if !regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`).MatchString(secret) {
		t.Fatal("minted bearer has unexpected format")
	}
	if err := store.View(func(tx *storage.Tx) error {
		for _, fixture := range fixtures {
			assertResetRefusal(t, s, tx, fixture.route, fixture.bearer)
			if taken, err := s.HashTaken(tx, bearerHash(fixture.bearer)); err != nil || !taken {
				t.Fatal("reset released an old bearer hash")
			}
		}
		if p, err := s.Issuer().Lookup(tx, op.Operator, secret); err != nil || p.Kind != op.Operator || p.CredentialID != id {
			t.Fatal("minted operator could not authenticate")
		}
		if got, err := s.OperatorID(tx); err != nil || got != id {
			t.Fatal("OperatorID did not select the active operator")
		}
		bucket := s.owned.In(tx)
		known := make(map[string]bool, len(fixtures))
		for _, fixture := range fixtures {
			known[bearerHash(fixture.bearer)] = fixture.alreadyRevoked
		}
		for _, family := range Families() {
			name := strings.TrimPrefix(family.Name, "identity/")
			if err := bucket.Scan(name, nil, func(_ []any, raw []byte) error {
				if bytes.Contains(raw, []byte(secret)) {
					t.Fatal("minted bearer appeared in storage")
				}
				if _, refusal := contract.Decode(raw, family.Shape); refusal != nil {
					t.Fatalf("invalid stored shape for %s", name)
				}
				if family.Kind == storage.Index {
					return nil
				}
				var row struct {
					storage.RecordMeta
					Hash      string  `json:"hash"`
					Status    string  `json:"status"`
					RevokedAt *string `json:"revoked_at"`
					Audience  audience
				}
				if err := json.Unmarshal(raw, &row); err != nil {
					t.Fatal("failed to decode stored identity record")
				}
				if row.ID == id {
					if row.Hash != bearerHash(secret) || row.LastChange != restoreChange || row.Revision != 1 ||
						row.RevokedAt != nil || row.Audience != (audience{Origin: "https://bus.example.test", Hat: "example"}) {
						t.Fatal("minted operator record is incorrect")
					}
					return nil
				}
				prior, exists := known[row.Hash]
				if !exists {
					t.Fatal("unexpected identity record after reset")
				}
				delete(known, row.Hash)
				change, at, revision := restoreChange, resetAt, uint64(2)
				if prior {
					change, at = setupChange, sampleTime
					if name == "registration_keys" {
						revision = 1
					}
				}
				if row.LastChange != change || row.Revision != revision {
					t.Fatalf("unexpected attribution or revision for %s", name)
				}
				if name == "registration_keys" {
					if row.Status != "revoked" {
						t.Fatal("registration key still active")
					}
				} else if row.RevokedAt == nil || *row.RevokedAt != contract.FormatTime(at) {
					t.Fatal("wrong credential revocation timestamp")
				}
				return nil
			}); err != nil {
				return errors.New("could not scan persisted identity records")
			}
		}
		if len(known) != 0 {
			t.Fatal("reset removed an existing identity record")
		}
		return nil
	}); err != nil {
		t.Fatal("could not verify persisted identity reset")
	}
}

func TestResetAllRejectsMismatchedRecordID(t *testing.T) {
	for family, prefix := range map[string]byte{"credentials": 'c', "registration_keys": 'r'} {
		t.Run(family, func(t *testing.T) {
			store := storagetest.TempStore(t, Families(), nil)
			s := New(store.Owner("identity"), nil, Deps{})
			bearer := "example-operator"
			keyBearer := "example-registration"
			write(t, store, "identity.issue", func(tx *storage.Tx) error {
				operator, err := s.CreateOperator(tx, bearerHash(bearer), "")
				if err != nil {
					return err
				}
				bucket := s.owned.In(tx)
				key := operator
				if family == "registration_keys" {
					key, err = contract.NewID('r')
					if err != nil {
						return err
					}
					entry := registrationKey{registrationView: registrationView{
						ID: key, ExpiresAt: contract.FormatTime(sampleTime.Add(time.Hour)),
						MaxRegistrations: 1, Status: "active",
					}, Hash: bearerHash(keyBearer), Epoch: 1}
					if err := bucket.PutRecord(family, []any{key}, entry); err != nil {
						return err
					}
				}
				raw, _, err := bucket.Get(family, []any{key})
				if err != nil {
					return err
				}
				var row map[string]json.RawMessage
				if err := json.Unmarshal(raw, &row); err != nil {
					return err
				}
				id, err := contract.NewID(prefix)
				if err != nil {
					return err
				}
				row["id"], _ = json.Marshal(id)
				return bucket.PutRecord(family, []any{key}, row)
			})
			err := store.Update(func(tx *storage.Tx) error {
				tx.SetNow(sampleTime)
				_, err := s.ResetAll(tx)
				return err
			})
			if err == nil || !strings.Contains(err.Error(), "does not match record ID") {
				t.Fatalf("reset error = %v", err)
			}
			if err := store.View(func(tx *storage.Tx) error {
				tx.SetNow(sampleTime)
				_, err := s.Issuer().Lookup(tx, op.Operator, bearer)
				return err
			}); err != nil {
				t.Fatal("failed reset revoked the operator")
			}
		})
	}
}

func seedResetBearer(s *Service, tx *storage.Tx, route op.BearerKind, bearer, agent string, revoked bool) error {
	hash := bearerHash(bearer)
	switch route {
	case op.Operator:
		_, err := s.CreateOperator(tx, hash, "")
		return err
	case op.Session:
		id, err := s.CreateSession(tx, hash, agent, "s-"+strings.Repeat("0", 26))
		if err == nil && revoked {
			err = s.RevokeSession(tx, id)
		}
		return err
	case op.Base:
		id, err := contract.NewID('c')
		if err != nil {
			return err
		}
		entry, err := newCredential(tx, id, "base", agent, hash, "")
		if err != nil {
			return err
		}
		return s.putNewCredential(tx, entry)
	case op.Registration:
		id, err := contract.NewID('r')
		if err != nil {
			return err
		}
		key := registrationKey{registrationView: registrationView{
			ID: id, Status: "active", MaxRegistrations: 1, ExpiresAt: contract.FormatTime(sampleTime.Add(time.Hour)),
		}, Hash: hash, Epoch: 1}
		if revoked {
			key.Status = "revoked"
		}
		return s.owned.In(tx).PutRecord("registration_keys", []any{id}, key)
	}
	return errors.New("unknown reset fixture kind")
}

func assertResetRefusal(t *testing.T, s *Service, tx *storage.Tx, route op.BearerKind, bearer string) {
	t.Helper()
	_, err := s.Issuer().Lookup(tx, route, bearer)
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeUnauthenticated {
		t.Fatal("bearer did not receive an unauthenticated refusal")
	}
	if strings.Contains(err.Error(), bearer) || strings.Contains(err.Error(), bearerHash(bearer)) {
		t.Fatal("lookup error exposed bearer material")
	}
}
