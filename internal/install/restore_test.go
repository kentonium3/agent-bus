package install

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/api"
	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/governance"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/manager"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/messaging"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/status"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/keylayout"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
	"go.etcd.io/bbolt"
)

func maintenanceOK(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func maintenanceRoot(t *testing.T, families []storage.Family, hat, origin string) string {
	t.Helper()
	return maintenanceRootIn(t, t.TempDir(), families, hat, origin)
}

// shortMaintenanceRoot is a root whose path is short on every runner, for a
// test that expects a command naming the root twice in the next step: the
// test directory of macOS is long enough to move such a command into the
// data (adminsettings.WithCommand).
func shortMaintenanceRoot(t *testing.T, families []storage.Family, hat, origin string) string {
	t.Helper()
	base := os.TempDir()
	if runtime.GOOS != "windows" {
		base = "/tmp"
	}
	parent, err := os.MkdirTemp(base, "ab-")
	maintenanceOK(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(parent) })
	return maintenanceRootIn(t, parent, families, hat, origin)
}

func maintenanceRootIn(t *testing.T, parent string, families []storage.Family, hat, origin string) string {
	t.Helper()
	parent, err := filepath.EvalSymlinks(parent)
	maintenanceOK(t, err)
	root := filepath.Join(parent, "controller")
	opts := controllerOptions(root)
	opts["hat"], opts["origin"] = hat, origin
	_, err = ControllerConfigureWithHosted(families, nil, CheckHostedTarget)(t.Context(), opts, nil)
	maintenanceOK(t, err)
	return root
}

type restoreFixture struct {
	root, dir, name string
	manifest        migrate.Manifest
}

func takeRestoreFixture(t *testing.T, root, source string) restoreFixture {
	t.Helper()
	dir := filepath.Join(root, "snapshots")
	manifest, err := migrate.Snapshot(source, dir)
	maintenanceOK(t, err)
	name, _ := migrate.SnapshotFiles(manifest)
	return restoreFixture{root, dir, name, manifest}
}

func newRestoreFixture(t *testing.T) restoreFixture {
	t.Helper()
	root := maintenanceRoot(t, migrate.Families(), "example-hat", testOrigin)
	return takeRestoreFixture(t, root, root)
}

func (f restoreFixture) live() string { return filepath.Join(f.root, maintenanceDB) }
func (f restoreFixture) db() string   { return filepath.Join(f.dir, f.name) }

func (f restoreFixture) opts(confirm string) map[string]string {
	return map[string]string{"root": f.root, "snapshot": f.name, "confirm": confirm}
}

func (f restoreFixture) edited(t *testing.T, edit func(*migrate.Manifest)) restoreFixture {
	t.Helper()
	original := f.db()
	edit(&f.manifest)
	f.name, _ = migrate.SnapshotFiles(f.manifest)
	if original != f.db() {
		maintenanceOK(t, os.Rename(original, f.db()))
		maintenanceOK(t, os.Remove(original+".manifest.json"))
	}
	raw, err := json.Marshal(f.manifest)
	maintenanceOK(t, err)
	maintenanceOK(t, platform.WriteAtomic(f.db()+".manifest.json", raw, 0600))
	return f
}

func fileSHA(raw []byte) string { return fmt.Sprintf("%x", sha256.Sum256(raw)) }

// expectedConfirmation is the digest a restore of f asks for while the live
// store holds live (nil: no store) and the settings file is as it is now.
func expectedConfirmation(f restoreFixture, live []byte) string {
	members := [4]*string{&f.manifest.SHA256}
	if f.manifest.AdminSettings.SHA256 != "" {
		members[1] = &f.manifest.AdminSettings.SHA256
	}
	if live != nil {
		digest := fileSHA(live)
		members[2] = &digest
	}
	if settings, err := os.ReadFile(adminsettings.Path(f.root)); err == nil {
		digest := fileSHA(settings)
		members[3] = &digest
	}
	raw, _ := json.Marshal(members)
	return fileSHA(raw)
}

// restoreLeftovers lists the record, the stages and the temporary files that
// a restore or a compaction leaves in root.
func restoreLeftovers(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(root)
	maintenanceOK(t, err)
	var found []string
	for _, entry := range entries {
		if name := entry.Name(); name == restoreRecordFile || strings.HasPrefix(name, restoreStagePrefix) ||
			name == maintenanceDB+".next" || strings.HasPrefix(name, ".agent-bus-") {
			found = append(found, name)
		}
	}
	return found
}

func requireNoMaintenanceTemps(t *testing.T, root string) {
	t.Helper()
	if found := restoreLeftovers(t, root); len(found) != 0 {
		t.Errorf("a record, stage or temporary file is left in the root: %v", found)
	}
}

func directoryBytes(t *testing.T, dir string) map[string][]byte {
	t.Helper()
	entries, err := os.ReadDir(dir)
	maintenanceOK(t, err)
	files := make(map[string][]byte, len(entries))
	for _, entry := range entries {
		files[entry.Name()] = snapshot(t, filepath.Join(dir, entry.Name())).data
	}
	return files
}

func TestRestoreRefusals(t *testing.T) {
	unchanged := func(_ *testing.T, f restoreFixture) restoreFixture { return f }
	named := func(name string) func(*testing.T, restoreFixture) restoreFixture {
		return func(_ *testing.T, f restoreFixture) restoreFixture {
			f.name = name
			return f
		}
	}
	edit := func(edit func(*migrate.Manifest)) func(*testing.T, restoreFixture) restoreFixture {
		return func(t *testing.T, f restoreFixture) restoreFixture { return f.edited(t, edit) }
	}
	mode := func(dir bool) func(*testing.T, restoreFixture) restoreFixture {
		return func(t *testing.T, f restoreFixture) restoreFixture {
			if runtime.GOOS == "windows" {
				t.Skip("POSIX mode assertion")
			}
			if dir {
				maintenanceOK(t, os.Chmod(f.dir, 0755))
			} else {
				maintenanceOK(t, os.Chmod(f.db(), 0644))
			}
			return f
		}
	}
	foreign := func(member string, mask bool) func(*testing.T, restoreFixture) restoreFixture {
		return func(t *testing.T, f restoreFixture) restoreFixture {
			hat, origin := f.manifest.Hat, f.manifest.Origin
			if member == "hat" {
				hat = "other-example"
			} else {
				origin = "https://other.example.test"
			}
			source := maintenanceRoot(t, migrate.Families(), hat, origin)
			other := takeRestoreFixture(t, f.root, source)
			if mask {
				other = other.edited(t, func(m *migrate.Manifest) {
					m.Hat, m.Origin = f.manifest.Hat, f.manifest.Origin
				})
			}
			return other
		}
	}
	role := func(role string) any { return map[string]string{"role": role} }
	member := func(member string) any { return map[string]string{"member": member} }
	mismatch := func(member string) any { return map[string]string{"role": "snapshot", "member": member} }
	cases := []struct {
		name    string
		mutate  func(*testing.T, restoreFixture) restoreFixture
		code    contract.Code
		data    any
		confirm string
	}{
		{"busy", func(t *testing.T, f restoreFixture) restoreFixture {
			unlock, err := storage.LockRoot(f.root)
			maintenanceOK(t, err)
			t.Cleanup(func() { maintenanceOK(t, unlock()) })
			return f
		}, contract.CodeBusy, nil, ""},
		{"parent", named("../example-missing"), contract.CodeNotFound, nil, ""},
		{"separator", named("snapshots/example-missing"), contract.CodeNotFound, nil, ""},
		{"backslash", named(`snapshots\example-missing`), contract.CodeNotFound, nil, ""},
		{"empty", named(""), contract.CodeNotFound, nil, ""},
		{"unknown", named("example-missing.db"), contract.CodeNotFound, nil, ""},
		{"directory mode", mode(true), contract.CodeUnsafeLocation, role("snapshot"), ""},
		{"file mode", mode(false), contract.CodeUnsafeLocation, role("snapshot"), ""},
		{"missing manifest", func(t *testing.T, f restoreFixture) restoreFixture {
			maintenanceOK(t, os.Remove(f.db()+".manifest.json"))
			return f
		}, contract.CodeRecordCorrupt, role("snapshot_manifest"), ""},
		{"unknown manifest member", func(t *testing.T, f restoreFixture) restoreFixture {
			path := f.db() + ".manifest.json"
			raw := bytes.TrimSpace(snapshot(t, path).data)
			raw = append(raw[:len(raw)-1], []byte(`,"extra":true}`)...)
			maintenanceOK(t, platform.WriteAtomic(path, raw, 0600))
			return f
		}, contract.CodeRecordCorrupt, role("snapshot_manifest"), ""},
		{"bad hash", func(t *testing.T, f restoreFixture) restoreFixture {
			raw := snapshot(t, f.db()).data
			raw[len(raw)-1] ^= 1
			maintenanceOK(t, platform.WriteAtomic(f.db(), raw, 0600))
			return f
		}, contract.CodeRecordCorrupt, mismatch("sha256"), ""},
		{"generation", edit(func(m *migrate.Manifest) { m.Generation++ }), contract.CodeRecordCorrupt, mismatch("generation"), ""},
		{"sequence", edit(func(m *migrate.Manifest) { m.LastSequence++ }), contract.CodeRecordCorrupt, mismatch("last_sequence"), ""},
		// A manifest below the settings format is valid only without the settings member.
		// An older format is restored through the migration, so a manifest
		// that claims one for a current store is a mismatch, found on the copy.
		{"older format", edit(func(m *migrate.Manifest) {
			if m.FormatVersion--; m.FormatVersion < migrate.SettingsFormat {
				m.AdminSettings = migrate.SettingsMember{}
			}
		}), contract.CodeRecordCorrupt, mismatch("format_version"), ""},
		// Risk: a restore publishes a store with settings other than the ones
		// it ran with. The settings member is verified with the database.
		{"missing settings", func(t *testing.T, f restoreFixture) restoreFixture {
			maintenanceOK(t, os.Remove(filepath.Join(f.dir, migrate.SettingsFile(f.manifest))))
			return f
		}, contract.CodeRecordCorrupt, mismatch("sha256"), ""},
		{"changed settings", func(t *testing.T, f restoreFixture) restoreFixture {
			path := filepath.Join(f.dir, migrate.SettingsFile(f.manifest))
			maintenanceOK(t, platform.WriteAtomic(path, bytes.ToUpper(snapshot(t, path).data), 0600))
			return f
		}, contract.CodeRecordCorrupt, mismatch("sha256"), ""},
		{"newer format", edit(func(m *migrate.Manifest) { m.FormatVersion++ }), contract.CodeMigrationRequired, map[string]any{"from_version": storage.CurrentFormat + 1}, ""},
		{"manifest hat", foreign("hat", false), contract.CodeStateConflict, member("hat"), ""},
		{"manifest origin", foreign("origin", false), contract.CodeStateConflict, member("origin"), ""},
		{"decoded hat", foreign("hat", true), contract.CodeRecordCorrupt, mismatch("hat"), ""},
		{"decoded origin", foreign("origin", true), contract.CodeRecordCorrupt, mismatch("origin"), ""},
		{"missing confirmation", unchanged, contract.CodeConfirmationRequired, nil, ""},
		{"wrong confirmation", unchanged, contract.CodeConfirmationRequired, nil, "incorrect"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := tc.mutate(t, newRestoreFixture(t))
			before := snapshot(t, f.live())
			snapshots := directoryBytes(t, f.dir)
			info, err := os.Stat(f.live())
			maintenanceOK(t, err)
			reset := func(*storage.Store, ResetInput) (ResetResult, error) {
				t.Error("reset ran on refused input")
				return ResetResult{}, errors.New("unexpected reset")
			}
			_, err = ControllerRestore(migrate.Families(), reset)(t.Context(), f.opts(tc.confirm), nil)
			data := tc.data
			if tc.code == contract.CodeConfirmationRequired {
				data = map[string]string{"expected_digest": expectedConfirmation(f, before.data)}
			}
			requireRefusal(t, err, tc.code, data)
			var r *contract.Refusal
			if !errors.As(err, &r) {
				t.Fatal("missing typed refusal")
			}
			if tc.code == contract.CodeBusy && r.RetryAfter != 1 {
				t.Fatal("busy must carry a one-second retry")
			}
			if tc.code == contract.CodeNotFound && f.name != "" && bytes.Contains(contract.RefusalEnvelope("controller.restore", r), []byte(f.name)) {
				t.Fatal("refusal echoed the snapshot name")
			}
			requireUnchanged(t, f.live(), before)
			after, err := os.Stat(f.live())
			maintenanceOK(t, err)
			if after.Size() != info.Size() || after.Mode() != info.Mode() {
				t.Fatal("refusal changed store size or mode")
			}
			if !reflect.DeepEqual(snapshots, directoryBytes(t, f.dir)) {
				t.Fatal("refusal modified snapshot files")
			}
			requireNoMaintenanceTemps(t, f.root)
		})
	}
}

func resetFixtureOperator(st *storage.Store, input ResetInput) (ResetResult, error) {
	bearer, err := contract.NewID('c')
	if err != nil {
		return ResetResult{}, err
	}
	r := ResetResult{Credentials: 1, RegistrationKeys: 2, Sessions: 3, StalledWork: 4, Alerts: 5, OperatorSecret: bearer}
	err = st.Update(func(tx *storage.Tx) error {
		tx.SetNow(input.Clock.Now())
		tx.Change(storage.Change{By: "command", Name: "controller.restore"})
		r.OperatorID, err = writeOperator(st, tx, bearer, input.Origin)
		return err
	})
	return r, err
}

func TestRestorePublication(t *testing.T) {
	f := newRestoreFixture(t)
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	attempts := filepath.Join(state, "agent-bus", "attempts")
	maintenanceOK(t, platform.CreateOwnerOnlyDir(filepath.Dir(attempts)))
	maintenanceOK(t, platform.CreateOwnerOnlyDir(attempts))
	record := func(ref, op, origin string) string {
		return fmt.Sprintf(`{"attempt":%q,"operation":%q,"scope":{"origin":%q}}`, ref, op, origin)
	}
	files := map[string]string{
		"issuance.json": record("issuance", "identity.issue", f.manifest.Origin),
		// Risk: a producer issuance replayed after the restore mints a credential the restore never ended.
		"producer.json": record("producer", "signal.issue", f.manifest.Origin),
		"workone.json":  record("workone", "work.begin", f.manifest.Origin),
		"foreign.json":  record("foreign", "identity.issue", "https://other.example.test"),
		"invalid.json":  `{"attempt":"invalid","operation":"identity.issue"`,
		"mismatch.json": record("workone", "identity.issue", f.manifest.Origin),
	}
	for name, raw := range files {
		maintenanceOK(t, platform.WriteAtomic(filepath.Join(attempts, name), []byte(raw), 0600))
	}
	if runtime.GOOS != "windows" {
		files["readable.json"] = record("readable", "identity.issue", f.manifest.Origin)
		path := filepath.Join(attempts, "readable.json")
		maintenanceOK(t, os.WriteFile(path, []byte(files["readable.json"]), 0644))
		maintenanceOK(t, os.Chmod(path, 0644))
		maintenanceOK(t, os.Symlink("workone.json", filepath.Join(attempts, "symlink.json")))
	}
	old := snapshot(t, f.live())
	priorBearer := snapshot(t, filepath.Join(f.root, operatorBearer)).data
	var restored ResetResult
	reset := func(st *storage.Store, input ResetInput) (ResetResult, error) {
		if input.Hat != f.manifest.Hat || input.Origin != f.manifest.Origin || input.Clock == nil {
			t.Fatal("reset input does not match endpoint")
		}
		wait := make(chan error, 1)
		go func() {
			other, err := storage.Open(f.root, migrate.Families(), storage.Options{})
			if other != nil {
				other.Close()
			}
			wait <- err
		}()
		if err := <-wait; !errors.Is(err, storage.ErrServerRunning) {
			t.Fatal("opener acquired the lock during reset")
		}
		var err error
		restored, err = resetFixtureOperator(st, input)
		return restored, err
	}
	handler := ControllerRestore(migrate.Families(), reset)
	// Replace the source after copying. Only the pinned copy may be activated.
	restoreCheckpoint = func(step int) error {
		if step == 1 {
			return platform.WriteAtomic(f.db(), []byte("different source"), 0600)
		}
		return nil
	}
	t.Cleanup(func() { restoreCheckpoint = func(int) error { return nil } })
	result, err := handler(t.Context(), f.opts(expectedConfirmation(f, old.data)), nil)
	maintenanceOK(t, err)
	data := result.Data.(map[string]any)
	for key, want := range map[string]any{
		"root": platform.ToContractPath(f.root), "snapshot": f.name, "operator_bearer_file": operatorBearer,
		"credentials_revoked": 1, "registration_keys_revoked": 2, "sessions_retired": 3, "work_stalled": 4, "alerts": 5,
	} {
		if data[key] != want {
			t.Errorf("unexpected restore data member %s", key)
		}
	}
	if result.Code != contract.CodeOK || len(data) != 9 || bytes.Contains(contract.Envelope("controller.restore", result), []byte(restored.OperatorSecret)) {
		t.Fatal("restore returned an invalid result or disclosed the bearer")
	}
	backup := filepath.Join(f.root, data["backup"].(string))
	requireOwners(t, backup)
	if !bytes.Equal(snapshot(t, backup).data, old.data) {
		t.Fatal("backup does not match original database")
	}
	bearerPath := filepath.Join(f.root, operatorBearer)
	requireOwners(t, bearerPath)
	published := snapshot(t, bearerPath).data
	if bytes.Equal(published, priorBearer) || string(published) != restored.OperatorSecret+"\n" {
		t.Fatal("new bearer was not published")
	}
	requireNoMaintenanceTemps(t, f.root)
	for _, name := range []string{"issuance.json", "producer.json"} {
		if _, err := os.Lstat(filepath.Join(attempts, name)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("restored bus's issuance attempt remains: %s", name)
		}
		delete(files, name)
	}
	for name, want := range files {
		raw, err := os.ReadFile(filepath.Join(attempts, name))
		maintenanceOK(t, err)
		if string(raw) != want {
			t.Errorf("unrelated or unreadable attempt changed: %s", name)
		}
	}
	if runtime.GOOS != "windows" {
		target, err := os.Readlink(filepath.Join(attempts, "symlink.json"))
		maintenanceOK(t, err)
		if target != "workone.json" {
			t.Fatal("attempt symlink changed")
		}
	}

	// The published operator record is the durable marker. Use the real issuer
	// and identity.issue handler with the bearer as read from the published file.
	store, err := storage.Open(f.root, migrate.Families(), storage.Options{Clock: platform.SystemClock{}})
	maintenanceOK(t, err)
	defer func() { maintenanceOK(t, store.Close()) }()
	service := identity.New(store.Owner("identity"), platform.SystemClock{}, identity.Deps{})
	maintenanceOK(t, store.Update(func(tx *storage.Tx) error {
		principal, err := service.Issuer().Lookup(tx, op.Operator, strings.TrimSpace(string(published)))
		if err != nil {
			return err
		}
		if principal.Kind != op.Operator || principal.CredentialID != restored.OperatorID {
			t.Fatal("published bearer did not authenticate as the candidate operator")
		}
		return issueFixtureKey(tx, service, principal)
	}))
}

func issueFixtureKey(tx *storage.Tx, service *identity.Service, principal op.Principal) error {
	key, err := contract.NewID('r')
	if err != nil {
		return err
	}
	tx.Change(storage.Change{By: "command", Name: "identity.issue"})
	body := fmt.Appendf(nil, `{"schema_version":1,"bearer_sha256":"%s","max_registrations":1,"expires_in_seconds":60}`, fileSHA([]byte(key)))
	index := slices.IndexFunc(service.Ops(), func(o op.Op) bool { return o.Name == "identity.issue" })
	result, err := service.Ops()[index].Handle(&op.Call{Tx: tx, Now: tx.Now(), Principal: principal, Body: body})
	if err == nil && result.Code != contract.CodeOK {
		return errors.New("registration key was not issued")
	}
	if err != nil {
		return err
	}
	_, err = service.Issuer().Lookup(tx, op.Registration, key)
	return err
}

func TestRestoreCorruptLiveDatabase(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	f := newRestoreFixture(t)
	corrupt := []byte("corrupt database")
	maintenanceOK(t, platform.WriteAtomic(f.live(), corrupt, 0600))
	handler := ControllerRestore(migrate.Families(), func(st *storage.Store, input ResetInput) (ResetResult, error) {
		if input.Previous != nil || input.LiveEpoch != 0 {
			t.Fatal("reset received the unreadable live database")
		}
		return api.Reset(st, input)
	})
	confirm := expectedConfirmation(f, corrupt)
	_, err := handler(t.Context(), f.opts(""), nil)
	requireRefusal(t, err, contract.CodeConfirmationRequired, map[string]string{"expected_digest": confirm})

	result, err := handler(t.Context(), f.opts(confirm), nil)
	maintenanceOK(t, err)
	if result.Code != contract.CodeOK {
		t.Fatalf("restore result = %s", result.Code)
	}
	data := result.Data.(map[string]any)
	if data["identity_epoch_fallback"] != true {
		t.Fatal("restore did not report using the snapshot epoch")
	}
	backup := data["backup"].(string)
	if !strings.HasPrefix(backup, maintenanceDB+".replaced-0-") ||
		!bytes.Equal(snapshot(t, filepath.Join(f.root, backup)).data, corrupt) {
		t.Fatal("backup does not preserve the corrupt live bytes at generation zero")
	}
	assertOperatorEpoch(t, f.root, 2)
	requireNoMaintenanceTemps(t, f.root)
}

func assertOperatorEpoch(t *testing.T, root string, want uint64) string {
	t.Helper()
	bearer := strings.TrimSpace(string(snapshot(t, filepath.Join(root, operatorBearer)).data))
	st, err := storage.Open(root, migrate.Families(), storage.Options{ReadOnly: true})
	maintenanceOK(t, err)
	defer func() { maintenanceOK(t, st.Close()) }()
	owner := st.Owner("identity")
	service := identity.New(owner, nil, identity.Deps{})
	var id string
	maintenanceOK(t, st.View(func(tx *storage.Tx) error {
		epoch, err := tx.IdentityEpoch()
		if err != nil || epoch != want {
			t.Fatalf("store epoch = %d, want %d: %v", epoch, want, err)
		}
		id, err = service.OperatorID(tx)
		if err != nil {
			return err
		}
		principal, err := service.Issuer().Lookup(tx, op.Operator, bearer)
		if err != nil || principal.Kind != op.Operator || principal.CredentialID != id {
			t.Fatal("published bearer did not authenticate as the current operator")
		}
		raw, found, err := owner.In(tx).Get("credentials", []any{id})
		if err != nil || !found {
			t.Fatalf("current operator record missing: %v", err)
		}
		var record struct{ Epoch uint64 }
		if err := json.Unmarshal(raw, &record); err != nil || record.Epoch != want {
			t.Fatalf("operator epoch = %d, want %d: %v", record.Epoch, want, err)
		}
		return nil
	}))
	return id
}

func TestRestoreIdentityEpoch(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	f := newRestoreFixture(t)
	families := migrate.Families()
	oldID := assertOperatorEpoch(t, f.root, 1)
	oldBearer := strings.TrimSpace(string(snapshot(t, filepath.Join(f.root, operatorBearer)).data))
	oldHash := fileSHA([]byte(oldBearer))
	configure := ControllerConfigureWithHosted(families, nil, CheckHostedTarget)
	assertRepeatConfigure := func(wantID string) {
		t.Helper()
		before := snapshot(t, f.live()).data
		result, err := configure(t.Context(), controllerOptions(f.root), nil)
		maintenanceOK(t, err)
		if result.Code != contract.CodeUnchanged || result.Data.(map[string]string)["operator_id"] != wantID ||
			!bytes.Equal(snapshot(t, f.live()).data, before) {
			t.Fatal("repeat configure changed the store or returned the wrong operator")
		}
	}
	assertRepeatConfigure(oldID)
	handler := ControllerRestore(families, api.Reset)
	restoreLive := func() {
		t.Helper()
		confirm := expectedConfirmation(f, snapshot(t, f.live()).data)
		result, err := handler(t.Context(), f.opts(confirm), nil)
		maintenanceOK(t, err)
		if result.Code != contract.CodeOK || result.Data.(map[string]any)["identity_epoch_fallback"] != nil {
			t.Fatal("restore did not use readable live metadata")
		}
	}
	restoreLive()
	firstID := assertOperatorEpoch(t, f.root, 2)
	firstBearer := strings.TrimSpace(string(snapshot(t, filepath.Join(f.root, operatorBearer)).data))

	// Clear only the revocation on the restored old credential, leaving its index intact.
	st, err := storage.Open(f.root, families, storage.Options{Clock: platform.SystemClock{}})
	maintenanceOK(t, err)
	owner := st.Owner("identity")
	service := identity.New(owner, nil, identity.Deps{})
	maintenanceOK(t, st.Update(func(tx *storage.Tx) error {
		tx.Change(storage.Change{By: "rule", Name: "restore"})
		bucket := owner.In(tx)
		index, found, err := bucket.Get("credential_by_hash", []any{oldHash})
		if err != nil || !found {
			t.Fatalf("old credential index missing: %v", err)
		}
		var entry struct{ Target string }
		if err := json.Unmarshal(index, &entry); err != nil || entry.Target != oldID {
			t.Fatalf("old hash does not index the old credential: %v", err)
		}
		raw, found, err := bucket.Get("credentials", []any{oldID})
		if err != nil || !found {
			t.Fatalf("old credential missing: %v", err)
		}
		var record map[string]json.RawMessage
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		if string(record["epoch"]) != "1" || len(record["revoked_at"]) == 0 || string(record["revoked_at"]) == "null" {
			t.Fatal("restore did not preserve the old epoch and revoke its credential")
		}
		record["revoked_at"] = json.RawMessage("null")
		if err := bucket.PutRecord("credentials", []any{oldID}, record); err != nil {
			return err
		}
		_, err = service.Issuer().Lookup(tx, op.Operator, oldBearer)
		requireRefusal(t, err, contract.CodeUnauthenticated, nil)
		if !errors.Is(err, identity.ErrKnownCredential) {
			t.Fatal("old indexed credential was not recognized")
		}
		return nil
	}))
	maintenanceOK(t, st.Close())
	assertRepeatConfigure(firstID)

	before, err := inspectMaintenanceDB(f.live(), families, true)
	maintenanceOK(t, err)
	compact, err := ControllerCompact(families)(t.Context(), map[string]string{"root": f.root}, nil)
	maintenanceOK(t, err)
	after, err := inspectMaintenanceDB(f.live(), families, true)
	maintenanceOK(t, err)
	if compact.Code != contract.CodeOK || after.digest != before.digest || after.identityEpoch != 2 {
		t.Fatal("compact changed persisted records at a non-default epoch")
	}

	restoreLive()
	assertOperatorEpoch(t, f.root, 3)
	st, err = storage.Open(f.root, families, storage.Options{ReadOnly: true})
	maintenanceOK(t, err)
	defer func() { maintenanceOK(t, st.Close()) }()
	service = identity.New(st.Owner("identity"), nil, identity.Deps{})
	maintenanceOK(t, st.View(func(tx *storage.Tx) error {
		for _, bearer := range []string{oldBearer, firstBearer} {
			_, err := service.Issuer().Lookup(tx, op.Operator, bearer)
			requireRefusal(t, err, contract.CodeUnauthenticated, nil)
		}
		return nil
	}))
}

func TestRestoreReadsLiveEpochWithDamagedRecords(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	f := newRestoreFixture(t)
	families := migrate.Families()
	st, err := storage.Open(f.root, families, storage.Options{Clock: platform.SystemClock{}})
	maintenanceOK(t, err)
	messaging := st.Owner("messaging")
	maintenanceOK(t, st.Update(func(tx *storage.Tx) error {
		tx.Change(storage.Change{By: "rule", Name: "restore"})
		if err := tx.SetIdentityEpoch(7); err != nil {
			return err
		}
		return messaging.In(tx).Put("messages", []any{uint64(1)}, []byte("{}"))
	}))
	maintenanceOK(t, st.Close())
	_, err = storage.Open(f.root, families, storage.Options{ReadOnly: true})
	requireRefusal(t, err, contract.CodeRecordCorrupt, map[string]any{"bucket": "messaging", "family": "messages"})

	handler := ControllerRestore(families, func(st *storage.Store, input ResetInput) (ResetResult, error) {
		if input.Previous != nil || input.LiveEpoch != 7 {
			t.Fatalf("reset received live epoch %d or damaged live records", input.LiveEpoch)
		}
		return api.Reset(st, input)
	})
	confirm := expectedConfirmation(f, snapshot(t, f.live()).data)
	result, err := handler(t.Context(), f.opts(confirm), nil)
	maintenanceOK(t, err)
	_, fallback := result.Data.(map[string]any)["identity_epoch_fallback"]
	if result.Code != contract.CodeOK || fallback {
		t.Fatal("restore did not use the intact live epoch")
	}
	assertOperatorEpoch(t, f.root, 8)
}

func TestRestoreIdentityEpochOverflow(t *testing.T) {
	for _, source := range []string{"live", "live with damaged records", "snapshot"} {
		t.Run(source, func(t *testing.T) {
			f := newRestoreFixture(t)
			families := migrate.Families()
			st, err := storage.Open(f.root, families, storage.Options{Clock: platform.SystemClock{}})
			maintenanceOK(t, err)
			messaging := st.Owner("messaging")
			maintenanceOK(t, st.Update(func(tx *storage.Tx) error {
				tx.Change(storage.Change{By: "rule", Name: "restore"})
				if err := tx.SetIdentityEpoch(storage.MaxIdentityEpoch); err != nil {
					return err
				}
				if source == "live with damaged records" {
					return messaging.In(tx).Put("messages", []any{uint64(1)}, []byte("{}"))
				}
				return nil
			}))
			maintenanceOK(t, st.Close())
			if source == "snapshot" {
				f = takeRestoreFixture(t, f.root, f.root)
				st, err := storage.Open(f.root, families, storage.Options{Clock: platform.SystemClock{}})
				maintenanceOK(t, err)
				maintenanceOK(t, st.Update(func(tx *storage.Tx) error {
					tx.Change(storage.Change{By: "rule", Name: "restore"})
					return tx.SetIdentityEpoch(1)
				}))
				maintenanceOK(t, st.Close())
			}
			before := snapshot(t, f.live()).data
			bearerPath := filepath.Join(f.root, operatorBearer)
			published := snapshot(t, bearerPath).data
			handler := ControllerRestore(families, api.Reset)
			confirm := expectedConfirmation(f, before)
			_, err = handler(t.Context(), f.opts(confirm), nil)
			requireRefusal(t, err, contract.CodeInternalError, nil)
			if !bytes.Equal(snapshot(t, f.live()).data, before) || !bytes.Equal(snapshot(t, bearerPath).data, published) {
				t.Fatal("epoch overflow changed the live database or published bearer")
			}
			requireNoMaintenanceTemps(t, f.root)
		})
	}
}

func TestRestoreSkipsDamagedLiveJoinIntents(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	f := newRestoreFixture(t)
	families := migrate.Families()
	st, err := storage.Open(f.root, families, storage.Options{Clock: platform.SystemClock{}})
	maintenanceOK(t, err)
	id := func(kind byte, digit string) string { return string(kind) + "-" + strings.Repeat(digit, 26) }
	first, damagedKey, damagedID := id('j', "1"), id('j', "2"), id('j', "3")
	digest := strings.Repeat("a", 64)
	owner := st.Owner("membership")
	maintenanceOK(t, st.Update(func(tx *storage.Tx) error {
		tx.Change(storage.Change{By: "command", Name: "session.join"})
		if err := tx.SetIdentityEpoch(7); err != nil {
			return err
		}
		bucket := owner.In(tx)
		for _, pair := range [][2]string{{first, first}, {damagedKey, damagedID}} {
			if err := bucket.PutRecord("join_intents", []any{pair[0]}, map[string]any{
				"id": pair[1], "state": "cancelled", "conversation_ref": "example",
				"principal": map[string]any{"agent": id('a', "1"), "base": id('c', "1")},
				"hat":       f.manifest.Hat, "origin": f.manifest.Origin, "bearer_sha256": digest,
				"scope": nil, "presented_digest": nil, "approval": nil, "choices": []any{},
				"deadline": contract.FormatTime(tx.Now()), "launch_id": nil, "session": nil,
			}); err != nil {
				return err
			}
		}
		return nil
	}))
	maintenanceOK(t, st.Close())
	before := snapshot(t, f.live())

	var logs bytes.Buffer
	result, err := restore(f.root, f.name, expectedConfirmation(f, before.data), families, api.Reset, &logs)
	maintenanceOK(t, err)
	data := result.Data.(map[string]any)
	if data["identity_epoch_fallback"] != nil {
		t.Fatal("restore discarded the readable live epoch after a join-intent failure")
	}
	assertOperatorEpoch(t, f.root, 8)
	backup := data["backup"].(string)
	if !bytes.Equal(snapshot(t, filepath.Join(f.root, backup)).data, before.data) {
		t.Fatal("backup did not preserve the damaged live database")
	}
	st, err = storage.Open(f.root, families, storage.Options{ReadOnly: true})
	maintenanceOK(t, err)
	defer st.Close()
	owner = st.Owner("membership")
	maintenanceOK(t, st.View(func(tx *storage.Tx) error {
		meta, err := tx.Meta()
		if err != nil {
			return err
		}
		if meta.Generation != f.manifest.Generation+1 {
			t.Error("candidate contains writes from more than one reset")
		}
		return owner.In(tx).Scan("join_intents", nil, func([]any, []byte) error {
			return errors.New("a post-snapshot intent survived restore")
		})
	}))

	var logLine struct {
		Level, Component, Event, Code string
		Count                         int
	}
	maintenanceOK(t, json.Unmarshal(logs.Bytes(), &logLine))
	if logLine.Level != "warn" || logLine.Component != "maintenance" || logLine.Event != "damaged_join_intent_skipped" ||
		logLine.Code != string(contract.CodeRecordCorrupt) || logLine.Count != 1 {
		t.Fatal("restore did not log the skipped join-intent record kind and count")
	}
	secret := strings.TrimSpace(string(snapshot(t, filepath.Join(f.root, operatorBearer)).data))
	for _, value := range []string{digest, first, damagedKey, damagedID, secret, f.manifest.Origin, f.root} {
		if strings.Contains(logs.String(), value) {
			t.Fatal("restore logged an unregistered value")
		}
	}
	pkg, findings := load.Load("../../docs/design/slice-5-contracts")
	if len(findings) != 0 {
		t.Fatal("could not load the log schema package")
	}
	schema, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:local.log-line:1")
	maintenanceOK(t, err)
	var record any
	maintenanceOK(t, json.Unmarshal(logs.Bytes(), &record))
	if err := schema.Validate(record); err != nil {
		t.Fatal("restore warning did not validate as a structured log line")
	}
}

func TestRestoreResetErrorSecrecy(t *testing.T) {
	f := newRestoreFixture(t)
	before := snapshot(t, f.live())
	marker, err := contract.NewID('c')
	maintenanceOK(t, err)
	reset := func(*storage.Store, ResetInput) (ResetResult, error) {
		return ResetResult{OperatorSecret: marker}, errors.New(marker)
	}
	_, err = ControllerRestore(migrate.Families(), reset)(t.Context(), f.opts(expectedConfirmation(f, before.data)), nil)
	requireRefusal(t, err, contract.CodeInternalError, nil)
	if strings.Contains(fmt.Sprint(err), marker) || errors.Unwrap(err) != nil {
		t.Fatal("reset failure exposed a sensitive error")
	}
	requireUnchanged(t, f.live(), before)
	requireNoMaintenanceTemps(t, f.root)
}

func TestRestoreRefusesChangedPublicationBytes(t *testing.T) {
	// Risk: bytes that changed in the stage after they were verified are
	// recorded as the restore's own and published. The store is tampered with
	// at 4 and 5, the settings at 6: each digest comes from its verified source.
	for _, checkpoint := range []int{4, 5, restoreBearerStaged} {
		t.Run(strconv.Itoa(checkpoint), func(t *testing.T) {
			f := newRestoreFixture(t)
			before := snapshot(t, f.live())
			bearerPath := filepath.Join(f.root, operatorBearer)
			beforeBearer := snapshot(t, bearerPath)
			restoreCheckpoint = func(step int) error {
				if step != checkpoint {
					return nil
				}
				stages, err := filepath.Glob(filepath.Join(f.root, restoreStagePrefix+"*"))
				if err != nil || len(stages) != 1 {
					t.Fatalf("stages = %v", stages)
				}
				path := filepath.Join(stages[0], stageStore)
				if step == restoreBearerStaged {
					return platform.WriteAtomic(filepath.Join(stages[0], stageSettings), writeLiveSettings(t, t.TempDir(), 900), 0600)
				}
				if step == 4 {
					return platform.WriteAtomic(path, snapshot(t, f.db()).data, 0600)
				}
				data := snapshot(t, path).data
				data[len(data)-1] ^= 1
				return platform.WriteAtomic(path, data, 0600)
			}
			t.Cleanup(func() { restoreCheckpoint = func(int) error { return nil } })
			_, err := ControllerRestore(migrate.Families(), resetFixtureOperator)(t.Context(),
				f.opts(expectedConfirmation(f, before.data)), nil)
			requireRefusal(t, err, contract.CodeInternalError, nil)
			requireUnchanged(t, f.live(), before)
			requireUnchanged(t, bearerPath, beforeBearer)
			requireNoMaintenanceTemps(t, f.root)
		})
	}
}

func TestRestoreDepartedCredentials(t *testing.T) {
	families := migrate.Families()
	root := maintenanceRoot(t, families, "example-hat", testOrigin)
	clock := platform.SystemClock{}
	agent, err := contract.NewID('a')
	maintenanceOK(t, err)
	type sessionFixture struct {
		id, bearer, credential string
	}
	sessions := make([]sessionFixture, 2)

	services := func(st *storage.Store) (*identity.Service, *membership.Service) {
		identityService := identity.New(st.Owner("identity"), clock, identity.Deps{})
		members := membership.New(st.Owner("membership"), clock, membership.Deps{
			Credentials:   identityService,
			Holds:         messaging.New(st.Owner("messaging"), clock, messaging.Deps{}),
			Notifications: status.New(st.Owner("status"), clock, status.Deps{}),
		})
		return identityService, members
	}
	update := func(change string, fn func(*storage.Store, *storage.Tx) error) {
		t.Helper()
		st, err := storage.Open(root, families, storage.Options{Clock: clock})
		maintenanceOK(t, err)
		err = st.Update(func(tx *storage.Tx) error {
			tx.Change(storage.Change{By: "command", Name: change})
			return fn(st, tx)
		})
		maintenanceOK(t, errors.Join(err, st.Close()))
	}
	update("session.join", func(st *storage.Store, tx *storage.Tx) error {
		idService := identity.New(st.Owner("identity"), clock, identity.Deps{})
		bucket := st.Owner("membership").In(tx)
		for i := range sessions {
			id, err := contract.NewID('s')
			if err != nil {
				return err
			}
			bearer, err := contract.NewID('c')
			if err != nil {
				return err
			}
			credential, err := idService.CreateSession(tx, fileSHA([]byte(bearer)), agent, id)
			if err != nil {
				return err
			}
			sessions[i] = sessionFixture{id, bearer, credential}
			if err := bucket.PutRecord("sessions", []any{id}, map[string]any{
				"id": id, "agent": agent, "conversation_ref": "example", "project": "example", "role": "worker",
				"state": "idle", "presence": "idle", "restriction": "none",
				"lease_deadline": contract.FormatTime(tx.Now().Add(time.Hour)), "away_since": nil, "away_episode": 0, "retirement": nil, "returned_at": nil, "retire_deadline": nil,
				"incarnation": 1, "seat": nil,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	leave := func(session sessionFixture) {
		update("session.leave", func(st *storage.Store, tx *storage.Tx) error {
			idService, members := services(st)
			principal, err := idService.Issuer().Lookup(tx, op.Session, session.bearer)
			if err != nil {
				return err
			}
			for _, operation := range members.Ops() {
				if operation.Name == "session.leave" {
					result, err := operation.Handle(&op.Call{Tx: tx, Now: tx.Now(), Principal: principal})
					if err == nil && result.Code != contract.CodeOK {
						return errors.New("session leave was refused")
					}
					return err
				}
			}
			return errors.New("session.leave unavailable")
		})
	}
	leave(sessions[0])
	f := takeRestoreFixture(t, root, root)
	leave(sessions[1])

	reset := func(st *storage.Store, input ResetInput) (ResetResult, error) {
		idService, members := services(st)
		r := ResetResult{Credentials: len(sessions), Sessions: 1}
		var err error
		r.OperatorSecret, err = contract.NewID('c')
		if err != nil {
			return ResetResult{}, err
		}
		err = st.Update(func(tx *storage.Tx) error {
			tx.SetNow(input.Clock.Now())
			tx.Change(storage.Change{By: "command", Name: "controller.restore"})
			for i, session := range sessions {
				state, exists, err := members.State(tx, session.id)
				if err != nil {
					return err
				}
				if !exists || state != []string{"left", "idle"}[i] {
					return errors.New("reset did not receive the snapshotted session states")
				}
				if _, err := idService.Issuer().Lookup(tx, op.Session, session.bearer); err != nil {
					return err
				}
				if err := idService.RevokeSession(tx, session.credential); err != nil {
					return err
				}
			}
			if _, err := members.RetireAgentSessions(tx, agent, tx.Now()); err != nil {
				return err
			}
			r.OperatorID, err = idService.CreateOperator(tx, fileSHA([]byte(r.OperatorSecret)), input.Origin)
			return err
		})
		return r, err
	}
	before := snapshot(t, f.live())
	_, err = ControllerRestore(families, reset)(t.Context(), f.opts(expectedConfirmation(f, before.data)), nil)
	maintenanceOK(t, err)

	st, err := storage.Open(root, families, storage.Options{ReadOnly: true})
	maintenanceOK(t, err)
	defer func() { maintenanceOK(t, st.Close()) }()
	idService, members := services(st)
	maintenanceOK(t, st.View(func(tx *storage.Tx) error {
		// The session that left is plainly not a member; the one the restore
		// retired is told so (D109), since its base credential still stands.
		for i, session := range sessions {
			_, err := idService.Issuer().Lookup(tx, op.Session, session.bearer)
			requireRefusal(t, err, contract.CodeUnauthenticated, nil)
			_, _, err = members.Authorize(tx, session.id, clock.Now(), membership.FirstAdmission)
			requireRefusal(t, err, contract.CodeNotMember, []any{nil, map[string]any{"reason": "session_retired"}}[i])
		}
		return nil
	}))
}

func TestMaintenanceBackupCollision(t *testing.T) {
	f := newRestoreFixture(t)
	unlock, err := storage.LockRoot(f.root)
	maintenanceOK(t, err)
	defer func() { maintenanceOK(t, unlock()) }()
	original := snapshot(t, f.live())
	state, err := inspectMaintenanceDB(f.live(), migrate.Families(), false)
	maintenanceOK(t, err)
	stamp := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	a, err := backupMaintenanceDB(f.root, state, stamp)
	maintenanceOK(t, err)
	first := snapshot(t, filepath.Join(f.root, a))
	b, err := backupMaintenanceDB(f.root, state, stamp)
	maintenanceOK(t, err)
	if a == b || !bytes.Equal(original.data, first.data) || !bytes.Equal(original.data, snapshot(t, filepath.Join(f.root, b)).data) {
		t.Fatal("backup collision did not preserve both copies")
	}
	requireUnchanged(t, filepath.Join(f.root, a), first)
}

func TestRestorePublishesStalledWorkAndPendingAlert(t *testing.T) {
	clock := platform.SystemClock{}
	families := migrate.Families()
	root := maintenanceRoot(t, families, "example-hat", testOrigin)
	id := func(prefix byte) string {
		id, err := contract.NewID(prefix)
		maintenanceOK(t, err)
		return id
	}
	worker, lead, agent := id('s'), id('s'), id('a')
	request, delivery := id('m'), id('d')
	const project = "example"
	seq := uint64(1)
	st, err := storage.Open(root, families, storage.Options{Clock: clock})
	maintenanceOK(t, err)
	mail := st.Owner("messaging")
	maintenanceOK(t, st.Update(func(tx *storage.Tx) error {
		tx.Change(storage.Change{By: "command", Name: "work.assign"})
		b := mail.In(tx)
		if err := b.PutRecord("messages", []any{seq}, map[string]any{
			"id": request, "sequence": seq, "conversation": project, "kind": "request",
			"sender": core.MessageSender{Kind: "session", Agent: agent, Session: lead, Role: "lead"},
			"to":     []string{worker}, "recipients": []string{worker}, "subject": nil, "body": "Example request.",
			"reply_to": nil, "outcome": nil, "work_ref": nil, "alert": nil, "intent_sha256": nil,
		}); err != nil {
			return err
		}
		if err := b.PutRecord("deliveries", []any{delivery}, map[string]any{
			"id": delivery, "message": map[string]any{"id": request, "sequence": seq},
			"recipient": worker, "consumption": "leased", "handover": "not_handed", "effect_key": strings.Repeat("0", 64),
			"claim": map[string]any{"holder": worker, "claim_epoch": 1}, "claim_epoch": 1,
			"handover_lease": nil, "handover_epoch": 0, "evidence": []any{}, "external_effect": nil,
		}); err != nil {
			return err
		}
		if err := b.PutRecord("obligations", []any{request, worker}, map[string]any{
			"id": request + "/" + worker, "request": request, "assignee": worker, "requester": lead,
			"state": "open", "delivery": delivery, "cancel_requested": false, "reply": nil,
		}); err != nil {
			return err
		}
		return b.PutIndex("inbox", []any{worker, seq, delivery}, nil)
	}))
	maintenanceOK(t, st.Close())
	f := takeRestoreFixture(t, root, root)
	before := snapshot(t, f.live())

	// Use the lane's held-work rule to drive real messaging and manager writes.
	// The restore-wide work scan and restore-specific alert wiring belong to WP13 and its dependencies.
	reset := func(st *storage.Store, input ResetInput) (ResetResult, error) {
		service := messaging.New(st.Owner("messaging"), clock, messaging.Deps{})
		policies := governance.New(st.Owner("governance"), clock, governance.Deps{})
		members := membership.New(st.Owner("membership"), clock, membership.Deps{Policies: policies})
		alerts := manager.New(st.Owner("manager"), clock, manager.Deps{Publisher: service, Leads: members})
		service.SetStallHook(alerts)
		r := ResetResult{OperatorSecret: id('c')}
		err := st.Update(func(tx *storage.Tx) error {
			tx.SetNow(input.Clock.Now())
			tx.Change(storage.Change{By: "command", Name: "controller.restore"})
			effects, err := service.StallHeldBy(tx, worker, tx.Now())
			if err != nil {
				return err
			}
			r.StalledWork, r.Alerts = len(effects), len(effects)
			r.OperatorID, err = writeOperator(st, tx, r.OperatorSecret, input.Origin)
			return err
		})
		return r, err
	}
	result, err := ControllerRestore(families, reset)(t.Context(), f.opts(expectedConfirmation(f, before.data)), nil)
	maintenanceOK(t, err)
	data := result.Data.(map[string]any)
	if data["work_stalled"] != 1 || data["alerts"] != 1 {
		t.Fatal("restore did not report the committed stall and alert")
	}

	st, err = storage.Open(root, families, storage.Options{Clock: clock})
	maintenanceOK(t, err)
	defer func() { maintenanceOK(t, st.Close()) }()
	service := messaging.New(st.Owner("messaging"), clock, messaging.Deps{})
	alertOwner := st.Owner("manager")
	alerts := manager.New(alertOwner, clock, manager.Deps{Publisher: service})
	alertKey := []any{core.RuleDeliveryStalled, delivery, uint64(1)}
	assertAlert := func(tx *storage.Tx, delivered bool) {
		t.Helper()
		raw, found, err := alertOwner.In(tx).Get("alerts", alertKey)
		maintenanceOK(t, err)
		var alert struct{ Message *string }
		if !found {
			t.Fatal("stall alert is missing")
		}
		maintenanceOK(t, json.Unmarshal(raw, &alert))
		if (alert.Message != nil) != delivered {
			t.Fatal("stall alert delivery state differs from lead availability")
		}
	}
	maintenanceOK(t, st.View(func(tx *storage.Tx) error {
		state, err := service.DeliveryState(tx, delivery)
		if err == nil && state.Consumption != "stalled" {
			return errors.New("stalled work was returned to the offer state")
		}
		assertAlert(tx, false)
		return err
	}))
	issuer := identity.New(st.Owner("identity"), clock, identity.Deps{})
	bearer := id('c')
	maintenanceOK(t, st.Update(func(tx *storage.Tx) error {
		tx.Change(storage.Change{By: "command", Name: "session.join"})
		_, err := issuer.CreateSession(tx, fileSHA([]byte(bearer)), agent, worker)
		return err
	}))
	maintenanceOK(t, st.Update(func(tx *storage.Tx) error {
		reused, err := issuer.Issuer().Lookup(tx, op.Session, bearer)
		if err != nil {
			return err
		}
		ops := service.Ops()
		index := slices.IndexFunc(ops, func(o op.Op) bool { return o.Name == "work.begin" })
		_, err = ops[index].Handle(&op.Call{Tx: tx, Now: tx.Now(), Principal: reused,
			Body: fmt.Appendf(nil, `{"schema_version":1,"delivery":"%s"}`, delivery)})
		requireRefusal(t, err, contract.CodeStateConflict, nil)
		return alerts.LeadArrived(tx, project, id('s'), tx.Now())
	}))
	maintenanceOK(t, st.View(func(tx *storage.Tx) error {
		assertAlert(tx, true)
		return nil
	}))
}

const inspectionPanicExit = 42

func TestRestoreInspectionPanicChild(t *testing.T) {
	if len(os.Args) < 3 || os.Args[len(os.Args)-2] != "--" {
		return
	}
	defer func() {
		if recover() != nil {
			os.Exit(inspectionPanicExit)
		}
	}()
	_, _ = inspectMaintenanceDB(os.Args[len(os.Args)-1], migrate.Families(), false)
}

// A raw inspection that panics during OpenPinned cannot close the mapping.
// Run it in a child so the probe releases its mapping before restore and cleanup.
func inspectionPanics(t *testing.T, path string) bool {
	t.Helper()
	binary, err := os.Executable()
	maintenanceOK(t, err)
	cmd := exec.CommandContext(t.Context(), binary, "-test.run=^TestRestoreInspectionPanicChild$", "--", path)
	err = cmd.Run()
	if err == nil {
		return false
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == inspectionPanicExit {
		return true
	}
	t.Fatalf("raw inspection child failed: %v", err)
	return false
}

// damageTreePage returns a copy of a real store with one data page's type
// flags overwritten, leaving the header and meta pages valid, so that the tree
// walk during inspection panics inside the storage library.
func damageTreePage(t *testing.T, f restoreFixture) []byte {
	t.Helper()
	good, err := os.ReadFile(f.live())
	maintenanceOK(t, err)
	// bbolt writes native-endian structs. Its 16-byte page header starts with
	// an 8-byte page ID then uint16 flags. Meta starts with magic, version,
	// and page size (three uint32 fields). This copy starts with a valid meta.
	const (
		sizeOffset  = 16 + 8
		flagsOffset = 8
		branchPage  = 0x01
		leafPage    = 0x02
	)
	if len(good) < sizeOffset+4 {
		t.Fatal("bbolt fixture is missing its first meta page")
	}
	size := int(binary.NativeEndian.Uint32(good[sizeOffset : sizeOffset+4]))
	if size < sizeOffset+4 || size > len(good)/3 {
		t.Fatalf("invalid bbolt fixture page size: %d", size)
	}
	parent, err := filepath.EvalSymlinks(t.TempDir())
	maintenanceOK(t, err)
	dir := filepath.Join(parent, "probe")
	maintenanceOK(t, platform.CreateOwnerOnlyDir(dir))
	scratch := filepath.Join(dir, maintenanceDB)
	// Check that inspection can get past the path and permissions checks.
	maintenanceOK(t, platform.WriteAtomic(scratch, good, 0600))
	_, err = inspectMaintenanceDB(scratch, migrate.Families(), false)
	maintenanceOK(t, err)
	// bbolt rejects unknown tree page types with a Go panic. Preserve the first
	// two meta pages and look only for plausible tree page headers.
	for page := 2; (page+1)*size <= len(good); page++ {
		offset := page * size
		flags := binary.NativeEndian.Uint16(good[offset+flagsOffset:])
		if binary.NativeEndian.Uint64(good[offset:]) != uint64(page) || (flags != branchPage && flags != leafPage) {
			continue
		}
		damaged := bytes.Clone(good)
		binary.NativeEndian.PutUint16(damaged[offset+flagsOffset:], 0xffff)
		maintenanceOK(t, platform.WriteAtomic(scratch, damaged, 0600))
		if inspectionPanics(t, scratch) {
			return damaged
		}
	}
	t.Fatal("no damaged tree page makes the inspection panic")
	return nil
}

func repackRestoreLive(t *testing.T, path string, pageSize int) {
	t.Helper()
	repacked := filepath.Join(t.TempDir(), "repacked.db")
	src, err := bbolt.Open(path, 0600, &bbolt.Options{ReadOnly: true})
	maintenanceOK(t, err)
	dst, err := bbolt.Open(repacked, 0600, &bbolt.Options{PageSize: pageSize})
	if err != nil {
		t.Fatal(errors.Join(err, src.Close()))
	}
	maintenanceOK(t, errors.Join(bbolt.Compact(dst, src, 0), dst.Close(), src.Close()))
	raw, err := os.ReadFile(repacked)
	maintenanceOK(t, err)
	maintenanceOK(t, platform.WriteAtomic(path, raw, 0600))
}

func TestRestoreLiveInspectionPanic(t *testing.T) {
	f := newRestoreFixture(t)
	// Exercise a store created with a different page size even on hosts that
	// already default to 16 KiB.
	pageSize := 16 * 1024
	if pageSize == os.Getpagesize() {
		pageSize *= 2
	}
	repackRestoreLive(t, f.live(), pageSize)
	damaged := damageTreePage(t, f)
	maintenanceOK(t, platform.WriteAtomic(f.live(), damaged, 0600))

	t.Run("unrecovered inspection panics", func(t *testing.T) {
		if !inspectionPanics(t, f.live()) {
			t.Fatal("fixture does not panic without the recover")
		}
	})
	t.Run("recovered inspection is an error", func(t *testing.T) {
		_, err := inspectLiveMaintenanceDB(f.live(), migrate.Families())
		if !errors.Is(err, storage.ErrPinnedInspectionPanic) {
			t.Fatalf("err = %v", err)
		}
	})
	t.Run("restore uses the raw fallback", func(t *testing.T) {
		handler := ControllerRestore(migrate.Families(), resetFixtureOperator)
		confirm := expectedConfirmation(f, damaged)
		result, err := handler(t.Context(), f.opts(confirm), nil)
		maintenanceOK(t, err)
		backup := result.Data.(map[string]any)["backup"].(string)
		if !strings.HasPrefix(backup, maintenanceDB+".replaced-0-") ||
			!bytes.Equal(snapshot(t, filepath.Join(f.root, backup)).data, damaged) {
			t.Fatal("backup does not preserve the damaged bytes at generation zero")
		}
		store, err := storage.Open(f.root, migrate.Families(), storage.Options{ReadOnly: true})
		maintenanceOK(t, err)
		maintenanceOK(t, store.Close())
		requireNoMaintenanceTemps(t, f.root)
	})
}

func TestRestoreResetPanicNotSwallowed(t *testing.T) {
	f := newRestoreFixture(t)
	live, err := os.ReadFile(f.live())
	maintenanceOK(t, err)
	handler := ControllerRestore(migrate.Families(), func(*storage.Store, ResetInput) (ResetResult, error) {
		panic("injected reset panic")
	})
	defer func() {
		if recover() == nil {
			t.Fatal("reset panic was swallowed")
		}
	}()
	_, _ = handler(t.Context(), f.opts(expectedConfirmation(f, live)), nil)
	t.Fatal("handler returned despite the reset panic")
}

func issuanceRestoreFixture(t *testing.T, state string) (restoreFixture, string) {
	t.Helper()
	f := newRestoreFixture(t)
	attempts := filepath.Join(state, "agent-bus", "attempts")
	maintenanceOK(t, platform.CreateOwnerOnlyDir(filepath.Dir(attempts)))
	maintenanceOK(t, platform.CreateOwnerOnlyDir(attempts))
	path := filepath.Join(attempts, "issuance.json")
	raw := fmt.Appendf(nil, `{"attempt":"issuance","operation":"identity.issue","scope":{"origin":%q}}`, f.manifest.Origin)
	maintenanceOK(t, platform.WriteAtomic(path, raw, 0600))
	return f, path
}

func TestRestoreIssuanceCleanupPrecedesPublication(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	f, path := issuanceRestoreFixture(t, state)
	before := snapshot(t, f.live())
	interruption := errors.New("interrupted after live replacement")
	restoreCheckpoint = func(step int) error {
		if step == restoreDatabasePublished {
			return interruption
		}
		return nil
	}
	t.Cleanup(func() { restoreCheckpoint = func(int) error { return nil } })
	_, err := ControllerRestore(migrate.Families(), resetFixtureOperator)(t.Context(), f.opts(expectedConfirmation(f, before.data)), nil)
	if !errors.Is(err, interruption) {
		t.Fatal("restore did not reach the publication checkpoint")
	}
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("issuance attempt survived a database publication interruption")
	}
}

func TestRestoreWithoutHostedFeatureAcceptsAlternateRoot(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	f := newRestoreFixture(t)
	opts := f.opts(expectedConfirmation(f, snapshot(t, f.live()).data))
	sep := string(filepath.Separator)
	opts["root"] = f.root + sep + "."
	endpointPath := filepath.Join(f.root, "endpoint.json")
	raw, err := platform.ReadOwnerFile(endpointPath)
	maintenanceOK(t, err)
	var ep endpoint
	maintenanceOK(t, decodeMachine(raw, endpointShape, &ep))
	ep.TrustRoot = platform.ToContractPath(opts["root"] + sep + "trust-root.crt")
	raw, err = json.Marshal(ep)
	maintenanceOK(t, err)
	maintenanceOK(t, platform.WriteAtomic(endpointPath, raw, 0600))
	result, err := ControllerRestore(migrate.Families(), resetFixtureOperator)(t.Context(), opts, nil)
	maintenanceOK(t, err)
	if result.Code != contract.CodeOK {
		t.Fatalf("restore returned %s", result.Code)
	}
	if _, err := os.Lstat(filepath.Join(f.root, hostedFeatureLock)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("ordinary restore must leave the hosted fence absent: %v", err)
	}
}

func TestRestoreHostedFenceContentionPreservesArtifacts(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	f, attempt := issuanceRestoreFixture(t, state)
	feature, err := json.Marshal(HostedFeature{1, f.manifest.Hat, f.manifest.Origin, true,
		platform.ToContractPath(filepath.Join(f.root, "example-program")), platform.ToContractPath(f.root)})
	maintenanceOK(t, err)
	maintenanceOK(t, platform.WriteAtomic(filepath.Join(f.root, hostedFeatureFile), feature, 0600))
	pairing := filepath.Join(f.root, t3PairingFile)
	raw, err := json.Marshal(t3Pairing{1, "fixture", "fixture", t3PairingScopes, contract.FormatTime(time.Now().Add(time.Hour))})
	maintenanceOK(t, err)
	maintenanceOK(t, platform.WriteAtomic(pairing, raw, 0600))
	paths := [4]string{f.live(), filepath.Join(f.root, operatorBearer), attempt, pairing}
	var before [4]fileSnapshot
	for i, path := range paths {
		before[i] = snapshot(t, path)
	}
	_, _, release, err := AcquireHostedFeature(f.root, f.manifest.Hat, f.manifest.Origin)
	maintenanceOK(t, err)
	defer release()
	_, err = ControllerRestore(migrate.Families(), resetFixtureOperator)(t.Context(), f.opts(expectedConfirmation(f, before[0].data)), nil)
	requireRefusal(t, err, contract.CodeBusy, nil)
	for i, path := range paths {
		requireUnchanged(t, path, before[i])
	}
}

func TestRestoreIssuanceCleanupLocksAttempt(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	f, path := issuanceRestoreFixture(t, state)
	lock := filepath.Join(state, "agent-bus", "attempt-locks", "issuance.lock")
	maintenanceOK(t, platform.CreateOwnerOnlyDir(filepath.Dir(lock)))

	orig := removeIssuanceAttempt
	removeIssuanceAttempt = func(dir *platform.PublicationDir, name string) error {
		unlock, err := platform.LockWithin(lock, false, 0)
		if err == nil {
			maintenanceOK(t, unlock())
			t.Error("the CLI could acquire the attempt lock while restore was removing the attempt")
		} else if !errors.Is(err, platform.ErrLockTimeout) {
			t.Fatal("could not test the attempt lock")
		}
		return orig(dir, name)
	}
	t.Cleanup(func() { removeIssuanceAttempt = orig })
	before := snapshot(t, f.live())
	_, err := ControllerRestore(migrate.Families(), resetFixtureOperator)(t.Context(), f.opts(expectedConfirmation(f, before.data)), nil)
	maintenanceOK(t, err)
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("issuance attempt survived restore")
	}
}

func TestRestoreIssuanceCleanupRemovalFailure(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	f, _ := issuanceRestoreFixture(t, state)
	before := snapshot(t, f.live())
	bearer := filepath.Join(f.root, operatorBearer)
	priorBearer := snapshot(t, bearer)
	orig := removeIssuanceAttempt
	removeIssuanceAttempt = func(*platform.PublicationDir, string) error { return os.ErrPermission }
	t.Cleanup(func() { removeIssuanceAttempt = orig })
	result, err := ControllerRestore(migrate.Families(), resetFixtureOperator)(t.Context(), f.opts(expectedConfirmation(f, before.data)), nil)
	if err == nil || result.Code == contract.CodeOK {
		t.Fatal("restore reported success despite failing to remove a matching issuance attempt")
	}
	requireUnchanged(t, f.live(), before)
	requireUnchanged(t, bearer, priorBearer)
}

func TestRestoreSyncsAttemptsDirectoryAfterUnlinkRetry(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	f, path := issuanceRestoreFixture(t, state)
	// Simulate an interrupted unlink that removed the last entry before syncing.
	maintenanceOK(t, os.Remove(path))
	before := snapshot(t, f.live())
	bearer := filepath.Join(f.root, operatorBearer)
	priorBearer := snapshot(t, bearer)
	orig := syncIssuanceAttempts
	t.Cleanup(func() { syncIssuanceAttempts = orig })
	calls := 0
	syncIssuanceAttempts = func(dir *platform.PublicationDir) error {
		calls++
		if filepath.Base(dir.Name()) != "attempts" {
			t.Error("synced the wrong directory")
		}
		if calls == 1 {
			return os.ErrPermission
		}
		return orig(dir)
	}
	run := ControllerRestore(migrate.Families(), resetFixtureOperator)
	opts := f.opts(expectedConfirmation(f, before.data))
	result, err := run(t.Context(), opts, nil)
	if err == nil || result.Code == contract.CodeOK || calls != 1 {
		t.Fatal("restore did not fail on an attempts directory sync failure")
	}
	requireUnchanged(t, f.live(), before)
	requireUnchanged(t, bearer, priorBearer)
	_, err = run(t.Context(), opts, nil)
	maintenanceOK(t, err)
	if calls != 2 {
		t.Fatal("retry did not sync the empty attempts directory")
	}
}

func TestRestoreIssuanceCleanupUsesCLIHome(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("XDG_STATE_HOME", "")
	state := filepath.Join(home, ".local", "state")
	maintenanceOK(t, os.MkdirAll(state, 0700))
	f, path := issuanceRestoreFixture(t, state)
	before := snapshot(t, f.live())
	_, err := ControllerRestore(migrate.Families(), resetFixtureOperator)(t.Context(), f.opts(expectedConfirmation(f, before.data)), nil)
	maintenanceOK(t, err)
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("restore did not clean the CLI's HOME-based state directory")
	}
}

func TestRestoreIssuanceCleanupRequiresResolvableState(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", "")
	f := newRestoreFixture(t)
	before := snapshot(t, f.live())
	result, err := ControllerRestore(migrate.Families(), resetFixtureOperator)(t.Context(), f.opts(expectedConfirmation(f, before.data)), nil)
	if err == nil || result.Code == contract.CodeOK {
		t.Fatal("restore reported success even though the CLI state directory could not be resolved")
	}
	requireUnchanged(t, f.live(), before)
}

func TestMaintenanceBackupMidCopyInterruption(t *testing.T) {
	f := newRestoreFixture(t)
	state, err := inspectMaintenanceDB(f.live(), migrate.Families(), false)
	maintenanceOK(t, err)
	orig := copyMaintenanceBytes
	interruption := errors.New("interrupted during backup copy")
	copyMaintenanceBytes = func(dst io.Writer, src io.Reader) (int64, error) {
		n, err := io.CopyN(dst, src, 128)
		maintenanceOK(t, err)
		matches, err := filepath.Glob(filepath.Join(f.root, maintenanceDB+".replaced-*"))
		maintenanceOK(t, err)
		if len(matches) != 0 {
			t.Error("a partial rollback backup is visible under its final name")
		}
		return n, interruption
	}
	t.Cleanup(func() { copyMaintenanceBytes = orig })
	_, err = backupMaintenanceDB(f.root, state, time.Now())
	if !errors.Is(err, interruption) {
		t.Fatal("backup did not stop on the injected interruption")
	}
}

func TestRestoreCorruptLiveFallbackHashFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fixture requires POSIX permission bits")
	}
	f := newRestoreFixture(t)
	corrupt := []byte("corrupt database")
	maintenanceOK(t, platform.WriteAtomic(f.live(), corrupt, 0600))
	maintenanceOK(t, os.Chmod(f.live(), 0644))
	if _, err := rollbackFileHash(f.root, maintenanceDB); err == nil || errors.Is(err, keylayout.ErrUnknownFamily) {
		t.Fatalf("fallback hash error = %v, want an error distinct from the inspection error", err)
	}
	families := migrate.Families()
	checkpoint := restoreCheckpoint
	t.Cleanup(func() { restoreCheckpoint = checkpoint })
	restoreCheckpoint = func(step int) error {
		if step == 2 {
			// The snapshot has been verified. Fail live inspection before it opens the file.
			owner, _, _ := strings.Cut(families[0].Name, "/")
			families[0].Name = owner + "/unknown-test-family"
		}
		return nil
	}
	before, err := os.ReadDir(f.root)
	maintenanceOK(t, err)
	operatorBefore, err := os.ReadFile(filepath.Join(f.root, operatorBearer))
	maintenanceOK(t, err)
	handler := ControllerRestore(families, func(*storage.Store, ResetInput) (ResetResult, error) {
		t.Fatal("failed fallback reached reset")
		return ResetResult{}, nil
	})
	_, err = handler(t.Context(), f.opts(expectedConfirmation(f, corrupt)), nil)
	if !errors.Is(err, keylayout.ErrUnknownFamily) {
		t.Fatalf("restore error = %v, want inspection error wrapping %v", err, keylayout.ErrUnknownFamily)
	}
	requireNoMaintenanceTemps(t, f.root)
	after, err := os.ReadDir(f.root)
	maintenanceOK(t, err)
	liveAfter, err := os.ReadFile(f.live())
	maintenanceOK(t, err)
	operatorAfter, err := os.ReadFile(filepath.Join(f.root, operatorBearer))
	maintenanceOK(t, err)
	if !bytes.Equal(liveAfter, corrupt) || !bytes.Equal(operatorAfter, operatorBefore) ||
		!slices.EqualFunc(before, after, func(a, b os.DirEntry) bool { return a.Name() == b.Name() }) {
		t.Fatal("failed fallback changed live bytes or published a backup")
	}
}
