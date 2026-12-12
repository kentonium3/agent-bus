package storage

import (
	"encoding/json"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestFamilyInspection(t *testing.T) {
	const messages = "messaging/messages"
	const messageIDs = "messaging/message_ids"
	s := tempStore(t, []Family{
		{messages, Record, recordShape(contract.RequiredMember("body", textShape)), false},
		{messageIDs, Index, indexShape(nil), false},
	}, nil)
	owner := s.Owner("messaging")
	createMessage := func(tx *Tx, key uint64, id string) {
		t.Helper()
		mustOK(t, owner.In(tx).PutRecord("messages", []any{key}, map[string]string{"id": id, "body": "example payload"}))
	}
	mustOK(t, s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		for i, id := range []string{"e", "d", "c", "b", "a"} {
			createMessage(tx, uint64(5-i), id)
		}
		return owner.In(tx).PutIndex("message_ids", []any{"a"}, uint64(1))
	}))
	checkStats := func(tx *Tx) {
		t.Helper()
		stats, err := tx.FamilyStats()
		mustOK(t, err)
		want := []FamilyStat{
			{messageIDs, "messaging", Index, 1, 0},
			{messages, "messaging", Record, 5, 3},
			{"storage/meta", "storage", Record, 1, 3},
			{"storage/migrations", "storage", Record, 0, 0},
			{"storage/retry_keys", "storage", Record, 0, 0},
		}
		if !slices.Equal(stats, want) {
			t.Fatalf("FamilyStats = %+v, want %+v", stats, want)
		}
		for i, family := range s.Registered() {
			if family.Name != want[i].Name {
				t.Fatalf("Registered[%d] = %s, want %s", i, family.Name, want[i].Name)
			}
		}
	}
	mustOK(t, s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		createMessage(tx, 1, "a") // The largest generation is at the first key.
		checkStats(tx)
		return nil
	}))
	mustOK(t, s.View(func(tx *Tx) error {
		checkStats(tx)
		after := ""
		for _, want := range []struct {
			ids  []string
			next string
		}{
			{[]string{"a", "b"}, "b"}, {[]string{"c", "d"}, "d"}, {[]string{"e"}, ""},
		} {
			page, err := tx.InspectRecords(messages, after, 2)
			mustOK(t, err)
			var ids []string
			for _, item := range page.Items {
				ids = append(ids, item.ID)
				raw, err := json.Marshal(item)
				mustOK(t, err)
				var fields map[string]json.RawMessage
				mustOK(t, json.Unmarshal(raw, &fields))
				for _, key := range strings.Fields("schema_version id revision generation created_at updated_at last_change") {
					if _, ok := fields[key]; !ok {
						t.Errorf("missing metadata field %s", key)
					}
					delete(fields, key)
				}
				if len(fields) != 0 {
					t.Errorf("metadata contains fields outside RecordMeta: %v", fields)
				}
			}
			if !slices.Equal(ids, want.ids) || page.Next != want.next {
				t.Fatalf("after %q got %v (next %q), want %v (next %q)", after, ids, page.Next, want.ids, want.next)
			}
			after = page.Next
		}
		for _, tc := range []struct {
			family, after string
			want          error
		}{
			{messageIDs, "", ErrNotListable}, {"storage/retry_keys", "", ErrNotListable},
			{messages, "missing", ErrUnknownCursor}, {"storage/missing", "", fs.ErrNotExist},
		} {
			if _, err := tx.InspectRecords(tc.family, tc.after, 2); !errors.Is(err, tc.want) {
				t.Errorf("InspectRecords(%q, %q) = %v, want %v", tc.family, tc.after, err, tc.want)
			}
		}
		for _, limit := range []int{0, 101} {
			if _, err := tx.InspectRecords(messages, "", limit); err == nil {
				t.Errorf("InspectRecords accepted limit %d", limit)
			}
		}
		return nil
	}))
	size, err := s.FileBytes()
	mustOK(t, err)
	if size <= 0 {
		t.Errorf("FileBytes = %d, want a positive size", size)
	}
}
