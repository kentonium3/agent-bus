package governance

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

type fakeSessions struct{}

const (
	readSessionID = "s-00000000000000000000000001"
	readPeerID    = "s-00000000000000000000000002"
	readBaseID    = "c-00000000000000000000000001"
)

func (fakeSessions) SessionScope(_ *storage.Tx, id string) (string, string, string, string, bool, error) {
	return "example-project", "worker", readBaseID, "example-conversation", id == readSessionID, nil
}

func (fakeSessions) Standing(_ *storage.Tx, project string) ([]SessionStanding, error) {
	if project != "example-project" {
		panic("unexpected project")
	}
	return []SessionStanding{{Session: readSessionID, Standing: "stale"}, {Session: readPeerID, Standing: "current"}}, nil
}

func TestInspectAndStatusAreReadOnly(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}, Sessions: fakeSessions{}})
	raw := fixtureExport(t)
	compiled := compile(t, raw)
	project := compiled.Project
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": project}, contract.CodeOK, true)
	invoke(t, store, "governance.publish", service.publish, publicationRequest{Export: raw, ApprovedDigest: compiled.ProjectDigest}, contract.CodeOK, true)
	const session = readSessionID
	for _, tc := range []struct {
		name, query string
		principal   op.Principal
		wantScope   contract.Scope
		wantData    map[string]any
		wantRefusal contract.Code
	}{
		{"governance.inspect", "", op.Principal{Kind: op.Session, SessionID: session}, contract.Scope{Project: project, Session: session}, map[string]any{
			"project": project, "role": "worker", "scope": "project", "digest": compiled.RoleDigests[2].Digest,
			"directives": []string{compiled.Roles[2].Instructions}, "grants": compiled.Roles[2].Grants,
			"acknowledge_command": "agent-bus governance acknowledge --conversation example-conversation --scope project --digest " + compiled.RoleDigests[2].Digest,
		}, ""},
		{"governance.inspect", "project=" + project + "&role=worker", op.Principal{Kind: op.Operator}, contract.Scope{Project: project}, map[string]any{
			"project": project, "role": "worker", "scope": "project", "digest": compiled.RoleDigests[2].Digest,
			"directives": []string{compiled.Roles[2].Instructions}, "grants": compiled.Roles[2].Grants,
		}, ""},
		{"governance.status", "", op.Principal{Kind: op.Session, SessionID: session}, contract.Scope{Project: project}, map[string]any{
			"project": project, "revision": uint64(1), "project_digest": compiled.ProjectDigest,
			"sessions": []SessionStanding{{Session: session, Standing: "stale"}, {Session: readPeerID, Standing: "current"}},
		}, ""},
		{"governance.inspect", "role=lead", op.Principal{Kind: op.Session, SessionID: session}, contract.Scope{}, nil, contract.CodeNotMember},
		{"governance.status", "project=example-other", op.Principal{Kind: op.Session, SessionID: session}, contract.Scope{}, nil, contract.CodeNotMember},
	} {
		var operation op.Op
		for _, candidate := range service.Ops() {
			if candidate.Name == tc.name {
				operation = candidate
				break
			}
		}
		if operation.Method != http.MethodGet || operation.Bearers != op.Operator|op.Session ||
			operation.Policy(nil, tc.principal) != (op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewNever}) {
			t.Fatalf("%s is not an unkeyed operator/session read", tc.name)
		}
		query, refusal := contract.DecodeQuery(tc.query, operation.Shape)
		if refusal != nil {
			t.Fatal(refusal)
		}
		err := store.View(func(tx *storage.Tx) error {
			got, err := operation.Handle(&op.Call{Tx: tx, Now: sampleTime, Principal: tc.principal, Query: query})
			if tc.wantRefusal != "" {
				var refusal *contract.Refusal
				if !errors.As(err, &refusal) || refusal.Code != tc.wantRefusal {
					t.Fatalf("%s: got %v, want %s", tc.name, err, tc.wantRefusal)
				}
				return nil
			}
			if err != nil || got.Code != contract.CodeOK || !reflect.DeepEqual(got.Scope, &tc.wantScope) || !reflect.DeepEqual(got.Data, tc.wantData) {
				t.Fatalf("%s: got %+v, err=%v, want scope %+v and data %+v", tc.name, got, err, tc.wantScope, tc.wantData)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

type fakeBases struct{}

func (fakeBases) BaseExists(_ *storage.Tx, id string) (bool, error) {
	return id == readBaseID, nil
}

func TestInspectBase(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("governance"), nil, Deps{
		Source: SpecKittyExport{}, Sessions: fakeSessions{}, Bases: fakeBases{},
	})
	var policy policyExport
	if err := json.Unmarshal(fixtureExport(t), &policy); err != nil {
		t.Fatal(err)
	}
	policy.Version = 2
	policy.Exceptions = []policyException{{
		Name: "example-deny", Scope: "base:" + readBaseID,
		Rule:       exceptionRuleData{Grant: "send", Effect: "deny"},
		ValidUntil: contract.FormatTime(sampleTime.Add(time.Hour)),
	}}
	raw := marshal(t, policy)
	project := policy.Project
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": project}, contract.CodeOK, true)
	invoke(t, store, "governance.publish", service.publish, publicationRequest{
		Export: raw, ApprovedDigest: compile(t, raw).ProjectDigest,
	}, contract.CodeOK, true)
	program := invoke(t, store, "program.configure", service.configureProgram, map[string]any{
		"program": "example-program", "projects": []string{project}, "directives": []string{"Example program directive."},
	}, contract.CodeOK, true).Data.(map[string]any)["program"].(ProgramView)

	session := op.Principal{Kind: op.Session, SessionID: readSessionID}
	operator := op.Principal{Kind: op.Operator}
	operatorQuery := "project=" + project + "&role=worker&base="
	read := func(principal op.Principal, rawQuery string) (result contract.Result, err error) {
		query, refusal := contract.DecodeQuery(rawQuery, inspectShape)
		if refusal != nil {
			return result, refusal
		}
		err = store.View(func(tx *storage.Tx) error {
			var err error
			result, err = service.inspect(&op.Call{Tx: tx, Query: query, Principal: principal, Now: sampleTime})
			return err
		})
		return result, err
	}
	// D40: the selected operator view uses the same effective project policy as the session.
	sessionView, err := read(session, "")
	if err != nil {
		t.Fatal(err)
	}
	delete(sessionView.Data.(map[string]any), "acknowledge_command")
	t.Run("project_scope", func(t *testing.T) {
		got, err := read(operator, operatorQuery+readBaseID)
		if err != nil || got.Code != contract.CodeOK || !reflect.DeepEqual(got.Scope, &contract.Scope{Project: project}) ||
			!reflect.DeepEqual(got.Data, sessionView.Data) {
			t.Fatalf("operator inspect = %+v, %v, want session policy %+v", got, err, sessionView.Data)
		}
	})
	t.Run("program_scope", func(t *testing.T) {
		got, err := read(operator, operatorQuery+readBaseID+"&scope=program:example-program")
		want := map[string]any{
			"project": project, "role": "worker", "scope": "program:example-program", "digest": program.Digest,
			"directives": program.Directives, "grants": sessionView.Data.(map[string]any)["grants"],
		}
		if err != nil || got.Code != contract.CodeOK || !reflect.DeepEqual(got.Data, want) {
			t.Fatalf("operator inspect = %+v, %v, want %+v", got, err, want)
		}
	})
	for _, tc := range []struct {
		name, query string
		principal   op.Principal
		want        *contract.Refusal
	}{
		{"unknown", operatorQuery + "c-00000000000000000000000009", operator, contract.Refuse(contract.CodeNotFound)},
		{"malformed", operatorQuery + "invalid", operator, invalid("/base", "format")},
		{"empty", operatorQuery, operator, invalid("/base", "format")},
		{"session", "base=" + readBaseID, session, invalid("/base", "not_allowed")},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := read(tc.principal, tc.query)
			if !reflect.DeepEqual(err, tc.want) {
				t.Fatalf("inspect refusal = %#v, want %#v", err, tc.want)
			}
		})
	}
}
