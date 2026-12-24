package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/kentonium3/agent-bus/internal/core"
)

const menuBase = "agent-bus enroll advance --conversation " + wpConversation

// menuChoices is the server's join menu for the open roles, in its order and
// with its labels, then its wait choice.
func menuChoices(open ...JoinScope) []enrollChoice {
	var choices []enrollChoice
	for _, s := range open {
		command := "agent-bus session join --conversation " + wpConversation + " --project " + s.Project + " --role " + s.Role + " --from-intent " + wpIntent
		choices = append(choices, enrollChoice{"Join " + s.Project + " as " + s.Role, &command, "agent"})
	}
	return append(choices, enrollChoice{"Wait to be assigned", nil, "agent"})
}

func menuShown(data enrollData) (choices []string, next string) {
	for _, c := range data.Choices {
		line := c.Label + " |"
		if c.Command != nil {
			line += " " + strings.TrimPrefix(*c.Command, menuBase+" ")
		}
		choices = append(choices, line)
	}
	if data.Next != nil {
		next = *data.Next
	}
	return choices, next
}

// Risk (FR-007, FR-008, D133): lead is offered while it is held, a caller is
// joined as worker by default while the lead is vacant, or the bus names
// worker on a command for a join whose role the operator already decided.
func TestEnrollMenuLeadVacancy(t *testing.T) {
	lead, reviewer, worker := JoinScope{Project: "p", Role: "lead"}, JoinScope{Project: "p", Role: "reviewer"}, JoinScope{Project: "p", Role: "worker"}
	const wait = "Wait to be assigned |"
	for _, c := range []struct {
		name            string
		open            []JoinScope
		requested       JoinScope
		first, shortcut bool
		boundary        string
		choices         []string
		next            string // "" is a null next_command; "rerun" repeats the requested scope
		selected        *JoinScope
	}{
		{"1 project boundary: vacant lead labelled, held lead hands back worker", []JoinScope{reviewer, lead, worker, {Project: "q", Role: "worker"}}, JoinScope{}, true, true,
			"project", []string{"p (lead vacant) | --project p", "q | --project q --role worker", wait}, "rerun", nil},
		{"2 project boundary: no shortcut, no role added", []JoinScope{worker, {Project: "q", Role: "worker"}}, JoinScope{}, false, false,
			"project", []string{"p | --project p", "q | --project q", wait}, "", nil},
		{"3 project boundary: no lead published and no worker open", []JoinScope{reviewer, {Project: "q", Role: "worker"}}, JoinScope{}, false, true,
			"project", []string{"p | --project p", "q | --project q --role worker", wait}, "", nil},
		{"4 role boundary: vacant lead first, no default on a first call", []JoinScope{reviewer, lead, worker}, JoinScope{}, true, true,
			"role", []string{"Lead p (vacant) | --project p --role lead", "Join p as reviewer | --project p --role reviewer", "Join p as worker | --project p --role worker", wait}, "", nil},
		{"4 role boundary: vacant lead, started join", []JoinScope{lead, worker}, JoinScope{Project: "p"}, false, true,
			"role", []string{"Lead p (vacant) | --project p --role lead", "Join p as worker | --project p --role worker", wait}, "", nil},
		{"5 role boundary: lead held, first call defaults to worker", []JoinScope{reviewer, worker}, JoinScope{}, true, true,
			"role", []string{"Join p as reviewer | --project p --role reviewer", "Join p as worker | --project p --role worker", wait}, "rerun", &worker},
		{"6 role boundary: lead held, shortcut hands back the worker command", []JoinScope{reviewer, worker}, JoinScope{}, false, true,
			"role", []string{"Join p as reviewer | --project p --role reviewer", "Join p as worker | --project p --role worker", wait}, menuBase + " --project p --role worker", nil},
		{"6 role boundary: lead held, shortcut, no worker open", []JoinScope{reviewer}, JoinScope{}, false, true,
			"role", []string{"Join p as reviewer | --project p --role reviewer", wait}, "", nil},
		{"7 role boundary: lead held, any other started join", []JoinScope{reviewer, worker}, JoinScope{}, false, false,
			"role", []string{"Join p as reviewer | --project p --role reviewer", "Join p as worker | --project p --role worker", wait}, "", nil},
		{"8 a named role is unchanged while lead is vacant", []JoinScope{lead, worker}, JoinScope{Role: "worker"}, false, false,
			"role", []string{"Join p as worker | --project p --role worker", wait}, "rerun", &worker},
		{"8 a named lead keeps the server's label", []JoinScope{lead, worker}, JoinScope{Role: "lead"}, true, true,
			"role", []string{"Join p as lead | --project p --role lead", wait}, "rerun", &lead},
		{"9 a named role is kept on every project command", []JoinScope{lead, reviewer, worker, {Project: "q", Role: "reviewer"}, {Project: "q", Role: "worker"}}, JoinScope{Role: "reviewer"}, false, true,
			"project", []string{"p (lead vacant) | --project p --role reviewer", "q | --project q --role reviewer", wait}, "rerun", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			rerun := "rerun"
			data := enrollData{Conversation: wpConversation, Choices: []enrollChoice{}, Next: &rerun}
			selected, _ := enrollMenu(&data, enrollJoin{Choices: menuChoices(c.open...)}, c.requested, c.first, c.shortcut)
			choices, next := menuShown(data)
			if data.Boundary != c.boundary || strings.Join(choices, "\n") != strings.Join(c.choices, "\n") || next != c.next ||
				(selected == nil) != (c.selected == nil) || selected != nil && *selected != *c.selected {
				t.Fatalf("boundary %q, next %q, selected %v, choices:\n%s\nwant %q, %q, %v:\n%s", data.Boundary, next, selected,
					strings.Join(choices, "\n"), c.boundary, c.next, c.selected, strings.Join(c.choices, "\n"))
			}
		})
	}

	// When the shortcut applies is decided by the whole command, from what the
	// client saved for the conversation. The lead is held in every project here.
	type saved struct{ request, named JoinScope }
	for _, c := range []struct {
		name    string
		open    []JoinScope
		attach  bool   // attach opened the join: an unscoped menu is known
		file    *saved // the remembered request, or the marker a cancel leaves
		digest  bool
		project string // named on this run
		worker  bool   // the shortcut applies: worker is named on what the bus hands back
	}{
		{"6 attach opened the join: worker is next", []JoinScope{worker}, true, nil, false, "", true},
		{"6 attach opened the join, a project named on this run", []JoinScope{worker, {Project: "q", Role: "worker"}}, true, nil, false, "p", true},
		{"1 a fresh join: project commands name worker", []JoinScope{worker, {Project: "q", Role: "worker"}}, false, nil, false, "", true},
		{"7 a digest run", []JoinScope{worker}, true, nil, true, "", false},
		{"7 a remembered request", []JoinScope{worker, {Project: "q", Role: "worker"}}, true, &saved{request: JoinScope{Project: "p"}}, false, "", false},
		{"7 a project named by an earlier run", []JoinScope{worker, {Project: "q", Role: "worker"}}, true, &saved{named: JoinScope{Project: "q"}}, false, "", false},
		// Row 10, the recovery row. Risk: the operator authorised lead, the join was
		// cancelled, and the worker command the bus hands back replaces that role.
		{"10 a cancel marker that keeps named_role lead: role boundary", []JoinScope{worker}, false, &saved{named: JoinScope{Role: "lead"}}, false, "", false},
		{"10 a cancel marker that keeps named_role lead: project boundary", []JoinScope{worker, {Project: "q", Role: "worker"}}, false, &saved{named: JoinScope{Role: "lead"}}, false, "", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			var mu sync.Mutex
			var bodies []string
			f := startTLSFixture(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				body, _ := io.ReadAll(r.Body)
				var numbered []map[string]any
				for i, choice := range menuChoices(c.open...) {
					numbered = append(numbered, map[string]any{"number": i + 1, "label": choice.Label, "command": choice.Command, "approver": choice.Approver})
				}
				mu.Lock()
				bodies = append(bodies, string(body))
				mu.Unlock()
				w.Write(wpOK("session.join", map[string]any{"intent": core.IntentView{ID: wpIntent, State: "available"},
					"session": nil, "choices": numbered, "full_roles": []any{}, "policy": nil}))
			}))
			wpSetBase(t, f.local, false)
			client := NewClient(f.local, nil)
			if c.attach {
				if _, err := client.AttachJoin(t.Context(), wpConversation, nil); err != nil {
					t.Fatal(err)
				}
			}
			if c.file != nil {
				if err := f.local.lockedEnrollRequest(func() error { return f.local.putEnrollRequest(wpConversation, c.file.request, c.file.named) }); err != nil {
					t.Fatal(err)
				}
			}
			opts := map[string]string{"conversation": wpConversation}
			if c.digest {
				opts["digest"] = strings.Repeat("0", 64)
			}
			if c.project != "" {
				opts["project"] = c.project
			}
			result, err := client.EnrollAdvance(t.Context(), opts, nil)
			data, _ := result.Data.(enrollData)
			raw, _ := json.Marshal(data)
			if err != nil || data.Boundary != "role" && data.Boundary != "project" {
				t.Fatalf("want a menu, got %s, %v", raw, err)
			}
			mu.Lock()
			defer mu.Unlock()
			// D107: no command that does not name its role sends a join in one.
			if sent := strings.Join(bodies, "\n"); strings.Contains(sent, "worker") {
				t.Fatalf("a join as worker was sent: %s", sent)
			}
			choices, next := menuShown(data)
			named := strings.Contains(next, "--role worker")
			if data.Boundary == "project" {
				// A first call's next_command repeats what the caller named; a started join has none.
				fresh := !c.attach && c.file == nil
				if named = strings.Contains(strings.Join(choices, "\n"), "--role worker"); (next != "") != fresh || named != c.worker {
					t.Fatalf("project choices %q, next %q, want worker named: %v", choices, next, c.worker)
				}
			} else if named != c.worker || !c.worker && next != "" {
				t.Fatalf("next_command %q, want worker named: %v", next, c.worker)
			}
		})
	}
}
