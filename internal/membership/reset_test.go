package membership

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestRetireAllAndRefuseDepartedBearer(t *testing.T) {
	store := storagetest.TempStore(t, slices.Concat(Families(), identity.Families()), nil)
	ident := identity.New(store.Owner("identity"), nil, identity.Deps{})
	stalled := make(map[string]int)
	resetAt := exampleTime.Add(2 * time.Minute)
	s := New(store.Owner("membership"), nil, Deps{
		Holds: &fakeHolds{StallHeldByFunc: func(_ *storage.Tx, id string, at time.Time) ([]contract.Effect, error) {
			if at.Equal(resetAt) {
				stalled[id]++
			}
			return nil, nil
		}},
		Notifications: &fakeNotifications{LastNotifiedFunc: func(*storage.Tx, string) (*time.Time, error) { return nil, nil }},
	})
	deadline := exampleTime.Add(time.Hour)
	toRetire := []string{
		seedSession(t, s, store, 1, "idle", "worker", deadline),
		seedSession(t, s, store, 2, "working", "worker", deadline),
		seedSession(t, s, store, 3, "gone", "worker", deadline),
		seedSession(t, s, store, 6, "away", "worker", deadline), // restore ends an away hold at once (D109)
	}
	left := seedSession(t, s, store, 4, "idle", "worker", deadline)
	retired := seedSession(t, s, store, 5, "retired", "worker", deadline)
	bearer := "example-departed-session"
	digest := sha256.Sum256([]byte(bearer))
	hash := hex.EncodeToString(digest[:])
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		s.recordIdle(tx, toRetire[0], exampleTime, false)
		_, err := ident.CreateSession(tx, hash, exampleID('a', 1), left)
		if err != nil {
			return errors.New("could not seed session credential")
		}
		return nil
	})
	// Capture the generation of the snapshot point, then leave in a later transaction.
	snapshotGeneration := generation(t, store)
	mustUpdate(t, store, exampleTime.Add(time.Minute), func(tx *storage.Tx) error {
		p, err := ident.Issuer().Lookup(tx, op.Session, bearer)
		if err != nil || p.Kind != op.Session || p.SessionID != left {
			t.Fatal("session bearer could not authenticate before leave")
		}
		_, err = s.leave(&op.Call{Tx: tx, Now: tx.Now(), Principal: p})
		return err
	})

	mustUpdate(t, store, resetAt, func(tx *storage.Tx) error {
		before := readSession(t, s, tx, left)
		if before.State != "left" || before.Generation <= snapshotGeneration {
			t.Fatal("session did not leave after the snapshot point")
		}
		if _, err := ident.Issuer().Lookup(tx, op.Session, bearer); err != nil {
			t.Fatal("session bearer was already refused before reset")
		}
		previous := tx.CurrentChange()
		if _, err := ident.ResetAll(tx); err != nil {
			return err
		}
		count, err := s.RetireAll(tx, tx.Now())
		if err != nil || count != len(toRetire) || tx.CurrentChange() != previous {
			t.Fatalf("RetireAll count = %d, error = %v, prior attribution restored = %t", count, err, tx.CurrentChange() == previous)
		}
		return nil
	})

	mustView(t, store, func(tx *storage.Tx) error {
		_, err := ident.Issuer().Lookup(tx, op.Session, bearer)
		var refusal *contract.Refusal
		if !errors.As(err, &refusal) || refusal.Code != contract.CodeUnauthenticated {
			t.Fatal("departed bearer did not receive an unauthenticated refusal")
		}
		if strings.Contains(err.Error(), bearer) || strings.Contains(err.Error(), hash) {
			t.Fatal("lookup error exposed bearer material")
		}
		wantChange := storage.Change{By: "rule", Name: "restore"}
		for _, id := range toRetire {
			r := readSession(t, s, tx, id)
			if r.State != "retired" || r.LastChange != wantChange || r.Revision != 2 || stalled[id] != 1 {
				t.Fatal("non-terminal session was not retired, attributed and stalled exactly once")
			}
		}
		for _, end := range []struct {
			id, state string
			revision  uint64
		}{{left, "left", 2}, {retired, "retired", 1}} {
			r := readSession(t, s, tx, end.id)
			if r.State != end.state || r.Revision != end.revision || stalled[end.id] != 0 {
				t.Fatal("terminal session changed during restore")
			}
		}
		bucket := s.owned.In(tx)
		for _, family := range Families() {
			if family.Name == "membership/sessions" {
				if err := bucket.Scan("sessions", nil, func(_ []any, raw []byte) error {
					if _, refusal := contract.Decode(raw, family.Shape); refusal != nil {
						t.Fatal("invalid stored session shape")
					}
					return nil
				}); err != nil {
					return err
				}
			}
		}
		return bucket.Scan("deadlines", nil, func(_ []any, _ []byte) error {
			t.Fatal("session deadline index survived retirement")
			return nil
		})
	})
	if _, exists := s.idleSince[toRetire[0]]; exists {
		t.Fatal("retired session remained in idle tracking")
	}
}

func TestClearRestoreAcknowledgementsClearsOnlyAcknowledgements(t *testing.T) {
	s, store := sessionStore(t)
	mustUpdate(t, store, exampleTime, s.clearRestoreAcknowledgements)
	sessionID := seedSession(t, s, store, 1, "idle", "worker", exampleTime.Add(time.Hour))
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		for _, scope := range []string{"project", "program:project"} {
			ack := acknowledgementRecord{
				RecordMeta: storage.RecordMeta{ID: sessionID + "/" + scope},
				Session:    sessionID, Scope: scope, Digest: strings.Repeat("0", 64),
				State: "current", AcknowledgedAt: contract.FormatTime(exampleTime),
			}
			if err := s.saveAcknowledgement(tx, &ack); err != nil {
				return err
			}
		}
		return nil
	})
	mustUpdate(t, store, exampleTime, s.clearRestoreAcknowledgements)
	mustView(t, store, func(tx *storage.Tx) error {
		session := readSession(t, s, tx, sessionID)
		if session.State != "idle" || session.Revision != 1 {
			t.Fatalf("session changed during acknowledgement clear: state %q, revision %d", session.State, session.Revision)
		}
		return s.owned.In(tx).Scan("acknowledgements", nil, func(key []any, _ []byte) error {
			t.Fatalf("acknowledgement survived clear: %v", key)
			return nil
		})
	})
}
