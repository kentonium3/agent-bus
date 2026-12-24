package cli

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/launcher"
)

// Risk guarded (D121, AD-7; plan round 2, finding 3): after the operator
// re-registers a revoked base, the seat's launch profile still holds the old
// agent, and the local resume check refuses it before the server is asked. The
// seat could then never start again. So the server answers first: a check-only
// seat.start that reserves no launch and records no local attempt. Its fresh
// disposition starts the seat new. Its other refusals are the answer too. Only
// when the server would resume does the local refusal stand.
func TestResumeContinuityAsksServerFirst(t *testing.T) {
	// The launch profile cannot resume: it holds another agent's sessions.
	staleProfile := func(t *testing.T) *[]launcher.ChildInput {
		dispatched := detachedChild(t)
		inner := invokeSeatChild
		invokeSeatChild = func(child launcher.Child, ctx context.Context, mode string, input launcher.ChildInput) launcher.ChildResult {
			if mode == "--check" && input.Mode == "resume" {
				return launcher.ChildResult{Failure: "continuity"}
			}
			return inner(child, ctx, mode, input)
		}
		return dispatched
	}
	t.Run("fresh", func(t *testing.T) {
		bus := newSeatBus(t, "terminal")
		bus.view["session_state"] = "gone"
		bus.refuseStart = disposed(contract.CodeNotMember, map[string]any{"disposition": "fresh"}, "agent-bus start --seat desk")
		dispatched := staleProfile(t)
		_, stdout := bus.run("start", "--seat", "desk", "--json")
		fresh, _ := bus.view["conversation_ref"].(string)
		if len(bus.starts) < 2 || bus.starts[0]["mode"] != "resume" || bus.starts[1]["mode"] != "new" || len(bus.configures) != 1 ||
			bus.configures[0]["expected_conversation"] != "recorded-conversation" || fresh == "recorded-conversation" ||
			len(*dispatched) != 1 || (*dispatched)[0].Mode != "new" || (*dispatched)[0].Conversation != fresh {
			t.Fatalf("starts %v, configures %v, dispatched %+v, output %s", bus.starts, bus.configures, *dispatched, stdout)
		}
	})
	// Risk guarded (Codex WP05 round 1): the server's own refusal of the resume
	// must not be hidden behind the local one. On a stale profile, unknown
	// history still gets the seat questions step, and a place taken inside the
	// window still gets B's own next step.
	retired, _ := joinRefusals(t)
	for name, row := range map[string]struct {
		retirement any
		want       []string
	}{
		"unknown-history": {nil, []string{`"code":"state_conflict"`, `"command":"agent-bus seat questions --seat desk"`}},
		"slot-taken": {map[string]any{"cause": "rule", "at": contract.FormatTime(time.Now().UTC().Add(-time.Hour))},
			[]string{`"code":"not_member"`, `"reason":"session_retired"`, `"command":"agent-bus enroll advance `}},
	} {
		t.Run(name, func(t *testing.T) {
			bus := newSeatBus(t, "terminal")
			bus.view["session_state"], bus.view["session_retirement"] = "retired", row.retirement
			bus.refuseStart = retired
			dispatched := staleProfile(t)
			_, stdout := bus.run("start", "--seat", "desk", "--json")
			for _, want := range row.want {
				if !strings.Contains(stdout, want) {
					t.Errorf("output lacks %s: %s", want, stdout)
				}
			}
			if len(bus.starts) != 1 || len(bus.configures) != 0 || len(*dispatched) != 0 || len(localEffects(bus.fixture.local)) != 0 {
				t.Fatalf("starts %v, configures %v, dispatched %d, local %v", bus.starts, bus.configures, len(*dispatched), localEffects(bus.fixture.local))
			}
		})
	}
	// The control: the server would resume, so the profile's own refusal is the
	// answer. The question reserved nothing and left no attempt behind.
	t.Run("server resumes", func(t *testing.T) {
		bus := newSeatBus(t, "terminal")
		bus.view["session_state"] = "gone"
		dispatched := staleProfile(t)
		exit, stdout := bus.run("start", "--seat", "desk", "--json")
		if exit != 2 || bus.checks != 1 || len(bus.starts) != 1 || bus.view["state"] != "vacant" || len(bus.configures) != 0 || len(*dispatched) != 0 ||
			len(localEffects(bus.fixture.local)) != 0 || !strings.Contains(stdout, `"code":"state_conflict"`) {
			t.Fatalf("exit %d, checks %d, starts %v, local %v, output %s", exit, bus.checks, bus.starts, localEffects(bus.fixture.local), stdout)
		}
	})
}

// Risk guarded (AD-1): there is no restart command, so an operator who looks
// for one must learn from the start command's own help that it restarts.
func TestStartHelpNamesRestart(t *testing.T) {
	var out strings.Builder
	if exit := Main([]string{"start", "--help"}, nil, &out, &out); exit != 0 || !strings.Contains(out.String(), "start --seat S restarts a stopped seat") {
		t.Fatalf("exit %d, help %s", exit, out.String())
	}
}
