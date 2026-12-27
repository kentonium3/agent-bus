package adminsettings

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

const testHat = "example"

// body wraps members in a file with the two required members.
func body(members string) string {
	if members != "" {
		members = "," + members
	}
	return `{"schema_version":1,"hat":"example"` + members + `}`
}

type validationCase struct {
	name, input string
	want        []string // "pointer reason", in order
	// goOnly marks a failure no schema can express: the schema accepts the input.
	goOnly bool
}

func boundCases() []validationCase {
	var cases []validationCase
	add := func(group, at, name string, min, max int) {
		for _, value := range []int{min - 1, min, max, max + 1} {
			c := validationCase{name: fmt.Sprintf("%s %s=%d", at, name, value), input: body(fmt.Sprintf(group, name, value))}
			if value < min || value > max {
				c.want = []string{at + "/" + name + " out_of_bounds"}
			}
			cases = append(cases, c)
		}
	}
	for _, t := range timers {
		add(`"defaults":{%q:%d}`, "/defaults", t.name, t.min, t.max)
		add(`"projects":{"alpha":{%q:%d}}`, "/projects/alpha", t.name, t.min, t.max)
		if slices.Contains(floorNames, t.name) {
			add(`"program_floors":{"estate":{%q:%d}}`, "/program_floors/estate", t.name, t.min, t.max)
		}
	}
	add(`"projects":{"alpha":{"role_limits":{%q:%d}}}`, "/projects/alpha/role_limits", "worker", 1, 64)
	add(`"projects":{"alpha":{"role_capacity":{%q:%d}}}`, "/projects/alpha/role_capacity", "worker", 0, 64)
	add(`"projects":{"alpha":{%q:%d}}`, "/projects/alpha", "seat_maximum", 1, 64)
	// The seat maximum is a project setting only, and a number.
	return append(cases,
		validationCase{name: "seat_maximum as a string", input: body(`"projects":{"alpha":{"seat_maximum":"3"}}`), want: []string{"/projects/alpha/seat_maximum wrong_type"}},
		validationCase{name: "seat_maximum in defaults", input: body(`"defaults":{"seat_maximum":3}`), want: []string{"/defaults/seat_maximum unknown_member"}})
}

// signalCases are the signal_delivery group through both validators: what the
// schema refuses the walker must refuse, at the member an admin would fix.
func signalCases() []validationCase {
	group := func(name, value string, want ...string) validationCase {
		for i := range want {
			want[i] = "/signal_delivery" + want[i]
		}
		return validationCase{name: "signals: " + name, input: body(`"signal_delivery":` + value), want: want}
	}
	const urgent = "/power/urgent/"
	return []validationCase{
		group("no type", `{}`),
		group("power on with the defaults", `{"power":{}}`),
		group("every level set", `{"power":{"notice":{"deliver":"all"},"urgent":{"deliver":"leads"}}}`),
		group("one level only", `{"power":{"urgent":{"deliver":"all"}}}`),
		group("leads first, built-in lead step", `{"power":{"urgent":{"deliver":"leads_then_seats"}}}`),
		group("shortest lead step", `{"power":{"urgent":{"deliver":"leads_then_seats","lead_step_seconds":30}}}`),
		group("longest lead step, written first", `{"power":{"urgent":{"lead_step_seconds":300,"deliver":"leads_then_seats"}}}`),
		group("group not an object", `[]`, " wrong_type"),
		group("unknown type", `{"network":{}}`, "/network unknown_member"),
		group("case-folded type", `{"Power":{}}`, "/Power case_folded_member"),
		group("type not an object", `{"power":7}`, "/power wrong_type"),
		group("clear has no policy", `{"power":{"clear":{"deliver":"all"}}}`, "/power/clear unknown_member"),
		group("level not an object", `{"power":{"notice":"leads"}}`, "/power/notice wrong_type"),
		group("level without deliver", `{"power":{"notice":{}}}`, "/power/notice/deliver missing_member"),
		group("deliver not a string", `{"power":{"notice":{"deliver":7}}}`, "/power/notice/deliver wrong_type"),
		group("unknown policy", `{"power":{"urgent":{"deliver":"everyone"}}}`, urgent+"deliver out_of_bounds"),
		group("notice cannot wait for a lead", `{"power":{"notice":{"deliver":"leads_then_seats"}}}`, "/power/notice/deliver out_of_bounds"),
		group("lead step too short", `{"power":{"urgent":{"deliver":"leads_then_seats","lead_step_seconds":29}}}`, urgent+"lead_step_seconds out_of_bounds"),
		group("lead step too long", `{"power":{"urgent":{"deliver":"leads_then_seats","lead_step_seconds":301}}}`, urgent+"lead_step_seconds out_of_bounds"),
		group("lead step not a number", `{"power":{"urgent":{"deliver":"leads_then_seats","lead_step_seconds":"2m"}}}`, urgent+"lead_step_seconds wrong_type"),
		group("lead step beside all", `{"power":{"urgent":{"lead_step_seconds":120,"deliver":"all"}}}`, urgent+"lead_step_seconds unknown_member"),
		group("lead step beside leads", `{"power":{"urgent":{"deliver":"leads","lead_step_seconds":120}}}`, urgent+"lead_step_seconds unknown_member"),
		group("lead step without deliver", `{"power":{"urgent":{"lead_step_seconds":120}}}`, urgent+"lead_step_seconds unknown_member", urgent+"deliver missing_member"),
		group("notice has no lead step", `{"power":{"notice":{"deliver":"leads","lead_step_seconds":60}}}`, "/power/notice/lead_step_seconds unknown_member"),
		group("unknown member of a level", `{"power":{"urgent":{"deliver":"all","quiet":true}}}`, urgent+"quiet unknown_member"),
		group("one mistake does not hide another", `{"power":{"notice":{"deliver":"leads_then_seats","lead_step_seconds":10}},"ups":{}}`,
			"/power/notice/deliver out_of_bounds", "/power/notice/lead_step_seconds unknown_member", "/ups unknown_member"),
	}
}

var validationCases = append(append(boundCases(), signalCases()...), []validationCase{
	{name: "minimal", input: body("")},
	{name: "every group", input: body(`"defaults":{"session_lease_seconds":90,"heartbeat_seconds":30},
		"projects":{"alpha":{"session_lease_seconds":120,"role_limits":{"worker":4,"lead":1},"role_capacity":{"worker":3}},"beta":{}},
		"program_floors":{"estate":{"lead_absent_seconds":900},"9-lives":{}}`)},
	{name: "the default file", input: string(Encode(Default(testHat)))},
	{name: "integral number forms", input: body(`"defaults":{"heartbeat_seconds":30.0,"session_lease_seconds":9e1}`)},
	{name: "fraction", input: body(`"defaults":{"heartbeat_seconds":30.5}`), want: []string{"/defaults/heartbeat_seconds wrong_type"}},
	{name: "string for a timer", input: body(`"defaults":{"heartbeat_seconds":"30"}`), want: []string{"/defaults/heartbeat_seconds wrong_type"}},
	{name: "overflowing number", input: body(`"defaults":{"heartbeat_seconds":1e400}`), want: []string{"/defaults/heartbeat_seconds out_of_bounds"}},
	{name: "null group", input: body(`"defaults":null`), want: []string{"/defaults wrong_type"}},
	{name: "array group", input: body(`"projects":[{"a":1}]`), want: []string{"/projects wrong_type"}},
	{name: "project entry not an object", input: body(`"projects":{"alpha":7}`), want: []string{"/projects/alpha wrong_type"}},
	{name: "role group not an object", input: body(`"projects":{"alpha":{"role_limits":4}}`), want: []string{"/projects/alpha/role_limits wrong_type"}},
	{name: "floor entry not an object", input: body(`"program_floors":{"estate":true}`), want: []string{"/program_floors/estate wrong_type"}},
	{name: "unknown root member", input: body(`"quiet_hours":{}`), want: []string{"/quiet_hours unknown_member"}},
	{name: "unknown timer", input: body(`"defaults":{"nap_seconds":1}`), want: []string{"/defaults/nap_seconds unknown_member"}},
	{name: "role limits outside a project", input: body(`"defaults":{"role_limits":{"worker":2}}`), want: []string{"/defaults/role_limits unknown_member"}},
	{name: "timer that is not a floor", input: body(`"program_floors":{"estate":{"heartbeat_seconds":30}}`), want: []string{"/program_floors/estate/heartbeat_seconds unknown_member"}},
	{name: "case-folded timer", input: body(`"defaults":{"Heartbeat_Seconds":30}`), want: []string{"/defaults/Heartbeat_Seconds case_folded_member"}},
	{name: "case-folded root member", input: body(`"Defaults":{}`), want: []string{"/Defaults case_folded_member"}},
	{name: "both required members absent", input: `{}`, want: []string{"/schema_version missing_member", "/hat missing_member"}},
	{name: "later version", input: `{"schema_version":2,"hat":"example"}`, want: []string{"/schema_version version_unsupported"}},
	{name: "version as a string", input: `{"schema_version":"1","hat":"example"}`, want: []string{"/schema_version wrong_type"}},
	{name: "hat not a string", input: `{"schema_version":1,"hat":7}`, want: []string{"/hat wrong_type"}},
	{name: "hat not an ID", input: `{"schema_version":1,"hat":"Not A Hat"}`, want: []string{"/hat invalid_id", "/hat hat_mismatch"}},
	{name: "another bus's hat", input: `{"schema_version":1,"hat":"other"}`, want: []string{"/hat hat_mismatch"}, goOnly: true},
	// Review item 4: a misspelled member still has its value checked, at the pointer as written.
	{name: "case-folded group with a bad value", input: body(`"Defaults":{"heartbeat_seconds":0}`), want: []string{"/Defaults case_folded_member", "/Defaults/heartbeat_seconds out_of_bounds"}},
	{name: "case-folded timer with a bad value", input: body(`"projects":{"alpha":{"Heartbeat_Seconds":"x","ROLE_LIMITS":{"worker":0}}}`), want: []string{
		"/projects/alpha/Heartbeat_Seconds case_folded_member", "/projects/alpha/Heartbeat_Seconds wrong_type",
		"/projects/alpha/ROLE_LIMITS case_folded_member", "/projects/alpha/ROLE_LIMITS/worker out_of_bounds"}},
	{name: "case-folded required members", input: `{"Schema_Version":2,"HAT":"other"}`, want: []string{
		"/Schema_Version case_folded_member", "/Schema_Version version_unsupported", "/HAT case_folded_member", "/HAT hat_mismatch"}},
	// Review item 5: duplicates are found in every object, once per name.
	{name: "duplicate named three times", input: body(`"defaults":{"heartbeat_seconds":30,"heartbeat_seconds":40,"heartbeat_seconds":50}`), want: []string{"/defaults/heartbeat_seconds duplicate_member"}, goOnly: true},
	{name: "duplicate inside an unknown member", input: body(`"extra":{"a":{"b":1,"b":2},"a":3}`), want: []string{"/extra unknown_member", "/extra/a/b duplicate_member", "/extra/a duplicate_member"}},
	{name: "duplicate inside an array", input: body(`"projects":[1,{"a":1,"a":2}]`), want: []string{"/projects wrong_type", "/projects/1/a duplicate_member"}},
	{name: "duplicate inside a wrongly typed timer", input: body(`"defaults":{"heartbeat_seconds":{"a":1,"a":2}}`), want: []string{"/defaults/heartbeat_seconds wrong_type", "/defaults/heartbeat_seconds/a duplicate_member"}},
	{name: "duplicate inside a wrongly typed hat", input: `{"schema_version":1,"hat":[{"a":1,"a":2}]}`, want: []string{"/hat wrong_type", "/hat/0/a duplicate_member"}},
	// Review item 6: bytes that are not UTF-8 are one syntax failure.
	{name: "invalid UTF-8", input: body("\"extra\xff\":0,\"defaults\":{\"heartbeat_seconds\":0}"), want: []string{" syntax"}},
	{name: "duplicate timer", input: body(`"defaults":{"heartbeat_seconds":30,"heartbeat_seconds":40}`), want: []string{"/defaults/heartbeat_seconds duplicate_member"}, goOnly: true},
	{name: "duplicate project", input: body(`"projects":{"alpha":{},"alpha":{}}`), want: []string{"/projects/alpha duplicate_member"}, goOnly: true},
	{name: "invalid project ID", input: body(`"projects":{"Alpha_1":{}}`), want: []string{"/projects/Alpha_1 invalid_id"}},
	{name: "invalid role ID", input: body(`"projects":{"alpha":{"role_capacity":{"9x":1}}}`), want: []string{"/projects/alpha/role_capacity/9x invalid_id"}},
	{name: "invalid program ID", input: body(`"program_floors":{"-estate":{}}`), want: []string{"/program_floors/-estate invalid_id"}},
	{name: "ID that needs pointer escaping", input: body(`"projects":{"a/b~c":{}}`), want: []string{"/projects/a~1b~0c invalid_id"}},
	{name: "not an object", input: `[]`, want: []string{" wrong_type"}},
	{name: "cut short", input: `{"schema_version":1,`, want: []string{" syntax"}},
	{name: "trailing text", input: body("") + "x", want: []string{" syntax"}},
	{name: "empty", input: ``, want: []string{" syntax"}},
	// Review question 1: one mistake must not hide another, at any depth.
	{name: "every failure in one pass", input: `{"schema_version":3,"hat":"other","extra":1,
		"defaults":{"heartbeat_seconds":0,"Session_Lease_Seconds":90,"retirement_seconds":"x","nap":1},
		"projects":{"Bad":{"heartbeat_seconds":3601},"alpha":{"role_limits":{"worker":0,"lead":65},"role_capacity":{"worker":-1},"join_intent_seconds":1.5}},
		"program_floors":{"estate":{"lead_absent_seconds":0,"commitment_unresponsive_windows":101,"heartbeat_seconds":5}}}`,
		want: []string{
			"/schema_version version_unsupported", "/hat hat_mismatch", "/extra unknown_member",
			"/defaults/heartbeat_seconds out_of_bounds", "/defaults/Session_Lease_Seconds case_folded_member",
			"/defaults/retirement_seconds wrong_type", "/defaults/nap unknown_member",
			"/projects/Bad invalid_id", "/projects/Bad/heartbeat_seconds out_of_bounds",
			"/projects/alpha/role_limits/worker out_of_bounds", "/projects/alpha/role_limits/lead out_of_bounds",
			"/projects/alpha/role_capacity/worker out_of_bounds", "/projects/alpha/join_intent_seconds wrong_type",
			"/program_floors/estate/lead_absent_seconds out_of_bounds", "/program_floors/estate/commitment_unresponsive_windows out_of_bounds",
			"/program_floors/estate/heartbeat_seconds unknown_member",
		}},
}...)

func settingsSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	const id = "urn:agent-bus:contract:local.admin-settings:1"
	compiler := jsonschema.NewCompiler()
	for name, address := range map[string]string{"common.schema.json": "urn:agent-bus:contract:common:1", "local/admin-settings.schema.json": id} {
		raw, err := os.ReadFile(filepath.Join("../../docs/design/slice-1-contracts/schemas", name))
		if err != nil {
			t.Fatal(err)
		}
		document, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		if err := compiler.AddResource(address, document); err != nil {
			t.Fatal(err)
		}
	}
	schema, err := compiler.Compile(id)
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

// Risk: the published schema and the Go walker drift apart, so a file one
// accepts the other refuses; or one failure hides another; or a bound, a
// reason or a pointer is wrong. Every case goes through both validators.
func TestSchemaAndWalkerAgree(t *testing.T) {
	schema := settingsSchema(t)
	reasons := map[string]bool{}
	for _, c := range validationCases {
		t.Run(c.name, func(t *testing.T) {
			settings, failures := Parse([]byte(c.input), testHat)
			var got []string
			for _, f := range failures {
				got = append(got, f.Pointer+" "+f.Reason)
				reasons[f.Reason] = true
			}
			if !slices.Equal(got, c.want) {
				t.Errorf("failures:\n got %q\nwant %q", got, c.want)
			}
			if (settings != nil) != (len(failures) == 0) {
				t.Errorf("settings returned = %t with %d failures", settings != nil, len(failures))
			}
			instance, err := jsonschema.UnmarshalJSON(strings.NewReader(c.input))
			schemaValid := err == nil && schema.Validate(instance) == nil
			if want := len(c.want) == 0 || c.goOnly; schemaValid != want {
				t.Errorf("schema valid = %t, want %t", schemaValid, want)
			}
		})
	}
	for _, reason := range []string{ReasonSyntax, ReasonDuplicateMember, ReasonCaseFoldedMember, ReasonUnknownMember, ReasonMissingMember,
		ReasonWrongType, ReasonOutOfBounds, ReasonVersionUnsupported, ReasonHatMismatch, ReasonInvalidID} {
		if !reasons[reason] {
			t.Errorf("no case produces %s", reason)
		}
	}
}

// Risk: a failure names the member but not how to fix it, so the admin needs
// a second pass to learn the allowed range, the expected type or the offset.
func TestFailureData(t *testing.T) {
	for input, want := range map[string]Failure{
		body(`"defaults":{"heartbeat_seconds":0}`):                    {"/defaults/heartbeat_seconds", ReasonOutOfBounds, map[string]any{"bounds": map[string]int{"min": 1, "max": 3600}}},
		body(`"projects":{"alpha":{"role_capacity":{"w":65}}}`):       {"/projects/alpha/role_capacity/w", ReasonOutOfBounds, map[string]any{"bounds": map[string]int{"min": 0, "max": 64}}},
		body(`"defaults":{"heartbeat_seconds":true}`):                 {"/defaults/heartbeat_seconds", ReasonWrongType, map[string]any{"expected": "integer"}},
		body(`"defaults":[]`):                                         {"/defaults", ReasonWrongType, map[string]any{"expected": "object"}},
		body(`"defaults":{"HEARTBEAT_SECONDS":30}`):                   {"/defaults/HEARTBEAT_SECONDS", ReasonCaseFoldedMember, map[string]any{"expected": "heartbeat_seconds"}},
		`{"schema_version":1,"hat":"other"}`:                          {"/hat", ReasonHatMismatch, map[string]any{"expected": testHat}},
		`{"schema_version":2,"hat":"example"}`:                        {"/schema_version", ReasonVersionUnsupported, map[string]any{"supported": []int{1}}},
		`{"schema_version":1,"hat":"example" "defaults":{}}`:          {"", ReasonSyntax, map[string]any{"offset": int64(37)}},
		"{\"schema_version\":1,\"hat\":\"exa\xffmple\"}":              {"", ReasonSyntax, map[string]any{"offset": int64(30)}},
		body(`"program_floors":{"Estate":{}}`):                        {"/program_floors/Estate", ReasonInvalidID, map[string]any{"pattern": `^[a-z0-9][a-z0-9-]{0,63}$`}},
		body(`"projects":{"alpha":{"role_limits":{"Lead":1}}}`):       {"/projects/alpha/role_limits/Lead", ReasonInvalidID, map[string]any{"pattern": `^[a-z][a-z0-9-]{0,47}$`}},
		body(`"projects":{"alpha":{"heartbeat_seconds":3601}}`):       {"/projects/alpha/heartbeat_seconds", ReasonOutOfBounds, map[string]any{"bounds": map[string]int{"min": 1, "max": 3600}}},
		body(`"projects":{"alpha":{"retirement_seconds":0}}`):         {"/projects/alpha/retirement_seconds", ReasonOutOfBounds, map[string]any{"bounds": map[string]int{"min": 1, "max": 31536000}}},
		body(`"projects":{"alpha":{"role_limits":{"lead":0}}}`):       {"/projects/alpha/role_limits/lead", ReasonOutOfBounds, map[string]any{"bounds": map[string]int{"min": 1, "max": 64}}},
		body(`"program_floors":{"estate":{"lead_absent_seconds":0}}`): {"/program_floors/estate/lead_absent_seconds", ReasonOutOfBounds, map[string]any{"bounds": map[string]int{"min": 1, "max": 31536000}}},
	} {
		_, failures := Parse([]byte(input), testHat)
		if len(failures) != 1 || !reflect.DeepEqual(failures[0], want) {
			t.Errorf("%s:\n got %#v\nwant %#v", input, failures, want)
		}
	}
}
