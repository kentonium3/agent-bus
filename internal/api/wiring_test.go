package api

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

const (
	wiringProject  = "example-project"
	wiringOperator = "example-wiring-operator"
	wiringBase     = "example-wiring-base"
)

type wiringFixture struct {
	t      *testing.T
	store  *storage.Store
	h      *handler
	digest string
	// root and limit are set by fixtures that reopen their store.
	root  string
	limit int
}

func wiringHash(value string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(value))) }

func newWiringFixture(t *testing.T) wiringFixture {
	t.Helper()
	return newWiringFixtureOnStore(t, storagetest.TempStore(t, Families(), nil))
}

func newHandler(store *storage.Store, origin string, clock platform.Clock, app *components) http.Handler {
	return (Config{Clock: clock}).newHandler(store, origin, app)
}

func newWiringFixtureOnStore(t *testing.T, store *storage.Store) wiringFixture {
	t.Helper()
	return newWiringFixtureWithConfig(t, store, Config{
		Root:  t.TempDir(),
		Clock: fixedClock(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
	})
}

// wiringSettings is the admin settings value of the shared test exports:
// exports still state timers, limits and capacities, and the controller now
// reads none of them. A test that needs other values passes its own file in
// Config.settings, through settingsWith.
func wiringSettings() adminsettings.File {
	return adminsettings.File{
		Defaults: adminsettings.Values{"session_lease_seconds": 60, "heartbeat_seconds": 10, "retirement_seconds": 120,
			"observation_interval_seconds": 10, "handover_lease_seconds": 30, "join_intent_seconds": 60,
			"launch_join_seconds": 30, "stall_not_begun_seconds": 20},
		Projects: map[string]adminsettings.Project{wiringProject: {
			Timers:       adminsettings.Values{},
			RoleLimits:   map[string]int{"worker": 4},
			RoleCapacity: map[string]int{"worker": 2, "lead": 1, "reviewer": 1, "unused": 1},
		}},
	}
}

// settingsWith returns the shared settings after change has edited them.
func settingsWith(t testing.TB, change func(*adminsettings.File)) *adminsettings.Settings {
	t.Helper()
	file := wiringSettings()
	if change != nil {
		change(&file)
	}
	return settingstest.Of(t, file)
}

func newWiringFixtureWithConfig(t *testing.T, store *storage.Store, cfg Config) wiringFixture {
	t.Helper()
	clock := cfg.clock()
	if cfg.settings == nil {
		cfg.settings = settingsWith(t, nil)
	}
	app := wire(store, store.Owner("membership"), clock, testOrigin, "example", nil, cfg.Root, Config{settings: cfg.settings})
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(clock.Now())
		tx.Change(storage.Change{By: "command", Name: "test.seed"})
		_, err := app.Identity.CreateOperator(tx, wiringHash(wiringOperator), testOrigin)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	f := wiringFixture{t: t, store: store, h: cfg.newHandler(store, testOrigin, app)}
	f.ok(f.post("project/configure", wiringOperator, "create", map[string]any{"action": "create", "project": wiringProject}), 200, nil)
	f.digest = f.publish(0)
	const registration = "example-wiring-registration"
	f.ok(f.post("identity/issue", wiringOperator, "issue", map[string]any{
		"bearer_sha256": wiringHash(registration), "max_registrations": 1, "expires_in_seconds": 600,
	}), 201, nil)
	f.ok(f.post("identity/register", registration, "register", map[string]any{
		"bearer_sha256": wiringHash(wiringBase), "machine": "example-workstation",
		"provider": "claude_code", "model": "example-model", "capabilities_declared": []string{},
	}), 201, nil)
	return f
}

// AssertSessionAuthorizationUsesClock exercises the real session gate for a
// managed controller configuration without a listener or background sweep.
func AssertSessionAuthorizationUsesClock(t *testing.T, cfg Config, advance func() error) {
	t.Helper()
	f := newWiringFixtureWithConfig(t, storagetest.TempStore(t, Families(), nil), cfg)
	const bearer = "example-managed-clock-session"
	f.mint(f.join(bearer, "example-managed-clock-workspace"), bearer)

	// The fixture's 60 s lease stays live when the refresh arrives after
	// 61 s of wall time with the controller's logical clock held still.
	time.Sleep(61 * time.Second)
	f.ok(f.post("session/refresh", bearer, "managed-clock-refresh", map[string]any{}), http.StatusOK, nil)

	if err := advance(); err != nil {
		t.Fatal(err)
	}
	read := respond(f.h, request(http.MethodGet, "/v1/message/read", "", bearer))
	assertRefusal(t, read, "message.read", contract.Refuse(contract.CodeSessionExpired).WithCommand("agent-bus session join"))
}

func (f wiringFixture) post(path, bearer, key string, body map[string]any) *httptest.ResponseRecorder {
	f.t.Helper()
	body["schema_version"] = 1
	raw, err := json.Marshal(body)
	if err != nil {
		f.t.Fatal(err)
	}
	r := request(http.MethodPost, "/v1/"+path, string(raw), bearer)
	if key != "" {
		r.Header.Set("Idempotency-Key", "example-wiring-"+key)
	}
	return respond(f.h, r)
}

func (f wiringFixture) ok(w *httptest.ResponseRecorder, status int, data any) {
	f.t.Helper()
	if w.Code != status {
		f.t.Fatalf("HTTP %d, want %d: %s", w.Code, status, w.Body)
	}
	if data != nil {
		envelope := struct{ Data any }{Data: data}
		if err := json.Unmarshal(w.Body.Bytes(), &envelope); err != nil {
			f.t.Fatal(err)
		}
	}
}

func (f wiringFixture) publication(previous int) (map[string]any, string) {
	f.t.Helper()
	export := map[string]any{
		"schema_version": 1, "source": map[string]string{"name": "spec-kitty", "revision": fmt.Sprint(previous + 1)},
		"project": wiringProject, "roles": []core.RoleEntry{{
			Role: "worker", Limit: 4, Capacity: 2, Instructions: fmt.Sprintf("Instructions for revision %d.", previous+1),
			Grants: []string{"send"},
		}},
		"expiry": core.Expiry{SessionLeaseSeconds: 60, HeartbeatSeconds: 10, RetirementSeconds: 120,
			ObservationIntervalSeconds: 10, HandoverLeaseSeconds: 30, JoinIntentSeconds: 60, LaunchJoinSeconds: 30, StallNotBegunSeconds: 20},
	}
	var plan struct {
		ProjectDigest string `json:"project_digest"`
		Roles         []struct{ Digest string }
	}
	f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
	if len(plan.Roles) != 1 || plan.ProjectDigest == "" || plan.Roles[0].Digest == "" {
		f.t.Fatalf("invalid publication plan: %+v", plan)
	}
	return map[string]any{"export": export, "approved_digest": plan.ProjectDigest, "expected_revision": previous}, plan.Roles[0].Digest
}

func (f wiringFixture) publish(previous int) string {
	f.t.Helper()
	body, digest := f.publication(previous)
	f.ok(f.post("governance/publish", wiringOperator, fmt.Sprintf("publish-%d", previous), body), 200, nil)
	return digest
}

func (f wiringFixture) join(bearer, workspace string) core.IntentView {
	f.t.Helper()
	var joined struct{ Intent core.IntentView }
	f.ok(f.post("session/join", wiringBase, bearer, map[string]any{
		"conversation_ref": bearer, "project": wiringProject, "role": "worker",
		"workspace_ref": workspace, "bearer_sha256": wiringHash(bearer),
	}), 200, &joined)
	return joined.Intent
}

func (f wiringFixture) mint(intent core.IntentView, bearer string) string {
	f.t.Helper()
	var acknowledged struct{ Session core.SessionView }
	f.ok(f.post("governance/acknowledge", wiringBase, "mint-"+bearer, map[string]any{
		"intent": intent.ID, "digest": f.digest,
	}), 200, &acknowledged)
	if acknowledged.Session.ID == "" {
		f.t.Fatal("acknowledgement did not mint a session")
	}
	return acknowledged.Session.ID
}

func (f wiringFixture) approveWorkspace(intent core.IntentView) {
	f.t.Helper()
	f.ok(f.post("project/configure", wiringOperator, "approve-workspace", map[string]any{
		"action": "approve_workspace", "project": wiringProject, "intent": intent.ID,
	}), 200, nil)
}

func TestWireUnmappedWorkspaceCannotMint(t *testing.T) {
	f := newWiringFixture(t)
	if first := f.join("example-wiring-first", "example-first-workspace"); first.State != "awaiting_acknowledgement" {
		t.Fatalf("first workspace state = %q", first.State)
	}
	const bearer = "example-wiring-session"
	intent := f.join(bearer, "example-workspace")
	if intent.State != "choosing_workspace" {
		t.Fatalf("unmapped intent state = %q", intent.State)
	}
	before := generation(t, f.store)
	assertRefusal(t, f.post("governance/acknowledge", wiringBase, "unmapped", map[string]any{
		"intent": intent.ID, "digest": f.digest,
	}), "governance.acknowledge", contract.Refuse(contract.CodeStateConflict))
	if generation(t, f.store) != before {
		t.Fatal("acknowledging the unmapped intent wrote to the store")
	}
	f.approveWorkspace(intent)
	f.mint(intent, bearer)
	if next := f.join("example-wiring-next-session", "example-workspace"); next.State != "awaiting_acknowledgement" {
		t.Fatalf("approved workspace was not reused: %+v", next)
	}
}

// A real wired handler and store exercise the owner boundaries in this package.
func TestWireRepublicationIsAtomicWithoutE2E(t *testing.T) {
	f := newWiringFixture(t)
	const bearer = "example-wiring-session"
	intent := f.join(bearer, "example-workspace")
	session := f.mint(intent, bearer)
	body, _ := f.publication(1)
	body["schema_version"] = 1
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	if err := f.store.Update(func(tx *storage.Tx) error {
		tx.SetNow(f.h.clock.Now())
		tx.Change(storage.Change{By: "command", Name: "governance.publish"})
		state, _, found, err := f.h.app.Membership.Standing(tx, session, "project")
		if err != nil || !found || state != "current" {
			t.Fatalf("initial acknowledgement: %s, %v, %v", state, found, err)
		}
		publish := f.h.routes["/v1/governance/publish"]
		if _, err := publish.Handle(&op.Call{Tx: tx, Now: tx.Now(), Body: raw}); err != nil {
			return err
		}
		state, _, found, err = f.h.app.Membership.Standing(tx, session, "project")
		if err != nil || !found || state != "stale" {
			t.Fatalf("acknowledgement within publish transaction: %s, %v, %v", state, found, err)
		}
		read := f.h.routes["/v1/message/read"]
		inbox, err := read.Handle(&op.Call{Tx: tx, Now: tx.Now(), Principal: op.Principal{
			Kind: op.Session, SessionID: session,
		}, Query: map[string]string{"kind": "instruction_changed"}})
		if err != nil {
			return err
		}
		var data struct {
			Items []struct{ Message struct{ Kind string } }
		}
		items, err := json.Marshal(inbox.Data)
		if err != nil {
			return err
		}
		if err := json.Unmarshal(items, &data); err != nil {
			return err
		}
		if len(data.Items) != 1 || data.Items[0].Message.Kind != "instruction_changed" {
			t.Fatalf("publish transaction inbox: %s", items)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
