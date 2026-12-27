package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

// Risk (D135, review round 1, lead ruling m-wrfsfkees8m45tfn6i4u5qhjh5): a
// name adds authority over someone else's records. A worker owns a commitment
// by its join seat and goes gone; the operator gives the vacant seat to
// another conversation, by seat configure or seat start, and that
// conversation keeps the first worker's commitment. Both steps must be
// refused and write nothing, a replacement conversation must get its own name
// and no hold on the commitment, and the first conversation must get its own
// seat back when it rejoins.
func TestJoinSeatIsNeverAnotherConversations(t *testing.T) {
	clock := &seatTestClock{at: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	f := newWiringFixtureWithConfig(t, storagetest.TempStore(t, Families(), nil), Config{Root: t.TempDir(), Clock: clock})
	const first, second, workspace = "example-takeover-first", "example-takeover-second", "example-takeover-workspace"
	name := fmt.Sprintf("example-workstation-%s-worker-1", wiringProject)
	join := func(bearer string) core.SessionView {
		t.Helper()
		var minted struct{ Session core.SessionView }
		f.ok(f.post("governance/acknowledge", wiringBase, "mint-"+bearer, map[string]any{"intent": f.join(bearer, workspace).ID, "digest": f.digest}), 200, &minted)
		if minted.Session.Seat == nil {
			t.Fatalf("the join of %s was not named", bearer)
		}
		return minted.Session
	}
	refused := func(w *httptest.ResponseRecorder, code contract.Code, member, value string) {
		t.Helper()
		var got struct {
			Code contract.Code
			Data map[string]any
		}
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got.Code != code || w.Code != contract.HTTPStatus(code, 200) || got.Data[member] != value {
			t.Fatalf("HTTP %d %s; want %s with data.%s %q", w.Code, w.Body, code, member, value)
		}
	}
	seat := func() string {
		t.Helper()
		w := respond(f.h, request(http.MethodGet, "/v1/seat/status?seat="+name, "", wiringOperator))
		if w.Code != http.StatusOK {
			t.Fatalf("seat status: HTTP %d %s", w.Code, w.Body)
		}
		return w.Body.String()
	}

	// 1 and 2: the worker joins, is named, and owns a commitment by its seat.
	if owner := join(first); *owner.Seat != name {
		t.Fatalf("the first worker's name = %s, want %s", *owner.Seat, name)
	}
	var created struct{ Commitment struct{ ID string } }
	f.ok(f.post("commitment/create", first, "takeover-create", map[string]any{"owner_seat": name, "statement": "Example statement."}), 201, &created)

	// 3: it goes gone, and its seat is vacant.
	for _, wait := range []time.Duration{61 * time.Second, membership.AwayHold} {
		clock.at = clock.at.Add(wait)
		if err := f.h.app.Sweeper.Sweep(clock.at); err != nil {
			t.Fatal(err)
		}
	}
	vacant := seat()
	var status struct {
		Data struct {
			Seat struct {
				State string
				Bound *string `json:"bound_session"`
			}
		}
	}
	if err := json.Unmarshal([]byte(vacant), &status); err != nil || status.Data.Seat.State != "vacant" || status.Data.Seat.Bound != nil {
		t.Fatalf("the gone worker's seat = %s (%v), want it vacant and unbound", vacant, err)
	}

	// 4 and 5: the operator cannot hand the seat to another conversation.
	refused(f.post("seat/configure", wiringOperator, "takeover-configure", map[string]any{"seat": name, "project": wiringProject, "role": "worker",
		"machine": "example-workstation", "backend": "attended", "provider": "claude_code", "workspace": "/example/takeover",
		"conversation_ref": "example-takeover-other"}), contract.CodeStateConflict, "seat", name)
	refused(f.post("seat/start", wiringOperator, "takeover-start", map[string]any{"seat": name, "mode": "new",
		"launch_proof_sha256": wiringHash("example-takeover-proof")}), contract.CodeStateConflict, "seat", name)
	if after := seat(); after != vacant {
		t.Fatalf("a refused handover changed the seat:\n%s\nwas\n%s", after, vacant)
	}

	// 6: a replacement conversation has its own name and cannot keep the commitment.
	if replacement := join(second); *replacement.Seat == name {
		t.Fatalf("the replacement conversation was given the name %s", name)
	}
	keep := map[string]any{"commitment": created.Commitment.ID, "evidence_ref": "example-evidence-ref-1"}
	refused(f.post("commitment/keep", second, "takeover-keep", keep), contract.CodeForbidden, "capability", "owner")

	// 7: the first conversation comes back to its own seat, and keeps its commitment.
	const again = "example-takeover-first-again"
	var back struct{ Session *core.SessionView }
	f.ok(f.post("session/join", first, "takeover-rejoin", map[string]any{"conversation_ref": first, "bearer_sha256": wiringHash(again)}), 200, &back)
	if back.Session == nil || back.Session.Seat == nil || *back.Session.Seat != name {
		t.Fatalf("the rejoin = %+v, want its own seat %s", back.Session, name)
	}
	f.ok(f.post("commitment/keep", again, "takeover-keep-own", keep), http.StatusOK, nil)
}
