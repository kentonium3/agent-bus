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

func TestEffectiveExceptionsAfterRestore(t *testing.T) {
	base := "c-" + strings.Repeat("1", 26)
	var policy policyExport
	if err := json.Unmarshal(fixtureExport(t), &policy); err != nil {
		t.Fatal(err)
	}
	policy.Version = 2
	until := contract.FormatTime(sampleTime.Add(time.Hour))
	policy.Exceptions = []policyException{
		{Name: "example-base", Scope: "base:" + base, Rule: exceptionRuleData{Grant: "assign", Effect: "allow"}, ValidUntil: until},
		{Name: "example-role", Scope: "role:worker", Rule: exceptionRuleData{Grant: "send", Effect: "deny"}, ValidUntil: until},
		{Name: "example-project", Scope: "project", Rule: exceptionRuleData{Grant: "roster", Effect: "allow"}, ValidUntil: until},
	}
	raw := marshal(t, policy)
	compiled := compile(t, raw)
	store := tempStore(t, Families(), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}})
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": policy.Project}, contract.CodeOK, true)
	publish := func(revision uint64) {
		invoke(t, store, "governance.publish", service.publish, publicationRequest{
			Export: raw, ApprovedDigest: compiled.ProjectDigest, ExpectedRevision: revision,
		}, contract.CodeOK, true)
	}
	check := func(baseApplies bool) string {
		t.Helper()
		var digest string
		err := store.View(func(tx *storage.Tx) error {
			view, exists, err := service.EffectivePolicy(tx, policy.Project, "worker", base, sampleTime)
			if err != nil || !exists {
				t.Fatalf("effective policy exists=%v, err=%v", exists, err)
			}
			grants := view.Role.Grants
			if slices.Contains(grants, "assign") != baseApplies || slices.Contains(grants, "send") || !slices.Contains(grants, "roster") {
				t.Fatalf("effective grants=%v, want base exception active=%v, send denied, roster allowed", grants, baseApplies)
			}
			digest = view.Digest
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return digest
	}
	publish(0)
	before := check(true)
	err := store.Update(func(tx *storage.Tx) error {
		record, _, exists, err := service.currentPolicy(tx, policy.Project)
		if err != nil || !exists {
			t.Fatalf("current policy exists=%v, err=%v", exists, err)
		}
		tx.SetNow(sampleTime)
		tx.Change(storage.Change{By: "command", Name: "example.restore"})
		return tx.SetLastRestoreGeneration(record.Generation)
	})
	if err != nil {
		t.Fatal(err)
	}
	if after := check(false); after == before {
		t.Fatal("restore left the effective digest unchanged")
	}
	publish(1)
	if republished := check(true); republished != before {
		t.Fatal("republication did not recover the original effective digest")
	}
}
