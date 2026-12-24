package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/governance"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// questionFixture is the real service behind the real CLI, as the operator of
// a profile on the machine "example". Seats are on "example-workstation", so
// a read is remote until onMachine moves the CLI there.
type questionFixture struct {
	*attachAcceptance
	valid func(stdout string)
}

func newQuestionFixture(t *testing.T) questionFixture {
	t.Helper()
	// The fixture changes the working directory, so the contracts load first.
	pkg, findings := load.Load("../../docs/design/slice-4-contracts")
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	schema, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:cli.seat.questions.response:1")
	attachMust(t, err)
	f := questionFixture{attachAcceptance: newAttachAcceptance(t)}
	f.storeSeed["operator"] = map[string]any{"id": nil, "bearer": wiringOperator}
	f.seedPending()
	f.valid = func(stdout string) {
		t.Helper()
		var envelope any
		attachMust(t, json.Unmarshal([]byte(stdout), &envelope))
		if err := schema.Validate(envelope); err != nil {
			t.Fatalf("seat questions reply: %v\n%s", err, stdout)
		}
	}
	return f
}

// run drives the CLI's normal entry with the local commands a release build has.
func (f questionFixture) run(args ...string) (int, string) {
	var out bytes.Buffer
	exit := cli.MainWithHandlers(append(args, "--json"), nil, &out, io.Discard, cli.LocalHandlers(nil, nil, nil, nil, nil, nil))
	return exit, out.String()
}

// onMachine moves the CLI's profile to another machine.
func (f questionFixture) onMachine(machine string) {
	f.t.Helper()
	cfg, err := f.local.ReadConfig()
	attachMust(f.t, err)
	root, err := os.ReadFile(cfg.TrustRootFile)
	attachMust(f.t, err)
	cfg.Machine = machine
	attachMust(f.t, f.local.WriteConfig(cfg, root))
}

// edit rewrites one stored membership record, or stores it again under
// another id, across a restart of the controller: a running one has lent out
// membership's storage handle. It makes the states that only time, an older
// store or a second agent reach; membership's own tests derive every question
// from its records.
func (f questionFixture) edit(family, id, as string, change func(record map[string]any)) {
	f.t.Helper()
	attachMust(f.t, f.store.Close())
	store, err := storage.Open(f.root, Families(), storage.Options{})
	attachMust(f.t, err)
	f.t.Cleanup(func() { _ = store.Close() })
	owner := store.Owner("membership")
	attachMust(f.t, store.Update(func(tx *storage.Tx) error {
		tx.SetNow(f.clock.Now())
		tx.Change(storage.Change{By: "command", Name: "test.seed"})
		raw, found, err := owner.In(tx).Get(family, []any{id})
		var record map[string]any
		if err != nil || !found || json.Unmarshal(raw, &record) != nil {
			return fmt.Errorf("no %s record %s: %v", family, id, err)
		}
		change(record)
		if as != id {
			for _, meta := range []string{"schema_version", "revision", "generation", "created_at", "updated_at", "last_change"} {
				delete(record, meta)
			}
		}
		return owner.In(tx).PutRecord(family, []any{as}, record)
	}))
	app := wire(store, owner, f.clock, testOrigin, "example", nil, f.root, Config{settings: attachSettings(f.t, f.limit, nil)})
	f.store, f.h = store, (Config{Clock: f.clock}).newHandler(store, testOrigin, app)
}

// pendingJoin leaves a join of the fixture's agent waiting on the seat's
// conversation: for the operator's approval, or for a workspace.
func (f questionFixture) pendingJoin(conversation, state string) string {
	f.t.Helper()
	bearer := "example-pending-" + state
	if state == "awaiting_approval" {
		body, _ := f.publication(1)
		export := body["export"].(map[string]any)
		export["roles"].([]governance.PolicyRole)[0].NeedsApproval = true
		var plan struct {
			ProjectDigest string `json:"project_digest"`
		}
		f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
		body["approved_digest"] = plan.ProjectDigest
		f.ok(f.post("governance/publish", wiringOperator, "questions-approval", body), 200, nil)
	} else if first := f.join("example-first-mapping", "example-mapped-workspace"); first.State != "awaiting_acknowledgement" {
		f.t.Fatalf("the first workspace was not mapped: %s", first.State) // Only a second clone is asked about.
	}
	intent := f.join(bearer, "example-unmapped-"+state)
	if intent.State != state {
		f.t.Fatalf("the pending join is %s, want %s", intent.State, state)
	}
	f.edit("join_intents", intent.ID, intent.ID, func(record map[string]any) { record["conversation_ref"] = conversation })
	return intent.ID
}

type questionRead struct {
	Code string
	Data struct {
		Questions []struct {
			ID, Seat, Kind, Prompt, Since string
			Choices                       []questionChoiceRead
		}
	}
}

type questionChoiceRead struct {
	Number                          int
	Label, Command, Approver, Shell string
	RunsOn                          string  `json:"runs_on"`
	Prefix                          *string `json:"profile_prefix"`
	Navigation                      *bool
	Local                           *struct {
		Command, Shell string
		RunsOn         string `json:"runs_on"`
		Prefix         string `json:"profile_prefix"`
	}
}

// read reads the seat's questions through the CLI as the operator.
func (f questionFixture) read(seat string) questionRead {
	f.t.Helper()
	exit, stdout := f.run("seat", "questions", "--seat", seat)
	var reply questionRead
	if err := json.Unmarshal([]byte(stdout), &reply); err != nil || exit != 0 || reply.Code != "ok" {
		f.t.Fatalf("seat questions --seat %s exited %d: %s (%v)", seat, exit, stdout, err)
	}
	f.valid(stdout)
	return reply
}

// sessionRead reads the seat's questions over HTTP with a session's bearer.
func (f questionFixture) sessionRead(seat, bearer string) (int, questionRead) {
	f.t.Helper()
	w := respond(f.h, request(http.MethodGet, "/v1/seat/questions?seat="+seat, "", bearer))
	var reply questionRead
	attachMust(f.t, json.Unmarshal(w.Body.Bytes(), &reply))
	return w.Code, reply
}

func (f questionFixture) conversation(seat string) string {
	f.t.Helper()
	conversation, _ := f.seatStatus(seat)["conversation_ref"].(string)
	return conversation
}

// Risk guarded (FR-001 to FR-003, FR-006, S1, S2, D126; vector
// entry-questions): the operator is told the wrong thing a seat waits on, or
// a command that does not run where it says. A question changes between
// reads; a seat's session answers its own operator question; a remote reader
// is handed a local form of a machine-bound command; a late launch is given a
// guessed cause; or D121's next step for unknown history offers a resume.
// Each case runs the real service behind the real CLI.
func TestSeatQuestionsKindsAndAuthority(t *testing.T) {
	t.Run("approval", func(t *testing.T) {
		f := newQuestionFixture(t)
		launch, _ := f.seatedWorker("desk")
		id := f.pendingJoin(launch.Conversation, "awaiting_approval")
		// The same reference joined by another agent is not this seat's (F5).
		f.edit("join_intents", id, "j-00000000000000000000000099", func(record map[string]any) {
			record["id"], record["principal"].(map[string]any)["agent"] = "j-00000000000000000000000099", "a-00000000000000000000000099"
		})
		first := f.read("desk")
		questions := first.Data.Questions
		if len(questions) != 1 || questions[0].ID != id || questions[0].Kind != "approval" || questions[0].Seat != "desk" || len(questions[0].Choices) != 1 {
			t.Fatalf("questions = %+v, want the one approval %s", questions, id)
		}
		f.clock.step.Add(1)
		code, own := f.sessionRead("desk", "bearer-desk")
		_, again := f.sessionRead("desk", "bearer-desk")
		second := f.read("desk")
		for _, reply := range []questionRead{own, again, second} {
			if code != 200 || len(reply.Data.Questions) != 1 || reply.Data.Questions[0].ID != id || reply.Data.Questions[0].Since != questions[0].Since {
				t.Fatalf("a later read (HTTP %d) = %+v, want %s since %s", code, reply.Data.Questions, id, questions[0].Since)
			}
		}
		if count := f.seatStatus("desk")["questions"]; count != float64(1) {
			t.Fatalf("the operator's count = %v, want 1", count)
		}
		// The seat's session cannot carry out the operator's choice (S1, KL-3:
		// through the CLI it has no operator credential at all).
		approve := map[string]any{"action": "approve_intent", "project": wiringProject, "role": "worker", "intent": id}
		if w := f.post("project/configure", "bearer-desk", "session-approves", approve); w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), `"code":"forbidden"`) {
			t.Fatalf("the session's approval = HTTP %d %s", w.Code, w.Body)
		}
		// The operator runs the choice as printed for this machine.
		choice := questions[0].Choices[0]
		if choice.Approver != "operator" || choice.Local == nil || choice.Local.RunsOn != "example" {
			t.Fatalf("approval choice = %+v", choice)
		}
		command := strings.Fields(strings.TrimPrefix(choice.Local.Command, choice.Local.Prefix))
		if exit, stdout := f.run(command[1:]...); exit != 0 {
			t.Fatalf("%q exited %d: %s", choice.Local.Command, exit, stdout)
		}
		if after := f.read("desk"); len(after.Data.Questions) != 0 {
			t.Fatalf("after the approval: %+v", after.Data.Questions)
		}
	})

	t.Run("workspace", func(t *testing.T) {
		f := newQuestionFixture(t)
		launch, _ := f.seatedWorker("desk")
		id := f.pendingJoin(launch.Conversation, "choosing_workspace")
		questions := f.read("desk").Data.Questions
		if len(questions) != 1 || questions[0].ID != id || questions[0].Kind != "workspace" || len(questions[0].Choices) != 3 {
			t.Fatalf("questions = %+v, want the one workspace question %s", questions, id)
		}
		approvers := ""
		for i, choice := range questions[0].Choices {
			if choice.Number != i+1 || choice.Label == "" || !strings.HasPrefix(choice.Command, "agent-bus ") || choice.Navigation == nil || *choice.Navigation ||
				choice.RunsOn != "example-workstation" || choice.Shell != "posix" || choice.Prefix == nil {
				t.Errorf("choice %d = %+v", i, choice)
			}
			approvers += choice.Approver + " "
		}
		if approvers != "operator seat seat " || !strings.Contains(questions[0].Choices[0].Command, " --approve-workspace "+id) {
			t.Fatalf("choices = %+v", questions[0].Choices)
		}
	})

	t.Run("late", func(t *testing.T) {
		f := newQuestionFixture(t)
		f.ok(f.post("seat/configure", wiringOperator, "configure-desk", map[string]any{"seat": "desk", "project": wiringProject, "role": "worker",
			"machine": "example-workstation", "backend": "terminal", "provider": "claude_code", "workspace": "/example/desk"}), 200, nil)
		var started testSeatResult
		f.ok(f.post("seat/start", wiringOperator, "start-desk", map[string]any{"seat": "desk", "mode": "new", "launch_proof_sha256": wiringHash("proof")}), 200, &started)
		if early := f.read("desk"); len(early.Data.Questions) != 0 {
			t.Fatalf("before the join deadline: %+v", early.Data.Questions)
		}
		f.clock.step.Add(31)
		pins := fmt.Sprintf(" --seat desk --launch %s --epoch 0", started.Launch.ID)
		check := func(where string, evidence string) {
			t.Helper()
			questions := f.read("desk").Data.Questions
			if len(questions) != 1 || questions[0].ID != "desk:"+started.Launch.ID || questions[0].Kind != "late_launch" || len(questions[0].Choices) != 3 {
				t.Fatalf("%s: questions = %+v, want the one late launch", where, questions)
			}
			q, attach := questions[0], questions[0].Choices[0]
			if !strings.Contains(q.Prompt, "the cause is unknown") || strings.Contains(strings.ToLower(q.Prompt), "consent") || strings.HasSuffix(q.Prompt, "completed.") != (evidence != "") ||
				!strings.HasSuffix(q.Prompt, evidence) || attach.Command != "agent-bus seat attach --seat desk" || !*attach.Navigation ||
				q.Choices[1].Command != "agent-bus start"+pins || q.Choices[2].Command != "agent-bus session stop"+pins || *q.Choices[1].Navigation || *q.Choices[2].Navigation {
				t.Fatalf("%s: question = %+v", where, q)
			}
			for _, choice := range q.Choices {
				if choice.Local != nil || choice.RunsOn != "example-workstation" {
					t.Errorf("%s: machine-bound choice %q has a local form or another machine: %+v", where, choice.Command, choice)
				}
			}
		}
		// A journal on another machine says nothing about this launch.
		state, err := platform.ClientStateDir()
		attachMust(t, err)
		// The client only reads a journal from owner-only directories, which
		// os.MkdirAll does not make on Windows: create them as the CLI does.
		for _, dir := range []string{filepath.Dir(state), state, filepath.Join(state, "launches")} {
			if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
				attachMust(t, platform.CreateOwnerOnlyDir(dir))
			}
		}
		attachMust(t, platform.WriteAtomic(filepath.Join(state, "launches", started.Launch.ID+".journal"), mustJSON(t, map[string]any{
			"schema_version": 1, "launch_id": started.Launch.ID, "attempt": "exampleattempt", "hold_epoch": 0,
			"dispatch_end": map[string]string{"outcome": "completed", "observed_at": contract.FormatTime(time.Now().UTC())},
			"target":       map[string]string{"account": "", "switch_program": "", "endpoint": "example-endpoint"}}), 0600))
		check("remote", "")
		f.onMachine("example-workstation")
		check("on the seat's machine", " On this machine the launch journal records a tmux target: yes; dispatch: completed.")
	})

	t.Run("lost", func(t *testing.T) {
		f := newQuestionFixture(t)
		launch, _ := f.seatedWorker("desk")
		// An inconclusive stop leaves the seat uncertain with a live session: nothing is lost.
		f.edit("seats", "desk", "desk", func(record map[string]any) { record["state"] = "uncertain" })
		if live := f.read("desk"); len(live.Data.Questions) != 0 {
			t.Fatalf("a live bound session: %+v", live.Data.Questions)
		}
		f.clock.step.Add(int64((73 * time.Hour).Seconds())) // past the lease and the away hold
		questions := f.read("desk").Data.Questions
		pins := fmt.Sprintf(" --seat desk --launch %s --epoch 0", launch.ID)
		if len(questions) != 1 || questions[0].ID != "desk:"+launch.ID || questions[0].Kind != "session_lost" || len(questions[0].Choices) != 2 ||
			questions[0].Choices[0].Command != "agent-bus start"+pins || questions[0].Choices[1].Command != "agent-bus session stop"+pins {
			t.Fatalf("questions = %+v, want one session_lost pinned to%s", questions, pins)
		}
		f.clock.step.Add(1)
		if again := f.read("desk").Data.Questions; len(again) != 1 || again[0].Since != questions[0].Since {
			t.Fatalf("a later read = %+v, want since %s", again, questions[0].Since)
		}
	})

	t.Run("remote", func(t *testing.T) {
		f := newQuestionFixture(t)
		f.ok(f.post("seat/configure", wiringOperator, "profile-desk", map[string]any{"seat": "desk", "project": wiringProject, "role": "worker",
			"machine": "example-workstation", "backend": "terminal", "provider": "claude_code", "workspace": "/example/desk",
			"operator_profile": map[string]string{"config_home": "/team/config", "state_home": "/team/state"}}), 200, nil)
		launch, _ := f.seatedWorker("desk") // Its own configure leaves the profile as recorded.
		// A second seat waits on a machine-bound choice.
		f.ok(f.post("seat/configure", wiringOperator, "configure-late", map[string]any{"seat": "late", "project": wiringProject, "role": "worker",
			"machine": "example-workstation", "backend": "terminal", "provider": "claude_code", "workspace": "/example/late"}), 200, nil)
		f.ok(f.post("seat/start", wiringOperator, "start-late", map[string]any{"seat": "late", "mode": "new", "launch_proof_sha256": wiringHash("proof")}), 200, nil)
		id := f.pendingJoin(launch.Conversation, "awaiting_approval")
		f.clock.step.Add(31)

		const prefix = "XDG_CONFIG_HOME=/team/config XDG_STATE_HOME=/team/state"
		text := "agent-bus project configure --project " + wiringProject + " --approve-intent " + id + " --role worker"
		seatForm := func(where string) questionChoiceRead {
			t.Helper()
			questions := f.read("desk").Data.Questions
			if len(questions) != 1 || questions[0].ID != id || len(questions[0].Choices) != 1 {
				t.Fatalf("%s: questions = %+v", where, questions)
			}
			choice := questions[0].Choices[0]
			if choice.RunsOn != "example-workstation" || choice.Shell != "posix" || choice.Prefix == nil || *choice.Prefix != prefix || choice.Command != prefix+" "+text {
				t.Fatalf("%s: the seat-machine form = %+v", where, choice)
			}
			return choice
		}
		remote := seatForm("remote")
		own := cli.OperatorCommand(f.local.OperatorProfile(), text)
		localShell := "posix" // the reader's own shell; the seat's machine stays POSIX
		if runtime.GOOS == "windows" {
			localShell = "powershell"
		}
		if local := remote.Local; local == nil || local.RunsOn != "example" || local.Shell != localShell || local.Command != own ||
			local.Prefix == "" || local.Prefix == prefix || local.Prefix != strings.TrimSuffix(own, " "+text) {
			t.Fatalf("the remote reader's local form = %+v, want %q on example", remote.Local, own)
		}
		for _, choice := range f.read("late").Data.Questions[0].Choices {
			if choice.Local != nil || choice.RunsOn != "example-workstation" {
				t.Errorf("machine-bound choice %q has a local form: %+v", choice.Command, choice.Local)
			}
		}
		f.onMachine("example-workstation")
		if local := seatForm("on the seat's machine"); local.Local != nil {
			t.Fatalf("a read on the seat's machine added a local form: %+v", local.Local)
		}
	})

	t.Run("unknown-history", func(t *testing.T) {
		f := newQuestionFixture(t)
		_, session := f.seatedWorker("desk")
		// Only a store from before retirement causes holds this: a vacant seat
		// whose own session is retired with no recorded cause.
		f.edit("sessions", session, session, func(record map[string]any) { record["state"], record["retirement"] = "retired", nil })
		f.edit("seats", "desk", "desk", func(record map[string]any) {
			record["state"], record["reservation"], record["bound_session"] = "vacant", nil, nil
		})
		questions := f.read("desk").Data.Questions
		if len(questions) != 1 || questions[0].ID != "desk:"+session || questions[0].Kind != "session_lost" || len(questions[0].Choices) != 1 ||
			!strings.Contains(questions[0].Prompt, "the recorded conversation is replaced") || !strings.Contains(questions[0].Prompt, "the old one is not resumed") {
			t.Fatalf("questions = %+v, want one session_lost for the retired session %s", questions, session)
		}
		if choice := questions[0].Choices[0]; choice.Command != "agent-bus start --seat desk --new" || choice.Approver != "operator" || choice.Number != 1 ||
			*choice.Navigation || choice.RunsOn != "example-workstation" || choice.Local != nil {
			t.Fatalf("choice = %+v, want only the operator's new start on the seat's machine", choice)
		}
	})
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	raw, err := json.Marshal(value)
	attachMust(t, err)
	return raw
}

// Risk guarded (FR-004, FR-005, SC-003, S1): the list shows a count that the
// seat's own questions read does not bear out, drops or adds a retired seat,
// or a session reads every seat through the menu.
func TestSeatListCountsMatchQuestionReads(t *testing.T) {
	f := newQuestionFixture(t)
	launch, _ := f.seatedWorker("desk")
	f.pendingJoin(launch.Conversation, "choosing_workspace")
	for _, seat := range []string{"idle", "gone"} {
		f.ok(f.post("seat/configure", wiringOperator, "configure-"+seat, map[string]any{"seat": seat, "project": wiringProject, "role": "worker",
			"machine": "example-workstation", "backend": "terminal", "provider": "claude_code", "workspace": "/example/" + seat}), 200, nil)
	}
	f.ok(f.post("seat/configure", wiringOperator, "remove-gone", map[string]any{"seat": "gone", "project": wiringProject, "role": "worker",
		"machine": "example-workstation", "backend": "terminal", "provider": "claude_code", "remove": true}), 200, nil)
	type row struct {
		ID, Phase string
		Questions *int
		Reach     json.RawMessage
	}
	list := func(args ...string) []row {
		t.Helper()
		exit, stdout := f.run(append([]string{"seat", "list"}, args...)...)
		var reply struct {
			Code string
			Data struct{ Seats []row }
		}
		if err := json.Unmarshal([]byte(stdout), &reply); err != nil || exit != 0 || reply.Code != "ok" {
			t.Fatalf("seat list %v exited %d: %s (%v)", args, exit, stdout, err)
		}
		for _, seat := range reply.Data.Seats {
			if seat.Questions == nil || *seat.Questions != len(f.read(seat.ID).Data.Questions) || len(seat.Reach) == 0 {
				t.Errorf("row %s = %+v, want the count of its own questions read", seat.ID, seat)
			}
		}
		return reply.Data.Seats
	}
	if rows := list(); len(rows) != 2 || rows[0].ID != "desk" || *rows[0].Questions != 1 || rows[0].Phase != "launched" || rows[1].ID != "idle" || rows[1].Phase != "requested" {
		t.Fatalf("seat list = %+v, want desk with one question and idle", rows)
	}
	if rows := list("--all"); len(rows) != 3 || rows[1].ID != "gone" || rows[1].Phase != "retired" || string(rows[1].Reach) != "null" {
		t.Fatalf("seat list --all = %+v, want the retired seat too, with a null reach", rows)
	}
	for _, query := range []string{"menu=true", "menu=true&all=true"} {
		w := respond(f.h, request(http.MethodGet, "/v1/seat/status?"+query, "", "bearer-desk"))
		if w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), `"capability":"operator"`) {
			t.Fatalf("a session's menu read (%s) = HTTP %d %s", query, w.Code, w.Body)
		}
	}
}
