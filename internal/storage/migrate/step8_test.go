package migrate

import (
	"bytes"
	"encoding/json"
	"maps"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// The adoption format (D122, CD-7). The adopt-format vector runs
// TestFormatAdoptMigrateReopenRestore and its three named cases. The target is
// always storage.CurrentFormat: the number is provisional.
const adoptSource = 7

const configuredSeat = "spare"

// adoptSourceFixture is a store at the format before adoption's, with its
// settings file, a bound terminal seat and a configured vacant one.
func adoptSourceFixture(t *testing.T, extra func(*storage.Bucket) error) (root string, settings []byte) {
	t.Helper()
	root = fixtureWithFamilies(t, frozenFamilies[adoptSource], func(s *storage.Store, tx *storage.Tx) error {
		at, err := contract.ParseTime(fixtureTime)
		if err != nil {
			return err
		}
		tx.SetNow(at)
		b := s.Owner("membership").In(tx)
		if err := b.PutRecord("sessions", []any{assignee}, map[string]any{
			"id": assignee, "agent": agent, "conversation_ref": boundRef, "project": "example", "role": "worker",
			"state": "idle", "presence": "idle", "restriction": "none", "lease_deadline": leaseDeadline, "retire_deadline": nil,
			"incarnation": 1, "seat": boundSeat, "away_since": nil, "away_episode": 0, "retirement": nil, "returned_at": nil,
		}); err != nil {
			return err
		}
		for id, members := range map[string]map[string]any{
			boundSeat: {"state": "ready", "bound_session": assignee, "conversation_ref": boundRef, "autostart": true,
				"role_approval": map[string]any{"by": seatLauncher, "at": fixtureTime}},
			configuredSeat: {"state": "vacant", "bound_session": nil, "conversation_ref": nil, "autostart": false, "role_approval": nil},
		} {
			seat := map[string]any{"id": id, "project": "example", "role": "worker", "machine": "workstation", "backend": "terminal",
				"provider": "claude_code", "workspace": seatWorkspace, "hold": false, "hold_epoch": 2, "reservation": nil, "operator_profile": nil}
			maps.Copy(seat, members)
			if err := b.PutRecord("seats", []any{id}, seat); err != nil {
				return err
			}
		}
		if extra != nil {
			return extra(b)
		}
		return nil
	})
	rewriteFormat(t, root, adoptSource)
	return root, settingstest.Write(t, root, adminsettings.Default("example"))
}

// strictAdoptSourceReader stands in for the binary before adoption: the frozen
// registry of that format is the shape set it read.
func strictAdoptSourceReader(root string) error {
	return storage.WithMigrationStore(root, Families(), false, func(m *storage.MigrationStore, _ int) error {
		return m.StrictReopen(adoptSource, nil)
	})
}

// saveSeat writes one seat through production storage, which checks the live
// seat shape on every write.
func saveSeat(t *testing.T, root string, seat map[string]any) error {
	t.Helper()
	store, err := storage.Open(root, Families(), storage.Options{})
	must(t, err)
	defer func() { must(t, store.Close()) }()
	at, err := contract.ParseTime(leaseDeadline)
	must(t, err)
	return store.Update(func(tx *storage.Tx) error {
		tx.SetNow(at)
		tx.Change(storage.Change{By: "command", Name: "seat.adopt"})
		return store.Owner("membership").In(tx).PutRecord("seats", []any{seat["id"]}, seat)
	})
}

// Risk: the adoption step rewrites or drops a seat's bytes, the migrated store
// does not reopen or cannot hold a mark, a mark can hold more than identifiers
// (C-003), or the pre-migration snapshot does not give the earlier reader its
// store and settings back (D122, CD-7, C-004).
func TestFormatAdoptMigrateReopenRestore(t *testing.T) {
	root, settings := adoptSourceFixture(t, nil)
	storePath := filepath.Join(root, "store.db")
	before := storeRows(t, root)
	var result Result

	t.Run("migrate", func(t *testing.T) {
		var err error
		result, err = Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
		must(t, err)
		if result.FromVersion != adoptSource || result.ToVersion != storage.CurrentFormat || len(result.Steps) != storage.CurrentFormat-adoptSource ||
			result.Steps[0].From != adoptSource {
			t.Fatalf("migration = %+v", result)
		}
		// controller migrate must report the settings file on every run that ends here.
		if result.AdminSettings == nil || result.AdminSettings.Path != adminsettings.Path(root) {
			t.Errorf("admin settings = %+v, want the served file", result.AdminSettings)
		}
		assertMigrationSnapshot(t, result, adoptSource)
		assertFormat(t, root, storage.CurrentFormat)
		if after := storeRows(t, root); !maps.EqualFunc(after, before, bytes.Equal) {
			t.Error("the step rewrote a row")
		}
		// Two strict reopens through the live reader: no seat has a mark.
		for range 2 {
			for _, id := range []string{boundSeat, configuredSeat} {
				if seat := liveSeat(t, root, id); seat["pending_adoption"] != nil {
					t.Errorf("seat %s has the mark %v", id, seat["pending_adoption"])
				}
			}
		}
		if status := seatStatus(t, root, boundSeat); status["bound_session"] != assignee || status["state"] != "ready" {
			t.Errorf("seat.status = %v", status)
		}
		upgraded := read(t, storePath)
		rerun, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
		must(t, err)
		if rerun.FromVersion != storage.CurrentFormat || len(rerun.Steps) != 0 || rerun.Snapshot != nil || !bytes.Equal(read(t, storePath), upgraded) {
			t.Fatalf("rerun = %+v", rerun)
		}
		refusal(t, strictAdoptSourceReader(root), contract.CodeMigrationRequired)

		// A seat written with a mark reopens. The mark is closed: it cannot
		// carry a credential digest, and it names one of the two states.
		mark := map[string]any{"session": assignee, "credential": "source", "recorded_at": fixtureTime}
		seat := liveSeat(t, root, configuredSeat)
		for _, bad := range []map[string]any{
			{"session": assignee, "credential": "source", "recorded_at": fixtureTime, "bearer_sha256": strings.Repeat("0", 64)},
			{"session": assignee, "credential": "moved", "recorded_at": fixtureTime},
		} {
			seat["pending_adoption"] = bad
			refusal(t, saveSeat(t, root, seat), contract.CodeRequestInvalid)
		}
		seat["pending_adoption"] = mark
		must(t, saveSeat(t, root, seat))
		if got := liveSeat(t, root, configuredSeat)["pending_adoption"]; !reflect.DeepEqual(got, mark) {
			t.Errorf("reopened mark = %v, want %v", got, mark)
		}
		must(t, offline(root, false, func(m *storage.MigrationStore, _ int) error { return m.StrictReopen(storage.CurrentFormat, nil) }))
	})

	t.Run("restore", func(t *testing.T) {
		if result.Snapshot == nil {
			t.Fatal("no pre-migration snapshot to restore")
		}
		// The snapshot gives the earlier reader its store back, with the
		// settings it ran on. A mark made since the migration is not in it.
		copySnapshot(t, *result.Snapshot, storePath)
		assertFormat(t, root, adoptSource)
		must(t, strictAdoptSourceReader(root))
		if restored := storeRows(t, root); !maps.EqualFunc(restored, before, bytes.Equal) {
			t.Fatal("the restore changed a seat or a session")
		}
		var seat map[string]any
		must(t, json.Unmarshal(stoppedRow(t, root, "membership", "seats", []any{boundSeat}), &seat))
		if seat["conversation_ref"] != boundRef || seat["bound_session"] != assignee {
			t.Fatalf("restored seat = %v", seat)
		}
		_, carried, err := ReadSnapshot(filepath.Dir(*result.Snapshot), filepath.Base(*result.Snapshot))
		must(t, err)
		if !bytes.Equal(carried, settings) || !bytes.Equal(read(t, adminsettings.Path(root)), settings) {
			t.Error("the snapshot or the root lost the settings file")
		}
	})

	t.Run("corrupt", func(t *testing.T) {
		const seat = `"project":"example","role":"worker","machine":"workstation","provider":"claude_code","workspace":null,"state":"vacant",` +
			`"hold":false,"hold_epoch":0,"reservation":null,"bound_session":null,"conversation_ref":null,"autostart":false,"role_approval":null,"operator_profile":null,`
		// Complete seats the step never decodes. The second is valid in the new
		// format only, so the snapshot would hold a row its own reader refuses.
		for _, invalid := range []string{`"backend":"remote"`, `"backend":"terminal","pending_adoption":null`} {
			root, _ := adoptSourceFixture(t, func(b *storage.Bucket) error {
				return b.Put("seats", []any{"zz-corrupt"}, exampleRecord(seat+invalid))
			})
			storePath := filepath.Join(root, "store.db")
			source := read(t, storePath)
			result, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
			got := refusal(t, err, contract.CodeRecordCorrupt)
			if want := map[string]any{"bucket": "membership", "family": "seats"}; !reflect.DeepEqual(got.Data, want) {
				t.Fatalf("%s: refusal data = %v, want %v", invalid, got.Data, want)
			}
			if result.ToVersion != adoptSource || len(result.Steps) != 0 || !bytes.Equal(read(t, storePath), source) {
				t.Fatalf("%s: the corrupt seat changed the store: %+v", invalid, result)
			}
			assertFormat(t, root, adoptSource)
			journal(t, root, 0)
		}
	})
}
