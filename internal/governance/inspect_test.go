package governance

import (
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type fakeSessions struct{}

const (
	readSessionID = "s-00000000000000000000000001"
	readPeerID    = "s-00000000000000000000000002"
)

func (fakeSessions) SessionScope(_ *storage.Tx, id string) (string, string, string, bool, error) {
	return "example-project", "worker", "c-00000000000000000000000001", id == readSessionID, nil
}

func (fakeSessions) Standing(_ *storage.Tx, project string) ([]SessionStanding, error) {
	if project != "example-project" {
		panic("unexpected project")
	}
	return []SessionStanding{{Session: readSessionID, Standing: "stale"}, {Session: readPeerID, Standing: "current"}}, nil
}

func TestInspectAndStatusAreReadOnly(t *testing.T) {
	store := tempStore(t, Families(), nil)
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
