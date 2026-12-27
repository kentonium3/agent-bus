package adminsettings

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"testing"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func parse(t *testing.T, input string) *Settings {
	t.Helper()
	settings, failures := Parse([]byte(input), testHat)
	if len(failures) != 0 {
		t.Fatalf("parse: %+v", failures)
	}
	return settings
}

// Risk: a setting name, or the member a timer is written to, drifts from the
// JSON names on core.Expiry, so a reader gets another timer's value.
func TestTimersAreTheExpiryMembers(t *testing.T) {
	var set Values = map[string]int{}
	for i, name := range timerNames() {
		set[name] = i + 1
	}
	effective := (&Settings{file: File{Defaults: set}}).Effective("alpha", nil)
	raw, err := json.Marshal(effective.Expiry)
	if err != nil {
		t.Fatal(err)
	}
	var members map[string]int
	if err := json.Unmarshal(raw, &members); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(members, map[string]int(set)) || reflect.TypeFor[core.Expiry]().NumField() != len(timers) {
		t.Errorf("expiry members = %v, want %v", members, set)
	}
	want := append(timerNames(), "role_limits", "role_capacity", "program_floors", "signal_delivery", "lead_step_seconds", "seat_maximum")
	if got := Names(); !slices.Equal(got, want) || len(got) != 20 {
		t.Errorf("Names() = %v", got)
	}
}

// Risk: a built-in differs from the value the data model lists, so a bus
// with no file entry changes behaviour at the cutover.
func TestBuiltIns(t *testing.T) {
	want := core.Expiry{SessionLeaseSeconds: 90, HeartbeatSeconds: 30, ObservationIntervalSeconds: 30, HandoverLeaseSeconds: 300,
		JoinIntentSeconds: 1800, LaunchJoinSeconds: 120, RetirementSeconds: 604800, StallNotBegunSeconds: 900, StallInactiveSeconds: 3600,
		CommitmentWindowSeconds: 3600, CommitmentUnresponsiveWindows: 3, CommitmentAbandonedSeconds: 86400,
		CommitmentAwayLimitSeconds: 259200, LeadAbsentSeconds: 600}
	var none *Settings
	effective := none.Effective("alpha", []string{"estate"})
	if effective.Expiry != want {
		t.Errorf("built-ins = %+v", effective.Expiry)
	}
	for _, v := range effective.Values {
		if v.Source != SourceBuiltIn || v.Pointer != "" {
			t.Errorf("%s: source %q pointer %q", v.Name, v.Source, v.Pointer)
		}
	}
	if got := none.RoleLimit("alpha", "worker"); got != (Value{"role_limits", 1, SourceBuiltIn, ""}) {
		t.Errorf("limit = %+v", got)
	}
	if got := none.RoleCapacity("alpha", "worker"); got != (Value{"role_capacity", 0, SourceBuiltIn, ""}) {
		t.Errorf("capacity = %+v", got)
	}
	if none.Bytes() != nil || len(none.Warnings(nil)) != 0 || !bytes.Equal(Encode(none.File()), Encode(File{})) {
		t.Error("nil settings are not the empty file")
	}
	if got := parse(t, string(Encode(Default(testHat)))).Effective("alpha", nil).Expiry; got != want {
		t.Errorf("default file = %+v", got)
	}
}

const inherited = `"defaults":{"heartbeat_seconds":20,"lead_absent_seconds":700,"commitment_unresponsive_windows":4},
	"projects":{"alpha":{"heartbeat_seconds":10,"lead_absent_seconds":1000,"role_limits":{"worker":4},"role_capacity":{"worker":3}},"beta":{}},
	"program_floors":{"estate":{"lead_absent_seconds":900,"commitment_unresponsive_windows":5},"fleet":{"lead_absent_seconds":1200},"other":{"lead_absent_seconds":9000}}`

// Risk: a lookup returns the wrong level's value, or a value without its
// real source (review question 2): project entry, else defaults, else
// built-in, with the highest program floor as a minimum.
func TestEffectiveValuesAndSources(t *testing.T) {
	s := parse(t, body(inherited))
	value := func(e Effective, name string) Value {
		t.Helper()
		i := slices.IndexFunc(e.Values, func(v Value) bool { return v.Name == name })
		if i < 0 || len(e.Values) != len(timers) {
			t.Fatalf("%s missing from %d values", name, len(e.Values))
		}
		if _, def := timerNamed(name); !def || *timers[i].field(&e.Expiry) != e.Values[i].Value {
			t.Fatalf("%s: expiry and values differ", name)
		}
		return e.Values[i]
	}
	for _, tc := range []struct {
		project  string
		programs []string
		name     string
		want     Value
	}{
		{"alpha", nil, "heartbeat_seconds", Value{"heartbeat_seconds", 10, SourceProjects, "/projects/alpha/heartbeat_seconds"}},
		{"beta", nil, "heartbeat_seconds", Value{"heartbeat_seconds", 20, SourceDefaults, "/defaults/heartbeat_seconds"}},
		{"unlisted", nil, "heartbeat_seconds", Value{"heartbeat_seconds", 20, SourceDefaults, "/defaults/heartbeat_seconds"}},
		{"", nil, "heartbeat_seconds", Value{"heartbeat_seconds", 20, SourceDefaults, "/defaults/heartbeat_seconds"}},
		{"alpha", nil, "session_lease_seconds", Value{"session_lease_seconds", 90, SourceBuiltIn, ""}},
		// A floor below the value changes nothing; membership the caller did not give is ignored.
		{"alpha", []string{"estate"}, "lead_absent_seconds", Value{"lead_absent_seconds", 1000, SourceProjects, "/projects/alpha/lead_absent_seconds"}},
		{"alpha", nil, "lead_absent_seconds", Value{"lead_absent_seconds", 1000, SourceProjects, "/projects/alpha/lead_absent_seconds"}},
		// The highest floor wins, in either order, and is reported as the source.
		{"alpha", []string{"estate", "fleet"}, "lead_absent_seconds", Value{"lead_absent_seconds", 1200, SourceProgramFloors, "/program_floors/fleet/lead_absent_seconds"}},
		{"alpha", []string{"fleet", "estate"}, "lead_absent_seconds", Value{"lead_absent_seconds", 1200, SourceProgramFloors, "/program_floors/fleet/lead_absent_seconds"}},
		{"beta", []string{"estate"}, "lead_absent_seconds", Value{"lead_absent_seconds", 900, SourceProgramFloors, "/program_floors/estate/lead_absent_seconds"}},
		{"beta", []string{"estate", "missing"}, "commitment_unresponsive_windows", Value{"commitment_unresponsive_windows", 5, SourceProgramFloors, "/program_floors/estate/commitment_unresponsive_windows"}},
		{"beta", []string{"fleet"}, "commitment_unresponsive_windows", Value{"commitment_unresponsive_windows", 4, SourceDefaults, "/defaults/commitment_unresponsive_windows"}},
	} {
		if got := value(s.Effective(tc.project, tc.programs), tc.name); got != tc.want {
			t.Errorf("%s %v %s = %+v, want %+v", tc.project, tc.programs, tc.name, got, tc.want)
		}
	}
	for _, tc := range []struct {
		got, want Value
	}{
		{s.RoleLimit("alpha", "worker"), Value{"role_limits", 4, SourceProjects, "/projects/alpha/role_limits/worker"}},
		{s.RoleLimit("alpha", "lead"), Value{"role_limits", 1, SourceBuiltIn, ""}},
		{s.RoleLimit("beta", "worker"), Value{"role_limits", 1, SourceBuiltIn, ""}},
		{s.RoleCapacity("alpha", "worker"), Value{"role_capacity", 3, SourceProjects, "/projects/alpha/role_capacity/worker"}},
		{s.RoleCapacity("unlisted", "worker"), Value{"role_capacity", 0, SourceBuiltIn, ""}},
	} {
		if tc.got != tc.want {
			t.Errorf("role value = %+v, want %+v", tc.got, tc.want)
		}
	}
	// The value is immutable: a caller's edit of a copy must not reach readers.
	file := s.File()
	file.Defaults["heartbeat_seconds"], file.Projects["alpha"].Timers["heartbeat_seconds"] = 99, 99
	file.Projects["alpha"].RoleLimits["worker"], file.ProgramFloors["estate"]["lead_absent_seconds"] = 9, 99999
	s.Bytes()[0] = 'x'
	if s.Effective("alpha", []string{"estate"}).Expiry.HeartbeatSeconds != 10 || s.Effective("beta", []string{"estate"}).Expiry.LeadAbsentSeconds != 900 ||
		s.Effective("beta", nil).Expiry.HeartbeatSeconds != 20 || s.RoleLimit("alpha", "worker").Value != 4 || s.Bytes()[0] != '{' {
		t.Error("a copy shares state with the settings")
	}
}

// Risk: a risky timer set goes unreported for a project it applies to
// (FR-004: per project and for the defaults), is reported for the wrong
// project, or refuses a file that runs today.
func TestWarnings(t *testing.T) {
	lease := func(project string, seconds int, reason, at string) Warning {
		return Warning{Kind: KindShortLease, Project: project, Reason: reason, Seconds: seconds, Pointers: []string{at}}
	}
	for _, tc := range []struct {
		name, members string
		projects      []string
		want          []Warning
	}{
		{"built-ins and their edges are quiet", `"defaults":{"session_lease_seconds":90,"heartbeat_seconds":89,"observation_interval_seconds":89},"projects":{"alpha":{}}`, []string{"named"}, nil},
		{"heartbeat equal to the lease", `"defaults":{"session_lease_seconds":120,"heartbeat_seconds":120}`, nil, []Warning{
			{Kind: KindCombination, Reason: ReasonHeartbeatNotBelowLease, Pointers: []string{"/defaults/heartbeat_seconds", "/defaults/session_lease_seconds"}}}},
		{"observation above the built-in heartbeat", `"defaults":{"observation_interval_seconds":31}`, nil, []Warning{
			{Kind: KindCombination, Reason: ReasonObservationAboveHeartbeat, Pointers: []string{"/defaults/observation_interval_seconds"}}}},
		{"lease just below 90", `"defaults":{"session_lease_seconds":89}`, nil, []Warning{lease("", 89, ReasonOrdinaryClients, "/defaults/session_lease_seconds")}},
		{"lease of 45 is one warning", `"defaults":{"session_lease_seconds":45}`, nil, []Warning{lease("", 45, ReasonOrdinaryClients, "/defaults/session_lease_seconds")}},
		{"lease below 45 reports both", `"defaults":{"session_lease_seconds":44,"heartbeat_seconds":10,"observation_interval_seconds":10}`, nil, []Warning{
			lease("", 44, ReasonOrdinaryClients, "/defaults/session_lease_seconds"), lease("", 44, ReasonHostedTick, "/defaults/session_lease_seconds")}},
		// Review item 1: zulu, and the caller's project with no entry, only
		// inherit the risky default and are still warned. A project named
		// twice, or named and listed, is reported once. Name order after the defaults.
		{"per project", `"defaults":{"session_lease_seconds":60},
			"projects":{"zulu":{"retirement_seconds":5},"mid":{"heartbeat_seconds":60},"alpha":{"session_lease_seconds":30,"observation_interval_seconds":40},"safe":{"session_lease_seconds":90}}`,
			[]string{"named", "mid", "named"}, []Warning{
				lease("", 60, ReasonOrdinaryClients, "/defaults/session_lease_seconds"),
				{Kind: KindCombination, Project: "alpha", Reason: ReasonHeartbeatNotBelowLease, Pointers: []string{"/projects/alpha/session_lease_seconds"}},
				{Kind: KindCombination, Project: "alpha", Reason: ReasonObservationAboveHeartbeat, Pointers: []string{"/projects/alpha/observation_interval_seconds"}},
				lease("alpha", 30, ReasonOrdinaryClients, "/projects/alpha/session_lease_seconds"),
				lease("alpha", 30, ReasonHostedTick, "/projects/alpha/session_lease_seconds"),
				{Kind: KindCombination, Project: "mid", Reason: ReasonHeartbeatNotBelowLease, Pointers: []string{"/projects/mid/heartbeat_seconds", "/defaults/session_lease_seconds"}},
				lease("mid", 60, ReasonOrdinaryClients, "/defaults/session_lease_seconds"),
				lease("named", 60, ReasonOrdinaryClients, "/defaults/session_lease_seconds"),
				lease("zulu", 60, ReasonOrdinaryClients, "/defaults/session_lease_seconds")}},
	} {
		if got := parse(t, body(tc.members)).Warnings(tc.projects); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s:\n got %+v\nwant %+v", tc.name, got, tc.want)
		}
	}
}

const defaultFile = `{
  "defaults": {
    "commitment_abandoned_seconds": 86400,
    "commitment_away_limit_seconds": 259200,
    "commitment_unresponsive_windows": 3,
    "commitment_window_seconds": 3600,
    "handover_lease_seconds": 300,
    "heartbeat_seconds": 30,
    "join_intent_seconds": 1800,
    "launch_join_seconds": 120,
    "lead_absent_seconds": 600,
    "observation_interval_seconds": 30,
    "retirement_seconds": 604800,
    "session_lease_seconds": 90,
    "stall_inactive_seconds": 3600,
    "stall_not_begun_seconds": 900
  },
  "hat": "example",
  "program_floors": {},
  "projects": {},
  "schema_version": 1
}
`

// Risk: two writers of equal values produce different bytes, so migration
// cannot tell an identical file from a different one (NFR-002); or the
// encoder writes something the validator refuses or reads back differently.
func TestEncodeIsByteStable(t *testing.T) {
	if got := string(Encode(Default(testHat))); got != defaultFile {
		t.Errorf("default file:\n%s", got)
	}
	full := File{Hat: testHat, Defaults: Values{"heartbeat_seconds": 20, "session_lease_seconds": 120},
		Projects: map[string]Project{
			"beta":  {Timers: Values{"retirement_seconds": 5, "join_intent_seconds": 6}, RoleLimits: map[string]int{"worker": 4, "lead": 1}, RoleCapacity: map[string]int{"worker": 0}},
			"alpha": {},
		},
		ProgramFloors: map[string]Values{"estate": {"lead_absent_seconds": 900}, "fleet": {}}}
	want := Encode(full)
	// The same value, built in another order and with empty in place of absent.
	same := File{Hat: testHat, ProgramFloors: map[string]Values{"fleet": nil, "estate": {"lead_absent_seconds": 900}},
		Projects: map[string]Project{
			"alpha": {Timers: Values{}, RoleLimits: map[string]int{}, RoleCapacity: map[string]int{}},
			"beta":  {RoleCapacity: map[string]int{"worker": 0}, RoleLimits: map[string]int{"lead": 1, "worker": 4}, Timers: Values{"join_intent_seconds": 6, "retirement_seconds": 5}},
		}, Defaults: Values{"session_lease_seconds": 120, "heartbeat_seconds": 20}}
	if got := Encode(same); !bytes.Equal(got, want) {
		t.Errorf("equal values, different bytes:\n%s\n%s", got, want)
	}
	if !bytes.Equal(Encode(File{Hat: testHat}), Encode(File{Hat: testHat, Defaults: Values{}, Projects: map[string]Project{}, ProgramFloors: map[string]Values{}})) {
		t.Error("absent and empty groups encode differently")
	}
	settings := parse(t, string(want))
	if got := Encode(settings.File()); !bytes.Equal(got, want) || !bytes.Equal(settings.Bytes(), want) {
		t.Errorf("round trip changed the bytes:\n%s", got)
	}
	if got := settings.RoleCapacity("beta", "worker"); got.Source != SourceProjects || settings.Effective("beta", nil).Expiry.RetirementSeconds != 5 {
		t.Errorf("round trip lost a value: %+v", got)
	}
}

func mode(t *testing.T, path string) fs.FileMode {
	t.Helper()
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return info.Mode().Perm()
}

func scratchRoot(t *testing.T) string {
	t.Helper()
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(parent, "root")
	if err := platform.CreateOwnerOnlyDir(root); err != nil {
		t.Fatal(err)
	}
	return root
}

// Risk: a settings file is published with a wider mode, a create-only write
// replaces an admin's file, or a replace leaves the old content (NFR-005).
func TestCreateNeverReplacesAndReplaceDoes(t *testing.T) {
	root := scratchRoot(t)
	if _, _, err := Load(root, testHat); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("load of an absent file = %v, want ErrNotExist", err)
	}
	first, second := Encode(Default(testHat)), Encode(File{Hat: testHat, Defaults: Values{"heartbeat_seconds": 20}})
	if err := Create(root, first); err != nil {
		t.Fatal(err)
	}
	if err := Create(root, second); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("second create = %v, want ErrExist", err)
	}
	loaded := func(want []byte) {
		t.Helper()
		settings, failures, err := Load(root, testHat)
		if err != nil || len(failures) != 0 || !bytes.Equal(settings.Bytes(), want) {
			t.Fatalf("load = %v %+v, want the written bytes", err, failures)
		}
		if runtime.GOOS != "windows" && mode(t, Path(root)) != 0600 {
			t.Errorf("mode = %o", mode(t, Path(root)))
		}
		if entries, err := os.ReadDir(root); err != nil || len(entries) != 1 {
			t.Errorf("root holds %d entries, want only the file (%v)", len(entries), err)
		}
	}
	loaded(first)
	if err := Replace(root, second); err != nil {
		t.Fatal(err)
	}
	loaded(second)
	if got := Path(root); got != filepath.Join(root, "admin-settings.json") {
		t.Errorf("path = %s", got)
	}
}

// Risk: a file other accounts can read or write is loaded (NFR-005), or its
// content is reported before its mode, so the admin fixes the wrong thing.
func TestLoadChecksOwnerOnlyFirst(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX modes; the Windows DACL check is owned by internal/platform")
	}
	root := scratchRoot(t)
	path := Path(root)
	for _, tc := range []struct {
		name    string
		mode    fs.FileMode
		content string
		want    []Failure
	}{
		{"group-readable valid file", 0640, body(""), []Failure{{"", ReasonUnsafeMode, map[string]any{"path": platform.ToContractPath(path)}}}},
		{"world-readable invalid file", 0644, `{"hat":`, []Failure{{"", ReasonUnsafeMode, map[string]any{"path": platform.ToContractPath(path)}}}},
		{"owner-only invalid file", 0600, `{"schema_version":1,"hat":"other","x":1}`, []Failure{{"/hat", ReasonHatMismatch, map[string]any{"expected": testHat}}, {"/x", ReasonUnknownMember, nil}}},
		{"owner-only valid file", 0600, body(""), nil},
	} {
		if err := os.WriteFile(path, []byte(tc.content), 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, tc.mode); err != nil {
			t.Fatal(err)
		}
		settings, failures, err := Load(root, testHat)
		if err != nil || !reflect.DeepEqual(failures, tc.want) || (settings != nil) != (tc.want == nil) {
			t.Errorf("%s: settings %t, failures %+v, err %v", tc.name, settings != nil, failures, err)
		}
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "elsewhere"), path); err != nil {
		t.Fatal(err)
	}
	unreadable := func(name string) {
		t.Helper()
		want := []Failure{{"", ReasonUnreadable, map[string]any{"path": platform.ToContractPath(path)}}}
		if settings, failures, err := Load(root, testHat); err != nil || settings != nil || !reflect.DeepEqual(failures, want) {
			t.Errorf("%s: failures %+v, err %v, want unreadable", name, failures, err)
		}
	}
	unreadable("symlink")
	// Review item 2: unsafe_mode's repair is a chmod of the file, which
	// cannot fix a directory or a parent that denies the open.
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	unreadable("directory at the path")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body("")), 0600); err != nil {
		t.Fatal(err)
	}
	if os.Getuid() != 0 {
		if err := os.Chmod(root, 0); err != nil {
			t.Fatal(err)
		}
		defer os.Chmod(root, 0700)
		unreadable("parent denies the open")
	}
}

// Risk: the project seat maximum parses, bounds or encodes wrongly, so a
// project admits more seats than the admin set or refuses a valid file
// (FR-005). Unset is no limit, and has no number.
func TestSeatMaximumSetting(t *testing.T) {
	const project = "example-proj"
	with := body(`"projects":{"example-proj":{"seat_maximum":3},"example-other":{}}`)
	set := parse(t, with)
	if got, ok := set.SeatMaximum(project); !ok || got != (Value{"seat_maximum", 3, SourceProjects, "/projects/example-proj/seat_maximum"}) {
		t.Errorf("set = %+v, %t", got, ok)
	}
	var none *Settings
	for name, s := range map[string]*Settings{"nil settings": none, "no entry": set, "entry without it": set} {
		other := map[string]string{"nil settings": project, "no entry": "example-unlisted", "entry without it": "example-other"}[name]
		if got, ok := s.SeatMaximum(other); ok || got != (Value{Name: "seat_maximum", Source: SourceBuiltIn}) {
			t.Errorf("%s = %+v, %t", name, got, ok)
		}
	}
	if min, max, ok := Bounds("seat_maximum"); !ok || min != 1 || max != 64 {
		t.Errorf("bounds = %d, %d, %t", min, max, ok)
	}
	for _, value := range []int{0, 65} {
		input := body(fmt.Sprintf(`"projects":{"example-proj":{"seat_maximum":%d}}`, value))
		want := Failure{"/projects/example-proj/seat_maximum", ReasonOutOfBounds, map[string]any{"bounds": map[string]int{"min": 1, "max": 64}}}
		if s, failures := Parse([]byte(input), testHat); s != nil || len(failures) != 1 || !reflect.DeepEqual(failures[0], want) {
			t.Errorf("%d: %#v", value, failures)
		}
	}
	// Encode is the one encoder: a file with the setting and one without both
	// come back byte for byte, and the copy does not share the pointer.
	for _, input := range []string{with, body(`"projects":{"example-proj":{"heartbeat_seconds":10}}`)} {
		first := Encode(parse(t, input).File())
		if second := Encode(parse(t, string(first)).File()); !bytes.Equal(first, second) || bytes.Contains(first, []byte("seat_maximum")) != (input == with) {
			t.Errorf("round trip of %s:\n%s\n%s", input, first, second)
		}
	}
	file := set.File()
	if got := file.Projects[project].SeatMaximum; got == nil || *got != 3 {
		t.Fatalf("copy = %v", got)
	}
	*file.Projects[project].SeatMaximum = 9
	if got, _ := set.SeatMaximum(project); got.Value != 3 {
		t.Errorf("a change to the copy reached the settings: %+v", got)
	}
}
