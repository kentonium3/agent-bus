package api

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

// Risk (D110, D135, WP05 review round 4, lead ruling
// m-3ypuseukfz2y2x9dgvt562zvg8, condition 4): the attended adoption of a
// named conversation silences what its join seat owns. A worker owns a
// commitment by its join seat, the operator adopts its conversation on an
// attended seat, and the worker goes gone: the ladder must still tell the
// lead with owner_unreachable, and the operator must still withdraw it.
func TestAdoptionKeepsJoinSeatCommitmentAlerting(t *testing.T) {
	clock := &seatTestClock{at: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	f := newWiringFixtureWithConfig(t, storagetest.TempStore(t, Families(), nil), Config{Root: t.TempDir(), Clock: clock})
	const worker = "example-adoption-worker"
	name := fmt.Sprintf("example-workstation-%s-worker-1", wiringProject)
	var minted struct{ Session core.SessionView }
	f.ok(f.post("governance/acknowledge", wiringBase, "mint-"+worker, map[string]any{"intent": f.join(worker, "example-adoption-workspace").ID, "digest": f.digest}), 200, &minted)
	if minted.Session.Seat == nil || *minted.Session.Seat != name {
		t.Fatalf("the worker's name = %v, want %s", minted.Session.Seat, name)
	}
	var created struct{ Commitment struct{ ID string } }
	f.ok(f.post("commitment/create", worker, "adoption-create", map[string]any{"owner_seat": name, "statement": "Example statement."}), 201, &created)
	var adopted struct {
		Seat struct {
			Session *string `json:"session_state"`
		}
	}
	f.ok(f.post("seat/configure", wiringOperator, "adoption-configure", map[string]any{"seat": "example-desk", "project": wiringProject, "role": "worker",
		"machine": "example-workstation", "backend": "attended", "provider": "claude_code", "workspace": "/example/adoption",
		"conversation_ref": worker}), 200, &adopted)
	if adopted.Seat.Session == nil || *adopted.Seat.Session != "idle" {
		t.Fatalf("the adopted seat shows session_state %v, want idle", adopted.Seat.Session)
	}
	type ladder struct {
		Stage       string
		Unreachable bool `json:"owner_unreachable"`
	}
	read := func() ladder {
		t.Helper()
		var data struct {
			Commitments []struct {
				State  string
				Ladder ladder
			}
		}
		w := respond(f.h, request(http.MethodGet, "/v1/commitment/read?project="+wiringProject+"&commitment="+created.Commitment.ID, "", wiringOperator))
		f.ok(w, http.StatusOK, &data)
		if len(data.Commitments) != 1 || data.Commitments[0].State != "active" {
			t.Fatalf("commitment read = %s, want the one active commitment", w.Body)
		}
		return data.Commitments[0].Ladder
	}
	// The worker goes gone, then the ladder runs with no live owner.
	waits := []time.Duration{61 * time.Second, membership.AwayHold}
	for range 48 {
		waits = append(waits, time.Hour)
	}
	var got ladder
	for _, wait := range waits {
		clock.at = clock.at.Add(wait)
		if err := f.h.app.Sweeper.Sweep(clock.at); err != nil {
			t.Fatal(err)
		}
		if got = read(); got.Stage != "none" {
			break
		}
	}
	if got.Stage != "quiet" || !got.Unreachable {
		t.Fatalf("ladder after adoption and gone = %+v, want quiet with owner_unreachable", got)
	}
	f.ok(f.post("commitment/withdraw", wiringOperator, "adoption-withdraw", map[string]any{"commitment": created.Commitment.ID, "reason": "Example reason."}), http.StatusOK, nil)
}
