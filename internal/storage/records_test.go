package storage

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func mustGet(t *testing.T, b *Bucket, family string, key []any) []byte {
	t.Helper()
	raw, found, err := b.Get(family, key)
	mustOK(t, err)
	if !found {
		t.Fatalf("missing %s record at %v", family, key)
	}
	return raw
}

func assertMissing(t *testing.T, b *Bucket, family string, key []any) {
	t.Helper()
	if raw, found, err := b.Get(family, key); err != nil || found || raw != nil {
		t.Errorf("Get missing %s record = %q, %t, %v", family, raw, found, err)
	}
}

func readRecordMeta(t *testing.T, b *Bucket, family string, key []any) RecordMeta {
	t.Helper()
	var meta RecordMeta
	mustOK(t, json.Unmarshal(mustGet(t, b, family, key), &meta))
	return meta
}

func TestRecordCommonFields(t *testing.T) {
	s := tempStore(t, []Family{projectFamily()}, nil)
	owner := s.Owner("governance")
	key := []any{"example"}
	actor := "c-1"
	for i, change := range []Change{
		{By: "command", Name: "project.configure", Actor: &actor},
		{By: "rule", Name: "example.rule"},
	} {
		now := testTime.Add(time.Duration(i) * time.Second)
		mustOK(t, s.Update(func(tx *Tx) error {
			tx.SetNow(now)
			tx.Change(change)
			return owner.In(tx).PutRecord("projects", key, map[string]any{
				"id": "example", "enabled": i == 0, "schema_version": 9,
				"revision": 42, "generation": 42, "created_at": "ignored",
				"updated_at": "ignored", "last_change": "ignored",
			})
		}))
		mustOK(t, s.View(func(tx *Tx) error {
			b := owner.In(tx)
			var got struct {
				RecordMeta
				Enabled bool `json:"enabled"`
			}
			mustOK(t, json.Unmarshal(mustGet(t, b, "projects", key), &got))
			want := RecordMeta{
				SchemaVersion: 1, ID: "example", Revision: uint64(i + 1), Generation: uint64(i + 2),
				CreatedAt: contract.FormatTime(testTime), UpdatedAt: contract.FormatTime(now), LastChange: change,
			}
			if got.LastChange.Actor != nil && want.LastChange.Actor != nil && *got.LastChange.Actor == *want.LastChange.Actor {
				got.LastChange.Actor = want.LastChange.Actor
			}
			if got.RecordMeta != want || got.Enabled != (i == 0) {
				t.Errorf("stored record = %+v, want %+v with enabled=%t", got, want, i == 0)
			}
			meta, err := tx.Meta()
			mustOK(t, err)
			if meta.Revision != want.Generation || meta.UpdatedAt != want.UpdatedAt || meta.LastChange.Name != change.Name {
				t.Errorf("metadata was not stamped on write: %+v", meta)
			}
			return nil
		}))
	}
}

func TestPutRecordKeepingLastChange(t *testing.T) {
	s := tempStore(t, []Family{projectFamily()}, nil)
	owner := s.Owner("governance")
	first, second := []any{"first"}, []any{"second"}
	created := Change{By: "command", Name: "project.configure"}
	updated := Change{By: "rule", Name: "example.rule"}
	next := testTime.Add(time.Second)
	record := func(id string, enabled bool) map[string]any {
		return map[string]any{"id": id, "enabled": enabled}
	}
	mustOK(t, s.Update(func(tx *Tx) error {
		tx.SetNow(testTime)
		tx.Change(created)
		b := owner.In(tx)
		mustOK(t, b.PutRecordKeepingLastChange("projects", first, record("first", true)))
		return b.PutRecord("projects", second, record("second", true))
	}))
	var before RecordMeta
	mustOK(t, s.View(func(tx *Tx) error {
		before = readRecordMeta(t, owner.In(tx), "projects", first)
		if before.LastChange != created {
			t.Fatalf("new record last_change = %+v, want %+v", before.LastChange, created)
		}
		return nil
	}))
	mustOK(t, s.Update(func(tx *Tx) error {
		tx.SetNow(next)
		tx.Change(updated)
		b := owner.In(tx)
		mustOK(t, b.PutRecordKeepingLastChange("projects", first, record("first", false)))
		return b.PutRecord("projects", second, record("second", false))
	}))
	mustOK(t, s.View(func(tx *Tx) error {
		b := owner.In(tx)
		got := readRecordMeta(t, b, "projects", first)
		want := before
		want.Revision++
		want.Generation++
		want.UpdatedAt = contract.FormatTime(next)
		if got != want {
			t.Errorf("rewritten record metadata = %+v, want %+v", got, want)
		}
		if other := readRecordMeta(t, b, "projects", second); other.LastChange != updated {
			t.Errorf("ordinary write last_change = %+v, want %+v", other.LastChange, updated)
		}
		return nil
	}))
}

type marshaledRevision uint64

func (marshaledRevision) MarshalJSON() ([]byte, error) { return []byte(`"not an integer"`), nil }

type marshaledCredential string

func (marshaledCredential) MarshalJSON() ([]byte, error) { return []byte("42"), nil }

func TestPutIndexExactBytesAndTargetTypes(t *testing.T) {
	type revision uint64
	s := tempStore(t, []Family{
		projectFamily(),
		{"governance/policy_current", Index, indexShape(positive), false},
		{"membership/deadlines", Index, indexShape(nil), false},
		{"identity/credential_by_hash", Index, indexShape(textShape), false},
	}, nil)
	identity, governance, membership := s.Owner("identity"), s.Owner("governance"), s.Owner("membership")
	mustOK(t, s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		deadline := []any{uint64(10), "s-1", "lease"}
		hash := []any{"example"}
		mustOK(t, membership.In(tx).PutIndex("deadlines", deadline, nil))
		mustOK(t, identity.In(tx).PutIndex("credential_by_hash", hash, marshaledCredential("c-1")))
		if got := string(mustGet(t, membership.In(tx), "deadlines", deadline)); got != `{"schema_version":1}` {
			t.Errorf("targetless index = %s", got)
		}
		if got := string(mustGet(t, identity.In(tx), "credential_by_hash", hash)); got != `{"schema_version":1,"target":"c-1"}` {
			t.Errorf("string index = %s", got)
		}
		if err := identity.In(tx).PutIndex("credential_by_hash", hash, "\xff"); err == nil {
			t.Error("PutIndex accepted invalid UTF-8")
		}

		b := governance.In(tx)
		key := []any{"example"}
		for _, target := range []any{uint(41), uint8(41), uint16(41), uint32(41), uint64(41), uintptr(41), 41, revision(41), marshaledRevision(41)} {
			mustOK(t, b.PutIndex("policy_current", key, target))
			if got := string(mustGet(t, b, "policy_current", key)); got != `{"schema_version":1,"target":41}` {
				t.Errorf("%T target wrote %s", target, got)
			}
		}
		for _, target := range []any{-1, int64(41), float64(41), true, []byte("example"), (*uint64)(nil)} {
			if err := b.PutIndex("policy_current", key, target); err == nil {
				t.Errorf("accepted invalid %T target", target)
			}
		}
		if err := b.PutIndex("projects", key, nil); err == nil {
			t.Error("PutIndex accepted a record family")
		}
		if err := b.PutRecord("policy_current", key, map[string]any{"id": "example"}); err == nil {
			t.Error("PutRecord accepted an index family")
		}
		if got := string(mustGet(t, b, "policy_current", key)); got != `{"schema_version":1,"target":41}` {
			t.Errorf("invalid target replaced existing value with %s", got)
		}
		return nil
	}))
}

func TestRecordRequiresStampAndRejectsCorruptPreviousValue(t *testing.T) {
	t.Run("ordinary", func(t *testing.T) {
		checkRecordRequiresStampAndRejectsCorruptPreviousValue(t, (*Bucket).PutRecord)
	})
	t.Run("keeping last change", func(t *testing.T) {
		checkRecordRequiresStampAndRejectsCorruptPreviousValue(t, (*Bucket).PutRecordKeepingLastChange)
	})
}

func checkRecordRequiresStampAndRejectsCorruptPreviousValue(t *testing.T, put func(*Bucket, string, []any, any) error) {
	t.Helper()
	s := tempStore(t, []Family{projectFamily()}, nil)
	owner := s.Owner("governance")
	key := []any{"example"}
	record := map[string]any{"id": "example", "enabled": true}
	mustOK(t, s.Update(func(tx *Tx) error {
		b := owner.In(tx)
		tx.Change(Change{By: "command", Name: "project.configure"})
		if err := put(b, "projects", key, record); err == nil {
			t.Error("accepted a record without transaction time")
		}
		tx.SetNow(testTime)
		tx.Change(Change{})
		if err := put(b, "projects", key, record); err == nil {
			t.Error("accepted a record without transaction change")
		}
		assertMissing(t, b, "projects", key)
		return nil
	}))
	assertGeneration(t, s, 1)
	mustOK(t, s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		return owner.In(tx).Put("projects", key, []byte("{}"))
	}))
	err := s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		return put(owner.In(tx), "projects", key, record)
	})
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeRecordCorrupt {
		t.Fatalf("replacing corrupt record = %v, want record_corrupt", err)
	}
	assertGeneration(t, s, 2)
}
