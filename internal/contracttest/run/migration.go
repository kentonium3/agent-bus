package run

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

func init() {
	register(registration{"configure_historical_store", withProviderArgs(handleConfigureHistoricalStore), managedOnly})
	register(registration{"store_record_members", withProviderArgs(handleStoreRecordMembers), managedOnly})
	register(registration{"store_record_replace_member", withProviderArgs(handleStoreRecordReplaceMember), managedOnly})
	register(registration{"store_record_digest", withProviderArgs(handleStoreRecordDigest), managedOnly})
	register(registration{"migration_snapshot_inspect", withProviderArgs(handleMigrationSnapshotInspect), managedOnly})
	register(registration{"migration_snapshot_restore", withProviderArgs(handleMigrationSnapshotRestore), managedOnly})
}

type recordFamily struct {
	Bucket string
	Family string
}

type recordSelector struct {
	recordFamily
	Key []json.RawMessage
}

func keyedRecord(access storeAccess, h storeHandle, selector recordSelector) (storedRecord, error) {
	key, err := storeKeyParts(access, selector.Bucket, selector.Family, selector.Key, true)
	if err != nil {
		return storedRecord{}, err
	}
	records, err := h.scan(selector.Bucket, selector.Family)
	if err != nil {
		return storedRecord{}, err
	}
	for _, record := range records {
		if slices.Equal(record.key, key) {
			return record, nil
		}
	}
	return storedRecord{}, errors.New("keyed store record is missing")
}

type recordMembersArgs struct {
	recordSelector
	Where  json.RawMessage
	Count  *int
	Expect json.RawMessage
}

func decodedMembers(raw []byte) (map[string]any, error) {
	doc, err := match.Decode(raw)
	obj, ok := doc.(map[string]any)
	if err != nil || !ok {
		return nil, errors.New("expected a JSON object")
	}
	return obj, nil
}

func assertMembers(raw []byte, expect map[string]any) error {
	doc, err := decodedMembers(raw)
	if err != nil {
		return err
	}
	for member, want := range expect {
		got, ok := doc[member]
		equal, _ := match.Equal(want, got)
		if !ok || !equal {
			return fmt.Errorf("store record member %q differs", member)
		}
	}
	return nil
}

func handleStoreRecordMembers(ctx context.Context, x *executor, args recordMembersArgs) error {
	var expect map[string]any
	if len(args.Expect) != 0 {
		var err error
		expect, err = decodedMembers(args.Expect)
		if err != nil || len(expect) == 0 {
			return errors.New("expected nonempty record members")
		}
	}
	if len(args.Key) != 0 {
		if args.Count != nil || len(args.Where) != 0 || len(expect) == 0 {
			return errors.New("keyed assertion requires expected members only")
		}
		return x.withStore(ctx, false, func(h storeHandle) error {
			record, err := keyedRecord(x.storeAccess(), h, args.recordSelector)
			if err != nil {
				return err
			}
			return assertMembers(record.raw, expect)
		})
	}

	where, err := decodedMembers(args.Where)
	if err != nil || args.Count == nil || *args.Count < 0 {
		return errors.New("filtered assertion requires where and count")
	}
	return x.withStore(ctx, false, func(h storeHandle) error {
		records, err := h.scan(args.Bucket, args.Family)
		if err != nil {
			return err
		}
		count := 0
		for _, record := range records {
			matches, err := storeMatchesWhere(record.raw, where)
			if err != nil {
				return err
			}
			if matches {
				count++
				if len(expect) != 0 {
					if err := assertMembers(record.raw, expect); err != nil {
						return err
					}
				}
			}
		}
		if count != *args.Count {
			return fmt.Errorf("expected %d records, found %d", *args.Count, count)
		}
		return nil
	})
}

type recordReplaceArgs struct {
	recordSelector
	Member        string
	Expect, Value json.RawMessage
}

func handleStoreRecordReplaceMember(ctx context.Context, x *executor, args recordReplaceArgs) error {
	expect, err := match.Decode(args.Expect)
	if err != nil {
		return errors.New("missing expected record member")
	}
	value, err := match.Decode(args.Value)
	if err != nil || args.Member == "" {
		return errors.New("invalid record member replacement")
	}
	return x.withStore(ctx, true, func(h storeHandle) error {
		record, err := keyedRecord(x.storeAccess(), h, args.recordSelector)
		if err != nil {
			return err
		}
		doc, err := decodedMembers(record.raw)
		if err != nil {
			return err
		}
		old, exists := doc[args.Member]
		equal, _ := match.Equal(expect, old)
		if !exists || !equal {
			return errors.New("original store record member differs")
		}
		doc[args.Member] = value
		var out bytes.Buffer
		if err := appendStoreJSON(&out, doc); err != nil {
			return err
		}
		return h.put(args.Bucket, args.Family, record.key, out.Bytes())
	})
}

type recordDigestArgs struct {
	recordSelector
	SHA256Var string `json:"sha256_var"`
}

func handleStoreRecordDigest(ctx context.Context, x *executor, args recordDigestArgs) error {
	return x.withStore(ctx, false, func(h storeHandle) error {
		record, err := keyedRecord(x.storeAccess(), h, args.recordSelector)
		if err != nil {
			return err
		}
		return x.bindOrCompareDigest(args.SHA256Var, fmt.Sprintf("%x", sha256.Sum256(record.raw)), "store record")
	})
}

type historicalStoreArgs struct {
	Secondary string `json:"secondary_executable"`
	Expect    json.RawMessage
}

func handleConfigureHistoricalStore(ctx context.Context, x *executor, args historicalStoreArgs) error {
	if args.Secondary != format2Selector {
		return errors.New("historical configuration requires format_2")
	}
	expect, err := decodedMembers(args.Expect)
	if err != nil || len(expect) != 2 || expect["format_version"] != json.Number("2") || expect["generation"] == nil {
		return errors.New("historical configuration requires expected format 2 and generation")
	}
	binary, err := x.selectCLI(args.Secondary)
	if err != nil {
		return err
	}

	x.serverMu.Lock()
	defer x.serverMu.Unlock()
	if x.serverRunningLocked() {
		return errors.New("server is running")
	}
	if err := x.historicalRoot(); err != nil {
		return err
	}
	root, err := x.openBusRoot()
	if err != nil {
		return err
	}
	defer root.Close()

	// Configure fresh format-2 bytes in a separate root. Keep the running
	// fixture's endpoint and TLS files in place when publishing the stopped store.
	source, err := os.MkdirTemp(x.tmp, "format-2-")
	if err != nil {
		return errors.New("cannot create historical store workspace")
	}
	source = filepath.Join(source, "root")
	result, err := x.runCLIWithBinary(ctx, binary, &model.CLIStep{
		Actor: "operator",
		Argv: []string{"agent-bus", "controller", "configure", "--root", source,
			"--hat", "example-hat", "--origin", origin, "--listen", x.vars.storedString("server.listen"), "--json"},
	}, "")
	if err != nil {
		return err
	}
	if result.Exit != 0 {
		return fmt.Errorf("historical controller configure exited %d", result.Exit)
	}
	var configured struct {
		Data struct {
			OperatorID string `json:"operator_id"`
		}
	}
	if json.Unmarshal(result.Stdout, &configured) != nil || configured.Data.OperatorID == "" {
		return errors.New("historical controller configure omitted the operator ID")
	}
	access := x.storeAccess()
	h, err := access.open(source, false)
	if err != nil {
		return err
	}
	if err := useStore(h, func(h storeHandle) error {
		meta, err := keyedRecord(access, h, recordSelector{recordFamily{"storage", "meta"}, []json.RawMessage{json.RawMessage(`"meta"`)}})
		if err != nil {
			return err
		}
		return assertMembers(meta.raw, expect)
	}); err != nil {
		return err
	}
	db, err := x.workspaceRead(filepath.Join(source, "store.db"))
	if err != nil {
		return errors.New("cannot read historical database")
	}
	bearer, err := x.workspaceRead(filepath.Join(source, "operator.bearer"))
	if err != nil || len(bytes.TrimSpace(bearer)) == 0 {
		return errors.New("cannot read historical operator credential")
	}
	if err := platform.WriteAtomic(filepath.Join(root.Name(), "operator.bearer"), bearer, 0600); err != nil {
		return errors.New("cannot publish historical operator credential")
	}
	if err := replaceStoreFixture(root, db); err != nil {
		return err
	}
	return x.vars.commit(map[string]match.Value{
		"operator.id":     {V: configured.Data.OperatorID},
		"operator.bearer": {V: string(bytes.TrimSuffix(bearer, []byte("\n"))), Secret: true},
	})
}

type migrationSnapshotArgs struct {
	PathVar string `json:"path_var"`
	Expect  struct {
		Count         *int
		FormatVersion int `json:"format_version"`
		Generation    uint64
		Records       []recordDigestArgs
	}
}

func handleMigrationSnapshotInspect(_ context.Context, x *executor, args migrationSnapshotArgs) error {
	expect := args.Expect
	if expect.Count == nil || (*expect.Count != 0 && *expect.Count != 1) {
		return errors.New("invalid migration snapshot count")
	}
	root, err := x.openBusRoot()
	if err != nil {
		return err
	}
	defer root.Close()

	name, err := findMigrationSnapshot(root, *expect.Count)
	if err != nil || name == "" {
		return err
	}
	dir := filepath.Join(root.Name(), "snapshots")
	if args.PathVar != "" {
		value, err := x.vars.Lookup(args.PathVar)
		path, ok := value.V.(string)
		if err != nil || !ok || filepath.Clean(filepath.FromSlash(path)) != filepath.Join(dir, name) {
			return errors.New("migration snapshot path differs")
		}
	}
	manifest, err := migrate.ReadManifest(dir, name)
	if err != nil || manifest.FormatVersion != expect.FormatVersion || manifest.Generation != expect.Generation {
		return errors.New("migration snapshot manifest differs")
	}
	path := filepath.Join("snapshots", name)
	digest, err := fileSHA256(root, path)
	if err != nil || manifest.SHA256 != digest {
		return errors.New("migration snapshot database digest differs from manifest")
	}
	for _, record := range expect.Records {
		body, err := snapshotRecord(root, path, x.storeAccess(), record.recordSelector)
		if err != nil {
			return err
		}
		want, err := x.vars.Lookup(record.SHA256Var)
		if err != nil || want.V != fmt.Sprintf("%x", sha256.Sum256(body)) {
			return errors.New("migration snapshot record digest differs")
		}
	}
	return nil
}

// handleMigrationSnapshotRestore is the operator's rollback: with the server
// stopped, the single migration snapshot replaces store.db.
func handleMigrationSnapshotRestore(_ context.Context, x *executor, _ struct{}) error {
	x.serverMu.Lock()
	defer x.serverMu.Unlock()
	if x.serverRunningLocked() {
		return errors.New("server is running")
	}
	if err := x.historicalRoot(); err != nil {
		return err
	}
	root, err := x.openBusRoot()
	if err != nil {
		return err
	}
	defer root.Close()
	name, err := findMigrationSnapshot(root, 1)
	if err != nil {
		return err
	}
	data, err := x.workspaceRead(filepath.Join(root.Name(), "snapshots", name))
	if err != nil {
		return errors.New("cannot read migration snapshot")
	}
	return replaceStoreFixture(root, data)
}

func findMigrationSnapshot(root *os.Root, count int) (string, error) {
	info, err := root.Lstat("snapshots")
	if errors.Is(err, os.ErrNotExist) && count == 0 {
		return "", nil
	}
	if err != nil || !info.IsDir() || checkOwnerOnly(root, "snapshots") != nil {
		return "", errors.New("cannot inspect owner-only migration snapshot directory")
	}
	dir, err := root.Open("snapshots")
	if err != nil {
		return "", errors.New("cannot open migration snapshot directory")
	}
	defer dir.Close()
	entries, err := dir.ReadDir(-1)
	if err != nil {
		return "", errors.New("cannot list migration snapshots")
	}
	var databases, manifests []string
	for _, entry := range entries {
		name := entry.Name()
		switch {
		case strings.HasSuffix(name, ".db"):
			databases = append(databases, name)
		case strings.HasSuffix(name, ".db.manifest.json"):
			manifests = append(manifests, strings.TrimSuffix(name, ".manifest.json"))
		}
	}
	if len(databases) != count || !slices.Equal(databases, manifests) {
		return "", errors.New("migration snapshot database and manifest count differs")
	}
	if count == 0 {
		return "", nil
	}
	return databases[0], nil
}
