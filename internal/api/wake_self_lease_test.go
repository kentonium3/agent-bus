package api

import (
	"bytes"
	"encoding/json"
	"net/http"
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

	// (c) Past the deadline the read is refused and still changes nothing.
	f.clock.at = deadline
	w := respond(f.h, request(http.MethodGet, "/v1/wake/self", "", wakeSelfBearer))
	assertRefusal(t, w, "wake.self", contract.Refuse(contract.CodeSessionExpired).WithCommand("agent-bus session join"))
	if !bytes.Equal(f.record(), before) {
		t.Fatal("an expired read changed the session record")
	}

	// (d) The seat lapses on schedule: the sweep at the original deadline ends
	// the lease by rule.
	if err := f.h.app.Sweeper.Sweep(deadline); err != nil {
		t.Fatal(err)
	}
	var lapsed struct {
		storage.RecordMeta
		State          string  `json:"state"`
		RetireDeadline *string `json:"retire_deadline"`
	}
	if err := json.Unmarshal(f.record(), &lapsed); err != nil {
		t.Fatal(err)
	}
	// The wiring fixture's project expiry retires a gone session after 120 s.
	if lapsed.State != "gone" || lapsed.RetireDeadline == nil ||
		*lapsed.RetireDeadline != contract.FormatTime(deadline.Add(120*time.Second)) ||
		lapsed.LastChange != (storage.Change{By: "rule", Name: core.RuleSessionLease}) {
		t.Fatalf("polled seat did not lapse at its original deadline: %s", f.record())
	}
}
