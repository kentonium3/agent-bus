package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type restoreHTTP struct {
	t        *testing.T
	store    *storage.Store
	clock    *adjustableClock
	app      *components
	handler  http.Handler
	operator string
	nextKey  int
}

func newRestoreHTTP(t *testing.T, store *storage.Store, clock *adjustableClock, root, operator string) *restoreHTTP {
	app := wire(store, clock, testOrigin, "example", nil, root)
	return &restoreHTTP{t: t, store: store, clock: clock, app: app, handler: newHandler(store, testOrigin, clock, app), operator: operator}
}

type restoreFields map[string]any

func (f *restoreHTTP) send(method, path, bearer, key string, body restoreFields, want contract.Code, data any) {
	f.t.Helper()
	code := f.exchange(method, path, bearer, key, body, data)
	if code != want {
		f.t.Fatalf("%s returned %s, want %s", path, code, want)
	}
}

func (f *restoreHTTP) exchange(method, path, bearer, key string, body restoreFields, data any) contract.Code {
	f.t.Helper()
	var raw []byte
	if body != nil {
		body["schema_version"] = 1
		var err error
		raw, err = json.Marshal(body)
		requireStageB(f.t, err)
	}
	r := request(method, path, string(raw), bearer)
	if key != "" {
		r.Header.Set("Idempotency-Key", key)
	}
	w := respond(f.handler, r)
	var response struct {
		Code contract.Code
		Data json.RawMessage
	}
	requireStageB(f.t, json.Unmarshal(w.Body.Bytes(), &response))
	if response.Code == contract.CodeUnauthenticated &&
		(w.Code != http.StatusUnauthorized || w.Header().Get("WWW-Authenticate") != "Bearer") {
		f.t.Fatalf("%s returned an invalid authentication refusal", path)
	}
	if data != nil && response.Code == contract.CodeOK {
		requireStageB(f.t, json.Unmarshal(response.Data, data))
	}
	return response.Code
}

func (f *restoreHTTP) post(path, bearer string, body restoreFields, data any) {
	f.t.Helper()
	f.nextKey++
	f.send("POST", "/v1/"+path, bearer, fmt.Sprintf("example-restore-%04d", f.nextKey), body, contract.CodeOK, data)
}

func restoreIssue(secret string) restoreFields {
	return restoreFields{"bearer_sha256": restoreHash(secret), "max_registrations": 12, "expires_in_seconds": 600}
}

func restoreRegister(secret string) restoreFields {
	return restoreFields{"bearer_sha256": restoreHash(secret), "machine": "example-workstation",
		"provider": "claude_code", "model": "example-model", "capabilities_declared": []string{}}
}

func (f *restoreHTTP) publish(project string) map[string]string {
	f.t.Helper()
	raw, err := os.ReadFile("../../docs/design/slice-1-contracts/vectors/fixtures/project.json")
	requireStageB(f.t, err)
	var fixture struct {
		Steps []struct {
			HTTP struct {
				Path string
				Body struct{ Export restoreFields }
			}
		}
	}
	requireStageB(f.t, json.Unmarshal(raw, &fixture))
	var policy restoreFields
	for _, step := range fixture.Steps {
		if step.HTTP.Path == "/v1/governance/plan" {
			policy = step.HTTP.Body.Export
			break
		}
	}
	if policy == nil {
		f.t.Fatal("project fixture has no policy export")
	}
	policy["project"] = project
	expiry := policy["expiry"].(map[string]any)
	expiry["stall_not_begun_seconds"] = 60
	f.post("project/configure", f.operator, restoreFields{"action": "create", "project": project}, nil)
	var plan struct {
		Digest   string `json:"project_digest"`
		Revision int    `json:"expected_revision"`
		Roles    []struct{ Role, Digest string }
	}
	f.send("POST", "/v1/governance/plan", f.operator, "", restoreFields{"export": policy}, contract.CodeOK, &plan)
	f.post("governance/publish", f.operator, restoreFields{"export": policy, "approved_digest": plan.Digest, "expected_revision": plan.Revision}, nil)
	digests := make(map[string]string)
	for _, role := range plan.Roles {
		digests[role.Role] = role.Digest
	}
	return digests
}

func restoreJoinBody(project, role, ref, secret string) restoreFields {
	return restoreFields{"project": project, "role": role, "conversation_ref": ref, "bearer_sha256": restoreHash(secret)}
}

func (f *restoreHTTP) join(reg, name, project, role, digest string) string {
	f.t.Helper()
	base, session := name+"-base", name+"-session"
	f.post("identity/register", reg, restoreRegister(base), nil)
	var joined struct{ Intent struct{ ID string } }
	f.post("session/join", base, restoreJoinBody(project, role, name, session), &joined)
	if role == "lead" {
		f.post("project/configure", f.operator, restoreFields{"action": "approve_intent", "project": project, "intent": joined.Intent.ID}, nil)
	}
	var ack struct{ Session struct{ ID string } }
	f.post("governance/acknowledge", base, restoreFields{"intent": joined.Intent.ID, "digest": digest}, &ack)
	if ack.Session.ID == "" {
		f.t.Fatal("join did not yield a session")
	}
	return ack.Session.ID
}

type restoreAssignment struct {
	Message, Delivery struct{ ID string }
}

func (f *restoreHTTP) assign(lead, worker string) restoreAssignment {
	f.t.Helper()
	var assignment restoreAssignment
	f.post("work/assign", lead, restoreFields{"assignee": worker, "subject": "Example", "body": "Example work.", "allow_not_wake_ready": true}, &assignment)
	return assignment
}

func (f *restoreHTTP) alerts(bearer string) []core.AlertEvent {
	f.t.Helper()
	var data struct {
		Items []struct {
			Message struct{ Alert core.AlertEvent }
		}
	}
	f.send("GET", "/v1/message/read?kind=alert", bearer, "", nil, contract.CodeOK, &data)
	var alerts []core.AlertEvent
	for _, item := range data.Items {
		alerts = append(alerts, item.Message.Alert)
	}
	return alerts
}

func openRestoreStore(t *testing.T, root string) *storage.Store {
	t.Helper()
	store, err := storage.Open(root, Families(), storage.Options{})
	requireStageB(t, err)
	t.Cleanup(func() { _ = store.Close() })
	return store
}

func TestRestoreAcrossSnapshotAndRestart(t *testing.T) {
	clock := &adjustableClock{at: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	liveRoot := physicalTempDir(t)
	var oldOperatorID string
	store, err := storage.Create(liveRoot, storage.Meta{Hat: "example", BusOrigin: testOrigin}, Families(), func(store *storage.Store, tx *storage.Tx) error {
		tx.SetNow(clock.Now())
		tx.Change(storage.Change{By: "command", Name: "identity.issue"})
		id, err := wire(store, clock, testOrigin, "example", nil, liveRoot).Identity.CreateOperator(tx, restoreHash(exampleOperator), "")
		oldOperatorID = id
		return err
	})
	requireStageB(t, err)
	requireStageB(t, store.Close())
	store = openRestoreStore(t, liveRoot)
	live := newRestoreHTTP(t, store, clock, liveRoot, exampleOperator)
	bearerPath := filepath.Join(liveRoot, "operator.bearer")
	requireStageB(t, os.WriteFile(bearerPath, []byte(exampleOperator+"\n"), 0600))
	const project, secondary = "example-project", "example-secondary"
	const reg = "example-original-registration"
	const issued = "example-original-issue"
	live.send("POST", "/v1/identity/issue", exampleOperator, issued, restoreIssue(reg), contract.CodeOK, nil)
	digests := live.publish(project)
	secondaryDigests := live.publish(secondary)

	rotatedWorker := live.join(reg, "example-leaving", project, "worker", digests["worker"])
	clock.at = clock.at.Add(7 * time.Second)
	requireStageB(t, live.app.Sweeper.Sweep(clock.Now()))
	const rotated = "example-rotated-session"
	rotation := restoreJoinBody(project, "worker", "example-leaving", rotated)
	const rotationKey = "example-real-rotation"
	var rejoined struct{ Session struct{ ID string } }
	live.send("POST", "/v1/session/join", "example-leaving-session", rotationKey, rotation, contract.CodeOK, &rejoined)
	if rejoined.Session.ID != rotatedWorker {
		t.Fatal("continuity rejoin changed the session identity")
	}

	live.join(reg, "example-old-lead", project, "lead", digests["lead"])
	const oldLead = "example-old-lead-session"
	worker := live.join(reg, "example-old-worker", project, "worker", digests["worker"])
	const oldWorker = "example-old-worker-session"
	oldStalledWorker := live.join(reg, "example-stalled", project, "worker", digests["worker"])
	stalled := live.assign(oldLead, oldStalledWorker)
	live.post("work/begin", "example-stalled-session", restoreFields{"delivery": stalled.Delivery.ID}, nil)
	live.post("session/leave", "example-stalled-session", restoreFields{}, nil)
	if alerts := live.alerts(oldLead); len(alerts) != 1 || alerts[0].Delivery != stalled.Delivery.ID {
		t.Fatal("original stall alert did not reach the old lead")
	}
	terminal := live.assign(oldLead, worker)
	live.post("work/begin", oldWorker, restoreFields{"delivery": terminal.Delivery.ID}, nil)
	live.post("work/finish", oldWorker, restoreFields{"request": terminal.Message.ID, "outcome": "completed", "body": "Example result."}, nil)
	pending := live.assign(oldLead, worker)
	leased := live.assign(oldLead, rotatedWorker)
	var begun struct {
		Delivery struct {
			EffectKey string `json:"effect_key"`
		}
	}
	live.post("work/begin", rotated, restoreFields{"delivery": leased.Delivery.ID}, &begun)
	if begun.Delivery.EffectKey == "" {
		t.Fatal("expected a destination effect key")
	}

	live.join(reg, "example-secondary-lead", secondary, "lead", secondaryDigests["lead"])
	noLeadWorker := live.join(reg, "example-secondary-worker", secondary, "worker", secondaryDigests["worker"])
	undelivered := live.assign("example-secondary-lead-session", noLeadWorker)
	live.post("work/begin", "example-secondary-worker-session", restoreFields{"delivery": undelivered.Delivery.ID}, nil)
	live.post("session/leave", "example-secondary-lead-session", restoreFields{}, nil)
	live.post("session/leave", "example-secondary-worker-session", restoreFields{}, nil)
	snapshot := readSnapshot(t, respond(live.handler, request("POST", snapshotPath, snapshotBody, exampleOperator)))
	snapshotBytes, err := os.ReadFile(filepath.Join(liveRoot, "snapshots", snapshot.Snapshot))
	requireStageB(t, err)
	const lateReg, lateIssue = "example-late-registration", "example-late-issue"
	clock.at = clock.at.Add(time.Millisecond)
	lateBody := restoreIssue(lateReg)
	type issueData struct{ Registration struct{ ID, Status string } }
	var originalIssue issueData
	live.send("POST", "/v1/identity/issue", exampleOperator, lateIssue, lateBody, contract.CodeOK, &originalIssue)
	requireStageB(t, live.store.View(func(tx *storage.Tx) error {
		saved, found, err := tx.Reservation([]any{"operator", oldOperatorID}, lateIssue)
		if err == nil && (!found || saved.Operation != "identity.issue" || saved.State != "committed" || saved.Replays != 0) {
			t.Fatal("post-snapshot identity.issue must have a retained, unsettled receipt")
		}
		return err
	}))
	if originalIssue.Registration.ID == "" || originalIssue.Registration.Status != "active" {
		t.Fatal("post-snapshot issue did not activate the original registration")
	}
	destination := map[string]int{}
	performEffect := func(key string) { destination[key]++ }
	performEffect(begun.Delivery.EffectKey)
	const finishKey = "example-destination-finish"
	finish := restoreFields{"request": leased.Message.ID, "outcome": "completed", "body": "Example destination result."}
	live.send("POST", "/v1/work/finish", rotated, finishKey, finish, contract.CodeOK, nil)
	live.post("session/leave", rotated, restoreFields{}, nil)

	root := physicalTempDir(t)
	requireStageB(t, os.WriteFile(filepath.Join(root, "store.db"), snapshotBytes, 0600))
	candidate := openRestoreStore(t, root)
	alerts := candidate.Owner("manager")
	var stalledAlertKey []any
	for _, tc := range []struct {
		delivery  string
		delivered bool
	}{{stalled.Delivery.ID, true}, {undelivered.Delivery.ID, false}} {
		key, delivered := restoreAlert(t, candidate, alerts, tc.delivery)
		if delivered != tc.delivered {
			t.Fatal("snapshot did not preserve the original alerts' delivery state")
		}
		if tc.delivery == stalled.Delivery.ID {
			stalledAlertKey = key
		}
	}
	requireStageB(t, candidate.Close())
	candidate = openRestoreStore(t, root)
	input := ResetInput{Origin: testOrigin, Hat: "example", Clock: clock}
	before := generation(t, candidate)
	result, err := Reset(candidate, input)
	requireStageB(t, err)
	if before != snapshot.Manifest.Generation || generation(t, candidate) != before+1 ||
		result.StalledWork != 4 || result.Alerts != 4 || result.RegistrationKeys != 1 || result.Sessions != 3 {
		t.Fatalf("unexpected reset generation or counts: credentials=%d keys=%d sessions=%d work=%d alerts=%d",
			result.Credentials, result.RegistrationKeys, result.Sessions, result.StalledWork, result.Alerts)
	}

	// Verify all reset writes are visible together, including the alerts, before restarting.
	requireStageB(t, candidate.Close())
	candidate = openRestoreStore(t, root)
	assertRestoreRecords(t, candidate, before+1, begun.Delivery.EffectKey, terminal, leased,
		[]restoreAssignment{stalled, pending, leased, undelivered}, result)
	requireStageB(t, candidate.Close())
	candidate = openRestoreStore(t, root)
	restored := newRestoreHTTP(t, candidate, clock, root, result.OperatorSecret)
	for _, bearer := range []string{exampleOperator, reg, lateReg, "example-old-lead-base", "example-old-worker-base",
		"example-stalled-base", "example-leaving-base", "example-secondary-lead-base", "example-secondary-worker-base",
		oldLead, oldWorker, "example-stalled-session", "example-leaving-session", rotated,
		"example-secondary-lead-session", "example-secondary-worker-session"} {
		restored.send("GET", "/v1/controller/status", bearer, "", nil, contract.CodeUnauthenticated, nil)
	}
	restored.send("POST", "/v1/session/join", "example-leaving-session", rotationKey, rotation, contract.CodeUnauthenticated, nil)
	restored.send("POST", "/v1/session/join", rotated, rotationKey, rotation, contract.CodeUnauthenticated, nil)
	restored.send("POST", "/v1/work/finish", rotated, finishKey, finish, contract.CodeUnauthenticated, nil)
	restored.send("POST", "/v1/identity/issue", exampleOperator, issued, restoreIssue(reg), contract.CodeUnauthenticated, nil)
	restored.send("POST", "/v1/identity/issue", result.OperatorSecret, issued, restoreIssue(reg), contract.CodeStateConflict, nil)
	for _, bearer := range []string{reg, lateReg} {
		restored.send("POST", "/v1/identity/register", bearer, "example-old-registration-retry", restoreRegister("example-refused-base"), contract.CodeUnauthenticated, nil)
	}
	// ASTRA-4 evidence: retry the same retained request with the new operator.
	var retriedIssue issueData
	restored.send("POST", "/v1/identity/issue", result.OperatorSecret, lateIssue, lateBody, contract.CodeOK, &retriedIssue)
	if retriedIssue.Registration.Status != "active" || retriedIssue.Registration.ID == "" ||
		retriedIssue.Registration.ID == originalIssue.Registration.ID {
		t.Fatal("post-snapshot issue retry must create a new active registration")
	}
	restored.send("POST", "/v1/identity/register", lateReg, "example-late-register", restoreRegister("example-late-base"), contract.CodeOK, nil)
	requireStageB(t, candidate.View(func(tx *storage.Tx) error {
		page, err := tx.InspectRecords("identity/registration_keys", "", 100)
		for _, row := range page.Items {
			if row.ID == originalIssue.Registration.ID {
				t.Fatal("original post-snapshot registration must remain absent from the restored store")
			}
		}
		return err
	}))
	restored.send("GET", "/v1/controller/status", result.OperatorSecret, "", nil, contract.CodeOK, nil)
	const freshReg = "example-fresh-registration"
	restored.post("identity/issue", result.OperatorSecret, restoreIssue(freshReg), nil)
	restored.join(freshReg, "example-new-worker", project, "worker", digests["worker"])
	restored.join(freshReg, "example-new-lead", project, "lead", digests["lead"])
	restored.join(freshReg, "example-new-secondary-lead", secondary, "lead", secondaryDigests["lead"])
	assertRestoreAlerts(t, restored.alerts("example-new-lead-session"), stalled, pending, leased)
	assertRestoreAlerts(t, restored.alerts("example-new-secondary-lead-session"), undelivered)
	restored.post("session/leave", "example-new-lead-session", restoreFields{}, nil)
	restored.join(freshReg, "example-next-lead", project, "lead", digests["lead"])
	assertRestoreAlerts(t, restored.alerts("example-next-lead-session"))

	// Give the fresh worker valid destination evidence as well as the old delivery ID.
	// The client only performs effects for a successful begin.
	begin := restoreFields{"delivery": leased.Delivery.ID, "evidence": restoreFields{
		"kind": "destination_idempotent", "effect_key": begun.Delivery.EffectKey, "reference": "example-destination",
	}}
	before = generation(t, candidate)
	code := restored.exchange("POST", "/v1/work/begin", "example-new-worker-session", "example-rejected-claim", begin, nil)
	if code == contract.CodeOK {
		performEffect(begun.Delivery.EffectKey)
	}
	if code != contract.CodeNotFound || generation(t, candidate) != before || destination[begun.Delivery.EffectKey] != 1 {
		t.Fatal("fresh worker obtained an old claim or repeated its destination effect")
	}

	for _, fixture := range []struct {
		name, owner, family, member string
		key                         []any
		value                       any
		wantError                   string
	}{
		{"invalid retirement deadline", "membership", "sessions", "lease_deadline", []any{worker},
			"2026-99-01T00:00:00.000Z", "month out of range"},
		{"R1-1 delivery", "messaging", "deliveries", "id", []any{pending.Delivery.ID},
			terminal.Delivery.ID, "record ID does not match storage key"},
		{"R1-1 session", "membership", "sessions", "id", []any{worker},
			rotatedWorker, "session record ID does not match storage key"},
		{"R1-2 alert rule", "manager", "alerts", "rule", stalledAlertKey,
			core.RuleNotBegun, "alert tuple does not match storage key"},
		{"R1-2 alert subject", "manager", "alerts", "subject", stalledAlertKey,
			terminal.Delivery.ID, "alert tuple does not match storage key"},
		{"R1-2 alert episode", "manager", "alerts", "episode", stalledAlertKey,
			stalledAlertKey[2].(uint64) + 1, "alert tuple does not match storage key"},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			assertFailedRestorePreservesAuthority(t, live, input, bearerPath, snapshotBytes, fixture.wantError, func(candidate *storage.Store, tx *storage.Tx) error {
				bucket := candidate.Owner(fixture.owner).In(tx)
				raw, found, err := bucket.Get(fixture.family, fixture.key)
				if err != nil {
					return err
				}
				if !found {
					t.Fatal("restore fixture row is missing")
				}
				var row map[string]json.RawMessage
				if err := json.Unmarshal(raw, &row); err != nil {
					return err
				}
				row[fixture.member], err = json.Marshal(fixture.value)
				if err != nil {
					return err
				}
				return bucket.PutRecord(fixture.family, fixture.key, row)
			})
		})
	}
}

func assertRestoreAlerts(t *testing.T, alerts []core.AlertEvent, want ...restoreAssignment) {
	t.Helper()
	counts := map[string]int{}
	for _, alert := range alerts {
		if alert.Rule != core.RuleDeliveryStalled {
			t.Fatal("unexpected restore alert rule")
		}
		counts[alert.Delivery]++
	}
	if len(alerts) != len(want) {
		t.Fatalf("got %d restore alerts, want %d", len(alerts), len(want))
	}
	for _, assignment := range want {
		if counts[assignment.Delivery.ID] != 1 {
			t.Fatal("restore alert missing or duplicated")
		}
	}
}

func restoreAlert(t *testing.T, store *storage.Store, alerts *storage.Owned, delivery string) ([]any, bool) {
	t.Helper()
	var message *string
	var key []any
	requireStageB(t, store.View(func(tx *storage.Tx) error {
		count := 0
		err := alerts.In(tx).Scan("alerts", []any{core.RuleDeliveryStalled, delivery}, func(parts []any, raw []byte) error {
			count++
			key = parts
			var row struct{ Message *string }
			err := json.Unmarshal(raw, &row)
			message = row.Message
			return err
		})
		if err == nil && count != 1 {
			t.Fatalf("found %d stall alert records, want 1", count)
		}
		return err
	}))
	return key, message != nil
}

func assertRestoreRecords(t *testing.T, store *storage.Store, gen uint64, effect string, terminal, leased restoreAssignment, open []restoreAssignment, result ResetResult) {
	t.Helper()
	type row struct {
		storage.RecordMeta
		Delivery, State, Consumption string
		EffectKey                    string `json:"effect_key"`
	}
	requireStageB(t, store.View(func(tx *storage.Tx) error {
		deliveries, obligations := map[string]row{}, map[string]row{}
		messaging := store.Owner("messaging").In(tx)
		for family, rows := range map[string]map[string]row{"deliveries": deliveries, "obligations": obligations} {
			err := messaging.Scan(family, nil, func(_ []any, raw []byte) error {
				var value row
				err := json.Unmarshal(raw, &value)
				rows[value.ID] = value
				return err
			})
			requireStageB(t, err)
		}
		if len(obligations) != len(open)+1 || deliveries[terminal.Delivery.ID].Consumption != "acknowledged" ||
			deliveries[terminal.Delivery.ID].Generation >= gen || deliveries[leased.Delivery.ID].EffectKey != effect {
			t.Fatal("terminal work or restored effect key changed")
		}
		for _, assignment := range open {
			d := deliveries[assignment.Delivery.ID]
			if d.Consumption != "stalled" || d.Generation != gen || d.LastChange.Name != "restore" {
				t.Fatal("open work was not committed as stalled under restore")
			}
			count := 0
			for _, obligation := range obligations {
				if obligation.Delivery == d.ID && obligation.State == "open" && obligation.Generation < gen {
					count++
				}
			}
			if count != 1 {
				t.Fatal("original open obligation changed")
			}
		}
		alerts, retired, revoked := 0, 0, 0
		for owner, family := range map[string]string{"manager": "alerts", "membership": "sessions", "identity": "credentials"} {
			err := store.Owner(owner).In(tx).Scan(family, nil, func(_ []any, raw []byte) error {
				var value struct {
					row
					Message   *string
					RevokedAt *string `json:"revoked_at"`
				}
				if err := json.Unmarshal(raw, &value); err != nil {
					return err
				}
				if value.Generation != gen {
					return nil
				}
				switch owner {
				case "manager":
					if value.Message != nil {
						t.Fatal("restore alert reached a lead before restart")
					}
					alerts++
				case "membership":
					if value.State != "retired" {
						t.Fatal("reset left a session active")
					}
					retired++
				case "identity":
					if value.RevokedAt != nil {
						revoked++
					} else if value.ID != result.OperatorID || value.LastChange.Name != "restore" {
						t.Fatal("unexpected fresh authority")
					}
				}
				return nil
			})
			requireStageB(t, err)
		}
		if alerts != result.Alerts || retired != result.Sessions || revoked != result.Credentials {
			t.Fatal("reset counts disagree with committed records")
		}
		return nil
	}))
}

func assertFailedRestorePreservesAuthority(t *testing.T, live *restoreHTTP, input ResetInput, bearerPath string, snapshot []byte,
	wantError string, corruptRow func(*storage.Store, *storage.Tx) error) {
	t.Helper()
	root := physicalTempDir(t)
	requireStageB(t, os.WriteFile(filepath.Join(root, "store.db"), snapshot, 0600))
	candidate := openRestoreStore(t, root)
	requireStageB(t, candidate.Update(func(tx *storage.Tx) error {
		tx.SetNow(input.Clock.Now())
		tx.Change(storage.Change{By: "rule", Name: "restore"})
		return corruptRow(candidate, tx)
	}))
	requireStageB(t, candidate.Close())
	candidate = openRestoreStore(t, root)
	before, liveBefore := generation(t, candidate), generation(t, live.store)
	result, err := Reset(candidate, input)
	if err == nil || !strings.Contains(err.Error(), wantError) || result != (ResetResult{}) ||
		generation(t, candidate) != before || generation(t, live.store) != liveBefore {
		t.Fatalf("expected reset error containing %q and unchanged generations, got %v", wantError, err)
	}
	raw, err := os.ReadFile(bearerPath)
	requireStageB(t, err)
	if !bytes.Equal(raw, []byte(exampleOperator+"\n")) {
		t.Fatal("failed reset changed the live bearer file")
	}
	live.send("GET", "/v1/controller/status", strings.TrimSpace(string(raw)), "", nil, contract.CodeOK, nil)
	requireStageB(t, candidate.Close())
	candidate = openRestoreStore(t, root)
	candidateHTTP := newRestoreHTTP(t, candidate, live.clock, root, exampleOperator)
	candidateHTTP.send("GET", "/v1/controller/status", exampleOperator, "", nil, contract.CodeOK, nil)
}
