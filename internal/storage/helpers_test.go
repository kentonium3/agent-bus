package storage

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func tempStore(t testing.TB, families []Family, first func(*Store, *Tx) error) *Store {
	t.Helper()
	store, err := Create(t.TempDir(), Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, families, first)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	return store
}

func TestReservationReadAfterReopenAndReplay(t *testing.T) {
	root := t.TempDir()
	store, err := Create(root, Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, nil, func(*Store, *Tx) error {
		return nil
	})
	if errors.Is(err, contract.ErrNotBuilt) {
		t.Skip("storage is still the WP03 stub")
	}
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if store != nil {
			if err := store.Close(); err != nil {
				t.Error(err)
			}
		}
	}()

	now := time.Now().UTC().Truncate(time.Millisecond)
	operatorID, err := contract.NewID('c')
	if err != nil {
		t.Fatal(err)
	}
	scope := []any{"operator", operatorID}
	const key = "example-reservation-key"
	receipt := Reservation{
		Operation: "identity.issue", Owner: "identity",
		IntentSHA256: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
		Result:       ReservedResult{Status: "ok", Code: "ok", HTTPStatus: 201, Data: json.RawMessage(`{}`)},
	}
	if err := store.Update(func(tx *Tx) error {
		tx.SetNow(now)
		tx.Change(Change{By: "command", Name: receipt.Operation})
		return tx.Reserve(scope, key, receipt)
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = Open(root, nil, Options{})
	if err != nil {
		t.Fatal(err)
	}
	assertReceipt := func(replays uint64) {
		t.Helper()
		if err := store.View(func(tx *Tx) error {
			got, found, err := tx.Reservation(scope, key)
			if err != nil {
				return err
			}
			if !found || got == nil {
				t.Fatal("stored reservation missing")
			}
			if got.State != "committed" || !got.CommittedAt.Equal(now) || got.Replays != replays ||
				got.Operation != receipt.Operation || got.Owner != receipt.Owner || got.IntentSHA256 != receipt.IntentSHA256 ||
				got.Result.Status != receipt.Result.Status || got.Result.Code != receipt.Result.Code ||
				got.Result.HTTPStatus != receipt.Result.HTTPStatus || !bytes.Equal(got.Result.Data, receipt.Result.Data) {
				t.Fatalf("got %+v, want original committed receipt at %s with %d replays", got, now, replays)
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	assertReceipt(0)
	if err := store.Update(func(tx *Tx) error {
		tx.SetNow(now.Add(time.Second))
		tx.Change(Change{By: "command", Name: receipt.Operation})
		return tx.Replay(scope, key)
	}); err != nil {
		t.Fatal(err)
	}
	assertReceipt(1)
}
