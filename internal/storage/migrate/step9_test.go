package migrate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
)

// namesNumber is the number of the store format that adds the seat numbers
// and the join seat index (D135).
const namesNumber = 9

// namesFixture is the product-written format-7 store of step8_test.go taken to
// the format before the names format, with the published roles and the seats
// the seeding rule has to tell apart. The rows are written as stored bytes, as
// a binary of that format left them.
func namesFixture(t *testing.T) string {
	t.Helper()
	root := previousFormatStore(t)
	if _, err := Migrate(root, namesNumber-1, filepath.Join(root, "fixture-snapshots")); err != nil {
		t.Fatal(err)
	}
	db, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
	must(t, err)
	roles, err := db.Scan("governance", "roles")
	must(t, err)
	if len(roles) == 0 {
		t.Fatal("the fixture has no published role to copy")
	}
	for _, pair := range [][2]string{{"example-proj", "worker"}, {"example-proj", "lead"}, {"example-a", "b-c"}, {"example-a-b", "c"}} {
		var row map[string]any
		must(t, json.Unmarshal(roles[0].Raw, &row))
		row["id"], row["project"] = pair[0]+"/"+pair[1], pair[0]
		row["role"].(map[string]any)["role"] = pair[1]
		raw, err := json.Marshal(row)
		must(t, err)
		must(t, db.Put("governance", "roles", []any{pair[0], pair[1]}, raw))
	}
	for _, seat := range []struct{ id, project, role, state string }{
		{"example-m-example-proj-worker-3", "example-proj", "worker", "vacant"},
		{"example-m-example-proj-worker-7", "example-proj", "worker", "retired"},
		// Today's `seat add` default: the pair is not the suffix.
		{"example-proj-worker-example-m", "example-proj", "worker", "vacant"},
		// A leading zero is not a number the allocation gives: 09 would be the highest.
		{"example-m-example-proj-worker-09", "example-proj", "worker", "vacant"},
		// Fits (example-a, b-c) and (example-a-b, c).
		{"m-example-a-b-c-4", "example-a", "b-c", "vacant"},
		// A pair known from a seat record only: no role is published for it.
		{"example-m-example-solo-worker-2", "example-solo", "worker", "vacant"},
	} {
		raw := exampleRecord(fmt.Sprintf(`"project":%q,"role":%q,"machine":"example-m","backend":"attended","provider":"claude_code",`+
			`"workspace":null,"state":%q,"hold":false,"hold_epoch":0,"reservation":null,"bound_session":null,"conversation_ref":null,`+
			`"autostart":false,"role_approval":null,"operator_profile":null`, seat.project, seat.role, seat.state))
		raw = bytes.Replace(raw, []byte(`"id":"example"`), []byte(fmt.Sprintf(`"id":%q`, seat.id)), 1)
		must(t, db.Put("membership", "seats", []any{seat.id}, raw))
	}
	must(t, db.Close())
	// The fixture is a store the previous format's own reader accepts.
	must(t, namesSourceReader(root))
	return root
}

func namesSourceReader(root string) error {
	return storage.WithMigrationStore(root, testFormatDefinitions{}, false, func(m *storage.MigrationStore, _ int) error {
		return m.StrictReopen(namesNumber-1, nil)
	})
}

// familyRows reads every row of the given product families from a stopped
// store, keyed by family and raw key, and counts the families that hold one.
func familyRows(t *testing.T, root string, families []storage.Family) (rows map[string][]byte, held int) {
	t.Helper()
	db, err := stoppedstore.Open(root, stoppedstore.ReadOnly)
	must(t, err)
	defer func() { must(t, db.Close()) }()
	rows = map[string][]byte{}
	for _, family := range families {
		owner, name, _ := strings.Cut(family.Name, "/")
		scanned, err := db.Scan(owner, name)
		must(t, err)
		if len(scanned) != 0 {
			held++
		}
		for _, row := range scanned {
			key, err := stoppedstore.EncodeKey(owner, name, row.Key)
			must(t, err)
			rows[family.Name+"/"+string(key)] = row.Raw
		}
	}
	return rows, held
}

// Risk (NFR-003, FR-010, FR-002): the upgrade to the names format loses or
// rewrites a row, seeds a counter by parsing the machine out of a seat id (so
// a hyphenated project or role is missed, or a number is given again), counts
// an id the allocation never gave, writes a join seat that never joined, leaves
// a store the strict reopen refuses, or cannot be run twice.
func TestStep9(t *testing.T) {
	root := namesFixture(t)
	storePath := filepath.Join(root, "store.db")
	source := frozenFamilies[namesNumber-1]
	before, held := familyRows(t, root, source)
	// 20 families of the product-written store and the seats written above.
	if held < 21 {
		t.Fatalf("the fixture holds rows in %d families, want at least 21", held)
	}

	result := migrateToCurrent(t, root)
	if result.FromVersion != namesNumber-1 || result.ToVersion != storage.CurrentFormat || len(result.Steps) != storage.CurrentFormat-result.FromVersion ||
		len(result.Steps) == 0 || result.Steps[0].Name != fmt.Sprintf("format-%d", namesNumber) {
		t.Fatalf("migration = %+v", result)
	}
	assertMigrationSnapshot(t, result, namesNumber-1)
	assertFormat(t, root, storage.CurrentFormat)
	if after, _ := familyRows(t, root, source); !maps.EqualFunc(after, before, bytes.Equal) {
		t.Fatal("the step changed, added or removed a row of the format before")
	}

	numbers, keys := fixtureRows(t, root, "membership", "seat_numbers")
	got := map[string]any{}
	for i, row := range numbers {
		id, _ := row["id"].(string)
		got[id] = row["highest"]
		change, _ := row["last_change"].(map[string]any)
		if !reflect.DeepEqual(keys[i], []any{row["project"], row["role"]}) || id != fmt.Sprint(row["project"], "/", row["role"]) ||
			row["revision"] != float64(1) || change["name"] != "controller.migrate" {
			t.Errorf("seat number row %v = %v", keys[i], row)
		}
	}
	// example-proj/lead and the product-written example-project roles have no seat that fits.
	want := map[string]any{"example-proj/worker": float64(7), "example-a/b-c": float64(4), "example-a-b/c": float64(4), "example-solo/worker": float64(2)}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("seeded counters = %v, want %v", got, want)
	}
	if joined, _ := fixtureRows(t, root, "membership", "join_seats"); len(joined) != 0 {
		t.Fatalf("the step wrote %d join seats", len(joined))
	}

	// The strict reopen and the live reader both accept the result.
	must(t, offline(root, false, func(m *storage.MigrationStore, format int) error { return m.StrictReopen(format, nil) }))
	store, err := storage.Open(root, Families(), storage.Options{})
	must(t, err)
	must(t, store.Close())
	refusal(t, namesSourceReader(root), contract.CodeMigrationRequired)

	upgraded := read(t, storePath)
	if rerun := migrateToCurrent(t, root); len(rerun.Steps) != 0 || rerun.Snapshot != nil || rerun.FromVersion != storage.CurrentFormat ||
		!bytes.Equal(read(t, storePath), upgraded) {
		t.Fatalf("rerun = %+v", rerun)
	}
}
