package run

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/storage/keylayout"
	bolt "go.etcd.io/bbolt"
)

const (
	projectFamily = "projects"
	projectBucket = "governance"
	projectKey    = "example-project"
	deadlineValue = `{"schema_version":1}`
	deadlineText  = "2030-01-01T00:00:00.000Z"
)

type storeCases map[string]*model.Vector

func loadStoreCases(t *testing.T) (*model.Package, storeCases) {
	t.Helper()
	pkg, findings := load.Load(filepath.Join("testdata", "storepkg"))
	if len(findings) != 0 {
		t.Fatalf("store package findings: %v", findings)
	}
	cases := make(storeCases)
	for _, suite := range pkg.Suites {
		for i := range suite.Vectors {
			v := &suite.Vectors[i]
			cases[v.ID] = v
		}
	}
	return pkg, cases
}

func storeExecutor(t *testing.T) (*executor, string, storeCases) {
	t.Helper()
	pkg, cases := loadStoreCases(t)
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	x := workspaceExecutor(t, dir)
	x.schemas = newSchemaCheck(pkg)
	x.vars.seed(map[string]match.Value{"root": {V: root}})
	return x, root, cases
}

func (cases storeCases) run(t *testing.T, x *executor, id string, indexes ...int) {
	t.Helper()
	if err := cases.execute(t, x, id, indexes...); err != nil {
		t.Fatal(err)
	}
}

func (cases storeCases) execute(t *testing.T, x *executor, id string, indexes ...int) error {
	t.Helper()
	v := cases[id]
	if v == nil {
		t.Fatalf("missing store vector %q", id)
	}
	steps := v.Steps
	if len(indexes) > 0 {
		steps = make([]model.Step, 0, len(indexes))
		for _, i := range indexes {
			steps = append(steps, v.Steps[i])
		}
	}
	return x.runSteps(t.Context(), steps, nil, v.Pointer)
}

func (cases storeCases) fail(t *testing.T, x *executor, id, reason string) string {
	t.Helper()
	err := cases.execute(t, x, id)
	pointer := cases[id].Steps[0].Pointer + ": "
	if err == nil || !strings.HasPrefix(err.Error(), pointer) || !strings.Contains(err.Error(), reason) {
		t.Fatalf("vector %q: got %v, want failure at %scontaining %q", id, err, pointer, reason)
	}
	t.Logf("Expected failure: %s", err)
	return err.Error()
}

func (cases storeCases) body(id string, record int) []byte {
	return cases[id].Steps[0].Store.Records[record].Body
}

func openTestStore(t *testing.T, root string, readOnly bool) *bolt.DB {
	t.Helper()
	db, err := bolt.Open(filepath.Join(root, "store.db"), 0600, &bolt.Options{
		ReadOnly: readOnly, Timeout: 250 * time.Millisecond,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func closeTestStore(t *testing.T, db *bolt.DB) {
	t.Helper()
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
}

func seedTestStore(t *testing.T, root, bucket, family string, records ...storedRecord) {
	t.Helper()
	db := openTestStore(t, root, false)
	defer closeTestStore(t, db)
	if err := db.Update(func(tx *bolt.Tx) error {
		top, err := tx.CreateBucketIfNotExists([]byte(bucket))
		if err != nil {
			return err
		}
		nested, err := top.CreateBucketIfNotExists([]byte(family))
		if err != nil {
			return err
		}
		for _, record := range records {
			// Use the same key codec as the stopped-store adapter.
			key, err := keylayout.Encode(bucket, family, record.key)
			if err != nil {
				return err
			}
			if err := nested.Put(key, record.raw); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func readTestStore(t *testing.T, root, bucket, family string) [][]byte {
	t.Helper()
	db := openTestStore(t, root, true)
	defer closeTestStore(t, db)
	var records [][]byte
	if err := db.View(func(tx *bolt.Tx) error {
		top := tx.Bucket([]byte(bucket))
		if top == nil {
			return nil
		}
		nested := top.Bucket([]byte(family))
		if nested == nil {
			return nil
		}
		return nested.ForEach(func(_, raw []byte) error {
			records = append(records, bytes.Clone(raw))
			return nil
		})
	}); err != nil {
		t.Fatal(err)
	}
	return records
}

func projectRecord(key string, raw []byte) storedRecord {
	return storedRecord{key: []any{key}, raw: raw}
}

func TestStorePreflight(t *testing.T) {
	_, cases := loadStoreCases(t)
	for _, goos := range []string{"linux", "windows"} {
		v := cases["round-trip"]
		if reason, pending := Preflight(nil, v, Managed, goos); pending || reason != "" {
			t.Errorf("%s managed: got %q, %t", goos, reason, pending)
		}
		for _, step := range v.Steps {
			single := &model.Vector{Steps: []model.Step{step}}
			if reason, pending := Preflight(nil, single, External, goos); !pending || reason != "managed-only" {
				t.Errorf("%s external %s: got %q, %t", goos, step.Kind, reason, pending)
			}
		}
	}
}

func TestStoreFrozenNotPending(t *testing.T) {
	pkg, findings := load.Load(filepath.Join("..", "..", "..", "docs", "design", "slice-1-contracts"))
	if len(findings) != 0 {
		t.Fatalf("frozen package findings: %v", findings)
	}
	var count, storePending int
	for _, suite := range pkg.Suites {
		for i := range suite.Vectors {
			v := &suite.Vectors[i]
			count++
			setup := suite.Setup
			if v.Setup != nil {
				setup = *v.Setup
			}
			chain, ok := fixtureChain(pkg, setup)
			if !ok {
				t.Fatalf("unresolved fixture for %s", v.ID)
			}
			if reason, _ := Preflight(chain, v, Managed, "linux"); reason == "store" {
				storePending++
				t.Errorf("store pending: %s", v.ID)
			}
		}
	}
	if count == 0 {
		t.Fatal("empty frozen vector list")
	}
	t.Logf("Frozen vectors checked: %d; store pending: %d", count, storePending)
}

func TestStoreRoundTripRealFile(t *testing.T) {
	x, root, cases := storeExecutor(t)
	seedTestStore(t, root, projectBucket, projectFamily)
	cases.run(t, x, "round-trip", 0)
	// An exclusive open between steps proves the write released the file.
	closeTestStore(t, openTestStore(t, root, false))
	cases.run(t, x, "round-trip", 1)
	// An exclusive open after the read proves the shared handle closed too.
	closeTestStore(t, openTestStore(t, root, false))
}

func TestStoreWriteRecordCanonical(t *testing.T) {
	x, root, cases := storeExecutor(t)
	seedTestStore(t, root, projectBucket, projectFamily)
	cases.fail(t, x, "fractional", "store record numbers must be plain integers")
	if n := len(readTestStore(t, root, projectBucket, projectFamily)); n != 0 {
		t.Fatalf("fractional record wrote %d entries", n)
	}
	cases.run(t, x, "record-canonical")
	want := `{"created_at":"2030-01-01T00:00:00.000Z","enabled":true,"extra":{"𐀀":[true,null],"":0},"generation":1,"id":"example-<&\u0001\b\t\n\f\r` +
		"\u2028\u2029" + `","last_change":{"actor":"example-actor","by":"command","name":"configure"},"revision":1,"schema_version":1,"updated_at":"2030-01-01T00:00:00.000Z"}`
	got := readTestStore(t, root, projectBucket, projectFamily)
	if len(got) != 1 || string(got[0]) != want {
		t.Fatalf("canonical record: got %q, want %q", got, want)
	}
}

type canonicalisingStore struct{ storeAccess }
type canonicalisingHandle struct{ storeHandle }

func (s canonicalisingStore) open(root string, write bool) (storeHandle, error) {
	h, err := s.storeAccess.open(root, write)
	if err != nil {
		return nil, err
	}
	return canonicalisingHandle{h}, nil
}

func (h canonicalisingHandle) put(bucket, family string, key []any, raw []byte) error {
	raw, err := canonicalStoreRecord(raw)
	if err != nil {
		return err
	}
	return h.storeHandle.put(bucket, family, key, raw)
}

func TestStoreWriteRawTextVerbatim(t *testing.T) {
	for _, control := range []bool{false, true} {
		name := "verbatim"
		if control {
			name = "canonicalising-control"
		}
		t.Run(name, func(t *testing.T) {
			x, root, cases := storeExecutor(t)
			if control {
				x.state("store.access", func() any { return canonicalisingStore{bboltStore{}} })
			}
			seedTestStore(t, root, "storage", "meta")
			cases.run(t, x, "raw-text")
			want := *cases["raw-text"].Steps[0].StoreWrite.RawText
			got := readTestStore(t, root, "storage", "meta")
			if len(got) != 1 {
				t.Fatalf("expected 1 record, found %d", len(got))
			}
			var mismatch error
			if string(got[0]) != want {
				mismatch = fmt.Errorf("%s: raw_text byte-for-byte check failed", cases["raw-text"].Steps[0].Pointer)
			}
			if control {
				if mismatch == nil || string(got[0]) != `{"format_version":0,"id":"meta"}` {
					t.Fatal("canonicalising control did not produce the expected mismatch")
				}
				t.Logf("Expected failure: %s", mismatch)
			} else if mismatch != nil {
				t.Fatal(mismatch)
			}
		})
	}
}

func TestStoreWriteSchemaValid(t *testing.T) {
	x, root, cases := storeExecutor(t)
	seedTestStore(t, root, projectBucket, projectFamily)
	cases.run(t, x, "raw-text")
	got := readTestStore(t, root, "storage", "meta")
	if len(got) != 1 || x.schemas(storeSchema("storage", "meta"), got[0]) == nil {
		t.Fatal("expected the schema-invalid raw_text to survive the write")
	}
	cases.fail(t, x, "schema-invalid-write", storeSchema(projectBucket, projectFamily))
	if n := len(readTestStore(t, root, projectBucket, projectFamily)); n != 0 {
		t.Fatalf("rejected record wrote %d entries", n)
	}
	cases.run(t, x, "schema-invalid-write-allowed")
	got = readTestStore(t, root, projectBucket, projectFamily)
	if len(got) != 1 || x.schemas(storeSchema(projectBucket, projectFamily), got[0]) == nil {
		t.Fatal("expected the schema-invalid record to survive the write")
	}
}

func TestStoreDeadlineKeyExact(t *testing.T) {
	x, root, cases := storeExecutor(t)
	deadline, err := time.Parse(time.RFC3339, deadlineText)
	if err != nil {
		t.Fatal(err)
	}
	x.vars.commit(map[string]match.Value{
		"deadline": {V: deadlineText},
		"next":     {V: deadline.Add(time.Millisecond).Format(time.RFC3339Nano)},
	})
	seedTestStore(t, root, "membership", "deadlines", storedRecord{
		key: []any{uint64(deadline.UnixMilli()), "session_lease", "s-example0000000000000000001"},
		raw: []byte(deadlineValue),
	})
	cases.run(t, x, "deadline-exact")
	cases.fail(t, x, "deadline-adjacent-wrong", "expected 1 records, found 0")
	cases.run(t, x, "deadline-adjacent-zero")
}

type fakeStore struct {
	records map[[2]string]map[string]storedRecord
	puts    []storedRecord
}

func (*fakeStore) layout(bucket, family string) ([]keylayout.PartKind, error) {
	return keylayout.Layout(bucket, family)
}

func (s *fakeStore) open(string, bool) (storeHandle, error) { return s, nil }

func (s *fakeStore) scan(bucket, family string) ([]storedRecord, error) {
	records := s.records[[2]string{bucket, family}]
	keys := make([]string, 0, len(records))
	for key := range records {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	out := make([]storedRecord, 0, len(records))
	for _, key := range keys {
		out = append(out, records[key])
	}
	return out, nil
}

func (s *fakeStore) put(bucket, family string, key []any, raw []byte) error {
	for _, part := range key {
		if part == nil || part == "" {
			panic("store put received an empty key part")
		}
	}
	encoded, err := keylayout.Encode(bucket, family, key)
	if err != nil {
		return err
	}
	familyKey := [2]string{bucket, family}
	if s.records[familyKey] == nil {
		s.records[familyKey] = make(map[string]storedRecord)
	}
	record := storedRecord{key: slices.Clone(key), raw: bytes.Clone(raw)}
	s.records[familyKey][string(encoded)] = record
	s.puts = append(s.puts, record)
	return nil
}

func (*fakeStore) close() error { return nil }

func TestStoreNullKeyPart(t *testing.T) {
	x, root, cases := storeExecutor(t)
	seedTestStore(t, root, projectBucket, projectFamily)
	fake := &fakeStore{records: make(map[[2]string]map[string]storedRecord)}
	for i, key := range []string{"example-a", "example-b"} {
		if err := fake.put(projectBucket, projectFamily, []any{key}, cases.body("null-key-part", i)); err != nil {
			t.Fatal(err)
		}
	}
	fake.puts = nil
	x.state("store.access", func() any { return fake })
	cases.run(t, x, "null-key-part")
	if len(fake.puts) != 0 {
		t.Fatalf("read passed %d keys to put", len(fake.puts))
	}
}

func TestStoreWrongCount(t *testing.T) {
	x, root, cases := storeExecutor(t)
	seedTestStore(t, root, projectBucket, projectFamily,
		projectRecord("example-b", cases.body("right-count", 1)),
		projectRecord("example-a", cases.body("right-count", 0)))
	cases.run(t, x, "right-count")
	cases.fail(t, x, "wrong-count", "expected 1 records, found 2")
}

func TestStoreWrongValue(t *testing.T) {
	x, root, cases := storeExecutor(t)
	seedTestStore(t, root, projectBucket, projectFamily, projectRecord(projectKey, cases.body("right-value", 0)))
	cases.run(t, x, "right-value")
	reason := cases.fail(t, x, "wrong-value", "string differs")
	for _, sentinel := range []string{"actual-sentinel", "expected-sentinel"} {
		if strings.Contains(reason, sentinel) {
			t.Fatal("store mismatch revealed a record value")
		}
	}
}

func TestStoreSchemaInvalidRecord(t *testing.T) {
	x, root, cases := storeExecutor(t)
	seedTestStore(t, root, projectBucket, projectFamily, projectRecord(projectKey, cases.body("schema-valid-record", 0)))
	cases.run(t, x, "schema-valid-record")
	invalid := cases["schema-invalid-write"].Steps[0].StoreWrite.Record
	seedTestStore(t, root, projectBucket, projectFamily, projectRecord(projectKey, invalid))
	cases.fail(t, x, "schema-invalid-record", storeSchema(projectBucket, projectFamily))
}

func TestStoreWhere(t *testing.T) {
	x, root, cases := storeExecutor(t)
	seedTestStore(t, root, projectBucket, projectFamily,
		projectRecord(projectKey, cases.body("where-in-order", 1)),
		projectRecord("example-b", cases.body("right-count", 1)),
		projectRecord("example-a", cases.body("where-in-order", 0)))
	cases.run(t, x, "where-in-order")
	cases.run(t, x, "where-missing")
	cases.fail(t, x, "where-out-of-order", "string differs")
}

type unopenedStore struct{ storeAccess }

func (unopenedStore) open(string, bool) (storeHandle, error) {
	panic("unexpected store open")
}

func TestStoreRefusesRunningServer(t *testing.T) {
	t.Run("held-lock", func(t *testing.T) {
		x, root, cases := storeExecutor(t)
		seedTestStore(t, root, projectBucket, projectFamily, projectRecord(projectKey, cases.body("guards-read", 0)))
		db := openTestStore(t, root, false)
		start := time.Now()
		cases.fail(t, x, "guards-read", "store lock is held")
		if elapsed := time.Since(start); elapsed > 5*time.Second {
			t.Fatalf("lock wait took %s", elapsed)
		}
		closeTestStore(t, db)
		cases.run(t, x, "guards-read")
	})

	t.Run("live-child", func(t *testing.T) {
		x, root, cases := storeExecutor(t)
		seedTestStore(t, root, projectBucket, projectFamily, projectRecord(projectKey, cases.body("guards-read", 0)))
		cases.run(t, x, "guards-read")
		// Use another executor so injection occurs before its first store access.
		pkg, _ := loadStoreCases(t)
		x = workspaceExecutor(t, x.tmp)
		x.vars.seed(map[string]match.Value{"root": {V: root}})
		x.schemas = newSchemaCheck(pkg)
		x.state("store.access", func() any { return unopenedStore{bboltStore{}} })
		binary, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		child := exec.Command(binary, "-test.run=^TestStoreChild$", "--", storeChildArg)
		child.Dir = x.tmp
		// The child gets only its marker, not the parent's environment.
		child.Env = []string{storeChildEnv + "=1"}
		var output bytes.Buffer
		child.Stdout, child.Stderr = &output, &output
		stdin, err := child.StdinPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := child.Start(); err != nil {
			_ = stdin.Close()
			t.Fatal(err)
		}
		server := &serverProcess{child: child, done: make(chan struct{})}
		t.Cleanup(func() {
			_ = stdin.Close()
			select {
			case <-server.done:
			case <-time.After(10 * time.Second):
				if err := child.Process.Kill(); err != nil {
					t.Errorf("kill store child: %v", err)
				}
				select {
				case <-server.done:
				case <-time.After(10 * time.Second):
					t.Error("store child did not exit after kill")
					return
				}
			}
			// done is closed after Wait, which finishes copying the output.
			if code := child.ProcessState.ExitCode(); code != 0 {
				t.Errorf("store child exited %d: %q", code, output.String())
			} else if !strings.Contains(output.String(), storeChildAck) {
				t.Errorf("store child did not receive the token after both checks: %q", output.String())
			}
		})
		go func() {
			_ = child.Wait()
			close(server.done)
		}()
		x.server = server
		cases.fail(t, x, "guards-read", "server is running")
		cases.fail(t, x, "guards-write", "server is running")
		// The child acknowledges this token only if it was still reading.
		if _, err := io.WriteString(stdin, storeChildToken); err != nil {
			t.Fatalf("store child exited before both checks finished: %v", err)
		}
	})
}

// The re-executed test binary that stands in for a running server in
// TestStoreRefusesRunningServer carries both the environment marker and
// the trailing argument, so an exported marker alone changes nothing.
const (
	storeChildEnv   = "AGENT_BUS_STORE_CHILD"
	storeChildArg   = "agent-bus-store-child"
	storeChildToken = "checks-done"
	storeChildAck   = "store child received checks-done"
)

func isStoreChild() bool {
	return os.Getenv(storeChildEnv) == "1" && os.Args[len(os.Args)-1] == storeChildArg
}

func TestStoreChild(t *testing.T) {
	if !isStoreChild() {
		t.Skip("runs only as the live-child server stand-in")
	}
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		t.Fatal(err)
	}
	if string(input) == storeChildToken {
		fmt.Println(storeChildAck)
	}
}

func TestStoreRootConfinement(t *testing.T) {
	x, root, cases := storeExecutor(t)
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.Mkdir(outside, 0700); err != nil {
		t.Fatal(err)
	}
	original := cases.body("guards-read", 0)
	seedTestStore(t, root, projectBucket, projectFamily, projectRecord(projectKey, original))
	seedTestStore(t, outside, projectBucket, projectFamily, projectRecord(projectKey, original))
	cases.run(t, x, "guards-read")
	cases.run(t, x, "guards-write")
	for _, name := range []string{"outside", "parent", "root-symlink", "file-symlink", "file-directory"} {
		t.Run(name, func(t *testing.T) {
			badRoot, reason := outside, "store root is outside the vector workspace"
			switch name {
			case "parent":
				rel, err := filepath.Rel(x.tmp, outside)
				if err != nil {
					t.Fatal(err)
				}
				// Keep the parent segment in the supplied path.
				badRoot = x.tmp + string(filepath.Separator) + rel
			case "root-symlink":
				badRoot = filepath.Join(x.tmp, "root-link")
				makeStoreSymlink(t, outside, badRoot)
			case "file-symlink", "file-directory":
				badRoot = filepath.Join(x.tmp, name)
				if err := os.Mkdir(badRoot, 0700); err != nil {
					t.Fatal(err)
				}
				reason = "store.db is not a regular file"
				path := filepath.Join(badRoot, "store.db")
				if name == "file-symlink" {
					makeStoreSymlink(t, filepath.Join(outside, "store.db"), path)
				} else if err := os.Mkdir(path, 0700); err != nil {
					t.Fatal(err)
				}
			}
			x.vars.commit(map[string]match.Value{"root": {V: badRoot}})
			cases.fail(t, x, "guards-read", reason)
			cases.fail(t, x, "guards-write", reason)
			got := readTestStore(t, outside, projectBucket, projectFamily)
			if len(got) != 1 || !bytes.Equal(got[0], original) {
				t.Fatal("outside store changed")
			}
		})
	}
}

func makeStoreSymlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		if runtime.GOOS == "windows" {
			t.Skip("symlinks are unavailable")
		}
		t.Fatal(err)
	}
}

func TestStoreMissingStore(t *testing.T) {
	x, root, cases := storeExecutor(t)
	path := filepath.Join(root, "store.db")
	cases.fail(t, x, "guards-read", "store.db is missing or empty")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("expected no store.db, stat returned %v", err)
	}
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
	cases.fail(t, x, "guards-read", "store.db is missing or empty")
	if info, err := os.Stat(path); err != nil || info.Size() != 0 {
		t.Fatalf("expected an empty store.db, stat returned %v, %v", info, err)
	}
	seedTestStore(t, root, projectBucket, projectFamily, projectRecord(projectKey, cases.body("guards-read", 0)))
	cases.run(t, x, "guards-read")
}

func TestStoreRejectsInvalidKey(t *testing.T) {
	x, root, cases := storeExecutor(t)
	seedTestStore(t, root, projectBucket, projectFamily)
	for _, raw := range []string{`null`, `""`, `3`} {
		step := cases["guards-write"].Steps[0]
		step.StoreWrite.Key = []json.RawMessage{json.RawMessage(raw)}
		err := handleStoreWrite(t.Context(), x, step, nil, "")
		if err == nil || !strings.Contains(err.Error(), "key part 0") {
			t.Errorf("invalid write key %s: %v", raw, err)
		}
	}
}

// A malformed database key can carry a secret. Storage errors reach the report
// as plaintext (Put) or reversible hex (decode), so the seam must drop them.
func TestStoreDiagnosticsAreValueFree(t *testing.T) {
	const sentinel = "synthetic-marker-store-key"
	forms := []string{sentinel, hex.EncodeToString([]byte(sentinel))}
	assertFree := func(t *testing.T, label, text string) {
		t.Helper()
		for _, form := range forms {
			if strings.Contains(text, form) {
				t.Fatalf("%s exposed the sentinel %q", label, form)
			}
		}
	}
	t.Run("seam", func(t *testing.T) {
		for _, cause := range []error{
			fmt.Errorf("governance/projects key %x: trailing bytes", []byte(sentinel)),
			fmt.Errorf("governance/projects key %v: broken", []any{sentinel}),
		} {
			err := storeSeamError("scan store", cause)
			if err == nil || errors.Unwrap(err) != nil {
				t.Fatalf("got %v, want a value-free unwrapped error", err)
			}
			assertFree(t, "seam error", err.Error())
		}
	})
	t.Run("report", func(t *testing.T) {
		x, root, cases := storeExecutor(t)
		seedTestStore(t, root, projectBucket, projectFamily, projectRecord(projectKey, cases.body("guards-read", 0)))
		// Plant a record whose key cannot decode and holds the sentinel.
		db := openTestStore(t, root, false)
		if err := db.Update(func(tx *bolt.Tx) error {
			return tx.Bucket([]byte(projectBucket)).Bucket([]byte(projectFamily)).Put([]byte(sentinel+"\x00"), []byte("{}"))
		}); err != nil {
			t.Fatal(err)
		}
		closeTestStore(t, db)
		err := cases.execute(t, x, "guards-read")
		if err == nil {
			t.Fatal("expected a scan failure")
		}
		result := VectorResult{ID: "guards-read", Outcome: "failed", Reason: err.Error()}
		data, jerr := json.Marshal(Report{Failed: 1, Total: 1, Results: []VectorResult{result}})
		if jerr != nil {
			t.Fatal(jerr)
		}
		text := fmt.Sprintf("%s %s %s", result.Outcome, result.ID, result.Reason)
		assertFree(t, "text report", text)
		assertFree(t, "json report", string(data))
		if !strings.Contains(text, "scan store failed") {
			t.Fatalf("unexpected reason %q", text)
		}
	})
}
