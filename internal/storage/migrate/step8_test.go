package migrate

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

// signalsNumber is the number of the store format that adds signals: the one number a
// renumbering changes here, with the step's file name and registration.
const signalsNumber = 8

// testdata/format7/store.db was written at commit b00198d5, the last build of
// the previous store format, by the product's own operations: the test that
// wrote it, and how to run it, is testdata/format7/generate.go.txt. The store
// holds an operator, a base and two session credentials, a pending question,
// an open work request with its pending delivery, and the not_begun alert the
// lead was sent for that request.
func previousFormatStore(t *testing.T) string {
	t.Helper()
	root := ownerOnlyRoot(t)
	must(t, platform.WriteAtomic(filepath.Join(root, "store.db"), read(t, "testdata/format7/store.db"), 0600))
	settingstest.Write(t, root, adminsettings.Default("example"))
	return root
}

// previousFormatReader stands in for the last binary of the previous format:
// the frozen registry of that format is the shape set it read.
func previousFormatReader(root string) error {
	return storage.WithMigrationStore(root, frozenFamilies[signalsNumber-1], false, func(m *storage.MigrationStore, _ int) error {
		return m.StrictReopen(signalsNumber-1, nil)
	})
}

// fixtureRows returns the rows of one family, decoded, in key order.
func fixtureRows(t *testing.T, root, owner, family string) (rows []map[string]any, keys [][]any) {
	t.Helper()
	db, err := stoppedstore.Open(root, stoppedstore.ReadOnly)
	must(t, err)
	defer func() { must(t, db.Close()) }()
	scanned, err := db.Scan(owner, family)
	must(t, err)
	for _, row := range scanned {
		var decoded map[string]any
		must(t, json.Unmarshal(row.Raw, &decoded))
		rows, keys = append(rows, decoded), append(keys, row.Key)
	}
	return rows, keys
}

func count(rows []map[string]any, member string, value any) (n int) {
	for _, row := range rows {
		if row[member] == value {
			n++
		}
	}
	return n
}

// Risk (FR-015, C-003, NFR-003): the step loses or rewrites a row of a store
// the previous format's last build wrote, leaves a store its own reader or the
// strict reopen refuses, takes no snapshot the old binary can go back to, or
// lets the old binary read the new format as corruption.
func TestSignalsFormatMigratesReopensAndRestores(t *testing.T) {
	root := previousFormatStore(t)
	storePath := filepath.Join(root, "store.db")
	before := storeRows(t, root)
	credentials, _ := fixtureRows(t, root, "identity", "credentials")
	deliveries, _ := fixtureRows(t, root, "messaging", "deliveries")
	obligations, _ := fixtureRows(t, root, "messaging", "obligations")
	messages, messageKeys := fixtureRows(t, root, "messaging", "messages")
	if count(credentials, "kind", "operator") != 1 || count(credentials, "kind", "base") != 1 || count(credentials, "kind", "session") != 2 ||
		count(deliveries, "consumption", "pending") != 3 || count(obligations, "state", "open") != 1 || count(messages, "kind", "alert") != 1 {
		t.Fatalf("the fixture lacks a credential kind, a pending delivery, an open work request or an alert")
	}
	must(t, previousFormatReader(root))

	result := migrateToCurrent(t, root)
	if result.FromVersion != signalsNumber-1 || result.ToVersion != storage.CurrentFormat || len(result.Steps) != storage.CurrentFormat-result.FromVersion ||
		result.Steps[0].Name != fmt.Sprintf("format-%d", signalsNumber) {
		t.Fatalf("migration = %+v", result)
	}
	if result.AdminSettings == nil || result.AdminSettings.Path != platform.ToContractPath(adminsettings.Path(root)) {
		t.Fatalf("the run does not report the settings file the store runs on: %+v", result.AdminSettings)
	}
	assertMigrationSnapshot(t, result, signalsNumber-1)
	assertFormat(t, root, storage.CurrentFormat)
	if after := storeRows(t, root); !reflect.DeepEqual(after, before) {
		t.Fatal("the step changed a row")
	}
	upgraded := read(t, storePath)
	if rerun := migrateToCurrent(t, root); len(rerun.Steps) != 0 || rerun.Snapshot != nil || !bytes.Equal(read(t, storePath), upgraded) {
		t.Fatalf("rerun = %+v", rerun)
	}
	refusal(t, previousFormatReader(root), contract.CodeMigrationRequired)

	// The live reader opens the store and writes the three things the format
	// adds: a producer credential, a signal alert and the first signal record.
	const at = "2026-01-01T00:00:00.000Z"
	alert := messages[len(messages)-1]
	sequence := messageKeys[len(messageKeys)-1][0].(uint64) + 1
	alert["id"], alert["sequence"] = "m-00000000000000000000000001", sequence
	alert["alert"] = map[string]any{"rule": "external_signal", "request": nil, "episode": 1, "signal": map[string]any{"type": "power", "level": "clear", "raised_at": at}}
	producer := credentials[0]
	producer["id"], producer["kind"], producer["subject"], producer["capabilities"] = "c-00000000000000000000000001", "producer", "ups", []string{"signal:power"}
	store, err := storage.Open(root, Families(), storage.Options{})
	must(t, err)
	must(t, store.Update(func(tx *storage.Tx) error {
		now, err := contract.ParseTime(at)
		must(t, err)
		tx.SetNow(now)
		tx.Change(storage.Change{By: "command", Name: "signal.emit"})
		must(t, store.Owner("identity").In(tx).PutRecord("credentials", []any{producer["id"]}, producer))
		must(t, store.Owner("messaging").In(tx).PutRecord("messages", []any{sequence}, alert))
		return store.Owner("manager").In(tx).PutRecord("signals", []any{"power"}, map[string]any{
			"id": "power", "type": "power", "episode": 1, "level": "clear", "reported": "clear", "observed_at": at, "raised_at": at,
			"deadline": nil, "sent_deadline": nil, "short_warning": false, "expires_at": nil, "settling": nil, "projects": []any{}})
	}))
	must(t, store.Close())
	must(t, offline(root, false, func(m *storage.MigrationStore, format int) error { return m.StrictReopen(format, nil) }))
	// An older binary reads the format first, so rows it cannot decode are
	// still a migration to run, never a corrupt store.
	refusal(t, previousFormatReader(root), contract.CodeMigrationRequired)

	// Before the first write of the new format, the snapshot is the old store.
	copySnapshot(t, *result.Snapshot, storePath)
	assertFormat(t, root, signalsNumber-1)
	must(t, previousFormatReader(root))
	if restored := storeRows(t, root); !reflect.DeepEqual(restored, before) {
		t.Fatal("the snapshot does not restore every row")
	}
}

// Risk: a row only the new format admits is already in the old store, so the
// step succeeds and leaves a rollback snapshot its own reader refuses; or a
// row no format admits is stamped into the new one.
func TestSignalsFormatRefusesACorruptRow(t *testing.T) {
	for _, tc := range []struct {
		name, bucket, family string
		edit                 func(raw []byte) []byte
		newFormat            bool
	}{
		{"a producer credential", "identity", "credentials", func(raw []byte) []byte {
			return bytes.Replace(raw, []byte(`"kind":"operator"`), []byte(`"kind":"producer"`), 1)
		}, true},
		{"a signal alert", "messaging", "messages", func(raw []byte) []byte {
			i := bytes.Index(raw, []byte(`"alert":{`))
			if i < 0 {
				return raw
			}
			j := i + bytes.IndexByte(raw[i:], '}') + 1
			return append(bytes.Clone(raw[:i]), append([]byte(`"alert":{"rule":"external_signal","request":null,"episode":1,"signal":{"type":"power","level":"clear","raised_at":"2026-01-01T00:00:00.000Z"}}`), raw[j:]...)...)
		}, true},
		{"an empty delivery", "messaging", "deliveries", func([]byte) []byte { return []byte(`{}`) }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := previousFormatStore(t)
			db, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
			must(t, err)
			rows, err := db.Scan(tc.bucket, tc.family)
			must(t, err)
			edited := 0
			for _, row := range rows {
				raw := tc.edit(row.Raw)
				if edited == 0 && !bytes.Equal(raw, row.Raw) {
					_, refused := contract.Decode(raw, frozenShape(t, signalsNumber, tc.bucket+"/"+tc.family))
					if (refused == nil) != tc.newFormat {
						t.Fatalf("the edited row in the new format: refusal = %v, want valid = %t", refused, tc.newFormat)
					}
					must(t, db.Put(tc.bucket, tc.family, row.Key, raw))
					edited++
				}
			}
			must(t, db.Close())
			if edited != 1 {
				t.Fatalf("edited %d rows, want 1", edited)
			}
			storePath := filepath.Join(root, "store.db")
			source := read(t, storePath)

			result, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
			got := refusal(t, err, contract.CodeRecordCorrupt)
			if want := map[string]any{"bucket": tc.bucket, "family": tc.family}; !reflect.DeepEqual(got.Data, want) {
				t.Fatalf("refusal data = %v, want %v", got.Data, want)
			}
			if result.ToVersion != signalsNumber-1 || len(result.Steps) != 0 || !bytes.Equal(read(t, storePath), source) {
				t.Fatalf("a corrupt row changed the store: %+v", result)
			}
			assertFormat(t, root, signalsNumber-1)
			journal(t, root, 0)
		})
	}
}

// Risk: with a later step registered, the settings step is no longer final, so
// migrate no longer validates its result: a row its format refuses would be
// stamped into that format. Migrate validates the whole source before this
// step, so the step is applied directly here.
func TestSettingsStepValidatesItsOwnTarget(t *testing.T) {
	root, _ := format6Store(t)
	db, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
	must(t, err)
	must(t, db.Put("messaging", "cursors", []any{"s-00000000000000000000000099"}, []byte("{}")))
	must(t, db.Close())

	err = offline(root, false, func(store *storage.MigrationStore, format int) error {
		manifest, path, err := snapshot(store, filepath.Join(root, "snapshots"), fileSettings(root), nil)
		must(t, err)
		must(t, store.OpenWritable(format, manifest.Generation))
		_, err = store.Apply(6, 7, path, applyFormat7, storage.MigrationStepOptions{})
		return err
	})
	var rollback *storage.MigrationRollbackError
	if !errors.As(err, &rollback) {
		t.Fatalf("the step committed a row its format refuses: %v", err)
	}
	if data, _ := refusal(t, err, contract.CodeRecordCorrupt).Data.(map[string]any); data["bucket"] != "messaging" || data["family"] != "cursors" {
		t.Fatalf("refusal data = %v, want messaging/cursors", data)
	}
	assertFormat(t, root, 6)
}

// Risk: the live reader, the strict reopen and the event schema disagree on a
// signal alert, so a message one of them accepts is refused by another: the
// store would hold an alert no client can validate, or refuse a valid one.
func TestSignalAlertShapeAgreement(t *testing.T) {
	compiler := jsonschema.NewCompiler()
	const alertID = "urn:agent-bus:contract:event.alert:1"
	for id, path := range map[string]string{alertID: "events/alert.schema.json", "urn:agent-bus:contract:common:1": "common.schema.json"} {
		file, err := os.Open(filepath.Join("..", "..", "..", "docs", "design", "slice-1-contracts", "schemas", path))
		must(t, err)
		doc, err := jsonschema.UnmarshalJSON(file)
		must(t, errors.Join(err, file.Close()))
		must(t, compiler.AddResource(id, doc))
	}
	schema, err := compiler.Compile(alertID)
	must(t, err)
	shapes := map[string]*contract.Shape{
		"frozen": memberShape(frozenShape(t, signalsNumber, "messaging/messages"), "alert"),
		"live":   memberShape(familyShape(Families(), "messaging/messages"), "alert"),
	}
	const at, later = `"2000-01-01T00:00:00.000Z"`, `"2000-01-01T00:10:00.000Z"`
	const signal = `{"rule":"external_signal","request":null,"episode":1,"signal":{"type":"power","raised_at":` + at + `,"level":`
	const clear = `"signal":{"type":"power","raised_at":` + at + `,"level":"clear"}`
	for _, tc := range []struct {
		name, raw string
		valid     bool
	}{
		{"urgent", signal + `"urgent","deadline":` + later + `,"expires_at":` + later + `}}`, true},
		{"urgent to a lead in its lead step", signal + `"urgent","deadline":` + later + `,"expires_at":` + later + `,"acknowledge_by":` + at + `}}`, true},
		{"urgent without a deadline", signal + `"urgent","expires_at":` + later + `}}`, false},
		{"urgent without an expiry", signal + `"urgent","deadline":` + later + `}}`, false},
		{"notice", signal + `"notice","expires_at":` + later + `}}`, true},
		{"notice with a deadline", signal + `"notice","deadline":` + later + `,"expires_at":` + later + `}}`, false},
		{"notice with a lead step", signal + `"notice","expires_at":` + later + `,"acknowledge_by":` + at + `}}`, false},
		{"notice without an expiry", signal + `"notice"}}`, false},
		{"clear", signal + `"clear"}}`, true},
		{"clear with an expiry", signal + `"clear","expires_at":` + later + `}}`, false},
		{"unknown", signal + `"unknown"}}`, true},
		{"unknown with a deadline", signal + `"unknown","deadline":` + later + `}}`, false},
		{"unknown with a lead step", signal + `"unknown","acknowledge_by":` + later + `}}`, false},
		{"another level", signal + `"warning"}}`, false},
		{"another type", `{"rule":"external_signal","request":null,"episode":1,"signal":{"type":"network","raised_at":` + at + `,"level":"clear"}}`, false},
		{"no raised_at", `{"rule":"external_signal","request":null,"episode":1,"signal":{"type":"power","level":"clear"}}`, false},
		{"free text", signal + `"clear","text":"Example"}}`, false},
		{"no signal", `{"rule":"external_signal","request":null,"episode":1}`, false},
		{"no episode", `{"rule":"external_signal","request":null,` + clear + `}`, false},
		{"episode zero", `{"rule":"external_signal","request":null,"episode":0,` + clear + `}`, false},
		{"a request", `{"rule":"external_signal","request":"` + requestID + `","episode":1,` + clear + `}`, false},
		{"a delivery", signal + `"clear"},"delivery":"` + deliveryID + `"}`, false},
		{"a project", signal + `"clear"},"project":"example"}`, false},
		{"a commitment", signal + `"clear"},"commitment":"cm-00000000000000000000000001"}`, false},
		{"a cause", signal + `"clear"},"cause":"no_progress"}`, false},
		{"a session", signal + `"clear"},"session":"` + assignee + `"}`, false},
		{"signal on lead_absent", `{"rule":"lead_absent","request":null,"episode":1,"project":"example",` + clear + `}`, false},
		{"signal on not_begun", `{"rule":"not_begun","request":"` + requestID + `","episode":1,"delivery":"` + deliveryID + `",` + clear + `}`, false},
		{"signal on session_away", `{"rule":"session_away","request":null,"episode":1,"session":"` + assignee + `","away":{"project":"example","role":"worker","seat":null,"since":` + at + `,"held_until":` + later + `},` + clear + `}`, false},
		{"lead_absent", `{"rule":"lead_absent","request":null,"episode":1,"project":"example"}`, true},
		{"not_begun", `{"rule":"not_begun","request":"` + requestID + `","episode":1,"delivery":"` + deliveryID + `"}`, true},
	} {
		value, err := jsonschema.UnmarshalJSON(strings.NewReader(tc.raw))
		must(t, err)
		if err := schema.Validate(value); (err == nil) != tc.valid {
			t.Errorf("%s, event schema: error = %v, want valid = %t", tc.name, err, tc.valid)
		}
		for name, shape := range shapes {
			if _, refused := contract.Decode([]byte(tc.raw), shape); (refused == nil) != tc.valid {
				t.Errorf("%s, %s shape: refusal = %v, want valid = %t", tc.name, name, refused, tc.valid)
			}
		}
		// The previous format has no signal alert at all.
		if _, refused := contract.Decode([]byte(tc.raw), memberShape(frozenShape(t, signalsNumber-1, "messaging/messages"), "alert")); refused == nil && strings.Contains(tc.raw, `"signal"`) {
			t.Errorf("%s: the previous format accepts a signal", tc.name)
		}
	}
}

// Risk: the strict reopen and the live reader disagree on the producer
// credential, or the previous format's frozen shape gains it, so that format's
// rollback snapshot could hold a row its own binary refuses.
func TestProducerCredentialShapeAgreement(t *testing.T) {
	const fields = `"subject":"ups","hash":"0000000000000000000000000000000000000000000000000000000000000000","capabilities":["signal:power"],` +
		`"audience":{"origin":"https://bus.example.test","hat":"example"},"issued_at":"2000-01-01T00:00:00.000Z","expires_at":null,"revoked_at":null,"epoch":1,"kind":`
	const name = "identity/credentials"
	for kind, valid := range map[string]bool{"producer": true, "operator": true, "signal": false} {
		raw := exampleRecord(fields + `"` + kind + `"`)
		for reader, shape := range map[string]*contract.Shape{"live": familyShape(Families(), name), "frozen": frozenShape(t, signalsNumber, name)} {
			if _, refused := contract.Decode(raw, shape); (refused == nil) != valid {
				t.Errorf("kind %s, %s shape: refusal = %v, want valid = %t", kind, reader, refused, valid)
			}
		}
		if _, refused := contract.Decode(raw, frozenShape(t, signalsNumber-1, name)); (refused == nil) != (kind == "operator") {
			t.Errorf("kind %s, previous format: refusal = %v", kind, refused)
		}
	}
}
