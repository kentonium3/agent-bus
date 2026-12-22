package governance

import (
	"encoding/json"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

// oldExport is an export as written before D112, with members in the order a
// charter export uses.
func oldExport(version int, extra string) []byte {
	return []byte(`{
  "schema_version": ` + string(rune('0'+version)) + `,
  "source": {"name": "example-charter-export", "revision": "example-rev-1"},
  "project": "example-project",
  "roles": [
    {"role": "worker", "limit": 3, "capacity": 2, "needs_approval": false, "instructions": "Example <worker> instructions.", "grants": ["send", "work"]},
    {"role": "lead", "limit": 1, "capacity": 0, "needs_approval": true, "instructions": "Example lead instructions.", "grants": ["assign"]}
  ],
  "expiry": {"session_lease_seconds": 6, "heartbeat_seconds": 2, "retirement_seconds": 12, "observation_interval_seconds": 2,
    "handover_lease_seconds": 4, "join_intent_seconds": 120, "launch_join_seconds": 4, "stall_not_begun_seconds": 8}` + extra + `
}`)
}

const oldExportExtras = `,
  "exceptions": [{"scope": "role:worker", "name": "example-window", "rule": {"grant": "send", "effect": "deny"}, "valid_until": "2030-01-01T00:00:00.000Z"}],
  "programs": [{"program": "example-program", "directives": ["Example directive."]}],
  "repos": [{"repo": "example/alpha", "agents_md": "AGENTS.md"}]`

var oldExportDropped = []string{"/export/expiry", "/export/roles/0/limit", "/export/roles/0/capacity", "/export/roles/1/limit", "/export/roles/1/capacity"}

func decodeJSON(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var value map[string]any
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatalf("%v in %s", err, raw)
	}
	return value
}

// Risk: the converter changes a team rule, so the converted export publishes
// something the operator never wrote (review question 1); or it leaves an
// admin setting in, so the result is refused again.
func TestConvertExportDropsOnlyAdminSettings(t *testing.T) {
	for _, tc := range []struct {
		name    string
		input   []byte
		dropped []string
	}{
		{"version 1", oldExport(1, ""), oldExportDropped},
		{"version 2", oldExport(2, oldExportExtras), oldExportDropped},
		{"version 3 that still carries settings", oldExport(3, oldExportExtras), oldExportDropped},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ConvertExport(tc.input, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(got.Dropped, tc.dropped) || got.Checked || len(got.Differs) != 0 {
				t.Fatalf("dropped %v, checked %v, differs %v; want dropped %v and no comparison", got.Dropped, got.Checked, got.Differs, tc.dropped)
			}
			want := decodeJSON(t, tc.input)
			delete(want, "expiry")
			want["schema_version"] = 3.0
			for _, role := range want["roles"].([]any) {
				delete(role.(map[string]any), "limit")
				delete(role.(map[string]any), "capacity")
			}
			if converted := decodeJSON(t, got.Export); !reflect.DeepEqual(converted, want) {
				t.Fatalf("converted export = %s, want the input less its admin settings", got.Export)
			}
			// The file keeps its member order and its text, so a review of the
			// conversion shows only what was dropped.
			text := string(got.Export)
			if at := []int{strings.Index(text, `"schema_version": 3`), strings.Index(text, `"source"`), strings.Index(text, `"project"`), strings.Index(text, `"roles"`)}; !slices.IsSorted(at) || at[0] < 0 {
				t.Errorf("member order changed: %s", text)
			}
			if !strings.Contains(text, "Example <worker> instructions.") || !strings.HasSuffix(text, "}\n") {
				t.Errorf("text was re-escaped or the final newline is missing: %s", text)
			}
			// Converting the result again changes nothing and drops nothing.
			again, err := ConvertExport(got.Export, nil)
			if err != nil || len(again.Dropped) != 0 || string(again.Export) != text {
				t.Fatalf("second conversion: dropped %v, err %v, export %s", again.Dropped, err, again.Export)
			}
		})
	}
}

// Risk: the operator takes an unpublishable file for a repaired one, or a
// refusal does not say which member of the input is at fault.
func TestConvertExportRefusals(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		code        contract.Code
		data        any
	}{
		{"not JSON", `{"schema_version":`, contract.CodeRequestInvalid, map[string]any{"pointer": "", "reason": "not_json"}},
		{"not an object", `[]`, contract.CodeRequestInvalid, map[string]any{"pointer": "/export", "reason": "type"}},
		{"duplicate member", `{"schema_version":1,"schema_version":1}`, contract.CodeRequestInvalid, map[string]any{"pointer": "/export", "reason": "duplicate_member"}},
		{"version 4", strings.Replace(string(oldExport(1, "")), `"schema_version": 1`, `"schema_version": 4`, 1), contract.CodeRequestInvalid, map[string]any{"pointer": "/export/schema_version", "reason": "format"}},
		{"no version", `{"project":"example-project"}`, contract.CodeRequestInvalid, map[string]any{"pointer": "/export/schema_version", "reason": "format"}},
		{"invalid team rule", strings.Replace(string(oldExport(1, "")), `"grants": ["assign"]`, `"grants": ["example-unknown"]`, 1),
			contract.CodeRequestInvalid, map[string]any{"pointer": "/export/roles/1/grants/0", "reason": "format"}},
		// Review round 1, item 1: a version 1 export could state no exception,
		// program or repo, so such a file was never valid. Converting it would
		// make its exception publishable.
		{"version 1 with an exception", string(oldExport(1, oldExportExtras)), contract.CodeRequestInvalid, map[string]any{"pointer": "/export/exceptions", "reason": "unknown_member"}},
		{"version 1 with a program", string(oldExport(1, `, "programs": []`)), contract.CodeRequestInvalid, map[string]any{"pointer": "/export/programs", "reason": "unknown_member"}},
		{"version 1 with repos", string(oldExport(1, `, "repos": []`)), contract.CodeRequestInvalid, map[string]any{"pointer": "/export/repos", "reason": "unknown_member"}},
		// A member the converter does not know is refused where it is, never
		// dropped with the object that holds it.
		{"unknown member among the timers", strings.Replace(string(oldExport(2, "")), `"heartbeat_seconds": 2,`, `"heartbeat_seconds": 2, "example_unknown": 1,`, 1),
			contract.CodeRequestInvalid, map[string]any{"pointer": "/export/expiry/example_unknown", "reason": "unknown_member"}},
		{"timers that are no object", `{"schema_version": 2, "project": "example-project", "expiry": 5}`,
			contract.CodeRequestInvalid, map[string]any{"pointer": "/export/expiry", "reason": "type"}},
		{"timer that is no number", strings.Replace(string(oldExport(2, "")), `"heartbeat_seconds": 2,`, `"heartbeat_seconds": "2",`, 1),
			contract.CodeRequestInvalid, map[string]any{"pointer": "/export/expiry/heartbeat_seconds", "reason": "type"}},
		{"limit that is no number", strings.Replace(string(oldExport(2, "")), `"limit": 3,`, `"limit": [3],`, 1),
			contract.CodeRequestInvalid, map[string]any{"pointer": "/export/roles/0/limit", "reason": "type"}},
		// Review round 2, edit 1: the refusal names the unknown member itself,
		// in an old export and in a version 3 one alike.
		{"unknown member in a role", strings.Replace(string(oldExport(2, "")), `"limit": 3,`, `"limit": 3, "example_unknown": 1,`, 1),
			contract.CodeRequestInvalid, map[string]any{"pointer": "/export/roles/0/example_unknown", "reason": "unknown_member"}},
		{"unknown member first in the second role", strings.Replace(string(oldExport(1, "")), `{"role": "lead",`, `{"example_unknown": [], "role": "lead",`, 1),
			contract.CodeRequestInvalid, map[string]any{"pointer": "/export/roles/1/example_unknown", "reason": "unknown_member"}},
		{"unknown member in a version 3 role", `{"schema_version": 3, "source": {"name": "example-charter-export", "revision": "example-rev-1"}, "project": "example-project",
			"roles": [{"role": "lead", "needs_approval": true, "instructions": "Example lead instructions.", "grants": [], "example_unknown": 1}]}`,
			contract.CodeRequestInvalid, map[string]any{"pointer": "/export/roles/0/example_unknown", "reason": "unknown_member"}},
		{"member that is no setting", string(oldExport(2, `, "floors": {}`)), contract.CodeRequestInvalid, map[string]any{"pointer": "/export", "reason": "unknown_member"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ConvertExport([]byte(tc.input), nil)
			refusal, _ := err.(*contract.Refusal)
			if refusal == nil || refusal.Code != tc.code || !reflect.DeepEqual(refusal.Data, tc.data) {
				t.Fatalf("err = %#v, want %s with %v", err, tc.code, tc.data)
			}
		})
	}
}

// Risk: a value the export stated silently differs from the settings file, so
// the bus runs on another value after the cutover and nobody is told (FR-025).
func TestConvertExportComparesDroppedValues(t *testing.T) {
	same := adminsettings.File{
		Defaults: adminsettings.Values{"session_lease_seconds": 6, "heartbeat_seconds": 2, "retirement_seconds": 12, "observation_interval_seconds": 2,
			"handover_lease_seconds": 4, "join_intent_seconds": 120, "launch_join_seconds": 4, "stall_not_begun_seconds": 8},
		Projects: map[string]adminsettings.Project{"example-project": {
			Timers: adminsettings.Values{}, RoleLimits: map[string]int{"worker": 3}, RoleCapacity: map[string]int{"worker": 2}}},
	}
	got, err := ConvertExport(oldExport(1, ""), settingstest.Of(t, same))
	if err != nil || !got.Checked || len(got.Differs) != 0 {
		t.Fatalf("matching file: checked %v, differs %v, err %v", got.Checked, got.Differs, err)
	}
	differing := same
	differing.Defaults = adminsettings.Values{"session_lease_seconds": 6, "heartbeat_seconds": 3, "retirement_seconds": 12, "observation_interval_seconds": 2,
		"handover_lease_seconds": 4, "join_intent_seconds": 120, "launch_join_seconds": 4, "stall_not_begun_seconds": 8}
	differing.Projects = map[string]adminsettings.Project{"example-project": {
		Timers: adminsettings.Values{"retirement_seconds": 13}, RoleLimits: map[string]int{"worker": 3, "lead": 2}, RoleCapacity: map[string]int{}}}
	got, err = ConvertExport(oldExport(1, ""), settingstest.Of(t, differing))
	// The default and the project's own value both count; a role the file does
	// not list has the built-in limit 1 and capacity 0.
	want := []string{"/export/expiry/heartbeat_seconds", "/export/expiry/retirement_seconds", "/export/roles/0/capacity", "/export/roles/1/limit"}
	if err != nil || !got.Checked || !slices.Equal(got.Differs, want) {
		t.Fatalf("differing file: checked %v, differs %v, err %v; want %v", got.Checked, got.Differs, err, want)
	}
	// The comparison never alters what is written.
	plain, _ := ConvertExport(oldExport(1, ""), nil)
	if string(plain.Export) != string(got.Export) {
		t.Fatal("the comparison changed the converted export")
	}
}

// Done when: a version 2 export is refused with every obsolete member, the
// converter repairs it, and planning and publishing the result succeeds.
// The requests pass the same pre-shape check and shape as the HTTP pipeline.
func TestOldExportIsRefusedConvertedAndPublished(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}})
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": "example-project"}, contract.CodeOK, true)
	operation := func(name string) op.Op {
		for _, candidate := range service.Ops() {
			if candidate.Name == name {
				return candidate
			}
		}
		t.Fatalf("no operation %s", name)
		return op.Op{}
	}
	// check runs what the pipeline runs before the handler.
	check := func(o op.Op, body []byte) *contract.Refusal {
		parsed, refusal := contract.Decode(body, &contract.Shape{Kind: contract.Any})
		if refusal == nil {
			refusal = o.Obsolete(parsed)
		}
		if refusal == nil {
			_, refusal = contract.Decode(body, o.Shape)
		}
		return refusal
	}
	old := oldExport(2, oldExportExtras)
	wantData := map[string]any{"members": oldExportDropped, "required_version": 3}
	for _, name := range []string{"governance.plan", "governance.publish"} {
		body := `{"schema_version":1,"export":` + string(old) + `}`
		if name == "governance.publish" {
			body = `{"schema_version":1,"export":` + string(old) + `,"approved_digest":"` + strings.Repeat("0", 64) + `","expected_revision":0}`
		}
		refusal := check(operation(name), []byte(body))
		if refusal == nil || refusal.Code != contract.CodeAdminSettingInExport || !reflect.DeepEqual(refusal.Data, wantData) {
			t.Fatalf("%s of the version 2 export: %#v, want admin_setting_in_export with %v", name, refusal, wantData)
		}
	}
	converted, err := ConvertExport(old, nil)
	if err != nil || !slices.Equal(converted.Dropped, oldExportDropped) {
		t.Fatalf("conversion: dropped %v, err %v", converted.Dropped, err)
	}
	planBody := []byte(`{"schema_version":1,"export":` + string(converted.Export) + `}`)
	if refusal := check(operation("governance.plan"), planBody); refusal != nil {
		t.Fatalf("plan of the converted export refused: %#v", refusal)
	}
	plan := invoke(t, store, "governance.plan", service.plan, json.RawMessage(planBody), contract.CodeOK, false).Data.(map[string]any)
	digest := plan["project_digest"].(string)
	publishBody := []byte(`{"schema_version":1,"export":` + string(converted.Export) + `,"approved_digest":"` + digest + `","expected_revision":0}`)
	if refusal := check(operation("governance.publish"), publishBody); refusal != nil {
		t.Fatalf("publish of the converted export refused: %#v", refusal)
	}
	published := invoke(t, store, "governance.publish", service.publish, json.RawMessage(publishBody), contract.CodeOK, true).Data.(map[string]any)
	if published["revision"] != uint64(1) || published["project_digest"] != digest {
		t.Fatalf("published = %v", published)
	}
}

// Risk: an old member that is not the first fault hides the rest, or a version
// 2 export with no setting in it slips through to the shape check and is told
// only that its version is unsupported (FR-023, FR-024).
func TestObsoleteMembersAreListedTogether(t *testing.T) {
	parse := func(body string) any {
		t.Helper()
		parsed, refusal := contract.Decode([]byte(body), &contract.Shape{Kind: contract.Any})
		if refusal != nil {
			t.Fatal(refusal)
		}
		return parsed
	}
	for _, tc := range []struct {
		name, body string
		check      func(any) *contract.Refusal
		want       any
	}{
		{"version 2 without settings", `{"export":{"schema_version":2,"roles":[{"role":"lead"}]}}`, obsoleteExport,
			map[string]any{"members": []string{}, "required_version": 3}},
		{"version 3 with one capacity", `{"export":{"schema_version":3,"roles":[{"role":"lead"},{"role":"worker","capacity":2}]}}`, obsoleteExport,
			map[string]any{"members": []string{"/export/roles/1/capacity"}, "required_version": 3}},
		{"settings beside other faults", `{"export":{"schema_version":"x","expiry":7,"roles":[{"limit":"many"},5]},"unknown":1}`, obsoleteExport,
			map[string]any{"members": []string{"/export/expiry", "/export/roles/0/limit"}, "required_version": 3}},
		{"version 3 team rules", `{"export":{"schema_version":3,"roles":[{"role":"lead"}]}}`, obsoleteExport, nil},
		{"version 4 goes to the shape check", `{"export":{"schema_version":4}}`, obsoleteExport, nil},
		{"no export", `{"schema_version":1}`, obsoleteExport, nil},
		{"not an object", `[]`, obsoleteExport, nil},
		{"program floors", `{"program":"example-program","floors":{"lead_absent_seconds":900}}`, obsoleteProgram, map[string]any{"members": []string{"/floors"}}},
		{"empty program floors", `{"floors":{}}`, obsoleteProgram, map[string]any{"members": []string{"/floors"}}},
		{"program without floors", `{"program":"example-program"}`, obsoleteProgram, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			refusal := tc.check(parse(tc.body))
			if tc.want == nil {
				if refusal != nil {
					t.Fatalf("refused %#v, want none", refusal)
				}
				return
			}
			if refusal == nil || refusal.Code != contract.CodeAdminSettingInExport || !reflect.DeepEqual(refusal.Data, tc.want) {
				t.Fatalf("refusal = %#v, want admin_setting_in_export with %v", refusal, tc.want)
			}
		})
	}
	// Every operation that takes an export or a program has the check.
	service := New(nil, nil, Deps{})
	for _, o := range service.Ops() {
		if want := slices.Contains([]string{"governance.plan", "governance.publish", "program.configure"}, o.Name); (o.Obsolete != nil) != want {
			t.Errorf("%s: obsolete-member check present = %v, want %v", o.Name, o.Obsolete != nil, want)
		}
	}
}

// oldTimerBounds are the bounds of the expiry members in the version 1 and 2
// export schemas as they were before D112, and oldRequiredTimers the members
// those schemas required. They are written out here, apart from the table the
// converter reads, so the test fails if that table moves.
var oldTimerBounds = map[string][2]int{
	"session_lease_seconds": {1, 31536000}, "heartbeat_seconds": {1, 3600}, "retirement_seconds": {1, 31536000},
	"observation_interval_seconds": {1, 3600}, "handover_lease_seconds": {1, 31536000}, "join_intent_seconds": {1, 31536000},
	"launch_join_seconds": {1, 31536000}, "stall_not_begun_seconds": {1, 31536000}, "stall_inactive_seconds": {1, 31536000},
	"commitment_window_seconds": {1, 31536000}, "commitment_unresponsive_windows": {1, 100}, "commitment_abandoned_seconds": {1, 31536000},
	"commitment_away_limit_seconds": {1, 31536000}, "lead_absent_seconds": {1, 31536000},
}

var oldRequiredTimers = []string{"session_lease_seconds", "heartbeat_seconds", "retirement_seconds", "observation_interval_seconds",
	"handover_lease_seconds", "join_intent_seconds", "launch_join_seconds", "stall_not_begun_seconds"}

// legacyExport is a valid old export of the given version, changed by mutate.
func legacyExport(t *testing.T, version int, mutate func(export, timers map[string]any, roles []map[string]any)) []byte {
	t.Helper()
	export := decodeJSON(t, oldExport(version, ""))
	var roles []map[string]any
	for _, role := range export["roles"].([]any) {
		roles = append(roles, role.(map[string]any))
	}
	mutate(export, export["expiry"].(map[string]any), roles)
	raw, err := json.Marshal(export)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// Risk (review round 2, edit 2): an old export that was never valid, because
// a timer, limit or capacity was out of its bounds or a required one was
// missing, converts to a version 3 export that publishes. The invalid value
// would be dropped without a word.
func TestConvertExportChecksOldSettings(t *testing.T) {
	type mutation func(export, timers map[string]any, roles []map[string]any)
	type refused struct {
		name, pointer, reason string
		mutate                mutation
	}
	cases := []refused{
		{"heartbeat_seconds 0", "/export/expiry/heartbeat_seconds", "format", func(_, timers map[string]any, _ []map[string]any) { timers["heartbeat_seconds"] = 0 }},
		{"role without limit", "/export/roles/0/limit", "missing", func(_, _ map[string]any, roles []map[string]any) { delete(roles[0], "limit") }},
		{"role without capacity", "/export/roles/1/capacity", "missing", func(_, _ map[string]any, roles []map[string]any) { delete(roles[1], "capacity") }},
		{"no timers", "/export/expiry", "missing", func(export, _ map[string]any, _ []map[string]any) { delete(export, "expiry") }},
		{"limit 0", "/export/roles/0/limit", "format", func(_, _ map[string]any, roles []map[string]any) { roles[0]["limit"] = 0 }},
		{"limit 65", "/export/roles/1/limit", "format", func(_, _ map[string]any, roles []map[string]any) { roles[1]["limit"] = 65 }},
		{"capacity -1", "/export/roles/0/capacity", "format", func(_, _ map[string]any, roles []map[string]any) { roles[0]["capacity"] = -1 }},
		{"capacity 65", "/export/roles/1/capacity", "format", func(_, _ map[string]any, roles []map[string]any) { roles[1]["capacity"] = 65 }},
	}
	for name, bounds := range oldTimerBounds {
		for _, value := range []int{bounds[0] - 1, bounds[1] + 1} {
			cases = append(cases, refused{name + " " + strconv.Itoa(value), "/export/expiry/" + name, "format",
				func(_, timers map[string]any, _ []map[string]any) { timers[name] = value }})
		}
	}
	for _, name := range oldRequiredTimers {
		cases = append(cases, refused{"no " + name, "/export/expiry/" + name, "missing", func(_, timers map[string]any, _ []map[string]any) { delete(timers, name) }})
	}
	for _, version := range []int{1, 2} {
		for _, tc := range cases {
			t.Run("version "+strconv.Itoa(version)+", "+tc.name, func(t *testing.T) {
				_, err := ConvertExport(legacyExport(t, version, tc.mutate), nil)
				refusal, _ := err.(*contract.Refusal)
				want := map[string]any{"pointer": tc.pointer, "reason": tc.reason}
				if refusal == nil || refusal.Code != contract.CodeRequestInvalid || !reflect.DeepEqual(refusal.Data, want) {
					t.Fatalf("err = %#v, want request_invalid with %v", err, want)
				}
			})
		}
	}

	// Every export that was valid before still converts: with each value at
	// the low end of its bounds, at the high end, and with only the members
	// the old schemas required.
	for _, version := range []int{1, 2} {
		for name, mutate := range map[string]mutation{
			"low ends": func(_, timers map[string]any, roles []map[string]any) {
				for timer, bounds := range oldTimerBounds {
					timers[timer] = bounds[0]
				}
				for _, role := range roles {
					role["limit"], role["capacity"] = 1, 0
				}
			},
			"high ends": func(_, timers map[string]any, roles []map[string]any) {
				for timer, bounds := range oldTimerBounds {
					timers[timer] = bounds[1]
				}
				for _, role := range roles {
					role["limit"], role["capacity"] = 64, 64
				}
			},
			"required members only": func(_, timers map[string]any, _ []map[string]any) {
				if len(timers) != len(oldRequiredTimers) {
					t.Fatalf("the fixture states %d timers, want the %d required ones", len(timers), len(oldRequiredTimers))
				}
			},
		} {
			t.Run("version "+strconv.Itoa(version)+", valid, "+name, func(t *testing.T) {
				input := legacyExport(t, version, mutate)
				got, err := ConvertExport(input, nil)
				if err != nil {
					t.Fatal(err)
				}
				want := decodeJSON(t, input)
				delete(want, "expiry")
				want["schema_version"] = 3.0
				for _, role := range want["roles"].([]any) {
					delete(role.(map[string]any), "limit")
					delete(role.(map[string]any), "capacity")
				}
				if converted := decodeJSON(t, got.Export); !reflect.DeepEqual(converted, want) || !slices.Equal(got.Dropped, oldExportDropped) {
					t.Fatalf("converted export = %s, dropped %v", got.Export, got.Dropped)
				}
			})
		}
	}

	// A version 3 export never required these members, so one that still
	// carries some of them converts as before; a value it does carry is
	// still checked.
	partial := func(limit string) []byte {
		return []byte(`{"schema_version": 3, "source": {"name": "example-charter-export", "revision": "example-rev-1"}, "project": "example-project",
			"roles": [{"role": "lead", "limit": ` + limit + `, "needs_approval": true, "instructions": "Example lead instructions.", "grants": []}]}`)
	}
	if got, err := ConvertExport(partial("64"), nil); err != nil || !slices.Equal(got.Dropped, []string{"/export/roles/0/limit"}) {
		t.Fatalf("version 3 with one leftover limit: dropped %v, err %v", got.Dropped, err)
	}
	_, err := ConvertExport(partial("65"), nil)
	if refusal, _ := err.(*contract.Refusal); refusal == nil || !reflect.DeepEqual(refusal.Data, map[string]any{"pointer": "/export/roles/0/limit", "reason": "format"}) {
		t.Fatalf("version 3 with a limit above its bound: err = %#v", err)
	}
}
