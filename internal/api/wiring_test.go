package api

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"github.com/kentonium3/agent-bus/internal/governance"
	"net/http"
	"net/http/httptest"
	"reflect"
	"slices"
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

// wiringSettings is the admin settings value the shared tests run on. A test
// that needs other values passes its own file in Config.settings, through
// settingsWith.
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
	assertRefusal(t, read, "message.read", contract.Refuse(contract.CodeSessionExpired).WithCommand("agent-bus session join --conversation example-managed-clock-session"))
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
		"schema_version": 3, "source": map[string]string{"name": "spec-kitty", "revision": fmt.Sprint(previous + 1)},
		"project": wiringProject, "roles": []governance.PolicyRole{{
			Role: "worker", Instructions: fmt.Sprintf("Instructions for revision %d.", previous+1),
			Grants: []string{"send"},
		}},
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

const signalProducer = "example-signal-producer"

// newSignalWiring is one project with a live lead and a live worker, the
// power type turned on and a producer credential issued for it.
func newSignalWiring(t *testing.T) (handoverFixture, *adjustableClock) {
	t.Helper()
	clock := &adjustableClock{at: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	f := newHandoverFixture(t, clock, false)
	attachMust(t, f.store.Close())
	f.store = openRestoreStore(t, f.root)
	settings := settingsWith(t, func(file *adminsettings.File) {
		file.SignalDelivery = map[string]map[string]adminsettings.SignalLevel{"power": {}}
	})
	app := wire(f.store, f.store.Owner("membership"), clock, testOrigin, "example", nil, f.root, Config{settings: settings})
	f.h = newHandler(f.store, testOrigin, clock, app).(*handler)
	f.ok(f.post("signal/issue", wiringOperator, "signal-producer", map[string]any{
		"name": "ups", "types": []string{"power"}, "bearer_sha256": wiringHash(signalProducer),
	}), http.StatusCreated, nil)
	return f, clock
}

// emitSignal reports a level observed now, from the controller's own host.
func emitSignal(f handoverFixture, level string, deadlineSeconds int) *httptest.ResponseRecorder {
	body := map[string]any{"schema_version": 1, "type": "power", "level": level, "observed_at": contract.FormatTime(f.h.clock.Now())}
	if deadlineSeconds != 0 {
		body["deadline_seconds"] = deadlineSeconds
	}
	raw, err := json.Marshal(body)
	attachMust(f.t, err)
	return respond(f.h, onConnection(request(http.MethodPost, "/v1/signal/emit", string(raw), signalProducer), hostPeer, controllerAddr))
}

// signalInbox is what a session holds of the signal: each alert's body, and
// the time a lead must acknowledge by.
func signalInbox(f handoverFixture, bearer string) (bodies, acknowledgeBy []string) {
	f.t.Helper()
	var read struct {
		Items []struct {
			Message struct {
				Body  string
				To    []string
				Alert struct {
					Rule   string
					Signal core.AlertSignal
				}
			}
		}
	}
	f.ok(respond(f.h, request(http.MethodGet, "/v1/message/read?kind=alert", "", bearer)), http.StatusOK, &read)
	for _, item := range read.Items {
		if item.Message.Alert.Rule != core.RuleExternalSignal || len(item.Message.To) != 1 {
			f.t.Fatalf("alert %+v", item.Message)
		}
		bodies, acknowledgeBy = append(bodies, item.Message.Body), append(acknowledgeBy, item.Message.Alert.Signal.AcknowledgeBy)
	}
	return bodies, acknowledgeBy
}

// Risk (FR-001, FR-008, C-002): signal.emit is not reachable with the real
// components, the live lead is not the one told, or a signal changes work, a
// lease, a stall, a wait or a commitment.
func TestSignalEmitTellsTheLeadAndChangesNothingElse(t *testing.T) {
	f, clock := newSignalWiring(t)
	var work struct{ Delivery struct{ ID string } }
	f.ok(f.post("work/assign", hoLead, "signal-work", map[string]any{
		"assignee": f.worker, "subject": "Example", "body": "Work to preserve.", "allow_not_wake_ready": true,
	}), http.StatusCreated, &work)
	f.ok(f.post("work/begin", hoWorker, "signal-begin", map[string]any{"delivery": work.Delivery.ID}), http.StatusOK, nil)
	type facts struct {
		Work     map[string]any
		Sessions []core.SessionView
		Families map[string]storage.FamilyStat
	}
	read := func() facts {
		got := facts{Work: f.delivery(work.Delivery.ID), Families: map[string]storage.FamilyStat{}}
		attachMust(t, f.store.View(func(tx *storage.Tx) error {
			for _, id := range []string{f.lead, f.worker} {
				view, _, err := f.h.app.Membership.Session(tx, id)
				if err != nil {
					return err
				}
				got.Sessions = append(got.Sessions, view)
			}
			stats, err := tx.FamilyStats()
			for _, stat := range stats {
				got.Families[stat.Name] = stat
			}
			return err
		}))
		return got
	}
	before := read()
	clock.at = clock.at.Add(time.Second)

	// A retry key is refused, and so is another host, before anything is read.
	keyed := onConnection(request(http.MethodPost, "/v1/signal/emit", `{"schema_version":1,"type":"power","level":"clear","observed_at":"2026-01-01T00:00:01.000Z"}`, signalProducer), hostPeer, controllerAddr)
	keyed.Header.Set("Idempotency-Key", "example-signal-key")
	assertRefusal(t, respond(f.h, keyed), "signal.emit", invalid("header", "Idempotency-Key", "not_allowed"))
	assertRefusal(t, respond(f.h, onConnection(request(http.MethodPost, "/v1/signal/emit", "{}", signalProducer), remotePeer, controllerAddr)), "signal.emit", notLocal)

	var answer struct {
		Signal struct {
			Level, Reported string
			Episode         int
			Deadline        string
		}
		Effect string
	}
	f.ok(emitSignal(f, core.SignalUrgent, 600), http.StatusOK, &answer)
	if answer.Signal.Level != core.SignalUrgent || answer.Signal.Episode != 1 || answer.Effect != "sent" || answer.Signal.Deadline != "2026-01-01T00:10:01.000Z" {
		t.Fatalf("urgent: %+v", answer)
	}
	clock.at = clock.at.Add(time.Second)
	f.ok(emitSignal(f, core.SignalClear, 0), http.StatusOK, &answer)
	if answer.Signal.Level != core.SignalUrgent || answer.Signal.Reported != core.SignalClear || answer.Effect != "settling" {
		t.Fatalf("clear: %+v", answer)
	}

	// Read before the inboxes: a session's own read renews its lease.
	after := read()
	if !reflect.DeepEqual(after.Work, before.Work) || !reflect.DeepEqual(after.Sessions, before.Sessions) {
		t.Fatalf("the signal changed work or a lease:\nbefore %+v %+v\nafter  %+v %+v", before.Work, before.Sessions, after.Work, after.Sessions)
	}
	var changed []string
	for name, stat := range after.Families {
		if stat != before.Families[name] {
			changed = append(changed, name)
		}
	}
	slices.Sort(changed)
	// The signal record, the lead's one message with its delivery and their
	// indexes, the request counters and the store's own record. No session,
	// deadline, obligation, stall, wait, commitment, alert or step is written.
	if want := []string{"manager/signals", "messaging/deliveries", "messaging/inbox", "messaging/message_ids", "messaging/messages",
		"status/counters", "storage/meta"}; !slices.Equal(changed, want) {
		t.Fatalf("families written: %v", changed)
	}
	// The live lead holds the urgent message with its lead step. The worker
	// holds no alert: its lead has the step.
	bodies, acknowledgeBy := signalInbox(f, hoLead)
	if want := "The bus host expects to lose power at 2026-01-01T00:10:01.000Z. Direct your seats to a safe stop before then: push work, record its state and release claims. " +
		"Acknowledge this message once you are directing them. If you haven't by 2026-01-01T00:02:01.000Z, the bus tells them itself."; len(bodies) != 1 || bodies[0] != want || acknowledgeBy[0] != "2026-01-01T00:02:01.000Z" {
		t.Fatalf("the lead holds %q, acknowledge by %v", bodies, acknowledgeBy)
	}
	if bodies, _ := signalInbox(f, hoWorker); len(bodies) != 0 {
		t.Fatalf("the worker was told during the lead step: %q", bodies)
	}
}
