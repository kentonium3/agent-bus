package status

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const (
	statusMessageBody = "Example status vector message."
	statusBearer      = "example-private-bearer"
	statusRetryKey    = "example-private-retry-key"
	statusMessages    = "messaging/messages"
)

var hexDigest = regexp.MustCompile(`(?i)[a-f0-9]{64}`)

// statusSettingsDigest is the digest of the fixture's settings file.
var statusSettingsDigest = strings.Repeat("0a", 32)

func controllerFixture(t *testing.T) (*storage.Store, *Service) {
	t.Helper()
	return controllerFixtureWithExtraMessages(t, 0)
}

func controllerFixtureWithExtraMessages(t *testing.T, extraMessages int) (*storage.Store, *Service) {
	t.Helper()
	families := Families()
	for _, entry := range statusContractFamilies() {
		if entry.Owner == "status" || entry.Owner == "storage" {
			continue
		}
		kind := storage.Record
		if entry.Kind == "index" {
			kind = storage.Index
		}
		families = append(families, storage.Family{Name: entry.Name, Kind: kind,
			Shape: &contract.Shape{Kind: contract.ObjectKind, Open: true, Version: true}})
	}
	root := t.TempDir()
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: "https://192.0.2.1"}, families, nil)
	requireNoStatusError(t, err)
	t.Cleanup(func() { requireNoStatusError(t, store.Close()) })
	start := contract.FormatTime(testTime)
	oldest := testTime.Add(-301 * time.Second)
	service := New(store.Owner("status"), &statusClock{testTime}, Deps{
		Root: root, Server: ServerInfo{Version: "1.0.0", StartedAt: testTime, Ready: true},
		FileBytes:  func() (int64, error) { return 12345, nil },
		ReopenTime: func() time.Duration { return 9*time.Millisecond + time.Microsecond },
		Migrations: func(*storage.Tx) ([]storage.MigrationView, error) {
			return []storage.MigrationView{{Sequence: 1, FromVersion: 1, ToVersion: 2,
				GenerationBefore: 1, GenerationAfter: 2, StartedAt: start, Result: "failed"}}, nil
		},
		Sessions: func(*storage.Tx) (SessionCounts, error) { return SessionCounts{1, 2, 0, 3, 4, 5}, nil },
		Ended:    func(*storage.Tx) ([]string, error) { return nil, nil },
		Pending: func(_ *storage.Tx, before time.Time) ([]PendingGroup, error) {
			if want := testTime.Add(-300 * time.Second); !before.Equal(want) {
				t.Errorf("pending cutoff = %v, want %v", before, want)
			}
			return []PendingGroup{{testSession, "example", "worker", 2, oldest}}, nil
		},
		// A served controller always has its settings. Status shows them
		// from the first settings format on, and the schema then requires them.
		Settings: func(*storage.Tx) (Settings, error) {
			return Settings{File: SettingsFile{Path: "/srv/bus/admin-settings.json", SHA256: statusSettingsDigest, SchemaVersion: 1}}, nil
		},
	})
	requireNoStatusError(t, store.Update(func(tx *storage.Tx) error {
		tx.SetNow(testTime)
		tx.Change(storage.Change{By: "command", Name: "message.send"})
		messaging := store.Owner("messaging").In(tx)
		for i, id := range []string{"message-one", strings.Repeat("b", 64), "message-two"} {
			record := map[string]any{"id": id, "body": statusMessageBody, "hash": strings.Repeat("a", 64),
				"bearer": statusBearer, "root": root}
			if err := messaging.PutRecord("messages", []any{uint64(i + 1)}, record); err != nil {
				return err
			}
		}
		for i := range extraMessages {
			sequence := uint64(i + 4)
			record := map[string]any{"id": fmt.Sprintf("message-%d", sequence)}
			if err := messaging.PutRecord("messages", []any{sequence}, record); err != nil {
				return err
			}
		}
		if err := messaging.PutIndex("message_ids", []any{"message-one"}, uint64(1)); err != nil {
			return err
		}
		bucket := service.owned.In(tx)
		for name, count := range map[string]uint64{"requests.ok": 3, "carry.x": 1, "codes.ok": 1} {
			if err := addStoredCounter(bucket, name, count); err != nil {
				return err
			}
		}
		return seedReceipt(tx, "message.send", testSession, statusRetryKey, testTime)
	}))
	service.Count("requests.ok", 2)
	service.carry = &carryBatch{ID: "unapplied", Counts: map[string]uint64{"requests.ok": 4}}
	return store, service
}

func readControllerStatus(t *testing.T, store *storage.Store, service *Service, query StatusQuery) StatusData {
	t.Helper()
	var data StatusData
	requireNoStatusError(t, CounterView(store)(func(tx *storage.Tx) error {
		gen := tx.Generation()
		var err error
		data, err = service.Status(tx, testTime, query)
		if err == nil && (tx.Generation() != gen || data.Store.Generation != gen) {
			t.Error("status changed or misreported the transaction generation")
		}
		return err
	}))
	return data
}

func TestStatusCountersAcrossFlush(t *testing.T) {
	t.Run("R1-3 flush after read opens", func(t *testing.T) {
		store, service := controllerFixture(t)
		// The Sessions hook below writes while the status read is open.
		storagetest.ReserveWriteSpace(t, store, store.Owner("storage"), testTime)
		start := storeGeneration(t, store)
		sessions := service.deps.Sessions
		var reads []uint64
		service.deps.Sessions = func(tx *storage.Tx) (SessionCounts, error) {
			reads = append(reads, tx.Generation())
			if len(reads) == 1 {
				if err := store.Update(func(tx *storage.Tx) error { return writeWithCounters(service, tx) }); err != nil {
					return SessionCounts{}, err
				}
			}
			return sessions(tx)
		}
		data := readControllerStatus(t, store, service, StatusQuery{})
		if !reflect.DeepEqual(reads, []uint64{start, start + 1}) || data.Counters["requests.ok"] != 9 {
			t.Fatalf("read generations = %v, requests.ok = %d, want two snapshots and 9", reads, data.Counters["requests.ok"])
		}
	})
	t.Run("R1-3 commit before batch removal", func(t *testing.T) {
		store, service := controllerFixture(t)
		committed, release := make(chan struct{}), make(chan struct{})
		done := make(chan error, 1)
		go func() {
			done <- store.Update(func(tx *storage.Tx) error {
				tx.OnCommitted(func() {
					close(committed)
					<-release
				})
				return writeWithCounters(service, tx)
			})
		}()
		defer func() {
			close(release)
			requireNoStatusError(t, <-done)
		}()
		select {
		case <-committed:
		case err := <-done:
			done <- err
			t.Fatalf("write exited before commit hook: %v", err)
		}
		service.Count("requests.ok", 1)
		data := readControllerStatus(t, store, service, StatusQuery{})
		if got := data.Counters["requests.ok"]; got != 10 {
			t.Fatalf("requests.ok = %d, want 10", got)
		}
	})
}

func TestCounterViewRefusesAfterThreeOvertakes(t *testing.T) {
	store, service := controllerFixture(t)
	// The overtaking writes below run while CounterView holds a read transaction.
	storagetest.ReserveWriteSpace(t, store, store.Owner("storage"), testTime)
	attempts := 0
	err := CounterView(store)(func(tx *storage.Tx) error {
		attempts++
		if attempts > 3 {
			t.Fatal("status read retried after three overtakes")
		}
		service.Count("requests.ok", 1)
		requireNoStatusError(t, store.Update(func(write *storage.Tx) error {
			if err := service.FlushCounters(write); err != nil {
				return err
			}
			return seedWake(service, write, testSession, wakeReadiness, observationFixtureID(attempts), testTime)
		}))
		_, err := service.Status(tx, testTime, StatusQuery{})
		return err
	})
	var refusal *contract.Refusal
	if attempts != 3 || !errors.As(err, &refusal) || refusal.Code != contract.CodeBusy || refusal.RetryAfter != 1 {
		t.Fatalf("attempts = %d, error = %v, want busy with one-second retry after three attempts", attempts, err)
	}
}

func assertStatusPrivate(t *testing.T, raw []byte, root string) {
	t.Helper()
	for label, secret := range map[string]string{
		"root": root, "bearer": statusBearer, "retry key": statusRetryKey, "message body": statusMessageBody, "carry marker": "carry.x",
	} {
		if bytes.Contains(raw, []byte(secret)) {
			t.Errorf("status exposed the fixture %s", label)
		}
	}
	// The settings file's digest is shown by contract. Any other is a leak.
	if hexDigest.Match(bytes.ReplaceAll(raw, []byte(statusSettingsDigest), nil)) {
		t.Error("status exposed a 64-hex digest")
	}
}

func statusDataSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	const responseID = "urn:agent-bus:contract:op.controller.status.response:1"
	compiler := jsonschema.NewCompiler()
	for _, resource := range []struct{ path, id string }{
		{"slice-1-contracts/schemas/common.schema.json", "urn:agent-bus:contract:common:1"},
		{"slice-1-contracts/schemas/envelope.schema.json", "urn:agent-bus:contract:envelope:1"},
		{"slice-5-contracts/schemas/http/controller.status.response.schema.json", responseID},
	} {
		raw, err := os.ReadFile(filepath.Join("../../docs/design", resource.path))
		requireNoStatusError(t, err)
		doc, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		requireNoStatusError(t, err)
		requireNoStatusError(t, compiler.AddResource(resource.id, doc))
	}
	schema, err := compiler.Compile(responseID + "#/$defs/status_data")
	requireNoStatusError(t, err)
	return schema
}

func TestControllerStatus(t *testing.T) {
	store, service := controllerFixture(t)
	generation := storeGeneration(t, store)
	schema := statusDataSchema(t)
	validate := func(data StatusData) {
		t.Helper()
		raw, err := json.Marshal(data)
		requireNoStatusError(t, err)
		assertStatusPrivate(t, raw, service.deps.Root)
		value, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		requireNoStatusError(t, err)
		if schema.Validate(value) != nil {
			t.Error("status data did not match the response schema")
		}
	}

	data := readControllerStatus(t, store, service, StatusQuery{})
	validate(data)
	if data.Server != (StatusServer{"1.0.0", contract.FormatTime(testTime), true}) ||
		data.Sessions != (SessionCounts{1, 2, 0, 3, 4, 5}) ||
		data.Store != (StatusStore{storage.CurrentFormat, storage.CurrentFormat, generation, 12345, 9}) ||
		len(data.Migrations) != 1 || data.Migrations[0].Result != "failed" ||
		len(data.StalledPending) != 1 || data.StalledPending[0].Count != 2 ||
		data.StalledPending[0].Oldest != contract.FormatTime(testTime.Add(-301*time.Second)) {
		t.Error("incorrect server, store, migration, session or stalled-pending projection")
	}
	if want := map[string]uint64{"requests.ok": 9, "codes.ok": 1}; !reflect.DeepEqual(data.Counters, want) {
		t.Error("counter totals differ from stored plus pending and carry counts")
	}
	wantFamilies := statusContractFamilies()
	for i := range wantFamilies {
		family := &wantFamilies[i]
		family.Records = map[string]int{
			statusMessages: 3, "messaging/message_ids": 1, "status/counters": 3, "storage/meta": 1, "storage/retry_keys": 1,
		}[family.Name]
	}
	if !reflect.DeepEqual(wantFamilies, data.Families) || len(store.Registered()) != len(data.Families) {
		t.Error("families differ from the registered family and read contract")
	}
	for _, component := range data.Components {
		if component.State != BeatUnknown || component.At != nil || component.Code != nil {
			t.Error("unobserved component must have unknown state and null time and code")
		}
	}

	service.Beat(Beat{Component: ComponentAPI, At: testTime, OK: true, Code: "ok"})
	service.Beat(Beat{Component: ComponentSweeper, At: testTime, Code: "internal_error"})
	requireNoStatusError(t, store.Update(func(tx *storage.Tx) error {
		_, err := service.RetainRule(tx, replayReceipt, testTime)
		return err
	}))
	first := readControllerStatus(t, store, service, StatusQuery{Family: statusMessages, Limit: 1})
	validate(first)
	if first.Components[0].State != BeatFresh || first.Components[1].State != BeatFailing ||
		first.Components[0].At == nil || first.Components[1].Code == nil || first.Retention[1].LastRun == nil {
		t.Error("missing observed heartbeat or completed retention run")
	}
	if first.Records == nil || len(first.Records.Items) != 1 || first.Records.Items[0].ID != "message-one" ||
		first.Records.Next == nil || *first.Records.Next != "message-one" {
		t.Fatal("incorrect first page or continuation")
	}
	second := readControllerStatus(t, store, service, StatusQuery{Family: statusMessages, Limit: 1, After: *first.Records.Next})
	validate(second)
	if second.Records == nil || len(second.Records.Items) != 1 || second.Records.Items[0].ID != "message-two" || second.Records.Next != nil {
		t.Error("incorrect second page or terminal cursor")
	}
	counters := readControllerStatus(t, store, service, StatusQuery{Family: "status/counters", Limit: 100})
	validate(counters)
	if counters.Records == nil || len(counters.Records.Items) != 2 || counters.Records.Next != nil {
		t.Error("counter metadata includes internal carry rows or has an incorrect cursor")
	}
	if got := storeGeneration(t, store); got != generation {
		t.Errorf("status reads and empty retention run changed generation from %d to %d", generation, got)
	}
}

func TestControllerStatusDefaultLimit(t *testing.T) {
	store, service := controllerFixtureWithExtraMessages(t, 99)

	first := readControllerStatus(t, store, service, StatusQuery{Family: statusMessages})
	if first.Records == nil || len(first.Records.Items) != 100 ||
		first.Records.Next == nil || *first.Records.Next != "message-101" {
		t.Fatal("default page must contain 100 public records and a continuation")
	}
	second := readControllerStatus(t, store, service, StatusQuery{Family: statusMessages, After: *first.Records.Next})
	if second.Records == nil || len(second.Records.Items) != 1 ||
		second.Records.Items[0].ID != "message-102" || second.Records.Next != nil {
		t.Error("incorrect terminal page with default limit")
	}
}

func TestControllerStatusRefusals(t *testing.T) {
	store, service := controllerFixture(t)
	for _, tt := range []struct {
		query StatusQuery
		code  contract.Code
		data  any
	}{
		{StatusQuery{Family: "messaging/message_ids", Limit: 1}, contract.CodeRequestInvalid, map[string]any{"member": "family"}},
		{StatusQuery{Family: "storage/retry_keys", Limit: 1}, contract.CodeRequestInvalid, map[string]any{"member": "family"}},
		{StatusQuery{Family: "status/unknown", Limit: 1}, contract.CodeNotFound, nil},
		{StatusQuery{Family: "messaging/inbox"}, contract.CodeRequestInvalid, map[string]any{"member": "family"}},
		{StatusQuery{Family: "storage/retry_keys"}, contract.CodeRequestInvalid, map[string]any{"member": "family"}},
		{StatusQuery{Family: "status/unknown"}, contract.CodeNotFound, nil},
		{StatusQuery{Family: "messaging/message_ids", Limit: 101}, contract.CodeRequestInvalid, map[string]any{"member": "family"}},
		{StatusQuery{Family: "status/unknown", Limit: -1}, contract.CodeNotFound, nil},
		{StatusQuery{Family: statusMessages, Limit: -1}, contract.CodeRequestInvalid, nil},
		{StatusQuery{Family: statusMessages, Limit: 101}, contract.CodeRequestInvalid, nil},
		{StatusQuery{Family: statusMessages, Limit: 1, After: "missing"}, contract.CodeRequestInvalid, nil},
		{StatusQuery{After: "missing"}, contract.CodeRequestInvalid, nil},
		{StatusQuery{Limit: 1}, contract.CodeRequestInvalid, nil},
	} {
		err := store.View(func(tx *storage.Tx) error {
			_, err := service.Status(tx, testTime, tt.query)
			return err
		})
		var refusal *contract.Refusal
		if !errors.As(err, &refusal) || refusal.Code != tt.code || !reflect.DeepEqual(refusal.Data, tt.data) {
			t.Errorf("query %+v did not return the expected %s refusal", tt.query, tt.code)
		}
	}
}

func TestControllerStatusHostedBackend(t *testing.T) {
	store, service := controllerFixture(t)
	generation := storeGeneration(t, store)
	schema := statusDataSchema(t)
	var hat, origin string
	requireNoStatusError(t, store.View(func(tx *storage.Tx) error {
		meta, err := tx.Meta()
		hat, origin = meta.Hat, meta.BusOrigin
		return err
	}))
	for _, view := range []HostedBackend{
		{"off", "default", "ok"},
		{"on", "feature_record", "ok"},
		{"off", "feature_record", "ok"},
		{"unknown", "feature_record", "unsafe"},
		{"unknown", "feature_record", "unreadable"},
		{"unknown", "feature_record", "corrupt"},
	} {
		t.Run(view.Source+"-"+view.Setting+"-"+view.Health, func(t *testing.T) {
			var calls int
			service.deps.HostedStatus = func(gotHat, gotOrigin string) (string, string, string) {
				calls++
				if gotHat != hat || gotOrigin != origin {
					t.Fatal("hosted status read outside the controller tuple")
				}
				return view.Setting, view.Source, view.Health
			}
			data := readControllerStatus(t, store, service, StatusQuery{})
			raw, err := json.Marshal(data)
			requireNoStatusError(t, err)
			assertStatusPrivate(t, raw, service.deps.Root)
			value, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
			requireNoStatusError(t, err)
			requireNoStatusError(t, schema.Validate(value))
			got, present := value.(map[string]any)["hosted_backend"]
			if view.Source == "default" {
				if present {
					t.Fatal("never-configured setting must be omitted")
				}
			} else if !reflect.DeepEqual(got, map[string]any{"setting": view.Setting, "source": view.Source, "health": view.Health}) {
				t.Fatal("hosted status differs from the closed three-field projection")
			}
			if calls != 1 || storeGeneration(t, store) != generation {
				t.Fatal("status changed storage or repeated its hosted read")
			}
		})
	}
}

// Risk: status shows the file on disk, not the one the controller runs on, or
// drops an empty list the contract requires (FR-008). The members come from
// the loaded value through one read, every list is present even when empty,
// and a controller with no settings reader keeps today's shape.
func TestControllerStatusShowsTheLoadedSettings(t *testing.T) {
	store, service := controllerFixture(t)
	first := settingsFormat
	t.Cleanup(func() { settingsFormat = first })
	// The schema requires the members from the first settings format on. An
	// answer without them is therefore checked against the schema only while
	// the fixture's store is older than that; from then on only a store this
	// binary cannot serve omits them, and the gate alone is checked.
	encode := func(shown bool) map[string]any {
		t.Helper()
		data := readControllerStatus(t, store, service, StatusQuery{})
		raw, err := json.Marshal(data)
		requireNoStatusError(t, err)
		value, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		requireNoStatusError(t, err)
		if shown || storage.CurrentFormat < first {
			if err := statusDataSchema(t).Validate(value); err != nil {
				t.Errorf("status data did not match the response schema: %v", err)
			}
		}
		if _, present := value.(map[string]any)["admin_settings"]; present != shown {
			t.Fatalf("status shows the settings members: %t, want %t", present, shown)
		}
		return value.(map[string]any)
	}
	service.SetSettings(nil)
	encode(false) // No reader: today's shape.

	loaded := Settings{File: SettingsFile{Path: "/srv/bus/admin-settings.json", SHA256: strings.Repeat("0a", 32), SchemaVersion: 1}}
	service.SetSettings(func(*storage.Tx) (Settings, error) { return loaded, nil })
	settingsFormat = storage.CurrentFormat + 1
	encode(false) // A store from before the settings file shows none.
	settingsFormat = min(first, storage.CurrentFormat)
	got := encode(true)
	for _, list := range []string{"admin_settings_unmatched", "admin_settings_constrained", "combination_warnings", "short_lease", "default_limit_roles"} {
		if items, ok := got[list].([]any); !ok || len(items) != 0 {
			t.Errorf("%s = %v, want an empty list", list, got[list])
		}
	}

	loaded.Unmatched = []SettingsUnmatched{{"/projects/gone", "project"}}
	loaded.Constrained = []SettingsConstrained{{"alpha", "worker", []string{"cm-" + strings.Repeat("0", 26)}}}
	loaded.Combinations = []SettingsWarning{{Reason: "heartbeat_not_below_lease", Pointers: []string{"/defaults/heartbeat_seconds"}}}
	loaded.ShortLease = []SettingsWarning{{Project: "alpha", Reason: "hosted_tick", Seconds: 30}}
	loaded.DefaultLimit = []SettingsRole{{"alpha", "lead"}}
	got = encode(true)
	want := map[string]any{
		"admin_settings":             map[string]any{"path": "/srv/bus/admin-settings.json", "sha256": strings.Repeat("0a", 32), "schema_version": json.Number("1")},
		"admin_settings_unmatched":   []any{map[string]any{"pointer": "/projects/gone", "kind": "project"}},
		"admin_settings_constrained": []any{map[string]any{"project": "alpha", "role": "worker", "commitments": []any{"cm-" + strings.Repeat("0", 26)}}},
		"combination_warnings":       []any{map[string]any{"reason": "heartbeat_not_below_lease", "pointers": []any{"/defaults/heartbeat_seconds"}}},
		"short_lease":                []any{map[string]any{"project": "alpha", "reason": "hosted_tick", "seconds": json.Number("30")}},
		"default_limit_roles":        []any{map[string]any{"project": "alpha", "role": "lead"}},
	}
	for name, value := range want {
		if !reflect.DeepEqual(got[name], value) {
			t.Errorf("%s = %#v, want %#v", name, got[name], value)
		}
	}

	service.SetSettings(func(*storage.Tx) (Settings, error) { return Settings{}, errors.New("read failed") })
	err := CounterView(store)(func(tx *storage.Tx) error {
		_, err := service.Status(tx, testTime, StatusQuery{})
		return err
	})
	if err == nil {
		t.Error("status hid a failed settings read")
	}
}
