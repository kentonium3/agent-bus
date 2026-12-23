package run

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

func TestMigrationRecordActions(t *testing.T) {
	// Use a physical workspace path, as the managed runner does.
	tmp, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	x := workspaceExecutor(t, tmp)
	x.pkgRoot = slice5Package(t, "slice-5-contracts").Root
	root := filepath.Join(x.tmp, "bus")
	if err := platform.CreateOwnerOnlyDir(root); err != nil {
		t.Fatal(err)
	}
	x.vars.seed(nil)
	if err := x.bind("root", root); err != nil {
		t.Fatal(err)
	}
	check := func(step string) {
		t.Helper()
		if err := runSlice5Step(t, x, step); err != nil {
			t.Fatal(err)
		}
	}
	check(storeFixtureStep("store-slice1.db", "9ee4101802e31d038d9c2ad9c231ce0185419c193a765d9a99e7b60c53838ba3"))
	const digest = `{"harness":{"action":"store_record_digest","args":{
		"bucket":"storage","family":"meta","key":["meta"],"sha256_var":"source.meta"}}}`
	const checkMembers = `{"harness":{"action":"store_record_members","args":{
		"bucket":"storage","family":"meta","where":{"/format_version":1},"count":1,"expect":{"generation":15}}}}`
	const replace = `{"harness":{"action":"store_record_replace_member","args":{
		"bucket":"storage","family":"meta","key":["meta"],"member":"generation","expect":15,"value":16}}}`
	check(checkMembers)
	check(digest)

	dir := filepath.Join(root, "snapshots")
	manifest, err := migrate.Snapshot(root, dir)
	if err != nil {
		t.Fatal(err)
	}
	name, _ := migrate.SnapshotFiles(manifest)
	if err := x.bind("snapshot.path", filepath.Join(dir, name)); err != nil {
		t.Fatal(err)
	}
	const inspect = `{"harness":{"action":"migration_snapshot_inspect","args":{
		"path_var":"snapshot.path","expect":{"count":1,"format_version":1,"generation":15,
			"records":[{"bucket":"storage","family":"meta","key":["meta"],"sha256_var":"source.meta"}]}}}}`
	check(inspect)
	check(replace)
	if err := runSlice5Step(t, x, digest); err == nil || err.Error() != "store record digest differs" {
		t.Fatalf("changed row digest was not refused: %v", err)
	}
	check(inspect)
}

func TestFormat2ProbeRejectsCurrentBinary(t *testing.T) {
	if _, err := probeFormat2(t.Context(), fakeCLI); err == nil ||
		!strings.Contains(err.Error(), "expected store format 2, observed 3") {
		t.Fatalf("unexpected secondary probe result: %v", err)
	}
}

// Risk: a format_4 step runs against a binary that is not the pinned format-4 reader.
func TestFormat4ProbeRejectsOtherFormat(t *testing.T) {
	if _, err := probeHistorical(t.Context(), fakeCLI, format4Selector, 4); err == nil ||
		!strings.Contains(err.Error(), "format_4 probe: expected store format 4, observed 3") {
		t.Fatalf("unexpected format-4 probe result: %v", err)
	}
}
