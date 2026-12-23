package status

import (
	"encoding/json"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"runtime"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var abortStatusUpdate = errors.New("abort status update")

func requireNoStatusError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

type statusFixture struct {
	t        *testing.T
	root     string
	store    *storage.Store
	families []storage.Family
}

func newStatusFixture(t *testing.T, extra ...storage.Family) *statusFixture {
	root := t.TempDir()
	families := append(Families(), extra...)
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, families, nil)
	requireNoStatusError(t, err)
	f := &statusFixture{t, root, store, families}
	t.Cleanup(func() { requireNoStatusError(t, f.store.Close()) })
	return f
}

func (f *statusFixture) reopen() {
	f.t.Helper()
	requireNoStatusError(f.t, f.store.Close())
	next, err := storage.Open(f.root, f.families, storage.Options{})
	requireNoStatusError(f.t, err)
	f.store = next
}

func counterValue(t *testing.T, s *Service, tx *storage.Tx, name string) uint64 {
	t.Helper()
	raw, found, err := s.owned.In(tx).Get(countersFamily, []any{name})
	requireNoStatusError(t, err)
	if !found {
		return 0
	}
	var record counterRecord
	requireNoStatusError(t, json.Unmarshal(raw, &record))
	return record.Value
}

func checkCounter(t *testing.T, store *storage.Store, s *Service, name string, want uint64) {
	t.Helper()
	requireNoStatusError(t, store.View(func(tx *storage.Tx) error {
		if got := counterValue(t, s, tx, name); got != want {
			t.Errorf("%s = %d, want %d", name, got, want)
		}
		return nil
	}))
}

func storeGeneration(t *testing.T, store *storage.Store) uint64 {
	t.Helper()
	var generation uint64
	requireNoStatusError(t, store.View(func(tx *storage.Tx) error {
		generation = tx.Generation()
		return nil
	}))
	return generation
}

func writeWithCounters(s *Service, tx *storage.Tx) error {
	if err := s.FlushCounters(tx); err != nil {
		return err
	}
	return seedWake(s, tx, testSession, wakeReadiness, observationFixtureID(1), testTime)
}

func TestCounterFlushNeedsDomainWrite(t *testing.T) {
	f := newStatusFixture(t)
	s := New(f.store.Owner("status"), nil, Deps{Root: f.root})
	generation := storeGeneration(t, f.store)
	requireNoStatusError(t, f.store.View(s.LoadCounters))
	s.Count("requests.ok", 2)
	requireNoStatusError(t, f.store.Update(s.FlushCounters))
	checkCounter(t, f.store, s, "server.starts", 0)
	checkCounter(t, f.store, s, "requests.ok", 0)
	if storeGeneration(t, f.store) != generation {
		t.Fatal("a no-op advanced generation")
	}

	update := func(tx *storage.Tx) error { return writeWithCounters(s, tx) }
	err := f.store.Update(func(tx *storage.Tx) error {
		requireNoStatusError(t, update(tx))
		tx.OnCommitting(func(tx *storage.Tx) error {
			if got := counterValue(t, s, tx, "requests.ok"); got != 2 {
				t.Errorf("staged counter = %d, want 2", got)
			}
			return abortStatusUpdate
		})
		return nil
	})
	if !errors.Is(err, abortStatusUpdate) {
		t.Fatalf("rollback error = %v", err)
	}
	checkCounter(t, f.store, s, "requests.ok", 0)
	requireNoStatusError(t, f.store.Update(func(tx *storage.Tx) error {
		requireNoStatusError(t, update(tx))
		tx.OnCommitting(func(tx *storage.Tx) error {
			counted := make(chan struct{})
			go func() {
				s.Count("requests.ok", 3)
				close(counted)
			}()
			<-counted
			if len(tx.Rules()) != 0 {
				t.Error("flush added a rule")
			}
			return nil
		})
		return nil
	}))
	checkCounter(t, f.store, s, "requests.ok", 2)
	checkCounter(t, f.store, s, "server.starts", 1)
	if storeGeneration(t, f.store) != generation+1 {
		t.Fatal("domain write and counter flush must share one generation")
	}
	requireNoStatusError(t, f.store.Update(update))
	checkCounter(t, f.store, s, "requests.ok", 5)
}

func TestCarryAcrossCommitAndRestart(t *testing.T) {
	f := newStatusFixture(t)
	deps := Deps{Root: f.root}
	s := New(f.store.Owner("status"), nil, deps)
	s.Count("requests.refused", 4)
	requireNoStatusError(t, s.WriteCarry())
	path := s.carryPath()
	info, err := os.Stat(path)
	requireNoStatusError(t, err)
	if runtime.GOOS != "windows" && info.Mode().Perm() != 0o600 {
		t.Fatalf("carry mode = %o", info.Mode().Perm())
	}

	f.reopen()
	s = New(f.store.Owner("status"), nil, deps)
	requireNoStatusError(t, f.store.View(s.LoadCounters))
	firstID := s.carry.ID
	s.Count("requests.refused", 2)
	requireNoStatusError(t, s.WriteCarry())
	raw, err := os.ReadFile(path)
	requireNoStatusError(t, err)

	f.reopen()
	s = New(f.store.Owner("status"), nil, deps)
	requireNoStatusError(t, f.store.View(s.LoadCounters))
	batchID := s.carry.ID
	if batchID == firstID {
		t.Fatal("graceful replacement reused the batch ID")
	}
	err = f.store.Update(func(tx *storage.Tx) error {
		requireNoStatusError(t, writeWithCounters(s, tx))
		tx.OnCommitting(func(*storage.Tx) error { return abortStatusUpdate })
		return nil
	})
	if !errors.Is(err, abortStatusUpdate) {
		t.Fatalf("rollback error = %v", err)
	}
	checkCounter(t, f.store, s, "carry."+batchID, 0)
	checkCounter(t, f.store, s, "requests.refused", 0)

	f.reopen()
	s = New(f.store.Owner("status"), nil, deps)
	requireNoStatusError(t, f.store.View(s.LoadCounters))
	requireNoStatusError(t, f.store.Update(func(tx *storage.Tx) error { return writeWithCounters(s, tx) }))
	checkCounter(t, f.store, s, "carry."+batchID, 1)
	checkCounter(t, f.store, s, "requests.refused", 6)
	checkCounter(t, f.store, s, "server.starts", 2)
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("commit did not retire the carry file")
	}

	// Restore the published file to model a crash after commit and before unlink.
	requireNoStatusError(t, os.WriteFile(path, raw, 0o600))
	f.reopen()
	s = New(f.store.Owner("status"), nil, deps)
	requireNoStatusError(t, f.store.View(s.LoadCounters))
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("startup did not remove the applied carry file")
	}
	requireNoStatusError(t, f.store.Update(func(tx *storage.Tx) error { return writeWithCounters(s, tx) }))
	checkCounter(t, f.store, s, "requests.refused", 6)
	checkCounter(t, f.store, s, "server.starts", 3)

	s.Count("requests.refused", 3)
	requireNoStatusError(t, s.WriteCarry())
	f.reopen()
	s = New(f.store.Owner("status"), nil, deps)
	requireNoStatusError(t, f.store.View(s.LoadCounters))
	nextID := s.carry.ID
	requireNoStatusError(t, f.store.Update(func(tx *storage.Tx) error { return writeWithCounters(s, tx) }))
	checkCounter(t, f.store, s, "carry."+batchID, 0)
	checkCounter(t, f.store, s, "carry."+nextID, 1)
	checkCounter(t, f.store, s, "requests.refused", 9)
}

func TestLoadCountersUsesDeleteSharingReader(t *testing.T) {
	// The platform reader is equivalent to os.ReadFile on Linux. Check the
	// call site here so Linux also guards the Windows sharing choice.
	file, err := parser.ParseFile(token.NewFileSet(), "counters.go", nil, 0)
	requireNoStatusError(t, err)
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "LoadCounters" {
			continue
		}
		var usesPlatformReader bool
		ast.Inspect(fn.Body, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			if selector, ok := call.Fun.(*ast.SelectorExpr); ok && selector.Sel.Name == "ReadFile" {
				pkg, _ := selector.X.(*ast.Ident)
				usesPlatformReader = pkg != nil && pkg.Name == "platform"
			}
			return true
		})
		if usesPlatformReader {
			return
		}
	}
	t.Fatal("LoadCounters must read the carry file with platform.ReadFile")
}

func TestCarryDropsUnknownCountersAndMarksBatchApplied(t *testing.T) {
	f := newStatusFixture(t)
	deps := Deps{Root: f.root}
	s := New(f.store.Owner("status"), nil, deps)
	const batch = "0123456789abcdef0123456789abcdef"
	const unknown = "example.future_counter"
	raw, err := json.Marshal(carryFile{Version: 1, Batch: batch, Counts: map[string]uint64{"requests.ok": 4, unknown: 7}})
	requireNoStatusError(t, err)
	requireNoStatusError(t, os.WriteFile(s.carryPath(), raw, 0o600))
	requireNoStatusError(t, f.store.View(s.LoadCounters))
	requireNoStatusError(t, f.store.Update(func(tx *storage.Tx) error { return writeWithCounters(s, tx) }))
	checkCounter(t, f.store, s, "requests.ok", 4)
	checkCounter(t, f.store, s, unknown, 0)
	checkCounter(t, f.store, s, "carry."+batch, 1)
	if _, err := os.Stat(s.carryPath()); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("commit did not retire the mixed carry file")
	}
}

func TestCarryRejectsInvalidContents(t *testing.T) {
	f := newStatusFixture(t)
	s := New(f.store.Owner("status"), nil, Deps{Root: f.root})
	const prefix = `{"schema_version":1,"batch":"0123456789abcdef0123456789abcdef","counts":`
	for _, suffix := range []string{
		`{}}` + `{}`, `null}`, `{},"extra":0}`,
		`{"requests.ok":0}}`, `{"requests.ok":-1}}`, `{"requests.ok":1,"requests.ok":2}}`,
	} {
		requireNoStatusError(t, os.WriteFile(s.carryPath(), []byte(prefix+suffix), 0o600))
		if err := f.store.View(s.LoadCounters); err == nil {
			t.Errorf("accepted malformed carry suffix %q", suffix)
		}
	}
	if len(s.pending) != 0 || s.carry != nil {
		t.Fatal("invalid carry changed counters")
	}
}

func TestDisabledCounterSurvivesCarryAndStoreReopen(t *testing.T) {
	f := newStatusFixture(t)
	deps := Deps{Root: f.root}
	s := New(f.store.Owner("status"), nil, deps)
	const disabled, unknown = "codes.disabled", "codes.example_unknown"
	s.Count(disabled, 2)
	s.Count(unknown, 5)
	requireNoStatusError(t, s.WriteCarry())
	f.reopen()
	s = New(f.store.Owner("status"), nil, deps)
	requireNoStatusError(t, f.store.View(s.LoadCounters))
	if s.carry == nil || s.carry.Counts[disabled] != 2 || len(s.carry.Counts) != 1 {
		t.Fatal("carry lost the disabled counter or accepted the unknown code")
	}
	requireNoStatusError(t, f.store.Update(func(tx *storage.Tx) error { return writeWithCounters(s, tx) }))
	f.reopen()
	s = New(f.store.Owner("status"), nil, deps)
	checkCounter(t, f.store, s, disabled, 2)
	checkCounter(t, f.store, s, unknown, 0)
}

// Risk: a request refused with one of the admin settings codes is not
// counted, so status cannot show how often it happens.
func TestAdminSettingsRefusalsAreCounted(t *testing.T) {
	f := newStatusFixture(t)
	s := New(f.store.Owner("status"), nil, Deps{Root: f.root})
	names := []string{"codes." + string(contract.CodeAdminSettingInExport), "codes." + string(contract.CodeRoleOwnerAmbiguous)}
	for _, name := range names {
		s.Count(name, 1)
	}
	requireNoStatusError(t, f.store.Update(func(tx *storage.Tx) error { return writeWithCounters(s, tx) }))
	for _, name := range names {
		checkCounter(t, f.store, s, name, 1)
	}
}
