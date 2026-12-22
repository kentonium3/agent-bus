package governance

import (
	"bytes"
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestConfigureProgram(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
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
	body := map[string]any{
		"schema_version": 1, "program": "project", "projects": []string{"example-other", project},
		"directives": []string{"Example directive."},
	}
	run := func(want contract.Code, writes bool) contract.Result {
		t.Helper()
		if _, refusal := contract.Decode(marshal(t, body), operation.Shape); refusal != nil {
			t.Fatal(refusal)
		}
		return invoke(t, store, operation.Name, operation.Handle, body, want, writes)
	}

	first := run(contract.CodeOK, true).Data.(map[string]any)["program"].(ProgramView)
	// Risk: a program digest equals one from before D112, so an acknowledgement
	// that was stale then is current now. The input carries a format tag that
	// no earlier input had; legacyDigest is this same program hashed before it.
	const legacyDigest = "8ccc2d028df0d1a17f1dabad0081bc4aca195d90fa4a107a6d681c11af5fb7be"
	const tagged = `{"directives":["Example directive."],"format":2,"program":"project","projects":["example-other","example-project"]}`
	if first.Revision != 1 || first.Digest == legacyDigest || first.Digest != sha(tagged) || !reflect.DeepEqual(first.Projects, []string{"example-other", project}) {
		t.Fatalf("first program = %+v", first)
	}
	if untagged := strings.Replace(tagged, `"format":2,`, "", 1); sha(untagged) != legacyDigest {
		t.Fatalf("the untagged input hashes to %s, not the digest from before the cutover", sha(untagged))
	}
	body["projects"] = []string{project, "example-other"}
	unchanged := run(contract.CodeUnchanged, false).Data.(map[string]any)["program"].(ProgramView)
	if !reflect.DeepEqual(unchanged, first) {
		t.Fatalf("unchanged program = %+v", unchanged)
	}
	body["projects"] = []string{"example-missing"}
	run(contract.CodeNotFound, false)
	body["projects"] = []string{project, "example-other"}
	body["directives"] = []string{"Updated example directive."}
	changed := run(contract.CodeOK, true).Data.(map[string]any)["program"].(ProgramView)
	if changed.Revision != 2 || changed.Digest == first.Digest {
		t.Fatalf("updated program = %+v", changed)
	}

	// Reordering a filter must never invalidate acknowledgements.
	body["role_filter"] = []RoleFilterEntry{{Project: project, Roles: []string{"worker", "lead"}}, {Project: "example-other", Roles: []string{"lead"}}}
	filtered := run(contract.CodeOK, true).Data.(map[string]any)["program"].(ProgramView)
	canonical := []RoleFilterEntry{{Project: "example-other", Roles: []string{"lead"}}, {Project: project, Roles: []string{"lead", "worker"}}}
	if filtered.Digest == changed.Digest || !reflect.DeepEqual(filtered.RoleFilter, canonical) {
		t.Fatalf("filtered program = %+v", filtered)
	}
	body["role_filter"] = canonical
	if got := run(contract.CodeUnchanged, false).Data.(map[string]any)["program"].(ProgramView); !reflect.DeepEqual(got, filtered) {
		t.Fatalf("reordered program = %+v", got)
	}
	body["role_filter"] = []RoleFilterEntry{}
	if got := run(contract.CodeOK, true).Data.(map[string]any)["program"].(ProgramView); got.Digest != changed.Digest || got.RoleFilter != nil {
		t.Fatalf("program with filter cleared = %+v", got)
	}
}

type membershipPrograms struct{ service *Service }

func (p membershipPrograms) Program(tx *storage.Tx, id string) (membership.ProgramView, bool, error) {
	view, ok, err := p.service.Program(tx, id)
	return membership.ProgramView{ID: view.ID, Projects: view.Projects, Directives: view.Directives, Digest: view.Digest, Revision: int(view.Revision)}, ok, err
}

func TestReconfigureProgramDerivesStandingWithoutWritingAcknowledgements(t *testing.T) {
	store := storagetest.TempStore(t, slices.Concat(Families(), membership.Families()), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}})
	memberOwner := store.Owner("membership")
	members := membership.New(memberOwner, nil, membership.Deps{Programs: membershipPrograms{service}})
	service.SetAcknowledgements(members)
	export := fixtureExport(t)
	compiled := compile(t, export)
	const otherProject = "example-other"
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": compiled.Project}, contract.CodeOK, true)
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": otherProject}, contract.CodeOK, true)
	invoke(t, store, "governance.publish", service.publish, publicationRequest{
		Export: export, ApprovedDigest: compiled.ProjectDigest,
	}, contract.CodeOK, true)
	const session = "s-00000000000000000000000001"
	const agent = "a-00000000000000000000000001"
	seedLiveMember(t, store, memberOwner, compiled.Project, "worker", session, agent)
	projects := []string{compiled.Project, otherProject}
	body := map[string]any{"program": "example-program", "projects": projects, "directives": []string{"First directive."}}
	first := invoke(t, store, "program.configure", service.configureProgram, body, contract.CodeOK, true).Data.(map[string]any)["program"].(ProgramView)
	const scope = "program:example-program"
	acknowledgeMember(t, store, members, session, scope, first.Digest)
	readAck := func() []byte {
		t.Helper()
		var record []byte
		if err := store.View(func(tx *storage.Tx) error {
			raw, found, err := memberOwner.In(tx).Get("acknowledgements", []any{session, scope})
			if err == nil && !found {
				t.Fatal("missing program acknowledgement")
			}
			record = raw
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return record
	}
	before := readAck()
	var calls int
	service.SetAcknowledgements(fakeAcknowledgements(func(tx *storage.Tx, project, scope string, digestFor func(session, role string) (string, error), at time.Time) ([]string, error) {
		calls++
		return members.MarkStale(tx, project, scope, digestFor, at)
	}))
	body["projects"] = []string{otherProject}
	invoke(t, store, "program.configure", service.configureProgram, body, contract.CodeOK, true)
	body["projects"] = projects
	body["directives"] = []string{"Updated directive."}
	updated := invoke(t, store, "program.configure", service.configureProgram, body, contract.CodeOK, true).Data.(map[string]any)["program"].(ProgramView)
	if calls != 0 {
		t.Errorf("program reconfiguration made %d MarkStale calls, want 0", calls)
	}
	if after := readAck(); !bytes.Equal(before, after) {
		t.Errorf("program acknowledgement changed from %s to %s", before, after)
	}
	var status op.Op
	for _, candidate := range members.Ops() {
		if candidate.Name == "program.status" {
			status = candidate
			break
		}
	}
	if status.Handle == nil {
		t.Fatal("program.status is missing")
	}
	if err := store.View(func(tx *storage.Tx) error {
		result, err := status.Handle(&op.Call{Tx: tx, Principal: op.Principal{Kind: op.Operator}, Query: map[string]string{"program": updated.ID}})
		if err != nil {
			return err
		}
		var response struct {
			Program  ProgramView
			Sessions []struct{ Session, Standing string }
		}
		raw := marshal(t, result.Data)
		if err := json.Unmarshal(raw, &response); err != nil {
			return err
		}
		if updated.Digest == first.Digest || response.Program.Digest != updated.Digest || len(response.Sessions) != 1 ||
			response.Sessions[0].Session != session || response.Sessions[0].Standing != "stale" {
			t.Fatalf("unexpected program status: %s", raw)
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
			"lease_deadline": contract.FormatTime(sampleTime.Add(time.Minute)), "away_since": nil, "away_episode": 0, "retirement": nil, "returned_at": nil, "retire_deadline": nil, "seat": nil,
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
