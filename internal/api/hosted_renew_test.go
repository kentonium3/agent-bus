//go:build hostedintegration && contractclock && (linux || darwin)

package api

import (
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestHostedRenewGate(t *testing.T) {
	for _, tc := range []struct{ name, risk string }{
		{"foreign", "A valid foreign operator could keep another launch alive."},
		{"stale", "A stale launch could renew its replacement."},
		{"stopped", "An old probe or saved receipt could keep a stopped seat alive."},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Log(tc.risk)
			f := newHostedWiringFixture(t)
			clock := &adjustableClock{at: f.h.clock.Now()}
			f.h.clock = clock
			const seat, foreign = "example-seat", "example-foreign-operator"
			launch := seedTerminalLaunch(f, seat, "seed")
			session := seedTerminalBinding(f, launch, "example-bound-session")
			hostedSeatEdit(f, seat, func(row map[string]any) {
				row["backend"], row["state"], row["bound_session"] = "hosted", "ready", session
			})
			hostedFixtureUpdate(f, func(tx *storage.Tx) error {
				_, err := f.h.app.Identity.CreateOperator(tx, wiringHash(foreign), testOrigin)
				return err
			})
			deadline := func() time.Time { return noticeEpisodeLeaseDeadline(f.wiringFixture, session) }
			renew := func(bearer, key, id string, want contract.Code) string {
				t.Helper()
				w := f.post("seat/renew", bearer, key, map[string]any{"seat": seat, "launch_id": id, "thread_id": "example-thread"})
				hostedCode(t, w, want)
				return w.Body.String()
			}
			unchanged := func(want time.Time) {
				t.Helper()
				if !deadline().Equal(want) {
					t.Fatal("refusal or replay changed the lease deadline")
				}
			}
			old := deadline()
			clock.at = clock.at.Add(time.Second)
			switch tc.name {
			case "foreign":
				renew(foreign, "renew", launch.ID, contract.CodeStateConflict)
				unchanged(old)
			case "stale":
				stale, err := contract.NewID('l')
				attachMust(t, err)
				renew(wiringOperator, "renew", stale, contract.CodeStateConflict)
				unchanged(old)
			}
			renew(wiringOperator, "renew", launch.ID, contract.CodeOK)
			current := deadline()
			if !current.After(old) {
				t.Fatal("launcher renewal did not extend the live lease")
			}
			if tc.name == "stopped" {
				clock.at = clock.at.Add(time.Second)
				renew(wiringOperator, "renew", launch.ID, contract.CodeOK)
				unchanged(current)
				f.ok(f.post("session/stop", wiringOperator, "stop", map[string]any{
					"seat": seat, "launch_id": launch.ID, "hold_epoch": 0, "dispatch": "unknown", "process": "unknown", "bound_session": session,
				}), 200, nil)
				renew(wiringOperator, "after-stop", launch.ID, contract.CodeStateConflict)
				renew(wiringOperator, "renew", launch.ID, contract.CodeStateConflict)
				unchanged(current)
			}
		})
	}
}
