package governance

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func putResetApproval(t *testing.T, bucket *storage.Bucket, number int, kind string) []any {
	t.Helper()
	credential := "c-" + strings.Repeat("0", 26)
	id := fmt.Sprintf("p-%026d", number)
	record := approvalRecord{
		ID: id, Kind: kind, BoundTo: fmt.Sprintf("j-%026d", number), ApprovedBy: credential,
		ApprovedAt: contract.FormatTime(sampleTime), State: "approved",
	}
	if kind == "workspace_mapping" {
		record.Base, record.Project, record.Reference = credential, "example-project", "example-workspace"
	}
	key := []any{id}
	if err := bucket.PutRecord("approvals", key, record); err != nil {
		t.Fatal(err)
	}
	return key
}

func TestResetWorkspacesOnlyRemovesMappings(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	s := New(store.Owner("governance"), nil, Deps{})
	if err := store.Update(s.ResetWorkspaces); err != nil {
		t.Fatal(err)
	}

	var intentKey []any
	var intentRaw []byte
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(sampleTime)
		tx.Change(storage.Change{By: "command", Name: "project.configure"})
		bucket := s.owned.In(tx)
		putResetApproval(t, bucket, 1, "workspace_mapping")
		intentKey = putResetApproval(t, bucket, 2, "intent")
		putResetApproval(t, bucket, 3, "workspace_mapping")
		var err error
		intentRaw, _, err = bucket.Get("approvals", intentKey)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(sampleTime)
		tx.Change(storage.Change{By: "rule", Name: "restore"})
		return s.ResetWorkspaces(tx)
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.View(func(tx *storage.Tx) error {
		count := 0
		err := s.owned.In(tx).Scan("approvals", nil, func(key []any, raw []byte) error {
			count++
			if key[0] != intentKey[0] || !bytes.Equal(raw, intentRaw) {
				t.Fatalf("unexpected approval after reset: %v", key)
			}
			return nil
		})
		if err == nil && count != 1 {
			t.Errorf("approvals after reset = %d, want one retained intent approval", count)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func TestResetWorkspacesKeepsEarlierMappingOnScanError(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	s := New(store.Owner("governance"), nil, Deps{})
	err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(sampleTime)
		tx.Change(storage.Change{By: "rule", Name: "restore"})
		bucket := s.owned.In(tx)
		key := putResetApproval(t, bucket, 1, "workspace_mapping")
		before, found, err := bucket.Get("approvals", key)
		if err != nil || !found {
			t.Fatalf("read seeded mapping: found=%v, error=%v", found, err)
		}
		badKey := []any{fmt.Sprintf("p-%026d", 2)}
		if err := bucket.Put("approvals", badKey, []byte("{")); err != nil {
			return err
		}

		scanErr := s.ResetWorkspaces(tx)
		var syntaxErr *json.SyntaxError
		if !errors.As(scanErr, &syntaxErr) || syntaxErr.Error() != "unexpected end of JSON input" {
			t.Fatalf("reset error = %v, want malformed approval error", scanErr)
		}
		// Inspect before returning the error and letting Update roll back.
		after, found, err := bucket.Get("approvals", key)
		if err != nil || !found || !bytes.Equal(after, before) {
			t.Fatalf("earlier mapping changed before rollback: found=%v, error=%v", found, err)
		}
		return scanErr
	})
	var syntaxErr *json.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("update returned %v, want malformed approval error", err)
	}
}
