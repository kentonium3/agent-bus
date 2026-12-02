package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/platform"
)

func serviceRoot(t *testing.T) string {
	t.Helper()
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal("resolve temporary fixture path")
	}
	root := filepath.Join(parent, "root")
	if err := platform.CreateOwnerOnlyDir(root); err != nil {
		t.Fatal("create owner-only fixture directory")
	}
	return root
}

func writeServiceFixture(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := platform.WriteAtomic(path, data, 0600); err != nil {
		t.Fatal("write service fixture")
	}
}

func unitRecord(t *testing.T, root, bus string) Record {
	t.Helper()
	busPath := platform.ToContractPath(bus)
	name, err := UnitName(DefaultPrefix, busPath)
	if err != nil {
		t.Fatal("derive fixture unit name")
	}
	return Record{
		SchemaVersion: 1,
		Unit:          name,
		Manager:       "systemd",
		BusRoot:       busPath,
		InstallRoot:   platform.ToContractPath(root),
		File:          filepath.Join(root, "service.unit"),
		Exec:          filepath.Join(root, "current", "agent-bus"),
		ContentSHA256: strings.Repeat("a", 64),
		RegisteredAt:  fixtureTimestamp,
	}
}

const fixtureTimestamp = "2026-01-01T00:00:00.000Z"

func TestRecordLookupAndList(t *testing.T) {
	unsetTestPrefix(t)
	root := serviceRoot(t)
	bus := filepath.Join(root, "suite with spaces")
	record := unitRecord(t, root, bus)
	if got, err := Lookup(root, bus); err != nil || got != nil {
		t.Fatal("lookup of a missing units directory should return no record")
	}
	if got, err := List(root); err != nil || len(got) != 0 {
		t.Fatal("list of a missing units directory should be empty")
	}
	other := unitRecord(t, root, filepath.Join(root, "other suite"))
	want := []Record{record, other}
	slices.SortFunc(want, func(a, b Record) int { return strings.Compare(a.Unit, b.Unit) })
	for _, r := range []Record{want[1], want[0]} {
		if err := WriteRecord(root, r); err != nil {
			t.Fatal("write service unit record")
		}
	}
	if got, err := ReadRecord(root, record.Unit); err != nil || got == nil || *got != record {
		t.Fatal("record failed to round-trip")
	}
	if got, err := Lookup(root, bus); err != nil || got == nil || *got != record {
		t.Fatal("lookup failed to find the suite record")
	}
	if got, err := Lookup(root, filepath.Join(root, "unregistered")); err != nil || got != nil {
		t.Fatal("lookup of an unregistered suite should return no record")
	}
	writeServiceFixture(t, filepath.Join(root, "units", record.Unit+".xml"), []byte("not a record"))
	got, err := List(root)
	if err != nil || !slices.Equal(got, want) {
		t.Fatal("list should return only the unit records, sorted by name")
	}
}

func TestReadRecordNormalizesEarlierWindowsPaths(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows contract path spelling")
	}
	root := serviceRoot(t)
	record := unitRecord(t, root, filepath.Join(root, "suite"))
	if err := WriteRecord(root, record); err != nil {
		t.Fatal("write native record fixture")
	}
	legacy := record
	legacy.File = platform.ToContractPath(record.File)
	legacy.Exec = platform.ToContractPath(record.Exec)
	raw, err := json.Marshal(legacy)
	if err != nil {
		t.Fatal("encode earlier record fixture")
	}
	writeServiceFixture(t, filepath.Join(root, "units", record.Unit+".json"), raw)
	if got, err := ReadRecord(root, record.Unit); err != nil || got == nil || *got != record {
		t.Fatal("read did not normalize earlier Windows paths")
	}
}

func TestReadRecordRefusesInvalidData(t *testing.T) {
	for _, tc := range []struct {
		name   string
		change func(map[string]any)
	}{
		{"unknown member", func(fields map[string]any) { fields["unexpected"] = true }},
		{"unit differs from file name", func(fields map[string]any) { fields["unit"] = testUnitName }},
		{"unit differs from bus root", func(fields map[string]any) {
			fields["bus_root"] = fields["bus_root"].(string) + "-other"
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := serviceRoot(t)
			record := unitRecord(t, root, filepath.Join(root, "suite"))
			if err := WriteRecord(root, record); err != nil {
				t.Fatal("write valid record before changing its data")
			}
			path := filepath.Join(root, "units", record.Unit+".json")
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal("read record fixture")
			}
			var fields map[string]any
			if err := json.Unmarshal(raw, &fields); err != nil {
				t.Fatal("decode record fixture")
			}
			tc.change(fields)
			raw, err = json.Marshal(fields)
			if err != nil {
				t.Fatal("encode invalid record fixture")
			}
			writeServiceFixture(t, path, raw)
			if got, err := ReadRecord(root, record.Unit); err == nil || got != nil {
				t.Fatal("read accepted an invalid record")
			}
			if got, err := List(root); err == nil || len(got) != 0 {
				t.Fatal("list accepted an invalid record")
			}
		})
	}
}

func TestReadRecordRefusesGroupReadableDirectory(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX directory modes")
	}
	root := serviceRoot(t)
	record := unitRecord(t, root, filepath.Join(root, "suite"))
	if err := WriteRecord(root, record); err != nil {
		t.Fatal("write record fixture")
	}
	if err := os.Chmod(filepath.Join(root, "units"), 0750); err != nil {
		t.Fatal("make units directory group-readable")
	}
	if got, err := ReadRecord(root, record.Unit); err == nil || got != nil {
		t.Fatal("read accepted a group-readable units directory")
	}
	if got, err := List(root); err == nil || len(got) != 0 {
		t.Fatal("list accepted a group-readable units directory")
	}
}

func TestRecordIORedactsAcceptedPrefix(t *testing.T) {
	t.Setenv(prefixVariable, fixturePrefix)
	root, bus := serviceRoot(t), serviceRoot(t)
	for _, dir := range []string{root, bus} {
		writeServiceFixture(t, filepath.Join(dir, allocationMarker), []byte(fixturePrefix))
	}
	record := unitRecord(t, root, bus)
	name, err := ResolveUnitName(root, bus)
	if err != nil || !strings.HasPrefix(name, fixturePrefix) {
		t.Fatal("resolve the accepted prefixed unit")
	}
	record.Unit = name
	if err := WriteRecord(root, record); err != nil {
		t.Fatal("write prefixed fixture record")
	}
	if got, err := Lookup(root, bus); err != nil || got == nil || *got != record {
		t.Fatal("look up prefixed fixture record before breaking access")
	}
	path := filepath.Join(root, "units", name+".json")
	if runtime.GOOS == "windows" {
		unreadableAllocation(t, path)
	} else if err := os.Chmod(path, 0640); err != nil {
		t.Fatal("make prefixed record group-readable")
	}
	if got, err := Lookup(root, bus); got != nil || err != errRecordRead {
		t.Fatal("lookup must return a fixed error for an unreadable prefixed record")
	}
	if os.Remove(path) != nil || os.Mkdir(path, 0700) != nil {
		t.Fatal("replace the prefixed destination with a directory")
	}
	if err := WriteRecord(root, record); err != errRecordWrite {
		t.Fatal("write must return a fixed error for an unusable prefixed destination")
	}
}
