package governance

import (
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestConfigureProgram(t *testing.T) {
	store := tempStore(t, Families(), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}})
	var operation op.Op
	for _, candidate := range service.Ops() {
		if candidate.Name == "program.configure" {
			operation = candidate
			break
		}
	}
	if operation.Method != http.MethodPost || operation.Bearers != op.Operator || operation.Policy(nil, op.Principal{}).Key != op.KeyFromHeader {
		t.Fatalf("program.configure is not a keyed operator POST")
	}

	const project = "example-project"
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": project}, contract.CodeOK, true)
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": "example-other"}, contract.CodeOK, true)
	export := fixtureExport(t)
	invoke(t, store, "governance.publish", service.publish, publicationRequest{
		Export: export, ApprovedDigest: compile(t, export).ProjectDigest,
	}, contract.CodeOK, true)
	body := map[string]any{
		"schema_version": 1, "program": "project", "projects": []string{"example-other", project},
		"directives": []string{"Example directive."},
	}
	var calls int
	service.SetAcknowledgements(fakeAcknowledgements(func(tx *storage.Tx, gotProject, scope string, digestFor func(session, role string) (string, error), at time.Time) ([]string, error) {
		calls++
		if (gotProject != project && gotProject != "example-other") || scope != "program:project" || at != sampleTime {
			t.Fatalf("unexpected staleness scope %q for %q at %v", scope, gotProject, at)
		}
		view, ok, err := service.Program(tx, "project")
		if err != nil || !ok || view.Revision != 2 {
			t.Fatalf("program=%+v, exists=%v, err=%v", view, ok, err)
		}
		for _, role := range []string{"lead", "reviewer", "worker", "unknown"} {
			want := ""
			if gotProject == project && role != "unknown" {
				want = view.Digest
			}
			if got, err := digestFor("", role); got != want || err != nil {
				t.Fatalf("staleness digest for %s = %q, %v, want %q", role, got, err, want)
			}
		}
		return nil, nil
	}))
	run := func(want contract.Code, writes bool) contract.Result {
		t.Helper()
		if _, refusal := contract.Decode(marshal(t, body), operation.Shape); refusal != nil {
			t.Fatal(refusal)
		}
		return invoke(t, store, operation.Name, operation.Handle, body, want, writes)
	}

	first := run(contract.CodeOK, true).Data.(map[string]any)["program"].(ProgramView)
	if first.Revision != 1 || first.Digest == "" || !reflect.DeepEqual(first.Projects, []string{"example-other", project}) {
		t.Fatalf("first program = %+v", first)
	}
	body["projects"] = []string{project, "example-other"}
	unchanged := run(contract.CodeUnchanged, false).Data.(map[string]any)["program"].(ProgramView)
	if !reflect.DeepEqual(unchanged, first) || calls != 0 {
		t.Fatalf("unchanged program = %+v, staleness calls = %d", unchanged, calls)
	}
	body["projects"] = []string{"example-missing"}
	run(contract.CodeNotFound, false)
	body["projects"] = []string{project, "example-other"}
	body["directives"] = []string{"Updated example directive."}
	changed := run(contract.CodeOK, true).Data.(map[string]any)["program"].(ProgramView)
	if changed.Revision != 2 || changed.Digest == first.Digest || calls != 2 {
		t.Fatalf("updated program = %+v, staleness calls = %d", changed, calls)
	}
}

type membershipPrograms struct{ service *Service }

func (p membershipPrograms) Program(tx *storage.Tx, id string) (membership.ProgramView, bool, error) {
	view, ok, err := p.service.Program(tx, id)
	return membership.ProgramView{ID: view.ID, Projects: view.Projects, Directives: view.Directives, Digest: view.Digest, Revision: int(view.Revision)}, ok, err
}

func TestReconfigureProgramStalesWorkerAcknowledgement(t *testing.T) {
	store := tempStore(t, slices.Concat(Families(), membership.Families()), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}})
	memberOwner := store.Owner("membership")
	members := membership.New(memberOwner, nil, membership.Deps{Programs: membershipPrograms{service}})
	service.SetAcknowledgements(members)
	export := fixtureExport(t)
	compiled := compile(t, export)
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": compiled.Project}, contract.CodeOK, true)
	invoke(t, store, "governance.publish", service.publish, publicationRequest{
		Export: export, ApprovedDigest: compiled.ProjectDigest,
	}, contract.CodeOK, true)
	const session = "s-00000000000000000000000001"
	const agent = "a-00000000000000000000000001"
	seedLiveMember(t, store, memberOwner, compiled.Project, "worker", session, agent)
	body := map[string]any{"program": "example-program", "projects": []string{compiled.Project}, "directives": []string{"First directive."}}
	first := invoke(t, store, "program.configure", service.configureProgram, body, contract.CodeOK, true).Data.(map[string]any)["program"].(ProgramView)
	const scope = "program:example-program"
	acknowledgeMember(t, store, members, session, scope, first.Digest)
	body["directives"] = []string{"Updated directive."}
	invoke(t, store, "program.configure", service.configureProgram, body, contract.CodeOK, true)
	if err := store.View(func(tx *storage.Tx) error {
		state, digest, ok, err := members.Standing(tx, session, scope)
		if err != nil || !ok || state != "stale" || digest != first.Digest {
			t.Fatalf("worker program acknowledgement = %q, %q, %t, %v", state, digest, ok, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func seedLiveMember(t *testing.T, store *storage.Store, owner *storage.Owned, project, role, session, agent string) {
	t.Helper()
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(sampleTime)
		tx.Change(storage.Change{By: "command", Name: "session.join"})
		return owner.In(tx).PutRecord("sessions", []any{session}, map[string]any{
			"id": session, "agent": agent, "project": project, "role": role, "conversation_ref": session,
			"state": "idle", "presence": "idle", "restriction": "none", "incarnation": 1,
			"lease_deadline": contract.FormatTime(sampleTime.Add(time.Minute)), "retire_deadline": nil, "seat": nil,
		})
	}); err != nil {
		t.Fatal(err)
	}
}

func acknowledgeMember(t *testing.T, store *storage.Store, members *membership.Service, session, scope, digest string) {
	t.Helper()
	for _, operation := range members.Ops() {
		if operation.Name != "governance.acknowledge" {
			continue
		}
		if err := store.Update(func(tx *storage.Tx) error {
			tx.SetNow(sampleTime)
			tx.Change(storage.Change{By: "command", Name: operation.Name})
			_, err := operation.Handle(&op.Call{Tx: tx, Now: sampleTime,
				Principal: op.Principal{Kind: op.Session, SessionID: session},
				Body:      marshal(t, map[string]any{"scope": scope, "digest": digest})})
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return
	}
	t.Fatal("governance.acknowledge is missing")
}
