package governance

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestEffectiveExceptionsConflictFree(t *testing.T) {
	var policy policyExport
	if err := json.Unmarshal(fixtureExport(t), &policy); err != nil {
		t.Fatal(err)
	}
	policy.Version = 3
	until := contract.FormatTime(sampleTime.Add(time.Hour))
	policy.Exceptions = []policyException{
		{Name: "example-deny-roster", Scope: "project", Rule: exceptionRuleData{Grant: "roster", Effect: "deny"}, ValidUntil: until},
		{Name: "example-allow-observe", Scope: "project", Rule: exceptionRuleData{Grant: "observe", Effect: "allow"}, ValidUntil: until},
		{Name: "example-deny-respond", Scope: "project", Rule: exceptionRuleData{Grant: "respond", Effect: "deny"}, ValidUntil: until},
		{Name: "example-allow-send", Scope: "project", Rule: exceptionRuleData{Grant: "send", Effect: "allow"}, ValidUntil: until},
		{Name: "example-repeat-observe", Scope: "project", Rule: exceptionRuleData{Grant: "observe", Effect: "allow"}, ValidUntil: until},
	}
	role := PolicyRole{Role: "worker", Grants: []string{"respond", "work"}}
	view, err := effective(policy, role, "example-base", sampleTime, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"work", "observe", "send"}; !slices.Equal(view.Role.Grants, want) {
		t.Errorf("grants = %v, want %v", view.Role.Grants, want)
	}
	// The digest covers the live exceptions in export order and the role with
	// its effective grants, in the version 2 form.
	exceptions, err := contract.Canonical(policy.Exceptions)
	if err != nil {
		t.Fatal(err)
	}
	wantPolicy := `{"exceptions":` + string(exceptions) + `,"project":"example-project",` +
		`"role":{"grants":["work","observe","send"],"instructions":"","needs_approval":false,"role":"worker"},"schema_version":2}`
	if want := sha(wantPolicy); view.Digest != want {
		t.Errorf("digest = %q, want %q", view.Digest, want)
	}
}

func TestEffectiveExceptionsDenyPrecedence(t *testing.T) {
	const base = "example-base"
	for _, tc := range []struct {
		name, denyScope, allowScope string
		holdsSend, expired          bool
		restoreGeneration           uint64
		wantSend                    bool
	}{
		{name: "base_and_project", denyScope: "base:" + base, allowScope: "project"},
		{name: "project_and_role", denyScope: "project", allowScope: "role:worker"},
		{name: "same_scope", denyScope: "project", allowScope: "project"},
		{name: "already_granted", denyScope: "project", allowScope: "project", holdsSend: true},
		{name: "expired_deny", denyScope: "project", allowScope: "project", expired: true, wantSend: true},
		{name: "different_base", denyScope: "base:example-other", allowScope: "project", wantSend: true},
		{name: "after_restore", denyScope: "base:" + base, allowScope: "project", restoreGeneration: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			role := PolicyRole{Role: "worker", Grants: []string{"work", "respond"}}
			if tc.holdsSend {
				role.Grants = append(role.Grants, "send")
			}
			wantGrants := []string{"respond", "work"}
			if tc.wantSend {
				wantGrants = []string{"respond", "send", "work"}
			}
			liveUntil := contract.FormatTime(sampleTime.Add(time.Hour))
			denyUntil := liveUntil
			if tc.expired {
				denyUntil = contract.FormatTime(sampleTime)
			}
			deny := policyException{Name: "example-deny", Scope: tc.denyScope, Rule: exceptionRuleData{Grant: "send", Effect: "deny"}, ValidUntil: denyUntil}
			allow := policyException{Name: "example-allow", Scope: tc.allowScope, Rule: exceptionRuleData{Grant: "send", Effect: "allow"}, ValidUntil: liveUntil}
			var denyFirst, allowFirst []string
			for _, order := range []struct {
				name       string
				exceptions []policyException
				grants     *[]string
			}{
				{name: "deny_first", exceptions: []policyException{deny, allow}, grants: &denyFirst},
				{name: "allow_first", exceptions: []policyException{allow, deny}, grants: &allowFirst},
			} {
				t.Run(order.name, func(t *testing.T) {
					policy := policyExport{Version: 2, Project: "example-project", Exceptions: order.exceptions}
					view, err := effective(policy, role, base, sampleTime, 1, tc.restoreGeneration)
					if err != nil {
						t.Fatal(err)
					}
					slices.Sort(view.Role.Grants)
					*order.grants = view.Role.Grants
					if !slices.Equal(view.Role.Grants, wantGrants) {
						t.Errorf("grants = %v, want %v", view.Role.Grants, wantGrants)
					}
				})
			}
			if !slices.Equal(denyFirst, allowFirst) {
				t.Errorf("grant membership differs by export order: deny first = %v, allow first = %v", denyFirst, allowFirst)
			}
		})
	}
}

func TestEffectiveExceptionsExpireWithoutPublication(t *testing.T) {
	base, peer := "c-"+strings.Repeat("1", 26), "c-"+strings.Repeat("2", 26)
	expires := sampleTime.Add(time.Minute)
	var policy policyExport
	if err := json.Unmarshal(fixtureExport(t), &policy); err != nil {
		t.Fatal(err)
	}
	policy.Version = 3
	policy.Exceptions = []policyException{
		{Name: "example-allow", Scope: "base:" + base, Rule: exceptionRuleData{Grant: "assign", Effect: "allow"}, ValidUntil: contract.FormatTime(expires)},
		{Name: "example-deny", Scope: "role:worker", Rule: exceptionRuleData{Grant: "send", Effect: "deny"}, ValidUntil: contract.FormatTime(expires.Add(time.Hour))},
		{Name: "example-project", Scope: "project", Rule: exceptionRuleData{Grant: "roster", Effect: "allow"}, ValidUntil: contract.FormatTime(expires.Add(time.Hour))},
	}
	raw := marshal(t, policy)
	compiled := compile(t, raw)
	store := storagetest.TempStore(t, Families(), nil)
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
	policy.Version = 3
	until := contract.FormatTime(sampleTime.Add(time.Hour))
	policy.Exceptions = []policyException{
		{Name: "example-base", Scope: "base:" + base, Rule: exceptionRuleData{Grant: "assign", Effect: "allow"}, ValidUntil: until},
		{Name: "example-deny", Scope: "base:" + base, Rule: exceptionRuleData{Grant: "send", Effect: "deny"}, ValidUntil: until},
		{Name: "example-project", Scope: "project", Rule: exceptionRuleData{Grant: "roster", Effect: "allow"}, ValidUntil: until},
	}
	raw := marshal(t, policy)
	compiled := compile(t, raw)
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}})
	service.SetAcknowledgements(fakeAcknowledgements(func(*storage.Tx, string, string, func(string, string) (string, error), time.Time) ([]string, error) {
		return nil, nil
	}))
	service.SetNotifier(fakeNotifier(func(*storage.Tx, string, string, string, string) (string, error) {
		t.Fatal("publication without sessions sent a notification")
		return "", nil
	}))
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

type membershipSessions struct{ *membership.Service }

func (m membershipSessions) SessionScope(tx *storage.Tx, id string) (string, string, string, string, bool, error) {
	return m.GovernanceScope(tx, id)
}

func (m membershipSessions) Standing(tx *storage.Tx, project string) ([]SessionStanding, error) {
	rows, err := m.ProjectStanding(tx, project)
	standing := make([]SessionStanding, len(rows))
	for i, row := range rows {
		standing[i] = SessionStanding(row)
	}
	return standing, err
}

func TestRepublicationUsesEachMembersEffectiveDigest(t *testing.T) {
	base := "c-" + strings.Repeat("1", 26)
	peer := "c-" + strings.Repeat("2", 26)
	rows := []struct{ role, base string }{
		{"lead", peer}, {"reviewer", base}, {"worker", base}, {"worker", peer},
	}
	for _, tc := range []struct {
		name, scope string
		restore     bool
		wantStale   []int
	}{
		{name: "role", scope: "role:worker", wantStale: []int{2, 3}},
		{name: "base", scope: "base:" + base, wantStale: []int{1, 2}},
		{name: "project", scope: "project", wantStale: []int{0, 1, 2, 3}},
		{name: "reactivated after restore", scope: "base:" + base, restore: true, wantStale: []int{1, 2}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			store := storagetest.TempStore(t, slices.Concat(Families(), membership.Families()), nil)
			service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}})
			owner := store.Owner("membership")
			members := membership.New(owner, nil, membership.Deps{Effective: service})
			service.SetSessions(membershipSessions{members})
			service.SetAcknowledgements(members)
			notified := map[string]string{}
			service.SetNotifier(fakeNotifier(func(tx *storage.Tx, project, session, scope, digest string) (string, error) {
				if _, duplicate := notified[session]; duplicate || project != "example-project" || scope != "project" || digest == "" {
					t.Fatalf("unexpected notification for %s/%s/%s (digest %q)", project, session, scope, digest)
				}
				state, _, _, err := members.Standing(tx, session, scope)
				if err != nil || state != "stale" {
					t.Fatalf("standing during notification = %q, %v", state, err)
				}
				notified[session] = digest
				return "example-notification", nil
			}))

			raw := fixtureExport(t)
			baseline := compile(t, raw)
			var policy policyExport
			if err := json.Unmarshal(raw, &policy); err != nil {
				t.Fatal(err)
			}
			policy.Version = 3
			policy.Programs = []exportProgram{{Program: "example-program", Directives: []string{"Example directive."}}}
			policy.Exceptions = []policyException{{
				Name: "example-exception", Scope: tc.scope, Rule: exceptionRuleData{Grant: "send", Effect: "allow"},
				ValidUntil: contract.FormatTime(sampleTime.Add(time.Hour)),
			}}
			withException := marshal(t, policy)
			publish := func(export json.RawMessage, revision uint64) {
				t.Helper()
				compiled := compile(t, export)
				result := invoke(t, store, "governance.publish", service.publish, publicationRequest{
					Export: export, ApprovedDigest: compiled.ProjectDigest, ExpectedRevision: revision,
				}, contract.CodeOK, true).Data.(map[string]any)
				if result["project_digest"] != compiled.ProjectDigest || !slices.Equal(result["roles"].([]RoleDigest), compiled.RoleDigests) {
					t.Fatalf("publication response changed exported digests: %+v", result)
				}
			}
			invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": policy.Project}, contract.CodeOK, true)
			if tc.restore {
				publish(withException, 0)
				if err := store.Update(func(tx *storage.Tx) error {
					record, _, _, err := service.currentPolicy(tx, policy.Project)
					if err != nil {
						return err
					}
					tx.SetNow(sampleTime)
					tx.Change(storage.Change{By: "command", Name: "example.restore"})
					return tx.SetLastRestoreGeneration(record.Generation)
				}); err != nil {
					t.Fatal(err)
				}
			} else {
				publish(raw, 0)
			}

			sessions := make([]string, len(rows))
			acknowledged := make([]string, len(rows))
			for i, row := range rows {
				var agent string
				if err := store.Update(func(tx *storage.Tx) error {
					tx.SetNow(sampleTime)
					tx.Change(storage.Change{By: "command", Name: "identity.register"})
					var err error
					agent, err = members.CreateAgent(tx, core.AgentSpec{BaseID: row.base, Machine: "example", Provider: "codex", Model: "example"})
					return err
				}); err != nil {
					t.Fatal(err)
				}
				session, err := contract.NewID('s')
				if err != nil {
					t.Fatal(err)
				}
				sessions[i] = session
				seedLiveMember(t, store, owner, policy.Project, row.role, session, agent)
				for _, entry := range baseline.RoleDigests {
					if entry.Role == row.role {
						acknowledged[i] = entry.Digest
					}
				}
				acknowledgeMember(t, store, members, session, "project", acknowledged[i])
			}
			check := func(wantStale []int) {
				t.Helper()
				if err := store.View(func(tx *storage.Tx) error {
					tx.SetNow(sampleTime)
					for i, session := range sessions {
						wantState := "current"
						stale := slices.Contains(wantStale, i)
						if stale {
							wantState = "stale"
						}
						state, digest, ok, err := members.Standing(tx, session, "project")
						if err != nil || !ok || state != wantState || digest != acknowledged[i] {
							t.Fatalf("%s/%s standing = %q, %q, %t, %v", rows[i].base, rows[i].role, state, digest, ok, err)
						}
						view, ok, err := service.EffectivePolicy(tx, policy.Project, rows[i].role, rows[i].base, sampleTime)
						if err != nil || !ok || (view.Digest != digest) != stale {
							t.Fatalf("%s/%s effective digest = %q, %t, %v", rows[i].base, rows[i].role, view.Digest, ok, err)
						}
						if notice, sent := notified[session]; sent != stale || sent && notice != view.Digest {
							t.Fatalf("%s/%s notification digest = %q, sent %v", rows[i].base, rows[i].role, notice, sent)
						}
						current, _, err := members.EffectiveStanding(tx, session)
						if err != nil || current == stale {
							t.Fatalf("%s/%s gate current = %v, %v", rows[i].base, rows[i].role, current, err)
						}
					}
					return nil
				}); err != nil {
					t.Fatal(err)
				}
				if len(notified) != len(wantStale) {
					t.Fatalf("received %d notifications, want %d", len(notified), len(wantStale))
				}
			}
			check(nil)
			publish(withException, 1)
			check(tc.wantStale)
			for _, i := range tc.wantStale {
				acknowledgeMember(t, store, members, sessions[i], "project", notified[sessions[i]])
				acknowledged[i] = notified[sessions[i]]
			}
			clear(notified)
			check(nil)
		})
	}
}

func TestRepublicationNotifiesAfterTwoExceptionExpiries(t *testing.T) {
	store := storagetest.TempStore(t, slices.Concat(Families(), membership.Families()), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}})
	owner := store.Owner("membership")
	members := membership.New(owner, nil, membership.Deps{Effective: service})
	service.SetSessions(membershipSessions{members})
	service.SetAcknowledgements(members)
	var notices []string
	service.SetNotifier(fakeNotifier(func(_ *storage.Tx, _, session, _, digest string) (string, error) {
		if session != readSessionID {
			t.Fatalf("notification for %s, want %s", session, readSessionID)
		}
		notices = append(notices, digest)
		return "example-notification", nil
	}))

	raw := fixtureExport(t)
	var policy policyExport
	if err := json.Unmarshal(raw, &policy); err != nil {
		t.Fatal(err)
	}
	shortExpiry := sampleTime.Add(10 * time.Second)
	longExpiry := sampleTime.Add(20 * time.Second)
	policy.Version = 3
	policy.Exceptions = []policyException{{
		Name: "example-long-allow", Scope: "role:worker", Rule: exceptionRuleData{Grant: "roster", Effect: "allow"},
		ValidUntil: contract.FormatTime(longExpiry),
	}}
	publish := func(at time.Time, export json.RawMessage, revision uint64) {
		t.Helper()
		invokeAt(t, store, at, "governance.publish", service.publish, publicationRequest{
			Export: export, ApprovedDigest: compile(t, export).ProjectDigest, ExpectedRevision: revision,
		}, contract.CodeOK, true)
	}
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": policy.Project}, contract.CodeOK, true)
	publish(sampleTime, marshal(t, policy), 0)
	const base = "c-00000000000000000000000001"
	var agent string
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(sampleTime)
		tx.Change(storage.Change{By: "command", Name: "identity.register"})
		var err error
		agent, err = members.CreateAgent(tx, core.AgentSpec{BaseID: base, Machine: "example", Provider: "codex", Model: "example"})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	seedLiveMember(t, store, owner, policy.Project, "worker", readSessionID, agent)
	digestAt := func(at time.Time) string {
		t.Helper()
		var digest string
		if err := store.View(func(tx *storage.Tx) error {
			view, ok, err := service.EffectivePolicy(tx, policy.Project, "worker", base, at)
			if err == nil && !ok {
				t.Fatal("worker role is missing")
			}
			digest = view.Digest
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return digest
	}
	acknowledged := digestAt(sampleTime)
	acknowledgeMember(t, store, members, readSessionID, "project", acknowledged)

	policy.Exceptions = append(policy.Exceptions, policyException{
		Name: "example-short-deny", Scope: "role:worker", Rule: exceptionRuleData{Grant: "send", Effect: "deny"},
		ValidUntil: contract.FormatTime(shortExpiry),
	})
	export := marshal(t, policy)
	publish(sampleTime, export, 1)
	first := digestAt(sampleTime)
	if first == acknowledged || !slices.Equal(notices, []string{first}) {
		t.Fatalf("expected one notice for the added exception, got %v", notices)
	}
	if digestAt(shortExpiry) != acknowledged || !slices.Equal(notices, []string{first}) {
		t.Fatalf("short expiry should silently restore the acknowledged digest, notices = %v", notices)
	}
	second := digestAt(longExpiry)
	if second == acknowledged || second == first || !slices.Equal(notices, []string{first}) {
		t.Fatalf("long expiry should silently change the effective digest again, notices = %v", notices)
	}
	for _, revision := range []uint64{2, 3} {
		publish(longExpiry, export, revision)
		if !slices.Equal(notices, []string{first, second}) {
			t.Fatalf("after publication of revision %d: notices = %v, want %v", revision+1, notices, []string{first, second})
		}
	}
}
