package governance

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestEffectiveExceptionsExpireWithoutPublication(t *testing.T) {
	base, peer := "c-"+strings.Repeat("1", 26), "c-"+strings.Repeat("2", 26)
	expires := sampleTime.Add(time.Minute)
	var policy policyExport
	if err := json.Unmarshal(fixtureExport(t), &policy); err != nil {
		t.Fatal(err)
	}
	policy.Version = 2
	policy.Exceptions = []policyException{
		{Name: "example-allow", Scope: "base:" + base, Rule: exceptionRuleData{Grant: "assign", Effect: "allow"}, ValidUntil: contract.FormatTime(expires)},
		{Name: "example-deny", Scope: "role:worker", Rule: exceptionRuleData{Grant: "send", Effect: "deny"}, ValidUntil: contract.FormatTime(expires.Add(time.Hour))},
		{Name: "example-project", Scope: "project", Rule: exceptionRuleData{Grant: "roster", Effect: "allow"}, ValidUntil: contract.FormatTime(expires.Add(time.Hour))},
	}
	raw := marshal(t, policy)
	compiled := compile(t, raw)
	store := tempStore(t, Families(), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}})
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": policy.Project}, contract.CodeOK, true)
	invoke(t, store, "governance.publish", service.publish, publicationRequest{Export: raw, ApprovedDigest: compiled.ProjectDigest}, contract.CodeOK, true)

	err := store.View(func(tx *storage.Tx) error {
		read := func(base string, at time.Time) core.PolicyView {
			t.Helper()
			view, exists, err := service.EffectivePolicy(tx, policy.Project, "worker", base, at)
			if err != nil || !exists {
				t.Fatalf("effective policy exists=%v, err=%v", exists, err)
			}
			return view
		}
		active := read(base, expires.Add(-time.Millisecond))
		unaffected := read(peer, sampleTime)
		if active.Digest == unaffected.Digest || !slices.Contains(active.Role.Grants, "assign") || slices.Contains(unaffected.Role.Grants, "assign") {
			t.Fatalf("base exception: active=%+v, peer=%+v", active, unaffected)
		}
		if slices.Contains(active.Role.Grants, "send") || !slices.Contains(active.Role.Grants, "roster") {
			t.Fatalf("role and project exceptions: grants=%v", active.Role.Grants)
		}
		for _, at := range []time.Time{expires, expires.Add(time.Millisecond)} {
			expired, other := read(base, at), read(peer, at)
			if expired.Digest != unaffected.Digest || other.Digest != unaffected.Digest ||
				!slices.Equal(expired.Role.Grants, unaffected.Role.Grants) {
				t.Fatalf("after expiry at %v: base=%+v, peer=%+v", at, expired, other)
			}
		}
		if revision, err := service.currentRevision(tx, policy.Project); err != nil || revision != 1 {
			t.Fatalf("published revision=%d, err=%v", revision, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
