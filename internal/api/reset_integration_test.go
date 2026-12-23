package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/install"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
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

// restoreSettings is the admin settings value of the project fixture export
// these tests publish, with its not-begun stall raised to 60 as publish does.
func restoreSettings(t *testing.T) *adminsettings.Settings {
	worker := adminsettings.Project{RoleLimits: map[string]int{"worker": 3}, RoleCapacity: map[string]int{"worker": 2}}
	return settingstest.Of(t, adminsettings.File{
		Defaults: adminsettings.Values{"session_lease_seconds": 6, "heartbeat_seconds": 2, "observation_interval_seconds": 2,
			"handover_lease_seconds": 4, "join_intent_seconds": 120, "launch_join_seconds": 4, "retirement_seconds": 12, "stall_not_begun_seconds": 60},
		Projects: map[string]adminsettings.Project{"example-project": worker, "example-secondary": worker},
	})
}

func newRestoreHTTP(t *testing.T, store *storage.Store, clock *adjustableClock, root, operator string) *restoreHTTP {
	app := wire(store, store.Owner("membership"), clock, testOrigin, "example", nil, root, Config{settings: restoreSettings(t)})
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
	return restoreFields{"project": project, "role": role, "conversation_ref": ref,
		"workspace_ref": "example-restore-workspace", "bearer_sha256": restoreHash(secret)}
}

func (f *restoreHTTP) join(reg, name, project, role, digest string) string {
	f.t.Helper()
	base, session := name+"-base", name+"-session"
	f.post("identity/register", reg, restoreRegister(base), nil)
	var joined struct{ Intent struct{ ID string } }
	f.post("session/join", base, restoreJoinBody(project, role, name, session), &joined)
	if role == "lead" {
		f.post("project/configure", f.operator, restoreFields{"action": "approve_intent", "project": project, "intent": joined.Intent.ID, "role": role}, nil)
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
	liveRoot := filepath.Join(physicalTempDir(t), "controller")
	config, err := install.ControllerConfigureWithHosted(Families(), nil, install.CheckHostedTarget)(t.Context(), map[string]string{
		"root": liveRoot, "hat": "example", "origin": testOrigin, "listen": "192.0.2.1:8443",
	}, nil)
	requireStageB(t, err)
	oldOperatorID := config.Data.(map[string]string)["operator_id"]
	bearerPath := filepath.Join(liveRoot, "operator.bearer")
	oldBearer, err := os.ReadFile(bearerPath)
	requireStageB(t, err)
	oldOperator := strings.TrimSpace(string(oldBearer))
	store := openRestoreStore(t, liveRoot)
	live := newRestoreHTTP(t, store, clock, liveRoot, oldOperator)
	const project, secondary = "example-project", "example-secondary"
	const reg = "example-original-registration"
	const issued = "example-original-issue"
	live.send("POST", "/v1/identity/issue", oldOperator, issued, restoreIssue(reg), contract.CodeOK, nil)
	digests := live.publish(project)
	secondaryDigests := live.publish(secondary)

	rotatedWorker := live.join(reg, "example-leaving", project, "worker", digests["worker"])
	clock.at = clock.at.Add(7 * time.Second)
	// Sweep through the away hold as well, so the session is gone (D109).
	requireStageB(t, live.app.Sweeper.Sweep(clock.Now().Add(membership.AwayHold)))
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
	// The lead's arrival first published the note retained for the worker that
	// lapsed before any lead had joined (D109).
	if alerts := live.alerts(oldLead); len(alerts) != 2 || alerts[0].Session != rotatedWorker || alerts[1].Delivery != stalled.Delivery.ID {
		t.Fatal("the retained away note and the original stall alert did not reach the old lead")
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
	snapshot := readSnapshot(t, respond(live.handler, request("POST", snapshotPath, snapshotBody, oldOperator)))
	snapshotBytes, err := os.ReadFile(filepath.Join(liveRoot, "snapshots", snapshot.Snapshot))
	requireStageB(t, err)
	const lateReg, lateIssue = "example-late-registration", "example-late-issue"
	clock.at = clock.at.Add(time.Millisecond)
	lateBody := restoreIssue(lateReg)
	type issueData struct{ Registration struct{ ID, Status string } }
	var originalIssue issueData
	live.send("POST", "/v1/identity/issue", oldOperator, lateIssue, lateBody, contract.CodeOK, &originalIssue)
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
	for _, bearer := range []string{oldOperator, reg, lateReg, "example-old-lead-base", "example-old-worker-base",
		"example-stalled-base", "example-leaving-base", "example-secondary-lead-base", "example-secondary-worker-base",
		oldLead, oldWorker, "example-stalled-session", "example-leaving-session", rotated,
		"example-secondary-lead-session", "example-secondary-worker-session"} {
		restored.send("GET", "/v1/controller/status", bearer, "", nil, contract.CodeUnauthenticated, nil)
	}
	restored.send("POST", "/v1/session/join", "example-leaving-session", rotationKey, rotation, contract.CodeUnauthenticated, nil)
	restored.send("POST", "/v1/session/join", rotated, rotationKey, rotation, contract.CodeUnauthenticated, nil)
	restored.send("POST", "/v1/work/finish", rotated, finishKey, finish, contract.CodeUnauthenticated, nil)
	restored.send("POST", "/v1/identity/issue", oldOperator, issued, restoreIssue(reg), contract.CodeUnauthenticated, nil)
	restored.send("POST", "/v1/identity/issue", result.OperatorSecret, issued, restoreIssue(reg), contract.CodeStateConflict, nil)
	for _, bearer := range []string{reg, lateReg} {
		restored.send("POST", "/v1/identity/register", bearer, "example-old-registration-retry", restoreRegister("example-refused-base"), contract.CodeUnauthenticated, nil)
	}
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

	t.Run("publish and start", func(t *testing.T) {
		requireStageB(t, live.store.Close())
		restoreThroughInstall(t, liveRoot, snapshot, snapshotBytes, pending, worker, oldBearer, lateReg, lateIssue,
			lateBody, project, digests["lead"])
	})
}

func restoreThroughInstall(t *testing.T, root string, snapshot snapshotData, snapshotBytes []byte, pending restoreAssignment,
	worker string, oldBearer []byte, lateReg, lateIssue string, lateBody restoreFields, project, leadDigest string) {
	t.Helper()
	state := physicalTempDir(t)
	t.Setenv("XDG_STATE_HOME", state)
	t.Setenv("XDG_CONFIG_HOME", physicalTempDir(t))
	attempts := filepath.Join(state, "agent-bus", "attempts")
	requireStageB(t, platform.CreateOwnerOnlyDir(filepath.Dir(attempts)))
	requireStageB(t, platform.CreateOwnerOnlyDir(attempts))
	const ref = "lateissuance"
	intent, err := json.Marshal(lateBody)
	requireStageB(t, err)
	digest, err := contract.IntentSHA256("identity.issue", intent)
	requireStageB(t, err)
	now := contract.FormatTime(time.Now())
	attempt := map[string]any{
		"schema_version": 1, "attempt": ref, "operation": "identity.issue", "state": "unknown", "retry_key": lateIssue,
		"scope":         map[string]any{"origin": testOrigin, "conversation_ref": nil, "project": nil, "session": nil},
		"intent":        map[string]any{"method": "POST", "path": "/v1/identity/issue", "body": json.RawMessage(intent)},
		"intent_sha256": digest, "created_at": now, "updated_at": now,
		"local": map[string]any{"channel_nonce": nil, "secret_out": filepath.Join(state, "registration.bearer"),
			"registration_secret_file": nil, "registration_secret_sha256": nil},
	}
	raw, err := json.Marshal(attempt)
	requireStageB(t, err)
	attemptPath := filepath.Join(attempts, ref+".json")
	requireStageB(t, platform.WriteAtomic(attemptPath, raw, 0600))

	// The corrupt snapshot is structurally valid and has its own matching
	// manifest. Reset fails when it reaches the mismatched session identity.
	brokenRoot := physicalTempDir(t)
	requireStageB(t, os.WriteFile(filepath.Join(brokenRoot, "store.db"), snapshotBytes, 0600))
	broken := openRestoreStore(t, brokenRoot)
	requireStageB(t, broken.Update(func(tx *storage.Tx) error {
		tx.SetNow(time.Now())
		tx.Change(storage.Change{By: "rule", Name: "restore"})
		bucket := broken.Owner("membership").In(tx)
		key := []any{worker}
		raw, found, err := bucket.Get("sessions", key)
		if err != nil || !found {
			t.Fatal("missing snapshot session")
		}
		var row map[string]json.RawMessage
		requireStageB(t, json.Unmarshal(raw, &row))
		id, err := contract.NewID('s')
		requireStageB(t, err)
		row["id"], err = json.Marshal(id)
		requireStageB(t, err)
		return bucket.PutRecord("sessions", key, row)
	}))
	badManifest, err := migrate.SnapshotStore(broken, filepath.Join(root, "snapshots"), restoreSettings(t).Bytes())
	requireStageB(t, err)
	requireStageB(t, broken.Close())
	badName, _ := migrate.SnapshotFiles(badManifest)

	handler := install.ControllerRestore(Families(), Reset)
	restore := func(name string, want contract.Code) {
		t.Helper()
		opts := map[string]string{"root": root, "snapshot": name}
		_, err := handler(t.Context(), opts, nil)
		refusal, ok := errors.AsType[*contract.Refusal](err)
		if !ok || refusal.Code != contract.CodeConfirmationRequired {
			t.Fatalf("restore did not request confirmation: %v", err)
		}
		opts["confirm"] = refusal.Data.(map[string]string)["expected_digest"]
		result, err := handler(t.Context(), opts, nil)
		if want == contract.CodeOK {
			requireStageB(t, err)
			if result.Code != want {
				t.Fatalf("restore returned %s, want %s", result.Code, want)
			}
		} else if failure, ok := errors.AsType[*contract.Refusal](err); !ok || failure.Code != want {
			t.Fatalf("restore returned %v, want %s", err, want)
		}
	}
	dbPath, bearerPath := filepath.Join(root, "store.db"), filepath.Join(root, "operator.bearer")
	before, err := os.ReadFile(dbPath)
	requireStageB(t, err)
	restore(badName, contract.CodeInternalError)
	for path, want := range map[string][]byte{dbPath: before, bearerPath: oldBearer, attemptPath: raw} {
		got, err := os.ReadFile(path)
		requireStageB(t, err)
		if !bytes.Equal(got, want) {
			t.Fatal("failed restore changed the database, bearer, or attempt")
		}
	}
	clock := &adjustableClock{at: time.Now()}
	liveStore := openRestoreStore(t, root)
	oldOperator := strings.TrimSpace(string(oldBearer))
	newRestoreHTTP(t, liveStore, clock, root, oldOperator).
		send("GET", "/v1/controller/status", oldOperator, "", nil, contract.CodeOK, nil)
	requireStageB(t, liveStore.Close())

	restore(snapshot.Snapshot, contract.CodeOK)
	if _, err := os.Lstat(attemptPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("late issuance attempt survived publication")
	}
	var output bytes.Buffer
	exit := cli.Main([]string{"identity", "issue", "--attempt", ref, "--json"}, nil, &output, io.Discard)
	var reply struct{ Code contract.Code }
	requireStageB(t, json.Unmarshal(output.Bytes(), &reply))
	if exit != 2 || reply.Code != contract.CodeUsageInvalid {
		t.Fatal("CLI could still replay the late issuance attempt")
	}
	published, err := os.ReadFile(bearerPath)
	requireStageB(t, err)
	operator := strings.TrimSpace(string(published))
	clock.at = time.Now()
	restored := openRestoreStore(t, root)
	server := newRestoreHTTP(t, restored, clock, root, operator)
	// Run the same startup transaction as Run before serving the first join.
	requireStageB(t, server.app.start(restored, clock))
	server.send("GET", "/v1/controller/status", operator, "", nil, contract.CodeOK, nil)
	server.send("GET", "/v1/controller/status", oldOperator, "", nil, contract.CodeUnauthenticated, nil)
	server.send("POST", "/v1/identity/register", lateReg, "example-late-register",
		restoreRegister("example-late-base"), contract.CodeUnauthenticated, nil)
	const freshReg = "example-published-registration"
	server.post("identity/issue", operator, restoreIssue(freshReg), nil)
	server.join(freshReg, "example-published-lead", project, "lead", leadDigest)
	alerts := server.alerts("example-published-lead-session")
	matched := 0
	for _, alert := range alerts {
		if alert.Rule == core.RuleDeliveryStalled && alert.Delivery == pending.Delivery.ID {
			matched++
		}
	}
	if matched != 1 {
		t.Fatal("first lead did not receive exactly one alert for restored pending work")
	}
	server.post("session/leave", "example-published-lead-session", restoreFields{}, nil)
	server.join(freshReg, "example-successor-lead", project, "lead", leadDigest)
	assertRestoreAlerts(t, server.alerts("example-successor-lead-session"))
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
	markerBefore, liveMarkerBefore := restoreMarker(t, candidate), restoreMarker(t, live.store)
	result, err := Reset(candidate, input)
	if err == nil || !strings.Contains(err.Error(), wantError) || result != (ResetResult{}) ||
		generation(t, candidate) != before || generation(t, live.store) != liveBefore {
		t.Fatalf("expected reset error containing %q and unchanged generations, got %v", wantError, err)
	}
	if restoreMarker(t, candidate) != markerBefore || restoreMarker(t, live.store) != liveMarkerBefore {
		t.Fatal("failed reset changed last_restore_generation")
	}
	raw, err := os.ReadFile(bearerPath)
	requireStageB(t, err)
	if !bytes.Equal(raw, []byte(live.operator+"\n")) {
		t.Fatal("failed reset changed the live bearer file")
	}
	live.send("GET", "/v1/controller/status", strings.TrimSpace(string(raw)), "", nil, contract.CodeOK, nil)
	requireStageB(t, candidate.Close())
	candidate = openRestoreStore(t, root)
	candidateHTTP := newRestoreHTTP(t, candidate, live.clock, root, live.operator)
	candidateHTTP.send("GET", "/v1/controller/status", live.operator, "", nil, contract.CodeOK, nil)
}

func TestRestoreRefusesPreResetJoinCandidates(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", physicalTempDir(t))
	root := filepath.Join(physicalTempDir(t), "controller")
	_, err := install.ControllerConfigureWithHosted(Families(), nil, install.CheckHostedTarget)(t.Context(), map[string]string{
		"root": root, "hat": "example", "origin": testOrigin, "listen": strings.TrimPrefix(testOrigin, "https://") + ":8443",
	}, nil)
	requireStageB(t, err)
	bearerFile := filepath.Join(root, "operator.bearer")
	raw, err := os.ReadFile(bearerFile)
	requireStageB(t, err)
	clock := &adjustableClock{at: time.Now()}
	store := openRestoreStore(t, root)
	live := newRestoreHTTP(t, store, clock, root, strings.TrimSpace(string(raw)))
	const project = "example-project"
	digests := live.publish(project)
	registration, err := cli.GenerateSecret()
	requireStageB(t, err)
	base, err := cli.GenerateSecret()
	requireStageB(t, err)
	live.post("identity/issue", live.operator, restoreIssue(registration), nil)
	live.post("identity/register", registration, restoreRegister(base), nil)
	before, err := cli.GenerateSecret()
	requireStageB(t, err)
	live.post("session/join", base, restoreJoinBody(project, "worker", "example-before", before), nil)
	manifest, err := migrate.SnapshotStore(store, filepath.Join(root, "snapshots"), restoreSettings(t).Bytes())
	requireStageB(t, err)
	name, _ := migrate.SnapshotFiles(manifest)

	late, err := cli.GenerateSecret()
	requireStageB(t, err)
	var joined struct{ Intent struct{ ID string } }
	live.post("session/join", base, restoreJoinBody(project, "worker", "example-late", late), &joined)
	live.post("governance/acknowledge", base, restoreFields{"intent": joined.Intent.ID, "digest": digests["worker"]}, nil)
	requireStageB(t, store.Close())

	restore := install.ControllerRestore(Families(), Reset)
	opts := map[string]string{"root": root, "snapshot": name}
	_, err = restore(t.Context(), opts, nil)
	refusal, ok := errors.AsType[*contract.Refusal](err)
	if !ok || refusal.Code != contract.CodeConfirmationRequired {
		t.Fatal("restore did not ask for confirmation")
	}
	opts["confirm"] = refusal.Data.(map[string]string)["expected_digest"]
	_, err = restore(t.Context(), opts, nil)
	requireStageB(t, err)

	raw, err = os.ReadFile(bearerFile)
	requireStageB(t, err)
	restored := newRestoreHTTP(t, openRestoreStore(t, root), clock, root, strings.TrimSpace(string(raw)))
	newRegistration, err := cli.GenerateSecret()
	requireStageB(t, err)
	newBase, err := cli.GenerateSecret()
	requireStageB(t, err)
	restored.post("identity/issue", restored.operator, restoreIssue(newRegistration), nil)
	restored.post("identity/register", newRegistration, restoreRegister(newBase), nil)
	for _, tc := range []struct{ ref, bearer string }{{"example-before", before}, {"example-late", late}} {
		t.Run(tc.ref, func(t *testing.T) {
			restored.t = t
			restored.send("POST", "/v1/session/join", newBase, "example-probe-"+tc.ref,
				restoreJoinBody(project, "worker", tc.ref, tc.bearer), contract.CodeStateConflict, nil)
		})
	}
}
