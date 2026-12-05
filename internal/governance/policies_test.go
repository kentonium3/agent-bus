package governance

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestPolicyReads(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}})
	var policy policyExport
	if err := json.Unmarshal(fixtureExport(t), &policy); err != nil {
		t.Fatal(err)
	}
	projects := []string{"example-second", "example-first"}
	var want []core.ProjectRole
	for _, project := range projects {
		policy.Project = project
		raw := marshal(t, policy)
		compiled := compile(t, raw)
		invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": project}, contract.CodeOK, true)
		if err := store.View(func(tx *storage.Tx) error {
			if exists, err := service.Project(tx, project); err != nil || !exists {
				t.Fatalf("created project exists = %v, %v", exists, err)
			}
			if exists, err := service.Project(tx, "example-unknown"); err != nil || exists {
				t.Fatalf("unknown project exists = %v, %v", exists, err)
			}
			if _, exists, err := service.Expiry(tx, project); err != nil || exists {
				t.Fatalf("unpublished expiry exists = %v, %v", exists, err)
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		invoke(t, store, "governance.publish", service.publish, map[string]any{"export": raw, "approved_digest": compiled.ProjectDigest, "expected_revision": 0}, contract.CodeOK, true)
		if err := store.View(func(tx *storage.Tx) error {
			if got, exists, err := service.Expiry(tx, project); err != nil || !exists || got != policy.Expiry {
				t.Fatalf("expiry = %+v, %v, %v", got, exists, err)
			}
			if got, exists, err := service.Current(tx, project); err != nil || !exists || got.Digest != compiled.ProjectDigest || got.RoleDigests["lead"] != compiled.RoleDigests[0].Digest {
				t.Fatalf("policy = %+v, %v, %v", got, exists, err)
			}
			if got, exists, err := service.Role(tx, project, "worker"); err != nil || !exists || !reflect.DeepEqual(got, compiled.Roles[2]) {
				t.Fatalf("role = %+v, %v, %v", got, exists, err)
			}
			if _, exists, err := service.Role(tx, project, "example-unknown"); err != nil || exists {
				t.Fatalf("unknown role exists = %v, %v", exists, err)
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		var roles []core.ProjectRole
		for _, role := range compiled.Roles {
			roles = append(roles, core.ProjectRole{Project: project, Role: role.Role, Limit: role.Limit, NeedsApproval: role.NeedsApproval})
		}
		want = append(roles, want...)
	}
	if err := store.View(func(tx *storage.Tx) error {
		got, err := service.Roles(tx)
		if err == nil && !reflect.DeepEqual(got, want) {
			t.Errorf("roles = %+v, want %+v", got, want)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}
