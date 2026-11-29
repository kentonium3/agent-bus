package storage

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestRetryReservationIdentityAndReplay(t *testing.T) {
	root := t.TempDir()
	families := []Family{projectFamily()}
	s, err := Create(root, exampleMeta(), families, nil)
	mustOK(t, err)
	defer s.Close()
	const key = `fixture<retry>"key`
	scope := []any{"session", "s-1"}
	otherScope := []any{"session", "s-2"}
	id := fmt.Sprintf("%x", sha256.Sum256([]byte(`[["session","s-1"],"fixture<retry>\"key"]`)))
	otherID := fmt.Sprintf("%x", sha256.Sum256([]byte(`[["session","s-2"],"fixture<retry>\"key"]`)))
	project := s.Owner("governance")
	projectKey := []any{"example"}
	input := Reservation{
		Operation: "project.configure", IntentSHA256: strings.Repeat("a", 64), Owner: "governance",
		State: "in_progress", CommittedAt: testTime.Add(-time.Second), Replays: 9,
		Result: ReservedResult{Status: "ok", Code: "ok", HTTPStatus: 201, Data: json.RawMessage(`{"enabled":true}`)},
	}
	want := input
	want.State, want.CommittedAt, want.Replays = "committed", testTime, 0
	failure := errors.New("rollback example")
	err = s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		mustOK(t, tx.Reserve(scope, key, input))
		return failure
	})
	if err != failure {
		t.Fatalf("rollback error = %v, want %v", err, failure)
	}
	assertGeneration(t, s, 1)
	mustOK(t, s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		if _, found, err := tx.Reservation(scope, key); err != nil || found {
			t.Fatalf("rolled-back reservation lookup = %t, %v", found, err)
		}
		if err := tx.Replay(scope, key); err == nil || strings.Contains(err.Error(), key) {
			t.Errorf("missing replay error = %v", err)
		}
		mustOK(t, tx.Reserve(scope, key, input))
		if err := tx.Reserve(scope, key, Reservation{}); err == nil || strings.Contains(err.Error(), key) {
			t.Errorf("duplicate reserve error = %v", err)
		}
		mustOK(t, tx.Reserve(otherScope, key, input))
		return project.In(tx).PutRecord("projects", projectKey, map[string]any{"id": "example", "enabled": true})
	}))
	assertGeneration(t, s, 2)
	mustOK(t, s.Close())
	db, err := os.ReadFile(filepath.Join(root, storeFile))
	mustOK(t, err)
	if bytes.Contains(db, []byte(key)) || bytes.Contains(db, []byte(`fixture<retry>\"key`)) {
		t.Fatal("store file contains the raw retry key")
	}

	reopened, err := Open(root, families, Options{})
	mustOK(t, err)
	defer reopened.Close()
	storage, project := reopened.Owner("storage"), reopened.Owner("governance")
	var beforeProject, beforeOther []byte
	mustOK(t, reopened.View(func(tx *Tx) error {
		assertReservation(t, tx, scope, key, want)
		assertReservation(t, tx, otherScope, key, want)
		b := storage.In(tx)
		if got := readRecordMeta(t, b, retryFamily, []any{id}); got.ID != id || got.Generation != 2 || got.Revision != 1 {
			t.Errorf("stored reservation meta = %+v, want canonical digest, generation 2, revision 1", got)
		}
		beforeOther = mustGet(t, b, retryFamily, []any{otherID})
		beforeProject = mustGet(t, project.In(tx), "projects", projectKey)
		return nil
	}))
	mustOK(t, reopened.Update(func(tx *Tx) error {
		stampTestTx(tx)
		tx.SetNow(testTime.Add(time.Second))
		return tx.Replay(scope, key)
	}))
	assertGeneration(t, reopened, 3)
	want.Replays = 1
	mustOK(t, reopened.View(func(tx *Tx) error {
		assertReservation(t, tx, scope, key, want)
		b := storage.In(tx)
		if got := readRecordMeta(t, b, retryFamily, []any{id}); got.Generation != 3 || got.Revision != 2 {
			t.Errorf("replayed reservation meta = %+v, want generation 3 and revision 2", got)
		}
		if !bytes.Equal(beforeOther, mustGet(t, b, retryFamily, []any{otherID})) ||
			!bytes.Equal(beforeProject, mustGet(t, project.In(tx), "projects", projectKey)) {
			t.Error("replay changed unrelated records")
		}
		return nil
	}))
}

func assertReservation(t *testing.T, tx *Tx, scope []any, key string, want Reservation) {
	t.Helper()
	got, found, err := tx.Reservation(scope, key)
	mustOK(t, err)
	if !found || !reflect.DeepEqual(got, &want) {
		t.Errorf("lookup returned %+v, want %+v", got, want)
	}
}
