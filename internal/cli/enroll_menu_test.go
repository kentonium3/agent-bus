package cli

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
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

// menuShown reports the choices and, apart from them, the status entries
// (D134): a wait is shown, but it is not a choice.
func menuShown(data enrollData) (choices, waits []string, next string) {
	for _, c := range data.Choices {
		line := c.Label + " |"
		if c.Command != nil {
			line += " " + strings.TrimPrefix(*c.Command, menuBase+" ")
		}
		choices = append(choices, line)
	}
	for _, w := range data.Waits {
		waits = append(waits, w.Message)
	}
	if data.Next != nil {
		next = *data.Next
	}
	return choices, waits, next
}

// Risk (FR-007, FR-008, D133): lead is offered while it is held, a caller is
// joined as worker by default while the lead is vacant, or the bus names
// worker on a command for a join whose role the operator already decided.
// Risk (FR-003, FR-009, FR-010, D134): a run that names nothing picks the only
// open project for the caller, the server's wait entry is handed out as a
// choice, or a command that names its scope changes its outcome.
func TestEnrollMenuLeadVacancy(t *testing.T) {
	lead, reviewer, worker := JoinScope{Project: "p", Role: "lead"}, JoinScope{Project: "p", Role: "reviewer"}, JoinScope{Project: "p", Role: "worker"}
	// Risk (FR-009): a status entry is listed as a choice. Every row's menu ends
	// with the server's wait entry: it is in waits, never in choices.
	const wait = "Wait to be assigned"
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
			"project", []string{"p (lead vacant) | --project p", "q | --project q --role worker"}, "rerun", nil},
		{"2 project boundary: no shortcut, no role added", []JoinScope{worker, {Project: "q", Role: "worker"}}, JoinScope{}, false, false,
			"project", []string{"p | --project p", "q | --project q"}, "", nil},
		{"3 project boundary: no lead published and no worker open", []JoinScope{reviewer, {Project: "q", Role: "worker"}}, JoinScope{}, false, true,
			"project", []string{"p | --project p", "q | --project q --role worker"}, "", nil},
		{"4 role boundary: vacant lead first, no default on a first call", []JoinScope{reviewer, lead, worker}, JoinScope{}, true, true,
			"role", []string{"Lead p (vacant) | --project p --role lead", "Join p as reviewer | --project p --role reviewer", "Join p as worker | --project p --role worker"}, "", nil},
		{"4 role boundary: vacant lead, started join", []JoinScope{lead, worker}, JoinScope{Project: "p"}, false, true,
			"role", []string{"Lead p (vacant) | --project p --role lead", "Join p as worker | --project p --role worker"}, "", nil},
		{"5 role boundary: lead held, first call defaults to worker", []JoinScope{reviewer, worker}, JoinScope{}, true, true,
			"role", []string{"Join p as reviewer | --project p --role reviewer", "Join p as worker | --project p --role worker"}, "rerun", &worker},
		{"6 role boundary: lead held, shortcut hands back the worker command", []JoinScope{reviewer, worker}, JoinScope{}, false, true,
			"role", []string{"Join p as reviewer | --project p --role reviewer", "Join p as worker | --project p --role worker"}, menuBase + " --project p --role worker", nil},
		{"6 role boundary: lead held, shortcut, no worker open", []JoinScope{reviewer}, JoinScope{}, false, true,
			"role", []string{"Join p as reviewer | --project p --role reviewer"}, "", nil},
		{"7 role boundary: lead held, any other started join", []JoinScope{reviewer, worker}, JoinScope{}, false, false,
			"role", []string{"Join p as reviewer | --project p --role reviewer", "Join p as worker | --project p --role worker"}, "", nil},
		{"8 a named role is unchanged while lead is vacant", []JoinScope{lead, worker}, JoinScope{Role: "worker"}, false, false,
			"role", []string{"Join p as worker | --project p --role worker"}, "rerun", &worker},
		{"8 a named lead keeps the server's label", []JoinScope{lead, worker}, JoinScope{Role: "lead"}, true, true,
			"role", []string{"Join p as lead | --project p --role lead"}, "rerun", &lead},
		{"9 a named role is kept on every project command", []JoinScope{lead, reviewer, worker, {Project: "q", Role: "reviewer"}, {Project: "q", Role: "worker"}}, JoinScope{Role: "reviewer"}, false, true,
			"project", []string{"p (lead vacant) | --project p --role reviewer", "q | --project q --role reviewer"}, "rerun", nil},
		// Risk (D134): with the wait gone from the choices, an empty list is sent as null.
		{"D134 the requested role is not open: no choice, the wait alone", []JoinScope{worker}, JoinScope{Role: "lead"}, false, false,
			"role", nil, "rerun", nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			rerun := "rerun"
			data := enrollData{Conversation: wpConversation, Choices: []enrollChoice{}, Next: &rerun}
			selected, _ := enrollMenu(&data, enrollJoin{Choices: menuChoices(c.open...)}, c.requested, c.first, c.shortcut, false)
			choices, waits, next := menuShown(data)
			if data.Boundary != c.boundary || strings.Join(choices, "\n") != strings.Join(c.choices, "\n") || next != c.next ||
				(selected == nil) != (c.selected == nil) || selected != nil && *selected != *c.selected {
				t.Fatalf("boundary %q, next %q, selected %v, choices:\n%s\nwant %q, %q, %v:\n%s", data.Boundary, next, selected,
					strings.Join(choices, "\n"), c.boundary, c.next, c.selected, strings.Join(c.choices, "\n"))
			}
			if raw, _ := json.Marshal(data); len(waits) != 1 || waits[0] != wait || !strings.Contains(string(raw), `"waits":[{"message":"Wait to be assigned"}]`) ||
				strings.Contains(string(raw), `"choices":null`) {
				t.Fatalf("waits %q, want the server's wait entry alone, as {message}, and choices never null: %s", waits, raw)
			}
		})
	}

	// When the shortcut applies is decided by the whole command, from what the
	// client saved for the conversation. The lead is held in every project here.
	// So is whether the run asks for the project (D134): only a run that names
	// nothing, with no digest and no remembered request, never takes the only
	// open project.
	type saved struct{ request, named JoinScope }
	two := []JoinScope{worker, {Project: "q", Role: "worker"}}
	for _, c := range []struct {
		name     string
		open     []JoinScope
		attach   bool   // attach opened the join: an unscoped menu is known
		file     *saved // the remembered request, or the marker a cancel leaves
		digest   bool
		project  string // named on this run
		role     string // named on this run
		boundary string
		joined   bool // the run answered the menu with a join as worker
		worker   bool // the shortcut applies: worker is named on what the bus hands back
	}{
		{"6 attach opened the join, a project named on this run", two, true, nil, false, "p", "", "role", false, true},
		// Risk (FR-003, D134): a run that names nothing is handed its own bare
		// command as next_command at the project boundary, and a caller loops on it.
		{"1 a fresh join, several projects: project commands name worker, no next_command", two, false, nil, false, "", "", "project", false, true},
		// Risk (FR-010): a --digest continuation is asked for the project again.
		{"7 a digest run: the only project is still taken", []JoinScope{worker}, true, nil, true, "", "", "role", false, false},
		{"7 a remembered request", two, true, &saved{request: JoinScope{Project: "p"}}, false, "", "", "role", false, false},
		{"7 a project named by an earlier run", two, true, &saved{named: JoinScope{Project: "q"}}, false, "", "", "project", false, false},
		// Row 10, the recovery row. Risk: the operator authorised lead, the join was
		// cancelled, and the worker command the bus hands back replaces that role.
		{"10 a cancel marker that keeps named_role lead: role boundary", []JoinScope{worker}, false, &saved{named: JoinScope{Role: "lead"}}, false, "", "", "role", false, false},
		{"10 a cancel marker that keeps named_role lead: project boundary", two, false, &saved{named: JoinScope{Role: "lead"}}, false, "", "", "project", false, false},
		// Risk (FR-003, D134): the bus picks the only open project for a caller that
		// named nothing, and joins it as worker without anyone having chosen.
		{"D134 a fresh run that names nothing, one project: asks for the project", []JoinScope{worker}, false, nil, false, "", "", "project", false, true},
		// Risk (FR-003, D134): the join attach opened is known, so the run is taken
		// for a started one and the only project is picked for the caller. A retry
		// of the fresh run above is the same case.
		{"D134 attach opened the join, nothing named, one project: asks for the project", []JoinScope{worker}, true, nil, false, "", "", "project", false, true},
		// Risk (FR-010): a scripted seat that names only its role no longer joins.
		{"FR-010 role only, one project: joins", []JoinScope{worker}, false, nil, false, "", "worker", "role", true, false},
		// Risk (FR-010): a remembered role is asked for the project again on every retry.
		{"FR-010 a remembered role, one project: joins", []JoinScope{worker}, false, &saved{request: JoinScope{Role: "worker"}}, false, "", "", "role", true, false},
		// Risk (FR-010): a seat that joins by command, with project and role, is asked again.
		{"FR-010 project and role: joins", []JoinScope{worker}, false, nil, false, "p", "worker", "role", true, false},
		// Risk (FR-010, D107, D133): the first call's worker default is lost for a named project.
		{"FR-010 project only, lead held, first call: joins as worker", []JoinScope{worker}, false, nil, false, "p", "", "role", true, false},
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
			if c.role != "" {
				opts["role"] = c.role
			}
			result, err := client.EnrollAdvance(t.Context(), opts, nil)
			data, _ := result.Data.(enrollData)
			raw, _ := json.Marshal(data)
			if err != nil || result.Code != "ok" || data.Boundary != c.boundary {
				t.Fatalf("want code ok at %s, got %s %s, %v", c.boundary, result.Code, raw, err)
			}
			mu.Lock()
			defer mu.Unlock()
			// D107: no command that does not name its role sends a join in one. The
			// first call's default for a named project is the one exception (D133).
			if sent := strings.Join(bodies, "\n"); strings.Contains(sent, "worker") != c.joined {
				t.Fatalf("a join as worker was sent: %v, want %v: %s", !c.joined, c.joined, sent)
			}
			choices, waits, next := menuShown(data)
			if len(waits) != 1 || strings.Contains(strings.Join(choices, "\n"), "Wait") {
				t.Fatalf("the wait entry must be in waits alone: choices %q, waits %q", choices, waits)
			}
			if c.joined {
				return
			}
			named := strings.Contains(next, "--role worker")
			if data.Boundary == "project" {
				// No run here names a role, so none has a next_command at the project
				// boundary: a started join has none, and neither has a run that names
				// nothing, with one open project or several (D134).
				if named = strings.Contains(strings.Join(choices, "\n"), "--role worker"); next != "" || named != c.worker {
					t.Fatalf("project choices %q, next %q, want worker named: %v", choices, next, c.worker)
				}
			} else if named != c.worker || !c.worker && next != "" {
				t.Fatalf("next_command %q, want worker named: %v", next, c.worker)
			}
		})
	}
}

// Risk (FR-009, D134, agent-bus#430 items 1 and 2): a status line is shown as
// a choice or carries an internal tag, or dropping the tag also drops the only
// text that keeps a model from running an operator's command.
func TestRenderEnrollStatusLines(t *testing.T) {
	raw := `{"code":"ok","data":{"boundary":"approval","next_command":"agent-bus enroll advance --conversation example-c",
		"choices":[{"label":"Join example-p as worker","command":"agent-bus enroll advance --conversation example-c --project example-p --role worker","approver":"agent"},
			{"label":"Operator approves this join","command":"agent-bus project configure --project example-p --approve-intent example-i --role worker","approver":"operator"},
			{"label":"Use the approved clone","command":"agent-bus enroll advance --conversation example-c --project example-p","approver":"agent"},
			{"label":"Wait for approval","command":null,"approver":"agent"}],
		"waits":[{"message":"Wait to be assigned"}],
		"full_roles":[{"project":"example-p","role":"lead","limit":1,"holders":1,"message":"All slots for lead in example-p are held (1 of 1). The limit is an admin setting.","command":"agent-bus session status --project example-p","approver":"operator"}]}}`
	want := strings.Join([]string{"ok: approval",
		"Join example-p as worker: agent-bus enroll advance --conversation example-c --project example-p --role worker",
		"Operator approves this join: agent-bus project configure --project example-p --approve-intent example-i --role worker",
		"The operator runs this with `!`.",
		"Use the approved clone: agent-bus enroll advance --conversation example-c --project example-p",
		"Wait for approval", // From a producer older than D134: still a status line.
		"Wait to be assigned",
		"All slots for lead in example-p are held (1 of 1). The limit is an admin setting.: agent-bus session status --project example-p",
		"The operator runs this with `!`.",
		"agent-bus enroll advance --conversation example-c", ""}, "\n")
	var out strings.Builder
	if exit := renderEnroll(&out, Reply{Code: "ok", Raw: []byte(raw)}, 0); exit != 0 || out.String() != want {
		t.Fatalf("exit %d, text:\n%s\nwant:\n%s", exit, out.String(), want)
	}
}

// Risk: the operator never sees the agent's name after a join, or the result
// takes it from wake.status, whose rows carry none (r1 finding 2, r2 finding 3).
func TestEnrollAgentName(t *testing.T) {
	const session, name = "s-00000000000000000000000000", "example-m-example-proj-worker-1"
	status := contract.Envelope("wake.status", contract.Result{Code: contract.CodeOK, Data: json.RawMessage(`{"sessions":[{"session":"` + session + `","preferences":{"conduct":"headlines","wake":"off","wake_group_progress":true},` +
		`"wakes_for":{"wake":"off","direct":[],"group":[],"source":"membership","summary":"Wake is off."},"role":"worker","state":"idle","presence":"idle","readiness":null,"last_notified_at":null}]}`)})
	for _, tc := range []struct{ saved, line, member string }{
		{name, "\nAgent name: " + name + "\n", `"seat":"` + name + `"`},
		{"", "", ""},
	} {
		f := startTLSFixture(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(status) }))
		if err := f.local.updateBearers(func(st *bearerStore) error {
			// Another conversation's seat is not this session's name.
			st.Sessions[0].Seat = tc.saved
			st.Sessions = append(st.Sessions, sessionEntry{"example-other", "s-" + strings.Repeat("1", 26), "project", "worker", "example-session-2", "example-other-seat"})
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		result, err := NewClient(f.local, nil).EnrollAdvance(t.Context(), map[string]string{"conversation": statuslineRef}, nil)
		if err != nil {
			t.Fatal(err)
		}
		reply := resultReply("enroll.advance", result)
		var text strings.Builder
		renderEnroll(&text, reply, 0)
		if tc.saved == "" && (strings.Contains(text.String(), "Agent name") || strings.Contains(string(reply.Raw), `"seat"`)) ||
			tc.saved != "" && !(strings.HasPrefix(text.String(), "ok: channel"+tc.line) && strings.Contains(string(reply.Raw), tc.member)) {
			t.Fatalf("saved %q:\n%s%s", tc.saved, text.String(), reply.Raw)
		}
	}
}
