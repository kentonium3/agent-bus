package schemacheck

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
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
			{"pending restore", reply(operation, "state_conflict", run, restore), true},
			{"conflict with null data", reply(operation, "state_conflict", run, `null`), false},
			{"conflict with failures", reply(operation, "state_conflict", run, failures), false},
			{"pending restore on another code", reply(operation, "root_not_found", `null`, restore), false},
		}
	}
	check("cli.controller.run.response:1", local("controller.run")...)
	check("cli.controller.start.response:1", append(local("controller.start"),
		instanceCase{"store before the cut-over", reply("controller.start", "migration_required", run, `{"from_version":6}`), true})...)
	check("cli.controller.settings.init.response:1",
		instanceCase{"pending restore", reply("controller.settings.init", "state_conflict", run, restore), true},
		instanceCase{"conflict with failures", reply("controller.settings.init", "state_conflict", run, failures), false})
	check("cli.controller.restore.response:1",
		instanceCase{"another snapshot while one is pending", reply("controller.restore", "state_conflict", run, restore), true})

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
		instanceCase{"combination without reason", ok(lease, `{"kind":"combination_warning"}`, "checked"), false},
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
			instanceCase{"both conditions", reply("commitment.create", "role_owner_ambiguous", `"agent-bus commitment create --owner-seat example-seat"`, `{"limit_not_one":{"limit":3},`+holders+`}`), true},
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
			instanceCase{"limit without occupancy", reply("session.join", "state_conflict", `null`, `{"limit":1}`), false})
	}
	for _, schema := range []string{"op.governance.acknowledge.response:1", "cli.governance.acknowledge.response:1"} {
		check(schema,
			instanceCase{"over limit", reply("governance.acknowledge", "choice_required", `null`, `{"choices":[],"limit":1,"occupancy":1,"source":"admin_settings"}`), true},
			instanceCase{"limit without source", reply("governance.acknowledge", "choice_required", `null`, `{"choices":[],"limit":1,"occupancy":1}`), false},
			instanceCase{"source alone", reply("governance.acknowledge", "choice_required", `null`, `{"choices":[],"source":"admin_settings"}`), false},
			instanceCase{"full role outside late redemption", reply("governance.acknowledge", "state_conflict", `null`, full), false})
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
