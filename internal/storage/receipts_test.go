package storage

import (
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestReceiptsAndDrop(t *testing.T) {
	s := tempStore(t, nil, nil)
	scope := []any{"operator", "example"}
	const key = "example-key"
	hash, err := ReceiptHash(scope, key)
	mustOK(t, err)
	reservation := Reservation{
		Operation: "identity.issue", Owner: "identity", IntentSHA256: strings.Repeat("0", 64),
		Result: ReservedResult{Status: "ok", Code: "ok", HTTPStatus: 201, Data: json.RawMessage(`{}`)},
	}
	mustOK(t, s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		mustOK(t, tx.Reserve(scope, key, reservation))
		bucket := &Bucket{&Owned{s, "storage"}, tx}
		id, err := ReceiptHash(scope, "pending")
		mustOK(t, err)
		return bucket.PutRecord(retryFamily, []any{id}, receipt{
			ID: id, Operation: "identity.revoke", Owner: reservation.Owner, State: "in_progress",
			IntentSHA256: reservation.IntentSHA256, Result: reservation.Result, CommittedAt: contract.FormatTime(testTime),
		})
	}))
	mustOK(t, s.View(func(tx *Tx) error {
		got, err := tx.Receipts(reservation.Operation)
		mustOK(t, err)
		if len(got) != 1 || got[0].Hash != hash || got[0].Operation != reservation.Operation ||
			got[0].Owner != reservation.Owner || got[0].State != "committed" ||
			!got[0].CommittedAt.Equal(testTime) || string(got[0].Data) != "{}" {
			t.Fatalf("unexpected committed receipt: %+v", got)
		}
		all, err := tx.Receipts("")
		mustOK(t, err)
		pending, err := tx.Receipts("identity.revoke")
		mustOK(t, err)
		if len(all) != 2 || len(pending) != 1 || pending[0].State != "in_progress" {
			t.Fatalf("receipt counts = %d total, %d pending, want 2 total and 1 in progress", len(all), len(pending))
		}
		if err := tx.DropReceipt(hash); !errors.Is(err, errReadOnly) {
			t.Errorf("DropReceipt in a View = %v, want %v", err, errReadOnly)
		}
		return nil
	}))
	assertGeneration(t, s, 2)
	mustOK(t, s.Update(func(tx *Tx) error {
		tx.SetNow(testTime)
		tx.Change(Change{By: "rule", Name: "receipt_retention"})
		mustOK(t, tx.DropReceipt(hash))
		if rules := tx.Rules(); !slices.Equal(rules, []string{"receipt_retention"}) {
			t.Errorf("Rules after DropReceipt = %v, want [receipt_retention]", rules)
		}
		return nil
	}))
	assertGeneration(t, s, 3)
	mustOK(t, s.View(func(tx *Tx) error {
		_, found, err := tx.Reservation(scope, key)
		mustOK(t, err)
		if found {
			t.Error("reservation still exists after DropReceipt")
		}
		return nil
	}))
	mustOK(t, s.Update(func(tx *Tx) error { return tx.DropReceipt(hash) }))
	assertGeneration(t, s, 3)
}

func TestReceiptsRejectCorruptValues(t *testing.T) {
	s := tempStore(t, nil, nil)
	for _, raw := range []string{`{`, `{"id":"example","committed_at":"invalid"}`} {
		mustOK(t, s.Update(func(tx *Tx) error {
			stampTestTx(tx)
			bucket := &Bucket{&Owned{s, "storage"}, tx}
			return bucket.Put(retryFamily, []any{"example"}, []byte(raw))
		}))
		mustOK(t, s.View(func(tx *Tx) error {
			_, err := tx.Receipts("")
			var refusal *contract.Refusal
			if !errors.As(err, &refusal) || refusal.Code != contract.CodeRecordCorrupt {
				t.Errorf("Receipts on corrupt data = %v, want record_corrupt", err)
			}
			return nil
		}))
	}
}
