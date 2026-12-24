package schemacheck

import "testing"

// Risk: a signal schema accepts a shape the contract rules out, such as an
// urgent report with no deadline, a notice alert that names a deadline, or a
// signal object on another rule, so a product that sends it still validates.
func TestSignalSchemas(t *testing.T) {
	compiler := contractCompiler(t)
	check := func(address string, cases ...instanceCase) {
		t.Helper()
		t.Run(address, func(t *testing.T) { checkInstances(t, compileSchema(t, compiler, contractID+address), cases) })
	}
	const at, later = `"2000-01-01T00:00:00.000Z"`, `"2000-01-01T00:10:00.000Z"`
	const report = `{"schema_version":1,"type":"power","observed_at":` + at + `,"level":`
	check("op.signal.emit.request:1",
		instanceCase{"urgent with a deadline", report + `"urgent","deadline_seconds":600}`, true},
		instanceCase{"urgent without a deadline", report + `"urgent"}`, false},
		instanceCase{"notice", report + `"notice"}`, true},
		instanceCase{"notice with a deadline", report + `"notice","deadline_seconds":600}`, false},
		instanceCase{"clear with a deadline", report + `"clear","deadline_seconds":600}`, false},
		instanceCase{"deadline too long", report + `"urgent","deadline_seconds":3601}`, false},
		instanceCase{"deadline of zero", report + `"urgent","deadline_seconds":0}`, false},
		instanceCase{"unknown is never reported", report + `"unknown"}`, false},
		instanceCase{"another type", `{"schema_version":1,"type":"network","observed_at":` + at + `,"level":"notice"}`, false},
		instanceCase{"producer text", report + `"notice","text":"Example"}`, false},
	)
	check("op.signal.issue.request:1",
		instanceCase{"one type", `{"schema_version":1,"name":"ups","types":["power"],"bearer_sha256":"0000000000000000000000000000000000000000000000000000000000000001"}`, true},
		instanceCase{"no type", `{"schema_version":1,"name":"ups","types":[],"bearer_sha256":"0000000000000000000000000000000000000000000000000000000000000001"}`, false},
		instanceCase{"an expiry", `{"schema_version":1,"name":"ups","types":["power"],"expires_in_seconds":600,"bearer_sha256":"0000000000000000000000000000000000000000000000000000000000000001"}`, false},
	)

	const signal = `{"rule":"external_signal","request":null,"episode":1,"signal":{"type":"power","raised_at":` + at + `,"level":`
	check("event.alert:1",
		instanceCase{"urgent", signal + `"urgent","deadline":` + later + `,"expires_at":` + later + `}}`, true},
		instanceCase{"urgent to a lead in its lead step", signal + `"urgent","deadline":` + later + `,"expires_at":` + later + `,"acknowledge_by":` + at + `}}`, true},
		instanceCase{"urgent without a deadline", signal + `"urgent","expires_at":` + later + `}}`, false},
		instanceCase{"notice", signal + `"notice","expires_at":` + later + `}}`, true},
		instanceCase{"notice with a deadline", signal + `"notice","deadline":` + later + `,"expires_at":` + later + `}}`, false},
		instanceCase{"notice with a lead step", signal + `"notice","expires_at":` + later + `,"acknowledge_by":` + at + `}}`, false},
		instanceCase{"notice without an expiry", signal + `"notice"}}`, false},
		instanceCase{"clear", signal + `"clear"}}`, true},
		instanceCase{"clear with an expiry", signal + `"clear","expires_at":` + later + `}}`, false},
		instanceCase{"unknown", signal + `"unknown"}}`, true},
		instanceCase{"unknown with a deadline", signal + `"unknown","deadline":` + later + `}}`, false},
		instanceCase{"no signal", `{"rule":"external_signal","request":null,"episode":1}`, false},
		instanceCase{"no episode", `{"rule":"external_signal","request":null,"signal":{"type":"power","raised_at":` + at + `,"level":"clear"}}`, false},
		instanceCase{"with a delivery", signal + `"clear"},"delivery":"d-example0000000000000000001"}`, false},
		instanceCase{"with a project", signal + `"clear"},"project":"example-project"}`, false},
		instanceCase{"with free text", signal + `"clear","text":"Example"}}`, false},
		instanceCase{"signal on lead_absent", `{"rule":"lead_absent","request":null,"episode":1,"project":"example-project","signal":{"type":"power","raised_at":` + at + `,"level":"clear"}}`, false},
		instanceCase{"signal on session_away", `{"rule":"session_away","request":null,"episode":1,"session":"s-example0000000000000000001","away":{"project":"example-project","role":"worker","seat":null,"since":` + at + `,"held_until":` + later + `},"signal":{"type":"power","raised_at":` + at + `,"level":"clear"}}`, false},
		instanceCase{"signal on not_begun", `{"rule":"not_begun","request":"m-example0000000000000000001","episode":1,"delivery":"d-example0000000000000000001","signal":{"type":"power","raised_at":` + at + `,"level":"clear"}}`, false},
		instanceCase{"lead_absent still valid", `{"rule":"lead_absent","request":null,"episode":1,"project":"example-project"}`, true},
		instanceCase{"commitment_quiet still valid", `{"rule":"commitment_quiet","request":null,"episode":1,"commitment":"cm-example0000000000000000001"}`, true},
	)

	const settings = `{"schema_version":1,"hat":"example-hat","signal_delivery":`
	check("local.admin-settings:1",
		instanceCase{"type on with defaults", settings + `{"power":{}}}`, true},
		instanceCase{"no type", settings + `{}}`, true},
		instanceCase{"everyone at once", settings + `{"power":{"notice":{"deliver":"all"},"urgent":{"deliver":"all"}}}}`, true},
		instanceCase{"lead step", settings + `{"power":{"urgent":{"deliver":"leads_then_seats","lead_step_seconds":30}}}}`, true},
		instanceCase{"one level only", settings + `{"power":{"urgent":{"deliver":"leads"}}}}`, true},
		instanceCase{"level without deliver", settings + `{"power":{"notice":{}}}}`, false},
		instanceCase{"lead step without deliver", settings + `{"power":{"urgent":{"lead_step_seconds":300}}}}`, false},
		instanceCase{"lead step too short", settings + `{"power":{"urgent":{"deliver":"leads_then_seats","lead_step_seconds":29}}}}`, false},
		instanceCase{"lead step too long", settings + `{"power":{"urgent":{"deliver":"leads_then_seats","lead_step_seconds":301}}}}`, false},
		instanceCase{"lead step without a lead step policy", settings + `{"power":{"urgent":{"deliver":"all","lead_step_seconds":60}}}}`, false},
		instanceCase{"notice cannot wait for a lead", settings + `{"power":{"notice":{"deliver":"leads_then_seats"}}}}`, false},
		instanceCase{"notice has no lead step", settings + `{"power":{"notice":{"deliver":"leads","lead_step_seconds":60}}}}`, false},
		instanceCase{"unknown type", settings + `{"network":{}}}`, false},
		instanceCase{"unknown level", settings + `{"power":{"clear":{"deliver":"all"}}}}`, false},
	)
}
