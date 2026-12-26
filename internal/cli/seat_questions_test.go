package cli

import (
	"context"
	"encoding/json"
	"maps"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// Risk guarded (S4; review F1; lead ruling Q5 condition 1): the choice to
// replace a seat's unknown history reaches the start decision for a seat the
// operator did not name, or from something the operator did not type. Only
// "start --seat S --new" sets the private option, to S. A seat picked from
// the menu never has it, and no argv can spell it. WP04 consumes the option.
func TestTypedSeatNewCapture(t *testing.T) {
	seat := listSeat("desk", "vacant", "requested", "terminal", "retired", listCommand("agent-bus start --seat desk"), 1)
	seat["machine"] = "example"
	bus := newListBus(t, seat)
	detachedChild(t)
	var given, left map[string]string
	typed := seatWrite
	seatWrite = func(c *Client, ctx context.Context, w writeCommand) (Reply, error) {
		given = maps.Clone(w.Options)
		reply, err := typed(c, ctx, w)
		left = w.Options
		return reply, err
	}
	t.Cleanup(func() { seatWrite = typed })
	run := func(args ...string) (int, string) {
		given, left = nil, nil
		return bus.run(append([]string{"start"}, args...)...)
	}

	run("--seat", "desk", "--new", "--json")
	if got, set := given[explicitNewOption]; !set || got != "desk" {
		t.Fatalf("a typed --seat desk --new gave the start %v, want the private option naming desk", given)
	}
	for _, args := range [][]string{{"--seat", "desk"}, {"--seat", "desk", "--resume"}, {"--seat=", "--new"}} {
		run(append(args, "--json")...)
		if _, set := given[explicitNewOption]; set || given == nil {
			t.Fatalf("start %v gave the start %v, want no private option", args, given)
		}
	}
	// The menu picks desk after the dispatch: the seat was never typed.
	bus.writes = 0
	exit, stdout := run("--project", "project", "--role", "worker", "--new", "--json")
	_, before := given[explicitNewOption]
	_, after := left[explicitNewOption]
	if before || after || left["seat"] != "desk" || exit != contract.ExitCode(contract.CodeStateConflict) || bus.writes != 0 {
		t.Fatalf("a menu-selected --new was given %v and left %v, exit %d with %d writes: %s", given, left, exit, bus.writes, stdout)
	}
	// The private key is not an option, with or without a value.
	for _, args := range [][]string{{"--seat", "desk", "--new", "--" + explicitNewOption}, {"--" + explicitNewOption, "desk"}, {"--" + explicitNewOption + "=desk"}} {
		exit, stdout := run(append(args, "--json")...)
		if exit != contract.ExitCode(contract.CodeUsageInvalid) || !strings.Contains(stdout, `"code":"usage_invalid"`) || given != nil {
			t.Fatalf("start %v exited %d and reached the start with %v: %s", args, exit, given, stdout)
		}
	}
}

// questionChoiceFor is a choice as seat.questions serves it for a seat on node
// whose operator profile is /team.
func questionChoiceFor(number int, label, approver, command string) map[string]any {
	choice := listCommand(command)
	if approver == "operator" {
		choice["profile_prefix"] = "XDG_CONFIG_HOME=/team/config XDG_STATE_HOME=/team/state"
		choice["command"] = "XDG_CONFIG_HOME=/team/config XDG_STATE_HOME=/team/state " + command
	}
	choice["number"], choice["label"], choice["approver"], choice["navigation"] = number, label, approver, strings.Contains(command, " seat attach ")
	return choice
}

func servedQuestion(id, seat, kind, prompt string, choices ...any) map[string]any {
	return map[string]any{"id": id, "seat": seat, "kind": kind, "prompt": prompt, "since": "2026-01-01T00:00:00.000Z", "choices": choices}
}

type readQuestions struct {
	Data struct {
		Questions []struct {
			ID, Prompt string
			Choices    []struct {
				Command string
				RunsOn  string `json:"runs_on"`
				Local   *struct {
					RunsOn  string `json:"runs_on"`
					Shell   string
					Prefix  string `json:"profile_prefix"`
					Command string
				}
			}
		}
	}
}

// Risk guarded (FR-003, D126 QD-6 to QD-8; review F4): a remote reader is
// handed a local form of a command that only works on the seat's machine, and
// replaces a conversation it cannot then start; the plain output loses a
// choice's number, approver, command or machine; or a late launch is
// described from a guess instead of this machine's launch journal.
func TestSeatQuestionsLocalFormsAndPlainOutput(t *testing.T) {
	const approve, mapClone = "agent-bus project configure --project project --approve-intent j-1 --role worker", "agent-bus project configure --project project --approve-workspace j-2"
	pins := " --seat desk --launch " + seatBusLaunch + " --epoch 2"
	latePrompt := "The seat's launch did not join before its deadline; the cause is unknown."
	bus := newListBus(t)
	bus.pending["desk"] = []map[string]any{
		servedQuestion("j-1", "desk", "approval", "A join for this seat is waiting for the operator's approval.", questionChoiceFor(1, "Approve the join", "operator", approve)),
		servedQuestion("j-2", "desk", "workspace", "A join for this seat is waiting for a workspace.", questionChoiceFor(1, "Map this clone", "operator", mapClone),
			questionChoiceFor(3, "Cancel", "seat", "agent-bus session cancel --intent j-2")),
		servedQuestion("desk:"+seatBusLaunch, "desk", "late_launch", latePrompt, questionChoiceFor(1, "Open the seat's terminal", "operator", "agent-bus seat attach --seat desk"),
			questionChoiceFor(2, "Restart the seat", "operator", "agent-bus start"+pins), questionChoiceFor(3, "Stop the seat's session", "operator", "agent-bus session stop"+pins)),
	}
	journal := func(target, end any) {
		t.Helper()
		record := map[string]any{"schema_version": 1, "launch_id": seatBusLaunch, "attempt": "exampleattempt", "hold_epoch": 2, "dispatch_end": end}
		if target != nil {
			record["target"] = target
		}
		path, err := bus.local.stateFile("launches", seatBusLaunch, ".journal", true)
		if err == nil {
			err = platform.WriteAtomic(path, jsonValue(record), 0600)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	terminal := map[string]string{"account": "", "switch_program": "", "endpoint": "example-endpoint"}
	completed := map[string]string{"outcome": "completed", "observed_at": contract.FormatTime(time.Now().UTC())}
	journal(terminal, completed) // This machine's journal says nothing about a seat on node.

	exit, stdout := bus.run("seat", "questions", "--seat", "desk", "--json")
	pkg, findings := load.Load("../../docs/design/slice-4-contracts")
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	schema, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:cli.seat.questions.response:1")
	if err != nil {
		t.Fatal(err)
	}
	var envelope any
	var read readQuestions
	if err := json.Unmarshal([]byte(stdout), &envelope); err != nil || json.Unmarshal([]byte(stdout), &read) != nil || exit != 0 {
		t.Fatalf("seat questions exited %d: %s (%v)", exit, stdout, err)
	}
	if err := schema.Validate(envelope); err != nil {
		t.Fatalf("seat questions reply: %v\n%s", err, stdout)
	}
	questions := read.Data.Questions
	if len(questions) != 3 || questions[2].Prompt != latePrompt {
		t.Fatalf("remote read = %s", stdout)
	}
	localApprove, localMap := OperatorCommand(bus.local.OperatorProfile(), approve), OperatorCommand(bus.local.OperatorProfile(), mapClone)
	prefix := strings.TrimSuffix(localApprove, " "+approve)
	localShell := "posix" // the reader's own shell; the seat's machine stays POSIX
	if runtime.GOOS == "windows" {
		localShell = "powershell"
	}
	for _, portable := range []struct {
		question int
		command  string
	}{{0, localApprove}, {1, localMap}} {
		choice := questions[portable.question].Choices[0]
		if choice.Local == nil || choice.Local.RunsOn != "example" || choice.Local.Shell != localShell || choice.Local.Prefix != prefix || prefix == "" ||
			choice.Local.Command != portable.command || choice.RunsOn != "node" || !strings.HasPrefix(choice.Command, "XDG_CONFIG_HOME=/team/config ") {
			t.Errorf("portable choice = %+v (local %+v), want a local form for example with prefix %q", choice, choice.Local, prefix)
		}
	}
	// A seat's own choice and every machine-bound one keep only the seat-machine form.
	for _, choice := range append(questions[1].Choices[1:], questions[2].Choices...) {
		if choice.Local != nil || choice.RunsOn != "node" {
			t.Errorf("choice %q has a local form %+v", choice.Command, choice.Local)
		}
	}

	exit, plain := bus.run("seat", "questions", "--seat", "desk")
	team := "XDG_CONFIG_HOME=/team/config XDG_STATE_HOME=/team/state "
	want := strings.Join([]string{
		"j-1 (approval): A join for this seat is waiting for the operator's approval.",
		"1. Approve the join", team + approve, operatorRunsLine, "Runs on node", localApprove, "Runs on example",
		"j-2 (workspace): A join for this seat is waiting for a workspace.",
		"1. Map this clone", team + mapClone, operatorRunsLine, "Runs on node", localMap, "Runs on example",
		"3. Cancel", "agent-bus session cancel --intent j-2",
		"desk:" + seatBusLaunch + " (late_launch): " + latePrompt,
		"1. Open the seat's terminal", team + "agent-bus seat attach --seat desk", operatorRunsLine, "Runs on node",
		"2. Restart the seat", team + "agent-bus start" + pins, operatorRunsLine, "Runs on node",
		"3. Stop the seat's session", team + "agent-bus session stop" + pins, operatorRunsLine, "Runs on node", "",
	}, "\n")
	if exit != 0 || plain != want {
		t.Fatalf("plain questions exited %d:\n%s\nwant:\n%s", exit, plain, want)
	}
	if exit, plain := bus.run("seat", "questions", "--seat", "idle"); exit != 0 || plain != "No questions are pending.\n" {
		t.Fatalf("no questions exited %d: %q", exit, plain)
	}

	// On the seat's own machine nothing is local, and the late launch gains
	// what this machine's journal records: never a probe, never a guess.
	late := servedQuestion("here:"+seatBusLaunch, "here", "late_launch", latePrompt, questionChoiceFor(2, "Restart the seat", "operator", "agent-bus start --seat here"))
	late["choices"].([]any)[0].(map[string]any)["runs_on"] = "example"
	approval := servedQuestion("j-3", "here", "approval", "A join for this seat is waiting for the operator's approval.", questionChoiceFor(1, "Approve the join", "operator", approve))
	approval["choices"].([]any)[0].(map[string]any)["runs_on"] = "example"
	bus.pending["here"] = []map[string]any{approval, late}
	for _, row := range []struct {
		name        string
		target, end any
		want        string
	}{
		{"a terminal target and a completed dispatch", terminal, completed, latePrompt + " On this machine the launch journal records a tmux target: yes; dispatch: completed."},
		{"an outstanding dispatch", nil, nil, latePrompt + " On this machine the launch journal records a tmux target: no; dispatch: none."},
		{"an attended target and an abandoned dispatch", map[string]string{"backend": "attended"}, map[string]string{"outcome": "abandoned", "observed_at": completed["observed_at"]},
			latePrompt + " On this machine the launch journal records a tmux target: no; dispatch: abandoned."},
		{"an unreadable journal", "not a target", nil, latePrompt},
	} {
		journal(row.target, row.end)
		_, stdout := bus.run("seat", "questions", "--seat", "here", "--json")
		var read readQuestions
		if err := json.Unmarshal([]byte(stdout), &read); err != nil || len(read.Data.Questions) != 2 || read.Data.Questions[1].Prompt != row.want ||
			read.Data.Questions[0].Choices[0].Local != nil || strings.Contains(strings.ToLower(stdout), "consent") {
			t.Errorf("%s: %s, want the prompt %q and no local form", row.name, stdout, row.want)
		}
	}
	if bus.writes != 0 {
		t.Fatalf("reading questions sent %d requests that are not reads (S2)", bus.writes)
	}
}

// Risk (FR-009, D134, agent-bus#430 items 1 and 2): the seat questions text
// shows an internal approver tag, numbers an entry that has no command, or
// loses who runs an operator's command when the tag goes.
func TestQuestionsTextStatusLines(t *testing.T) {
	envelope := `{"data":{"questions":[{"id":"example-q","seat":"example-seat","kind":"approval","prompt":"Example prompt.","choices":[
		{"number":1,"label":"Approve the join","approver":"operator","command":"agent-bus project configure --project example-p","runs_on":"example-node"},
		{"number":2,"label":"Wait for approval","approver":"agent","command":""},
		{"number":3,"label":"Cancel","approver":"seat","command":"agent-bus session cancel --intent example-i","runs_on":"example-node"}]}]}}`
	want := strings.Join([]string{"example-q (approval): Example prompt.",
		"1. Approve the join", "agent-bus project configure --project example-p", operatorRunsLine, "Runs on example-node",
		"Wait for approval",
		"3. Cancel", "agent-bus session cancel --intent example-i", ""}, "\n")
	if got := questionsText([]byte(envelope)); got != want {
		t.Fatalf("seat questions text:\n%s\nwant:\n%s", got, want)
	}
}
