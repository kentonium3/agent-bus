package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Risk guarded: a stale project acknowledgement cuts a seat off from its lead
// (spec.md US2 scenarios 1 and 2; quickstart rows 8 and 10; D97, D99). On the
// real server, after the instructions of both roles change and nobody
// re-acknowledges, the lead's ordinary message reaches the stale worker, whose
// read carries the acknowledgement_stale reminder, and a stale lead assigns to
// the stale worker, which begins and finishes the work.
func TestStaleProjectStandingKeepsLeadAndWorkerConnected(t *testing.T) {
	f := newHandoverFixture(t, platform.SystemClock{}, false)

	// Republish with changed instructions for both roles; neither re-acknowledges.
	policy, _ := f.publication(2)
	export := policy["export"].(map[string]any)
	roles := export["roles"].([]core.RoleEntry)
	roles[0].Grants = []string{"send", "wake", "work"}
	export["roles"] = append(roles, core.RoleEntry{Role: "lead", Limit: 1, Capacity: 1, Instructions: "Assign work, revised.", Grants: []string{"send", "assign"}})
	var plan struct {
		ProjectDigest string `json:"project_digest"`
	}
	f.ok(f.post("governance/plan", wiringOperator, "", map[string]any{"export": export}), 200, &plan)
	policy["approved_digest"] = plan.ProjectDigest
	f.ok(f.post("governance/publish", wiringOperator, "stale-both", policy), 200, nil)

	read := func(bearer string) (ids []string) {
		t.Helper()
		w := respond(f.h, request(http.MethodGet, "/v1/message/read", "", bearer))
		var envelope struct {
			Warnings []struct{ Code contract.Code }
			Data     struct {
				Items []struct{ Message struct{ ID, Kind string } }
			}
		}
		if w.Code != http.StatusOK || json.Unmarshal(w.Body.Bytes(), &envelope) != nil {
			t.Fatalf("message.read returned HTTP %d or an invalid envelope", w.Code)
		}
		if !slices.ContainsFunc(envelope.Warnings, func(w struct{ Code contract.Code }) bool { return w.Code == contract.WarnAcknowledgementStale }) {
			t.Fatal("stale read lacks acknowledgement_stale")
		}
		for _, item := range envelope.Data.Items {
			ids = append(ids, item.Message.ID)
		}
		return ids
	}
	read(hoLead) // the lead is stale too

	// Row 10: an ordinary project message to the stale worker is delivered and read.
	var sent struct{ Message struct{ ID string } }
	f.ok(f.post("message/send", hoLead, "stale-question", map[string]any{
		"kind": "question", "body": "Example question.", "project": wiringProject, "session": f.lead, "to": []string{f.worker},
	}), 201, &sent)
	if !slices.Contains(read(hoWorker), sent.Message.ID) {
		t.Fatal("the stale worker's inbox lacks the lead's question")
	}

	// Row 8: both stale, the assignment succeeds and the worker begins and finishes it.
	var work struct {
		Message  struct{ ID string }
		Delivery struct{ ID string }
	}
	f.ok(f.post("work/assign", hoLead, "stale-assign", map[string]any{
		"assignee": f.worker, "subject": "Example", "body": "Example work.", "allow_not_wake_ready": true,
	}), 201, &work)
	f.ok(f.post("work/begin", hoWorker, "stale-begin", map[string]any{"delivery": work.Delivery.ID}), 200, nil)
	f.ok(f.post("work/finish", hoWorker, "stale-finish", map[string]any{
		"request": work.Message.ID, "outcome": "completed", "body": "Done.",
	}), 201, nil)
}

// A stale session following the bus's commands must acknowledge only the
// instructions it just inspected, even if one scope changes again.
func TestStaleCommandsRestoreOnlyTheInspectedScope(t *testing.T) {
	f := newAttachAcceptance(t)
	const program, programScope = "example-program", "program:example-program"
	oldProject := f.publishRole(1, 4, false)
	shown := runEnrollAdvance(t, f, attachConversation)
	requireEnrollBoundary(t, shown, "acknowledgement")
	joined := runEnrollAdvance(t, f, attachConversation, "--digest", shown.Data.Instructions.Digest)
	requireEnrollBoundary(t, joined, "channel")
	type reply struct {
		Code      contract.Code
		Operation string
		Warnings  []cli.Warning
		Data      struct {
			Scope, Digest string
			Acknowledge   string `json:"acknowledge_command"`
		}
	}
	run := func(command, operation string, want contract.Code) reply {
		t.Helper()
		args := strings.Fields(command)
		if len(args) == 0 || args[0] != "agent-bus" {
			t.Fatal("missing agent-bus command")
		}
		var stdout bytes.Buffer
		exit := cli.Main(append(args[1:], "--json"), nil, &stdout, io.Discard)
		assertEnrollSecrets(t, f, stdout.String())
		var got reply
		if err := json.Unmarshal(stdout.Bytes(), &got); err != nil || got.Operation != operation || got.Code != want || exit != contract.ExitCode(want) {
			t.Fatalf("expected %s to return %s, got %s with exit %d", operation, want, got.Code, exit)
		}
		return got
	}
	configureProgram := func(revision string) string {
		t.Helper()
		var data struct{ Program struct{ Digest string } }
		f.ok(f.post("program/configure", wiringOperator, "program-"+revision, map[string]any{
			"program": program, "projects": []string{wiringProject}, "directives": []string{"Program revision " + revision},
		}), http.StatusOK, &data)
		return data.Program.Digest
	}
	oldProgram := configureProgram("one")
	run("agent-bus governance acknowledge --conversation "+attachConversation+" --scope "+programScope+" --digest "+oldProgram,
		"governance.acknowledge", contract.CodeOK)
	newProject := f.publishRole(2, 4, false)
	newProgram := configureProgram("two")

	checkStored := func(projectDigest, programDigest string) {
		t.Helper()
		attachMust(t, f.store.View(func(tx *storage.Tx) error {
			for scope, want := range map[string]string{"project": projectDigest, programScope: programDigest} {
				_, digest, exists, err := f.h.app.Membership.Standing(tx, *joined.Data.Session, scope)
				if err != nil || !exists || digest != want {
					t.Fatalf("wrong stored acknowledgement for %s", scope)
				}
			}
			return nil
		}))
	}
	inbox := run("agent-bus message read --conversation "+attachConversation, "message.read", contract.CodeOK)
	if len(inbox.Warnings) != 2 {
		t.Fatalf("got %d warnings, want one for the project and one for the program", len(inbox.Warnings))
	}
	inspect := func(index int, scope, digest string) string {
		t.Helper()
		warning := inbox.Warnings[index]
		if warning.Code != contract.WarnAcknowledgementStale {
			t.Fatalf("warning %d did not identify a stale acknowledgement", index)
		}
		data := run(warning.Command, "governance.inspect", contract.CodeOK).Data
		if data.Scope != scope || data.Digest != digest || !strings.Contains(data.Acknowledge, "--scope "+scope+" ") {
			t.Fatalf("warning %d did not inspect and offer acknowledgement for %s at its current digest", index, scope)
		}
		return data.Acknowledge
	}
	projectCommand := inspect(0, "project", newProject)
	checkStored(oldProject, oldProgram)
	programCommand := inspect(1, programScope, newProgram)
	checkStored(oldProject, oldProgram)

	newProgram = configureProgram("three")
	run(programCommand, "governance.acknowledge", contract.CodeStateConflict)
	checkStored(oldProject, oldProgram)
	programCommand = inspect(1, programScope, newProgram)
	checkStored(oldProject, oldProgram)
	run(programCommand, "governance.acknowledge", contract.CodeOK)
	checkStored(oldProject, newProgram)
	run(projectCommand, "governance.acknowledge", contract.CodeOK)
	checkStored(newProject, newProgram)
}
