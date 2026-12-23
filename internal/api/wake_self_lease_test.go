package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

// wakeSelfFixture is the real wiring with an adjustable clock and the
// membership owner kept, so the test can read the session record byte for byte.
type wakeSelfFixture struct {
	wiringFixture
	members *storage.Owned
	clock   *adjustableClock
	session string
}

const wakeSelfBearer = "example-wake-self-session"

func newWakeSelfFixture(t *testing.T) wakeSelfFixture {
	t.Helper()
	clock := &adjustableClock{at: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	store := storagetest.TempStore(t, Families(), nil)
	members := store.Owner("membership")
	cfg := Config{Root: t.TempDir(), Clock: clock}
	app := wire(store, members, clock, testOrigin, "example", nil, cfg.Root, Config{settings: settingsWith(t, nil)})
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
	session := f.mint(f.join(wakeSelfBearer, "example-wake-self-workspace"), wakeSelfBearer)
	return wakeSelfFixture{wiringFixture: f, members: members, clock: clock, session: session}
}

func (f wakeSelfFixture) record() []byte {
	f.t.Helper()
	var raw []byte
	if err := f.store.View(func(tx *storage.Tx) error {
		value, found, err := f.members.In(tx).Get("sessions", []any{f.session})
		if err == nil && !found {
			f.t.Fatal("session record missing")
		}
		raw = bytes.Clone(value)
		return err
	}); err != nil {
		f.t.Fatal(err)
	}
	return raw
}

func (f wakeSelfFixture) deadline() time.Time {
	f.t.Helper()
	var record struct {
		LeaseDeadline string `json:"lease_deadline"`
	}
	if err := json.Unmarshal(f.record(), &record); err != nil {
		f.t.Fatal(err)
	}
	at, err := contract.ParseTime(record.LeaseDeadline)
	if err != nil {
		f.t.Fatal(err)
	}
	return at
}

func (f wakeSelfFixture) read() *bytes.Buffer {
	f.t.Helper()
	return respond(f.h, request(http.MethodGet, "/v1/wake/self", "", wakeSelfBearer)).Body
}

// Risk guarded: a status line polling wake.self must never keep a seat alive
// or change its session record (agent-bus#223 P1); shared authentication
// bookkeeping and telemetry are outside the session record and may still write.
func TestWakeSelfNeverRenews(t *testing.T) {
	f := newWakeSelfFixture(t)
	before, deadline := f.record(), f.deadline()

	// (a) Reads before the deadline leave the session record byte-identical.
	for i := range 3 {
		f.clock.at = f.clock.at.Add(10 * time.Second)
		w := respond(f.h, request(http.MethodGet, "/v1/wake/self", "", wakeSelfBearer))
		var data struct{ Presence string }
		f.ok(w, http.StatusOK, &data)
		if data.Presence != "idle" {
			t.Fatalf("read %d presence = %q", i, data.Presence)
		}
		if !bytes.Equal(f.record(), before) {
			t.Fatalf("read %d changed the session record:\n%s\nwant\n%s", i, f.record(), before)
		}
	}

	// (b) A prior authentication failure from the same peer may write its own
	// bookkeeping, but the next read still leaves the session record alone.
	if w := respond(f.h, request(http.MethodGet, "/v1/wake/self", "", "example-unknown-bearer")); w.Code != http.StatusUnauthorized {
		t.Fatalf("unknown bearer HTTP %d: %s", w.Code, w.Body)
	}
	f.ok(respond(f.h, request(http.MethodGet, "/v1/wake/self", "", wakeSelfBearer)), http.StatusOK, nil)
	if !bytes.Equal(f.record(), before) {
		t.Fatal("a read after an authentication failure changed the session record")
	}

	// (c) The seat lapses on schedule: the sweep at the original deadline makes
	// the session away by rule (D109).
	f.clock.at = deadline
	if err := f.h.app.Sweeper.Sweep(deadline); err != nil {
		t.Fatal(err)
	}
	var lapsed struct {
		storage.RecordMeta
		State     string  `json:"state"`
		AwaySince *string `json:"away_since"`
	}
	if err := json.Unmarshal(f.record(), &lapsed); err != nil {
		t.Fatal(err)
	}
	if lapsed.State != "away" || lapsed.AwaySince == nil || *lapsed.AwaySince != contract.FormatTime(deadline) ||
		lapsed.LastChange != (storage.Change{By: "rule", Name: core.RuleSessionLease}) {
		t.Fatalf("polled seat did not lapse at its original deadline: %s", f.record())
	}

	// (d) wake.self is a genuine request: within the hold it returns the away
	// session in place (IC-07), and later reads still never renew it.
	f.clock.at = deadline.Add(time.Hour)
	f.ok(respond(f.h, request(http.MethodGet, "/v1/wake/self", "", wakeSelfBearer)), http.StatusOK, nil)
	returned := f.record()
	if err := json.Unmarshal(returned, &lapsed); err != nil {
		t.Fatal(err)
	}
	if lapsed.State != "idle" || lapsed.AwaySince != nil {
		t.Fatalf("pure read did not return the away session: %s", returned)
	}
	f.clock.at = f.clock.at.Add(10 * time.Second)
	f.ok(respond(f.h, request(http.MethodGet, "/v1/wake/self", "", wakeSelfBearer)), http.StatusOK, nil)
	if !bytes.Equal(f.record(), returned) {
		t.Fatal("a read after the return changed the session record")
	}
}

// Risk: a continuity join that arrives just after the lease deadline, before
// the sweep, is judged by the stored live state and refused forbidden(base),
// and the lapse never commits (review r1). A live caller is still refused.
func TestContinuityJoinAppliesDueLapseBeforeTheGate(t *testing.T) {
	f := newWakeSelfFixture(t)
	join := func(key string) *httptest.ResponseRecorder {
		return f.post("session/join", wakeSelfBearer, key, map[string]any{
			"conversation_ref": wakeSelfBearer, "project": wiringProject, "role": "worker",
			"workspace_ref": "example-wake-self-workspace", "bearer_sha256": wiringHash("example-wake-self-next"),
		})
	}
	assertRefusal(t, join("live-join"), "session.join", forbidden("base"))
	assertNoticeEpisodeSessionState(f.wiringFixture, f.session, "idle")

	lapse := f.deadline()
	f.clock.at = lapse.Add(time.Second)
	w := join("lapsed-join")
	var reply struct {
		Code string
		Data struct{ Capability string }
	}
	if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil || reply.Code == string(contract.CodeForbidden) {
		t.Fatalf("continuity join after an unswept lapse was judged live: HTTP %d %s (%v)", w.Code, w.Body, err)
	}
	if err := f.store.View(func(tx *storage.Tx) error {
		view, _, err := f.h.app.Membership.Session(tx, f.session)
		// The lapse commits, then the away session's own join resumes it with
		// the next incarnation (A-4).
		if err == nil && view.State == "idle" && view.Incarnation != 2 {
			t.Fatalf("the lapse did not commit: %+v", view)
		}
		if err == nil && view.State == "away" && (view.Away == nil || view.Away.Since != contract.FormatTime(lapse)) {
			t.Fatalf("away detail = %+v, want since %s", view.Away, contract.FormatTime(lapse))
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}
