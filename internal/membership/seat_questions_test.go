package membership

import (
	"cmp"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// edit changes the fixture's stored seat.
func (f *seatStartFixture) edit(change func(r *seatRecord)) {
	f.t.Helper()
	mustUpdate(f.t, f.store, exampleTime, func(tx *storage.Tx) error {
		r, err := f.s.seat(tx, restartSeatID)
		change(&r)
		return cmp.Or(err, f.s.saveSeat(tx, r))
	})
}

// questionLaunch is a dispatched reservation with the given join deadline.
func questionLaunch(n int, deadline time.Time) *seatLaunch {
	return &seatLaunch{Launcher: seatOperator.CredentialID, Proof: exampleJoinHash, seatLaunchView: seatLaunchView{ID: exampleID('l', n),
		Conversation: exampleConversation, Mode: "new", ReservedAt: contract.FormatTime(exampleTime), Deadline: contract.FormatTime(deadline),
		Dispatch: "completed", Process: "alive"}}
}

// pending stores a pending join intent of the agent on the seat's recorded
// conversation and returns its id and created_at.
func (f *seatStartFixture) pending(n int, state, agent string, launch *string) (string, string) {
	f.t.Helper()
	r := intentRecord{RecordMeta: storage.RecordMeta{ID: exampleID('j', n)}, State: state,
		Principal: intentPrincipal{Agent: agent, Base: exampleID('c', 5)}, ConversationRef: exampleConversation,
		Hat: f.s.deps.Hat, Origin: f.s.deps.Origin, Scope: &core.IntentScope{Project: exampleProject, Role: "worker"},
		Choices: []intentChoice{}, Deadline: contract.FormatTime(exampleTime.Add(time.Hour)), LaunchID: launch, BearerSHA256: exampleJoinHash}
	created := exampleTime.Add(time.Duration(n) * time.Second)
	mustUpdate(f.t, f.store, created, func(tx *storage.Tx) error { return f.s.saveIntent(tx, &r) })
	return r.ID, contract.FormatTime(created)
}

// bind binds the seat to the fixture's session on a launch whose join
// deadline has passed, as a joined launch leaves it.
func (f *seatStartFixture) bind(state string) *seatLaunch {
	launch := questionLaunch(3, exampleTime)
	f.edit(func(r *seatRecord) { r.State, r.Reservation, r.BoundSession = state, launch, &f.session })
	return launch
}

func (f *seatStartFixture) questions(p op.Principal, seat string, at time.Time) (questions []seatQuestion, err error) {
	f.t.Helper()
	mustView(f.t, f.store, func(tx *storage.Tx) error {
		var result contract.Result
		result, err = f.s.seatQuestionsRead(&op.Call{Tx: tx, Now: at, Principal: p, Query: map[string]string{"seat": seat}})
		if err == nil {
			questions = result.Data.(map[string]any)["questions"].([]seatQuestion)
		}
		return nil
	})
	return questions, err
}

// one reads the seat's questions twice as the operator and requires one
// question, the same both times, from reads that write nothing.
func (f *seatStartFixture) one(at time.Time) seatQuestion {
	f.t.Helper()
	before := generation(f.t, f.store)
	first, err := f.questions(seatOperator, restartSeatID, at)
	second, again := f.questions(seatOperator, restartSeatID, at.Add(time.Minute))
	if err != nil || again != nil || len(first) != 1 || !reflect.DeepEqual(first, second) || generation(f.t, f.store) != before {
		f.t.Fatalf("questions = %+v, %v; then %+v, %v; want one stable question and no write", first, err, second, again)
	}
	return first[0]
}

func (f *seatStartFixture) none(at time.Time) {
	f.t.Helper()
	if got, err := f.questions(seatOperator, restartSeatID, at); err != nil || got == nil || len(got) != 0 {
		f.t.Fatalf("questions = %+v, %v; want an empty list", got, err)
	}
}

// operatorChoice is a numbered operator choice of the fixture's seat, which
// records no operator profile.
func operatorChoice(number int, label, command string, navigation bool) questionChoice {
	return questionChoice{seatCommand: seatCommand{RunsOn: "example", Shell: "posix", Command: command}, Number: number, Label: label, Approver: "operator", Navigation: navigation}
}

// Risk guarded (FR-002, FR-006, C-001, D126; review F5, F6): a question is
// stored, or changes between reads; a seat shows another agent's pending
// join; an uncertain seat with a live session, or one still inside its join
// deadline, reports a loss that did not happen; a missed launch is hidden
// behind other questions; or the unknown-history seat offers a resume.
func TestSeatQuestionKinds(t *testing.T) {
	at, ts := exampleTime.Add(time.Hour), contract.FormatTime
	pins := " --seat desk --launch " + exampleID('l', 3) + " --epoch 4"

	t.Run("approval by launch", func(t *testing.T) {
		f := restartSeat(t, "retired", "rule", at)
		launch := questionLaunch(3, at.Add(time.Hour))
		f.edit(func(r *seatRecord) { r.State, r.Reservation = "starting", launch })
		id, created := f.pending(8, intentApproval, exampleID('a', 77), &launch.ID)
		// Another launch's approval is not this seat's.
		f.pending(9, intentApproval, exampleID('a', 77), new(exampleID('l', 9)))
		got := f.one(at)
		want := seatQuestion{ID: id, Seat: "desk", Kind: "approval", Prompt: approvalPrompt, Since: created, Choices: []questionChoice{
			operatorChoice(1, approveLabel, "agent-bus project configure --project "+exampleProject+" --approve-intent "+id+" --role worker", false)}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("question = %+v\nwant %+v", got, want)
		}
	})

	t.Run("workspace by own agent and conversation", func(t *testing.T) {
		f := restartSeat(t, "away", "", at)
		f.edit(func(r *seatRecord) {
			r.OperatorProfile = &operatorProfile{ConfigHome: "/team/config", StateHome: "/team/my state"}
		})
		id, created := f.pending(8, intentWorkspace, f.base.AgentID, nil)
		// F5: a different agent's intent on the same reference is not the seat's.
		f.pending(9, intentApproval, exampleID('a', 77), nil)
		f.pending(10, intentWorkspace, exampleID('a', 77), nil)
		got := f.one(at)
		prefix := "XDG_CONFIG_HOME=/team/config XDG_STATE_HOME='/team/my state'"
		mapClone := "agent-bus project configure --project " + exampleProject + " --approve-workspace " + id
		want := []questionChoice{
			{seatCommand: seatCommand{RunsOn: "example", Shell: "posix", Prefix: prefix, Command: prefix + " " + mapClone}, Number: 1, Label: "Map this clone", Approver: "operator"},
			{seatCommand: seatCommand{RunsOn: "example", Shell: "posix", Command: "agent-bus session join --conversation " + exampleConversation + " --project " + exampleProject + " --role worker"},
				Number: 2, Label: "Use the approved clone", Approver: "seat"},
			{seatCommand: seatCommand{RunsOn: "example", Shell: "posix", Command: "agent-bus session cancel --intent " + id}, Number: 3, Label: "Cancel", Approver: "seat"},
		}
		if got.ID != id || got.Kind != "workspace" || got.Since != created || !reflect.DeepEqual(got.Choices, want) {
			t.Fatalf("question = %+v\nwant choices %+v", got, want)
		}
	})

	// S1 (Codex review, 2026-12-24): ordinary admission lets another agent
	// hand-join the same reference in the same project and role. Its newer
	// session is not the seat's, so its intents are neither shown to the
	// bound session nor counted for the operator.
	t.Run("another agent's newer hand-joined session", func(t *testing.T) {
		f := restartSeat(t, "idle", "", at.Add(time.Hour))
		own, _ := f.pending(8, intentWorkspace, f.base.AgentID, nil)
		other := exampleID('a', 77)
		mustUpdate(t, f.store, exampleTime.Add(time.Minute), func(tx *storage.Tx) error {
			return f.s.saveSession(tx, &sessionRecord{RecordMeta: storage.RecordMeta{ID: exampleID('s', 2)}, Agent: other, ConversationRef: exampleConversation,
				Project: exampleProject, Role: "worker", State: "idle", Presence: "idle", Restriction: "none", LeaseDeadline: ts(at.Add(time.Hour)), Incarnation: 1})
		})
		f.pending(9, intentApproval, other, nil)
		f.pending(10, intentWorkspace, other, nil)
		check := func(when string, want ...string) {
			t.Helper()
			for name, p := range map[string]op.Principal{"operator": seatOperator, "bound session": continuityPrincipal(f.base, f.session)} {
				got, err := f.questions(p, "desk", at)
				if name != "operator" && f.seat().BoundSession == nil {
					continue
				}
				ids := []string{}
				for _, q := range got {
					ids = append(ids, q.ID)
				}
				if err != nil || !slices.Equal(ids, want) {
					t.Fatalf("%s, %s read = %v, %v; want only %v", when, name, ids, err, want)
				}
			}
			if data, err := f.status(seatOperator, map[string]string{"seat": "desk"}, at); err != nil || data["seat"].(map[string]any)["questions"] != float64(len(want)) {
				t.Fatalf("%s, operator count = %v, %v; want %d", when, data["seat"], err, len(want))
			}
		}
		check("unbound", own)
		launch := f.bind("ready")
		check("bound", own)
		// An intent of the seat's launch and of its own agent is one question.
		both, _ := f.pending(11, intentApproval, f.base.AgentID, &launch.ID)
		check("launch and own agent", own, both)
	})

	t.Run("late launch wins", func(t *testing.T) {
		f := restartSeat(t, "retired", "rule", at)
		launch := questionLaunch(3, at)
		f.edit(func(r *seatRecord) { r.State, r.Reservation, r.HoldEpoch = "uncertain", launch, 4 })
		f.pending(8, intentApproval, exampleID('a', 77), &launch.ID)
		// Before the deadline an unbound uncertain seat has only its intent.
		if early, err := f.questions(seatOperator, "desk", at.Add(-time.Second)); err != nil || len(early) != 1 || early[0].Kind != "approval" {
			t.Fatalf("before the deadline: %+v, %v; want only the approval", early, err)
		}
		got := f.one(at) // a deadline equal to now is due
		want := seatQuestion{ID: "desk:" + launch.ID, Seat: "desk", Kind: "late_launch", Prompt: lateLaunchPrompt, Since: ts(at), Choices: []questionChoice{
			operatorChoice(1, attachLabel, "agent-bus seat attach --seat desk", true),
			operatorChoice(2, restartLabel, "agent-bus start"+pins, false),
			operatorChoice(3, stopLabel, "agent-bus session stop"+pins, false)}}
		if !reflect.DeepEqual(got, want) || !strings.Contains(got.Prompt, "the cause is unknown") {
			t.Fatalf("question = %+v\nwant %+v", got, want)
		}
		// Attach opens a terminal seat only.
		f.edit(func(r *seatRecord) { r.Backend = "attended" })
		if got := f.one(at); len(got.Choices) != 2 || got.Choices[0].Navigation || got.Choices[0].Number != 1 || got.Choices[1].Command != "agent-bus session stop"+pins {
			t.Fatalf("attended late launch choices = %+v; want restart and stop", got.Choices)
		}
	})

	t.Run("uncertain before the deadline", func(t *testing.T) {
		f := restartSeat(t, "retired", "rule", at)
		f.edit(func(r *seatRecord) { r.State, r.Reservation = "uncertain", questionLaunch(3, at.Add(time.Hour)) })
		f.none(at)
	})

	t.Run("session lost", func(t *testing.T) {
		f := restartSeat(t, "gone", "", at)
		launch := f.bind("uncertain")
		f.edit(func(r *seatRecord) { r.HoldEpoch = 4 })
		got := f.one(at.Add(time.Hour))
		want := seatQuestion{ID: "desk:" + launch.ID, Seat: "desk", Kind: "session_lost", Prompt: sessionLostPrompt, Since: ts(at), Choices: []questionChoice{
			operatorChoice(1, restartLabel, "agent-bus start"+pins, false), operatorChoice(2, stopLabel, "agent-bus session stop"+pins, false)}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("question = %+v\nwant %+v", got, want)
		}
		// Rule-retired at its retirement deadline: the same question.
		if later := f.one(at.Add(8 * 24 * time.Hour)); !reflect.DeepEqual(later, want) {
			t.Fatalf("after the rule retirement = %+v\nwant %+v", later, want)
		}
	})

	t.Run("session removed while live", func(t *testing.T) {
		f := restartSeat(t, "retired", "deliberate", at)
		mustUpdate(t, f.store, exampleTime, func(tx *storage.Tx) error {
			r := readSession(t, f.s, tx, f.session)
			r.LeaseDeadline = ts(at.Add(time.Hour)) // its lease had not lapsed
			return f.s.saveSession(tx, &r)
		})
		f.bind("uncertain")
		if got := f.one(at.Add(2 * time.Hour)); got.Kind != "session_lost" || got.Since != ts(at) {
			t.Fatalf("question = %+v; want session_lost since the removal", got)
		}
	})

	t.Run("uncertain with a live session", func(t *testing.T) {
		// F6: an inconclusive stop leaves the seat uncertain; nothing is lost.
		f := restartSeat(t, "idle", "", at.Add(time.Hour))
		f.bind("uncertain")
		f.none(at)
	})

	t.Run("unknown history", func(t *testing.T) {
		f := restartSeat(t, "retired", "", at)
		f.none(at.Add(8 * 24 * time.Hour)) // a recorded cause is D121's to decide
		f.forgetRetirement()
		var session sessionRecord
		mustView(t, f.store, func(tx *storage.Tx) error { session = readSession(t, f.s, tx, f.session); return nil })
		got := f.one(at.Add(8 * 24 * time.Hour))
		want := seatQuestion{ID: "desk:" + f.session, Seat: "desk", Kind: "session_lost", Prompt: unknownHistoryPrompt, Since: session.UpdatedAt,
			Choices: []questionChoice{operatorChoice(1, newLabel, "agent-bus start --seat desk --new", false)}}
		if !reflect.DeepEqual(got, want) || !strings.Contains(got.Prompt, "replaced") || !strings.Contains(got.Prompt, "not resumed") {
			t.Fatalf("question = %+v\nwant %+v", got, want)
		}
	})

	t.Run("powershell only for an attended windows workspace", func(t *testing.T) {
		f := restartSeat(t, "retired", "rule", at)
		f.edit(func(r *seatRecord) {
			r.State, r.Reservation, r.Backend, r.Workspace = "uncertain", questionLaunch(3, at), "attended", new(`C:\work`)
			r.OperatorProfile = &operatorProfile{ConfigHome: `C:\cfg`, StateHome: `C:\state`}
		})
		prefix := `$env:XDG_CONFIG_HOME='C:\cfg'; $env:XDG_STATE_HOME='C:\state';`
		if got := f.one(at).Choices[0]; got.Shell != "powershell" || got.Prefix != prefix || !strings.HasPrefix(got.Command, prefix+" agent-bus start --seat desk") {
			t.Fatalf("windows attended choice = %+v", got)
		}
		f.edit(func(r *seatRecord) { r.Workspace = new("/work") })
		if got := f.one(at).Choices[0]; got.Shell != "posix" || !strings.HasPrefix(got.Prefix, "XDG_CONFIG_HOME=") {
			t.Fatalf("posix attended choice = %+v", got)
		}
	})
}

// Risk guarded (S1, NFR-004, C-005, D126): a session other than the seat's
// bound one reads its questions, with or without the roster grant that lets
// it read seat status; or the op gets a bearer mask of its own and so a
// lockout apart from seat.status.
func TestSeatQuestionsAccess(t *testing.T) {
	at := exampleTime.Add(time.Hour)
	f := restartSeat(t, "idle", "", at.Add(time.Hour))
	f.bind("ready")
	bound := continuityPrincipal(f.base, f.session)
	for name, p := range map[string]op.Principal{"operator": seatOperator, "bound session": bound} {
		if got, err := f.questions(p, "desk", at); err != nil || got == nil || len(got) != 0 {
			t.Errorf("%s read = %+v, %v; want an empty list", name, got, err)
		}
	}
	other := continuityPrincipal(f.base, seedResumeSession(t, f.s, f.store, 2, f.base.AgentID, "reviewer", "example-other-conversation", "idle", "", at.Add(time.Hour)))
	other.Grants = []string{"roster"}
	_, err := f.questions(other, "desk", at)
	if r := requireRefusal(t, err, contract.CodeForbidden, false); !reflect.DeepEqual(r.Data, map[string]string{"capability": "session"}) {
		t.Errorf("an unbound session's refusal data = %#v", r.Data)
	}
	// A session that was bound reads nothing once the seat is vacant.
	f.edit(func(r *seatRecord) { r.State, r.Reservation, r.BoundSession = "vacant", nil, nil })
	_, err = f.questions(bound, "desk", at)
	requireRefusal(t, err, contract.CodeForbidden, false)
	_, err = f.questions(seatOperator, "missing", at)
	if r := requireRefusal(t, err, contract.CodeNotFound, false); r.Data != nil {
		t.Errorf("a missing seat's refusal data = %#v", r.Data)
	}
	ops := f.s.seatOps()
	status := ops[slices.IndexFunc(ops, func(o op.Op) bool { return o.Name == "seat.status" })]
	i := slices.IndexFunc(ops, func(o op.Op) bool { return o.Name == "seat.questions" })
	if i < 0 || ops[i].Bearers != status.Bearers || ops[i].Method != "GET" || !ops[i].PureRead || ops[i].OK != 200 {
		t.Fatalf("seat.questions is not registered like seat.status: %+v", ops)
	}
	for query, want := range map[string]bool{"seat=desk": true, "": false, "seat=desk&menu=true": false} {
		if _, refusal := contract.DecodeQuery(query, ops[i].Shape); (refusal == nil) != want {
			t.Errorf("query %q accepted = %t, want %t", query, refusal == nil, want)
		}
	}
}

func (f *seatStartFixture) status(p op.Principal, query map[string]string, at time.Time) (data map[string]any, err error) {
	f.t.Helper()
	mustView(f.t, f.store, func(tx *storage.Tx) error {
		var result contract.Result
		if result, err = f.s.seatStatus(&op.Call{Tx: tx, Now: at, Principal: p, Query: query}); err != nil {
			return nil
		}
		raw, merr := json.Marshal(result.Data)
		return cmp.Or(merr, json.Unmarshal(raw, &data))
	})
	return data, err
}

func menuRows(t *testing.T, data map[string]any) map[string]map[string]any {
	t.Helper()
	rows := map[string]map[string]any{}
	for _, choice := range data["choices"].([]any) {
		seat := choice.(map[string]any)["seat"].(map[string]any)
		rows[seat["id"].(string)] = seat
	}
	return rows
}

// Risk guarded (FR-004, FR-005, NFR-001, S1; review F9, F10): a count that
// differs from the questions read; a count or reach served to a session or on
// a configure result; a menu that scans the intents once per seat; a failed
// scan reported as no questions; a hosted reach dropped instead of null; or a
// retired seat in the plain menu.
func TestSeatQuestionsProjection(t *testing.T) {
	at := exampleTime.Add(time.Hour)
	f := restartSeat(t, "gone", "", at)
	f.bind("uncertain")
	f.pending(8, intentWorkspace, f.base.AgentID, nil)
	command := func(text string) map[string]any {
		return map[string]any{"runs_on": "example", "shell": "posix", "profile_prefix": "", "command": text}
	}
	workspace := "/example/workspace"
	seat := func(id, backend, state string, reservation *seatLaunch) {
		mustUpdate(t, f.store, exampleTime, func(tx *storage.Tx) error {
			return f.s.saveSeat(tx, seatRecord{RecordMeta: storage.RecordMeta{ID: id}, State: state, Reservation: reservation,
				seatConfiguration: seatConfiguration{Project: exampleProject, Role: "worker", Machine: "example", Backend: backend, Provider: "claude_code", Workspace: &workspace}})
		})
	}
	absent := questionLaunch(4, at.Add(time.Hour))
	absent.Process = "absent"
	seat("gone-terminal", "terminal", "uncertain", absent)
	seat("hosted", "hosted", "vacant", nil)
	seat("attended-live", "attended", "starting", questionLaunch(5, at.Add(time.Hour)))
	seat("attended-stopped", "attended", "vacant", nil)
	seat("old", "terminal", "retired", nil)

	questions, err := f.questions(seatOperator, "desk", at)
	if err != nil || len(questions) != 2 {
		t.Fatalf("questions = %+v, %v; want the lost session and the workspace intent", questions, err)
	}
	data, err := f.status(seatOperator, map[string]string{"seat": "desk"}, at)
	view, _ := data["seat"].(map[string]any)
	if err != nil || view["questions"] != float64(2) || !reflect.DeepEqual(view["reach"], command("agent-bus seat attach --seat desk")) {
		t.Fatalf("operator status = %v, %v; want questions 2 and the attach reach", view, err)
	}

	scans := 0
	scan := seatIntentScan
	seatIntentScan = func(bucket *storage.Bucket, visit func(intentRecord) error) error {
		scans++
		return scan(bucket, visit)
	}
	t.Cleanup(func() { seatIntentScan = scan })
	data, err = f.status(seatOperator, map[string]string{"menu": "true"}, at)
	if err != nil || scans != 1 {
		t.Fatalf("menu: %v, %d intent scans; want one scan for the whole read", err, scans)
	}
	rows := menuRows(t, data)
	for id, want := range map[string]struct {
		questions float64
		reach     any
	}{
		"desk":             {2, command("agent-bus seat attach --seat desk")},
		"gone-terminal":    {0, command("agent-bus start --seat gone-terminal")},
		"hosted":           {0, nil},
		"attended-live":    {0, map[string]any{"runs_on": "example", "command": nil, "label": "The foreground terminal on example"}},
		"attended-stopped": {0, command("agent-bus start --seat attended-stopped")},
	} {
		reach, present := rows[id]["reach"]
		if rows[id]["questions"] != want.questions || !present || !reflect.DeepEqual(reach, want.reach) {
			t.Errorf("menu row %s: questions %v, reach %v (present %t); want %v and %v", id, rows[id]["questions"], reach, present, want.questions, want.reach)
		}
	}
	if _, listed := rows["old"]; listed || len(rows) != 5 {
		t.Errorf("the plain menu lists %d seats (retired listed: %t); want 5 and no retired seat", len(rows), listed)
	}
	data, err = f.status(seatOperator, map[string]string{"menu": "true", "all": "true"}, at)
	if rows := menuRows(t, data); err != nil || len(rows) != 6 || rows["old"]["phase"] != "retired" || rows["old"]["questions"] != float64(0) {
		t.Errorf("menu with all = %v, %v; want the retired seat too", rows, err)
	}
	// A retired seat cannot be started, so its reach is an explicit null.
	if reach, present := menuRows(t, data)["old"]["reach"]; !present || reach != nil {
		t.Errorf("retired menu row: reach %v (present %t); want an explicit null", reach, present)
	}
	data, err = f.status(seatOperator, map[string]string{"seat": "old"}, at)
	view, _ = data["seat"].(map[string]any)
	if reach, present := view["reach"]; err != nil || !present || reach != nil {
		t.Errorf("retired seat status = %v, %v; want an explicit null reach", view, err)
	}
	if i := slices.IndexFunc(f.s.seatOps(), func(o op.Op) bool { return o.Name == "seat.status" }); true {
		if _, refusal := contract.DecodeQuery("menu=true&all=true", f.s.seatOps()[i].Shape); refusal != nil {
			t.Errorf("seat.status refuses all=true: %+v", refusal)
		}
	}

	// A session's status read and a configure result carry neither member.
	data, err = f.status(continuityPrincipal(f.base, f.session), map[string]string{"seat": "desk"}, at)
	view, _ = data["seat"].(map[string]any)
	_, counted := view["questions"]
	_, reached := view["reach"]
	if err != nil || view["id"] != "desk" || counted || reached {
		t.Errorf("session status = %v, %v; want the seat with no questions or reach", view, err)
	}
	configured := configureSeatOK(t, f.s, f.store, seatBody("attended-stopped", map[string]any{"role": "worker", "workspace": workspace, "backend": "attended", "autostart": false}), contract.CodeUnchanged)
	_, counted = configured["questions"]
	_, reached = configured["reach"]
	if configured["phase"] != "requested" || counted || reached {
		t.Errorf("configure result = %v; want the entry members with no questions or reach", configured)
	}

	// A failed scan is an error on every operator read, never zero questions.
	mustUpdate(t, f.store, exampleTime, func(tx *storage.Tx) error {
		return f.s.owned.In(tx).Put("join_intents", []any{exampleID('j', 99)}, []byte(`{"id":`))
	})
	for name, query := range map[string]map[string]string{"status": {"seat": "hosted"}, "menu": {"menu": "true"}} {
		if _, err := f.status(seatOperator, query, at); !errors.Is(err, errDamagedIntent) {
			t.Errorf("%s with a damaged intent = %v; want the scan error", name, err)
		}
	}
	if _, err := f.questions(seatOperator, "hosted", at); !errors.Is(err, errDamagedIntent) {
		t.Errorf("questions with a damaged intent = %v; want the scan error", err)
	}
}
