package schemacheck

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"testing"
)

// Risk: a result schema of the admin settings mission accepts a refusal with
// empty or unrelated data, so a product that drops the explanation or the
// repair still validates. Each row is one such instance.
func TestAdminSettingsResultSchemas(t *testing.T) {
	root := contractsPath(t)
	documents, _, problems := loadDocuments(root)
	for _, slice := range []string{"slice-4-contracts", "slice-5-contracts", "slice-6-contracts"} {
		extension, _, more := loadDocuments(filepath.Join(filepath.Dir(root), slice))
		problems = append(problems, more...)
		for address, document := range extension {
			documents[address] = document
		}
	}
	if err := errors.Join(problems...); err != nil {
		t.Fatal(err)
	}
	compiler := newCompiler(documents)
	catalogue, err := readJSON(filepath.Join(root, "catalogue.json"))
	if err != nil {
		t.Fatal(err)
	}
	rows := make(map[string]map[string]any)
	for _, item := range catalogue.(map[string]any)["codes"].([]any) {
		rows[item.(map[string]any)["code"].(string)] = item.(map[string]any)
	}
	reply := func(operation, code, command, data string) string {
		row := rows[code]
		step := "null"
		if text, _ := row["next_step"].(string); text != "" {
			quoted, _ := json.Marshal(text)
			step = fmt.Sprintf(`{"text":%s,"command":%s}`, quoted, command)
		}
		message, _ := json.Marshal(row["message"])
		return fmt.Sprintf(`{"schema_version":1,"operation":%q,"status":%q,"code":%q,"message":%s,"next_step":%s,"warnings":[],"exclusions":[],"data":%s}`,
			operation, row["status"], code, message, step, data)
	}
	check := func(address string, cases ...instanceCase) {
		t.Helper()
		t.Run(address, func(t *testing.T) { checkInstances(t, compileSchema(t, compiler, contractID+address), cases) })
	}
	const run, restore = `"agent-bus controller example"`, `{"pending":"restore"}`
	const resume = `"agent-bus controller restore --root /bus --snapshot store-f7-g1-000000000001.db"`
	const quotedResume = `"'agent-bus' 'controller' 'restore' '--root' '/bus root' '--snapshot' 'store-f7-g1-000000000001.db'"`
	longRoot := "/" + strings.Repeat("b", 300)
	// A 357-character migrate repair, too long for next_step.command.
	longMigrate := "agent-bus controller migrate --root /" + strings.Repeat("m", 320)
	if len(longMigrate) != 357 {
		t.Fatalf("migrate repair is %d characters, want 357", len(longMigrate))
	}
	longResume := `"agent-bus controller restore --root ` + longRoot + ` --snapshot store-f7-g1-000000000001.db"`
	// pending lists the rows every operation that meets an unfinished restore shares.
	pending := func(operation string) []instanceCase {
		return []instanceCase{
			{"pending restore", reply(operation, "state_conflict", resume, restore), true},
			{"pending restore, command too long for next_step", reply(operation, "state_conflict", `null`, `{"pending":"restore","command":`+longResume+`}`), true},
			{"pending restore, quoted command with --root", reply(operation, "state_conflict", quotedResume, restore), true},
			{"pending restore with no command at all", reply(operation, "state_conflict", `null`, restore), false},
			{"short command in the fallback", reply(operation, "state_conflict", `null`, `{"pending":"restore","command":`+resume+`}`), false},
			{"pending restore on another code", reply(operation, "internal_error", resume, restore), false},
		}
	}
	const failures = `{"failures":[{"pointer":"/defaults/heartbeat_seconds","reason":"out_of_bounds","data":{"bounds":{"min":1,"max":3600}}}]}`
	const missing = `{"path":"/bus/admin-settings.json"}`
	local := func(operation string) []instanceCase {
		return []instanceCase{
			{"invalid with failures", reply(operation, "admin_settings_invalid", run, failures), true},
			{"invalid with null data", reply(operation, "admin_settings_invalid", run, `null`), false},
			{"invalid with no failures", reply(operation, "admin_settings_invalid", run, `{"failures":[]}`), false},
			{"invalid with pending restore data", reply(operation, "admin_settings_invalid", run, restore), false},
			{"missing with path", reply(operation, "admin_settings_missing", run, missing), true},
			{"missing with null data", reply(operation, "admin_settings_missing", run, `null`), false},
			{"missing with failures", reply(operation, "admin_settings_missing", run, failures), false},
			{"missing with the whole command in data", reply(operation, "admin_settings_missing", `null`, `{"path":"`+longRoot+`/admin-settings.json","command":"agent-bus controller settings init --root `+longRoot+`"}`), true},
			{"conflict with null data", reply(operation, "state_conflict", run, `null`), false},
			{"conflict with failures", reply(operation, "state_conflict", run, failures), false},
			{"pending restore on a code of its own", reply(operation, "root_not_found", `null`, restore), false},
		}
	}
	check("cli.controller.run.response:1", append(local("controller.run"), pending("controller.run")...)...)
	check("cli.controller.start.response:1", append(append(local("controller.start"), pending("controller.start")...),
		instanceCase{"store before the cut-over", reply("controller.start", "migration_required", run, `{"from_version":6}`), true},
		instanceCase{"store before the cut-over, 357-character repair in data.command", reply("controller.start", "migration_required", `null`, `{"from_version":6,"command":"`+longMigrate+`"}`), true})...)
	check("cli.controller.settings.init.response:1", append(pending("controller.settings.init"),
		instanceCase{"file already exists", reply("controller.settings.init", "state_conflict", `null`, `null`), true},
		instanceCase{"file already exists, with its path", reply("controller.settings.init", "state_conflict", `null`, missing), true},
		instanceCase{"conflict with failures", reply("controller.settings.init", "state_conflict", run, failures), false})...)
	check("cli.controller.restore.response:1", pending("controller.restore")...)
	check("cli.controller.compact.response:1", pending("controller.compact")...)
	check("cli.controller.migrate.response:1", pending("controller.migrate")...)
	check("cli.controller.migrate.response:2", pending("controller.migrate")...)

	const checked = `{"valid":true,"failures":[],"projects":[{"project":"example-project","values":[%s]}],"warnings":[%s],"store_checks":%q}`
	const lease = `{"name":"session_lease_seconds","value":84,"source":"defaults","pointer":"/defaults/session_lease_seconds"}`
	const short = `{"kind":"short_lease","reason":"ordinary_clients","seconds":84}`
	const constrained = `{"kind":"admin_settings_constrained","project":"example-project","role":"worker","commitments":["cm-00000000000000000000000001"]}`
	ok := func(value, warning, store string) string {
		return reply("controller.settings.check", "ok", `null`, fmt.Sprintf(checked, value, warning, store))
	}
	check("cli.controller.settings.check.response:1",
		instanceCase{"checked", ok(lease, short+","+constrained, "checked"), true},
		instanceCase{"unchecked with file findings", ok(lease, short, "unchecked"), true},
		instanceCase{"name outside the closed list", ok(`{"name":"away_hold_seconds","value":1,"source":"built_in"}`, "", "checked"), false},
		instanceCase{"short lease without seconds", ok(lease, `{"kind":"short_lease","reason":"ordinary_clients"}`, "checked"), false},
		instanceCase{"combination without reason", ok(lease, `{"kind":"combination_warning","pointers":["/defaults/heartbeat_seconds"]}`, "checked"), false},
		instanceCase{"combination for the defaults", ok(lease, `{"kind":"combination_warning","reason":"heartbeat_not_below_lease","pointers":["/defaults/heartbeat_seconds"]}`, "checked"), true},
		instanceCase{"combination without the settings that caused it", ok(lease, `{"kind":"combination_warning","reason":"heartbeat_not_below_lease"}`, "checked"), false},
		instanceCase{"combination with no pointer", ok(lease, `{"kind":"combination_warning","reason":"heartbeat_not_below_lease","pointers":[]}`, "checked"), false},
		instanceCase{"unmatched without pointers", ok(lease, `{"kind":"admin_settings_unmatched"}`, "checked"), false},
		instanceCase{"constrained without commitments", ok(lease, `{"kind":"admin_settings_constrained","project":"example-project","role":"worker"}`, "checked"), false},
		instanceCase{"store finding while unchecked", ok(lease, constrained, "unchecked"), false},
		instanceCase{"floor applied while unchecked", ok(`{"name":"lead_absent_seconds","value":900,"source":"program_floors"}`, "", "unchecked"), false},
		instanceCase{"refused with failures", reply("controller.settings.check", "admin_settings_invalid", run, failures), true},
		instanceCase{"refused with pending restore data", reply("controller.settings.check", "admin_settings_invalid", run, restore), false},
		instanceCase{"pending restore on a check", reply("controller.settings.check", "root_not_found", `null`, restore), false})

	convert := func(comparison, differs string) string {
		return reply("governance.convert", "ok", `null`, fmt.Sprintf(`{"dropped":["/export/expiry"],"out":"/work/export.json","comparison":%q,"differs":[%s]}`, comparison, differs))
	}
	check("cli.governance.convert.response:1",
		instanceCase{"checked with a difference", convert("checked", `"/export/expiry/heartbeat_seconds"`), true},
		instanceCase{"unchecked", convert("unchecked", ""), true},
		instanceCase{"unchecked with a difference", convert("unchecked", `"/export/expiry/heartbeat_seconds"`), false})

	const export = `{"members":["/export/expiry"],"required_version":3`
	for _, operation := range []string{"governance.plan", "governance.publish"} {
		check("op."+operation+".response:1",
			instanceCase{"members and version", reply(operation, "admin_setting_in_export", `null`, export+`}`), true},
			instanceCase{"old version only", reply(operation, "admin_setting_in_export", `null`, `{"members":[],"required_version":3}`), true},
			instanceCase{"null data", reply(operation, "admin_setting_in_export", `null`, `null`), false},
			instanceCase{"no members", reply(operation, "admin_setting_in_export", `null`, `{"required_version":3}`), false},
			instanceCase{"no version", reply(operation, "admin_setting_in_export", `null`, `{"members":["/export/expiry"]}`), false},
			instanceCase{"command from the server", reply(operation, "admin_setting_in_export", `null`, export+`,"command":"agent-bus example"}`), false},
			instanceCase{"members on another refusal", reply(operation, "not_found", `null`, export+`}`), false})
		check("cli."+operation+".response:1",
			instanceCase{"whole command added by the CLI", reply(operation, "admin_setting_in_export", `null`, export+`,"command":"agent-bus example"}`), true},
			instanceCase{"no members", reply(operation, "admin_setting_in_export", run, `{"required_version":3}`), false})
	}
	for _, schema := range []string{"op.program.configure.response:1", "cli.program.configure.response:1"} {
		check(schema,
			instanceCase{"floors", reply("program.configure", "admin_setting_in_export", `null`, `{"members":["/floors"]}`), true},
			instanceCase{"export version on a program", reply("program.configure", "admin_setting_in_export", `null`, `{"members":["/floors"],"required_version":3}`), false},
			instanceCase{"no members", reply("program.configure", "admin_setting_in_export", `null`, `{}`), false},
			instanceCase{"command", reply("program.configure", "admin_setting_in_export", `null`, `{"members":["/floors"],"command":"agent-bus example"}`), false})
	}

	const holders = `"occupancy_above_one":{"holders":["s-example0000000000000000001","s-example0000000000000000002"]}`
	for _, schema := range []string{"op.commitment.create.response:1", "cli.commitment.create.response:1"} {
		check(schema,
			instanceCase{"limit only", reply("commitment.create", "role_owner_ambiguous", `null`, `{"limit_not_one":{"limit":3}}`), true},
			instanceCase{"both conditions", reply("commitment.create", "role_owner_ambiguous", `"agent-bus commitment create --conversation example-conversation --owner-seat example-seat --statement '<statement>'"`, `{"limit_not_one":{"limit":3},`+holders+`}`), true},
			instanceCase{"neither condition", reply("commitment.create", "role_owner_ambiguous", `null`, `{}`), false},
			instanceCase{"null data", reply("commitment.create", "role_owner_ambiguous", `null`, `null`), false},
			instanceCase{"where the setting lives", reply("commitment.create", "role_owner_ambiguous", `null`, `{"limit_not_one":{"limit":3,"pointer":"/projects/example-project/role_limits/worker"}}`), false},
			instanceCase{"condition on another refusal", reply("commitment.create", "not_found", `null`, `{"limit_not_one":{"limit":3}}`), false})
	}

	const full = `{"reason":"role_full","seat":"example-seat","limit":1,"occupancy":1,"source":"admin_settings"}`
	const status = `"agent-bus seat status --seat example-seat"`
	for _, schema := range []string{"op.session.join.response:1", "cli.session.join.response:1"} {
		check(schema,
			instanceCase{"full role at late redemption", reply("session.join", "state_conflict", status, full), true},
			instanceCase{"bare conflict", reply("session.join", "state_conflict", `null`, `null`), true},
			instanceCase{"full role without the seat", reply("session.join", "state_conflict", status, `{"reason":"role_full","limit":1,"occupancy":1,"source":"admin_settings"}`), false},
			instanceCase{"full role without occupancy", reply("session.join", "state_conflict", status, `{"reason":"role_full","seat":"example-seat","limit":1,"source":"admin_settings"}`), false},
			instanceCase{"full role without the command", reply("session.join", "state_conflict", `null`, full), false},
			instanceCase{"full role with another command", reply("session.join", "state_conflict", run, full), false},
			instanceCase{"full role on another code", reply("session.join", "forbidden", status, full), false},
			instanceCase{"role removed from the policy, with no holder", reply("session.join", "state_conflict", status, `{"reason":"role_full","seat":"example-seat","limit":0,"occupancy":0,"source":"admin_settings"}`), true},
			instanceCase{"limit without occupancy", reply("session.join", "state_conflict", `null`, `{"limit":1}`), false})
	}
	const intent = `"intent":{"id":"j-example0000000000000000022","state":%q,"scope":null,"deadline":"2000-01-01T00:00:00.000Z","launch_id":null}`
	menu := func(state, more string) string {
		return reply("governance.acknowledge", "choice_required", `null`, `{"choices":[],`+fmt.Sprintf(intent, state)+more+`}`)
	}
	const triplet = `,"limit":1,"occupancy":1,"source":"admin_settings"`
	for _, schema := range []string{"op.governance.acknowledge.response:1", "cli.governance.acknowledge.response:1"} {
		check(schema,
			instanceCase{"full role returns to the menu", menu("available", triplet), true},
			instanceCase{"return to the menu without the comparison", menu("available", ""), false},
			instanceCase{"awaiting approval needs none", menu("awaiting_approval", ""), true},
			instanceCase{"over limit", reply("governance.acknowledge", "choice_required", `null`, `{"choices":[],"limit":1,"occupancy":1,"source":"admin_settings"}`), true},
			instanceCase{"limit without source", reply("governance.acknowledge", "choice_required", `null`, `{"choices":[],"limit":1,"occupancy":1}`), false},
			instanceCase{"source alone", reply("governance.acknowledge", "choice_required", `null`, `{"choices":[],"source":"admin_settings"}`), false},
			instanceCase{"full role outside late redemption", reply("governance.acknowledge", "state_conflict", `null`, full), false})
	}

	const wait = `{"number":1,"label":"Wait","command":null,"approver":"agent"}`
	const repo = `{"number":1,"label":"Use the first repository","command":"agent-bus seat add --seat example-seat --repo first","approver":"operator"}`
	seat := func(operation, code, data string) string { return reply(operation, code, `null`, data) }
	const start = `"agent-bus start --seat example-seat"`
	for _, target := range []struct{ schema, operation string }{
		{"op.seat.start.response:1", "seat.start"}, {"cli.seat.start.response:1", "seat.start"},
		{"cli.seat.add.response:1", "seat.add"}, {"cli.seat.restart.response:1", "seat.restart"},
	} {
		check(target.schema,
			instanceCase{"wait-only capacity refusal", seat(target.operation, "choice_required", `{"seat":"example-seat","choices":[`+wait+`]`+triplet+`}`), true},
			instanceCase{"wait-only refusal without the comparison", seat(target.operation, "choice_required", `{"seat":"example-seat","choices":[`+wait+`]}`), false},
			instanceCase{"wait-only refusal with the limit alone", seat(target.operation, "choice_required", `{"seat":"example-seat","choices":[`+wait+`],"limit":1}`), false},
			instanceCase{"repository choice needs none", seat(target.operation, "choice_required", `{"seat":"example-seat","choices":[`+repo+`,`+wait+`]}`), true},
			instanceCase{"stale restart pin needs none", seat(target.operation, "state_conflict", `{"seat":"example-seat"}`), true})
	}
	check("cli.seat.start.response:1",
		instanceCase{"single Wait menu with no eligible seat", seat("seat.start", "choice_required", `{"choices":[`+wait+`]}`), true},
		instanceCase{"capacity refusal with data.seat and no comparison", seat("seat.start", "choice_required", `{"seat":"example-seat","choices":[`+wait+`]}`), false})
	for _, schema := range []string{"op.seat.start.response:1", "cli.seat.start.response:1"} {
		check(schema,
			instanceCase{"fresh_conversation on another code", seat("seat.start", "state_conflict", `{"reason":"session_retired","fresh_conversation":true}`), false},
			instanceCase{"rule-retired resume, slot taken", seat("seat.start", "not_member", `{"reason":"session_retired"}`), true},
			instanceCase{"rule-retired resume, conversation held", seat("seat.start", "not_member", `{"reason":"session_retired","fresh_conversation":true}`), true},
			instanceCase{"rule-retired resume with a comparison", seat("seat.start", "not_member", `{"reason":"session_retired"`+triplet+`}`), false},
			// D121: the session left (session.leave). The resume decision's
			// plain not_member, with null data, passes through unchanged.
			instanceCase{"left", seat("seat.start", "not_member", `null`), true},
			// D121, post-merge review finding 1: the fresh refusal for a revoked
			// base names the agents registered in its place.
			instanceCase{"revoked base, replacements named", reply("seat.start", "not_member", start, `{"disposition":"fresh","replacement_agents":["a-00000000000000000000000001"]}`), true},
			instanceCase{"replacements with no disposition", reply("seat.start", "not_member", start, `{"reason":"session_retired","replacement_agents":["a-00000000000000000000000001"]}`), false},
			instanceCase{"replacements on recover", reply("seat.start", "unauthenticated", start, `{"disposition":"recover","replacement_agents":["a-00000000000000000000000001"]}`), false},
			instanceCase{"no replacement named", reply("seat.start", "not_member", start, `{"disposition":"fresh","replacement_agents":[]}`), false},
			instanceCase{"not a member with empty data", seat("seat.start", "not_member", `{}`), false},
			instanceCase{"not a member for another reason", seat("seat.start", "not_member", `{"reason":"conversation_changed"}`), false})
	}
	for _, schema := range []string{"op.session.offer.response:1", "cli.session.offer.response:1"} {
		check(schema,
			instanceCase{"full role", seat("session.offer", "state_conflict", `{"limit":1,"occupancy":1,"source":"admin_settings"}`), true},
			instanceCase{"intent already offered", seat("session.offer", "state_conflict", `null`), true},
			instanceCase{"limit alone", seat("session.offer", "state_conflict", `{"limit":1}`), false})
	}

	const sha = `"0000000000000000000000000000000000000000000000000000000000000001"`
	migrated := func(to int, settings string) string {
		return fmt.Sprintf(`{"root":"/bus","from_version":%d,"to_version":%d,"steps":[],"snapshot":null%s}`, to, to, settings)
	}
	const published = `,"admin_settings":{"path":"/bus/admin-settings.json","sha256":` + sha + `,"superseded":[]}`
	check("cli.controller.migrate.response:2#/$defs/run",
		instanceCase{"rerun at format 7", migrated(7, published), true},
		instanceCase{"rerun at format 7 without the file", migrated(7, ""), false},
		instanceCase{"format 6", migrated(6, ""), true},
		instanceCase{"format 6 with a file", migrated(6, published), false})
	check("cli.controller.migrate.response:1",
		instanceCase{"rerun at format 7", reply("controller.migrate", "unchanged", `null`, migrated(7, published)), true},
		instanceCase{"rerun at format 7 without the file", reply("controller.migrate", "unchanged", `null`, migrated(7, "")), false},
		instanceCase{"format 6 with a file", reply("controller.migrate", "unchanged", `null`, migrated(6, published)), false})
	manifest := func(format int, settings string) string {
		return fmt.Sprintf(`{"format_version":%d,"generation":1,"last_sequence":1,"sha256":%s,"taken_at":"2026-12-01T18:00:00.001Z","hat":"example","origin":"https://bus.example.test"%s}`, format, sha, settings)
	}
	const carried = `,"admin_settings":{"sha256":` + sha + `,"size":120}`
	check("local.snapshot-manifest:1",
		instanceCase{"format 7", manifest(7, carried), true},
		instanceCase{"format 7 without settings", manifest(7, ""), false},
		instanceCase{"format 7 without size", manifest(7, `,"admin_settings":{"sha256":`+sha+`}`), false},
		instanceCase{"format 6", manifest(6, ""), true},
		instanceCase{"format 6 with settings", manifest(6, carried), false})
	check("op.controller.status.response:1#/$defs/status_data/properties/admin_settings",
		instanceCase{"version 1", `{"path":"/bus/admin-settings.json","sha256":` + sha + `,"schema_version":1}`, true},
		instanceCase{"another version", `{"path":"/bus/admin-settings.json","sha256":` + sha + `,"schema_version":2}`, false})
}
