package governance

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

var sampleTime = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

func invoke(t testing.TB, store *storage.Store, name string, handle func(*op.Call) (contract.Result, error), body any, want contract.Code, writes bool) contract.Result {
	t.Helper()
	return invokeAt(t, store, sampleTime, name, handle, body, want, writes)
}

func invokeAt(t testing.TB, store *storage.Store, at time.Time, name string, handle func(*op.Call) (contract.Result, error), body any, want contract.Code, writes bool) contract.Result {
	t.Helper()
	var result contract.Result
	var tx *storage.Tx
	var before uint64
	err := store.Update(func(inner *storage.Tx) error {
		tx = inner
		before = tx.Generation()
		tx.SetNow(at)
		tx.Change(storage.Change{By: "command", Name: name})
		var err error
		result, err = handle(&op.Call{Tx: tx, Now: at, Principal: op.Principal{CredentialID: "c-" + strings.Repeat("0", 26)}, Body: marshal(t, body)})
		if err != nil && tx.Generation() != before {
			t.Error("refusal followed a write")
		}
		return err
	})
	if err != nil {
		var refusal *contract.Refusal
		if !errors.As(err, &refusal) || refusal.Code != want || refusal.Commit {
			t.Fatalf("%s: wanted %s, got %+v", name, want, err)
		}
		result.Data = refusal.Data
	} else if result.Code != want {
		t.Fatalf("%s: wanted %s, got %s", name, want, result.Code)
	}
	if tx.Wrote() != writes {
		t.Errorf("%s: committed writes = %v, want %v", name, tx.Wrote(), writes)
	}
	if err := store.View(func(tx *storage.Tx) error {
		expected := before
		if writes {
			expected++
		}
		if tx.Generation() != expected {
			t.Errorf("generation = %d, want %d", tx.Generation(), expected)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return result
}

func TestPlanAndPublish(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}})
	service.SetAcknowledgements(fakeAcknowledgements(func(*storage.Tx, string, string, func(string, string) (string, error), time.Time) ([]string, error) {
		return nil, nil
	}))
	service.SetNotifier(fakeNotifier(func(*storage.Tx, string, string, string, string) (string, error) {
		return "", errors.New("publication without sessions sent a notification")
	}))
	export := fixtureExport(t)
	compiled := compile(t, export)
	plan := map[string]any{"schema_version": 1, "export": export}
	request := map[string]any{"schema_version": 1, "export": export, "approved_digest": strings.Repeat("f", 64), "expected_revision": 1}
	var duplicate policyExport
	if err := json.Unmarshal(export, &duplicate); err != nil {
		t.Fatal(err)
	}
	duplicate.Roles[1].Role = duplicate.Roles[0].Role
	request["export"] = duplicate
	invoke(t, store, "governance.publish", service.publish, request, contract.CodeRequestInvalid, false)
	request["export"] = export
	invoke(t, store, "governance.plan", service.plan, plan, contract.CodeNotFound, false)
	invoke(t, store, "governance.publish", service.publish, request, contract.CodeNotFound, false)
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": compiled.Project}, contract.CodeOK, true)
	if got := invoke(t, store, "governance.plan", service.plan, plan, contract.CodeOK, false).Data.(map[string]any)["expected_revision"]; got != uint64(0) {
		t.Fatalf("initial expected revision = %v", got)
	}
	invoke(t, store, "governance.publish", service.publish, request, contract.CodeApprovalStale, false)
	request["approved_digest"] = compiled.ProjectDigest
	invoke(t, store, "governance.publish", service.publish, request, contract.CodeStateConflict, false)
	request["expected_revision"] = 0
	invoke(t, store, "governance.publish", service.publish, request, contract.CodeOK, true)
	invoke(t, store, "governance.publish", service.publish, request, contract.CodeStateConflict, false)
	request["expected_revision"] = 1
	invoke(t, store, "governance.publish", service.publish, request, contract.CodeOK, true)
	if got := invoke(t, store, "governance.plan", service.plan, plan, contract.CodeOK, false).Data.(map[string]any)["expected_revision"]; got != uint64(2) {
		t.Fatalf("published expected revision = %v", got)
	}
	if err := store.View(func(tx *storage.Tx) error {
		bucket := service.owned.In(tx)
		raw, _, err := bucket.Get("policy_current", []any{compiled.Project})
		if err != nil {
			return err
		}
		if string(raw) != `{"schema_version":1,"target":2}` {
			t.Errorf("index = %s", raw)
		}
		for family, want := range map[string]int{"projects": 1, "policy_current": 1, "policies": 2, "roles": len(compiled.Roles)} {
			count := 0
			if err := bucket.Scan(family, nil, func(_ []any, _ []byte) error { count++; return nil }); err != nil {
				return err
			}
			if count != want {
				t.Errorf("%s count = %d, want %d", family, count, want)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestRepublishRetryAndRollback(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}, Sessions: fakeSessions{}})
	markCalls, notifyCalls := 0, 0
	var markedTx *storage.Tx
	var failNotify bool
	ownerFailure := errors.New("example notification failed")
	service.SetAcknowledgements(fakeAcknowledgements(func(tx *storage.Tx, project, scope string, digestFor func(session, role string) (string, error), at time.Time) ([]string, error) {
		markCalls++
		markedTx = tx
		revision, err := service.currentRevision(tx, project)
		if err != nil || revision < 2 || scope != "project" || at != sampleTime {
			t.Fatalf("unexpected stale marking at revision %d, scope %q: %v", revision, scope, err)
		}
		if digest, err := digestFor(readSessionID, "worker"); err != nil || digest == "" {
			t.Fatalf("effective digest = %q, %v", digest, err)
		}
		return []string{readSessionID}, nil
	}))
	service.SetNotifier(fakeNotifier(func(tx *storage.Tx, project, session, scope, digest string) (string, error) {
		notifyCalls++
		view, exists, err := service.EffectivePolicy(tx, project, "worker", "c-00000000000000000000000001", sampleTime)
		if tx != markedTx || session != readSessionID || scope != "project" || err != nil || !exists || digest != view.Digest {
			t.Fatalf("instruction change digest = %s, want session digest %s", digest, view.Digest)
		}
		if failNotify {
			return "", ownerFailure
		}
		return "example-message", nil
	}))

	var policy policyExport
	if err := json.Unmarshal(fixtureExport(t), &policy); err != nil {
		t.Fatal(err)
	}
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": policy.Project}, contract.CodeOK, true)
	var publish op.Op
	for _, operation := range service.Ops() {
		if operation.Name == "governance.publish" {
			publish = operation
		}
	}
	run := func(key string, expected uint64, approved bool, want error) {
		t.Helper()
		raw := marshal(t, policy)
		digest := strings.Repeat("f", 64)
		if approved {
			digest = compile(t, raw).ProjectDigest
		}
		body := marshal(t, map[string]any{"schema_version": 1, "export": raw, "approved_digest": digest, "expected_revision": expected})
		err := store.Update(func(tx *storage.Tx) error {
			tx.SetNow(sampleTime)
			tx.Change(storage.Change{By: "command", Name: publish.Name})
			return runKeyedTestOp(t, publish, tx, key, body)
		})
		if refusal, ok := want.(*contract.Refusal); ok {
			var got *contract.Refusal
			if !errors.As(err, &got) || got.Code != refusal.Code {
				t.Fatalf("publish: got %v, want %s", err, refusal.Code)
			}
		} else if !errors.Is(err, want) {
			t.Fatalf("publish: got %v, want %v", err, want)
		}
	}
	check := func(wantRevision uint64, wantCalls int) {
		t.Helper()
		if err := store.View(func(tx *storage.Tx) error {
			got, err := service.currentRevision(tx, policy.Project)
			if got != wantRevision || markCalls != wantCalls || notifyCalls != wantCalls {
				t.Fatalf("revision = %d, mark calls = %d, notify calls = %d", got, markCalls, notifyCalls)
			}
			if _, exists, err := service.owned.In(tx).Get("policies", []any{policy.Project, wantRevision + 1}); exists || err != nil {
				t.Fatalf("unexpected next revision: exists=%v, error=%v", exists, err)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	run("example-first-key", 0, true, nil)
	policy.Roles[0].Instructions = "Example instructions A."
	run("example-second-key", 1, true, nil)
	check(2, 1)
	policy.Roles[0].Instructions = "Example instructions B."
	run("example-second-key", 2, true, contract.Refuse(contract.CodeRetryKeyReused))
	check(2, 1)
	run("example-third-key", 2, true, nil)
	check(3, 2)
	policy.Roles[0].Instructions = "Example instructions C."
	run("example-conflict-key", 2, true, contract.Refuse(contract.CodeStateConflict))
	run("example-refused-key", 3, false, contract.Refuse(contract.CodeApprovalStale))
	check(3, 2)
	run("example-refused-key", 3, true, nil)
	check(4, 3)
	policy.Roles[0].Instructions = "Example instructions D."
	failNotify = true
	run("example-rollback-key", 4, true, ownerFailure)
	check(4, 4)
}

func TestRepublishKeepsRemovedRoleDigest(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}, Sessions: fakeSessions{}})
	var scans int
	service.SetAcknowledgements(fakeAcknowledgements(func(_ *storage.Tx, _, _ string, digestFor func(string, string) (string, error), _ time.Time) ([]string, error) {
		scans++
		digest, err := digestFor(readSessionID, "worker")
		if err != nil || digest != roleRemovedDigest {
			t.Fatalf("scan %d: effective digest = %q, %v", scans, digest, err)
		}
		return nil, nil
	}))
	service.SetNotifier(fakeNotifier(func(*storage.Tx, string, string, string, string) (string, error) {
		return "", errors.New("publication sent a notification without an affected session")
	}))
	var policy policyExport
	if err := json.Unmarshal(fixtureExport(t), &policy); err != nil {
		t.Fatal(err)
	}
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": policy.Project}, contract.CodeOK, true)
	publish := func(revision uint64) {
		t.Helper()
		raw := marshal(t, policy)
		invoke(t, store, "governance.publish", service.publish, publicationRequest{
			Export: raw, ApprovedDigest: compile(t, raw).ProjectDigest, ExpectedRevision: revision,
		}, contract.CodeOK, true)
	}
	publish(0)
	policy.Roles = slices.DeleteFunc(policy.Roles, func(role core.RoleEntry) bool { return role.Role == "worker" })
	publish(1)
	publish(2)
	if scans != 2 {
		t.Fatalf("republication scans = %d, want 2", scans)
	}
}

func TestRepublishRestoredBaseDenyDoesNotNotify(t *testing.T) {
	const base = "c-00000000000000000000000001"
	var policy policyExport
	if err := json.Unmarshal(fixtureExport(t), &policy); err != nil {
		t.Fatal(err)
	}
	policy.Version = 2
	policy.Exceptions = []policyException{{
		Name: "example-deny", Scope: "base:" + base,
		Rule: exceptionRuleData{Grant: "send", Effect: "deny"}, ValidUntil: contract.FormatTime(sampleTime.Add(time.Hour)),
	}}
	raw := marshal(t, policy)
	compiled := compile(t, raw)
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}, Sessions: fakeSessions{}})
	var acknowledged string
	var scans int
	service.SetAcknowledgements(fakeAcknowledgements(func(_ *storage.Tx, _, _ string, digestFor func(string, string) (string, error), _ time.Time) ([]string, error) {
		scans++
		digest, err := digestFor(readSessionID, "worker")
		if err != nil || digest != acknowledged {
			t.Fatalf("effective digest = %q, %v, want %q", digest, err, acknowledged)
		}
		return nil, nil
	}))
	service.SetNotifier(fakeNotifier(func(*storage.Tx, string, string, string, string) (string, error) {
		return "", errors.New("unchanged base deny should not trigger a notification")
	}))
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": policy.Project}, contract.CodeOK, true)
	publication := publicationRequest{Export: raw, ApprovedDigest: compiled.ProjectDigest}
	invoke(t, store, "governance.publish", service.publish, publication, contract.CodeOK, true)
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(sampleTime)
		tx.Change(storage.Change{By: "command", Name: "example.restore"})
		record, _, _, err := service.currentPolicy(tx, policy.Project)
		if err != nil {
			return err
		}
		return tx.SetLastRestoreGeneration(record.Generation)
	}); err != nil {
		t.Fatal(err)
	}
	if err := store.View(func(tx *storage.Tx) error {
		view, ok, err := service.EffectivePolicy(tx, policy.Project, "worker", base, sampleTime)
		if err == nil && (!ok || view.Digest == "" || slices.Contains(view.Role.Grants, "send")) {
			t.Fatalf("invalid post-restore policy: %+v", view)
		}
		acknowledged = view.Digest
		return err
	}); err != nil {
		t.Fatal(err)
	}
	publication.ExpectedRevision = 1
	invoke(t, store, "governance.publish", service.publish, publication, contract.CodeOK, true)
	if scans != 1 {
		t.Fatalf("republication scans = %d, want 1", scans)
	}
}

func BenchmarkIdenticalRepublication(b *testing.B) {
	const live = 1000
	for _, historical := range []int{0, 10000} {
		b.Run(fmt.Sprintf("live=%d/historical=%d", live, historical), func(b *testing.B) {
			store := storagetest.TempStore(b, slices.Concat(Families(), membership.Families()), nil)
			owner := store.Owner("membership")
			service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}})
			members := membership.New(owner, nil, membership.Deps{Policies: service})
			service.SetAcknowledgements(members)
			service.SetSessions(membershipSessions{members})
			service.SetNotifier(fakeNotifier(func(*storage.Tx, string, string, string, string) (string, error) {
				return "", errors.New("identical publication unexpectedly sent a notice")
			}))
			raw := fixtureExport(b)
			policy := compile(b, raw)
			invoke(b, store, "project.configure", service.configure, map[string]any{"action": "create", "project": policy.Project}, contract.CodeOK, true)
			body := publicationRequest{Export: raw, ApprovedDigest: policy.ProjectDigest}
			invoke(b, store, "governance.publish", service.publish, body, contract.CodeOK, true)
			worker := slices.IndexFunc(policy.RoleDigests, func(role RoleDigest) bool { return role.Role == "worker" })
			if err := store.Update(func(tx *storage.Tx) error {
				tx.SetNow(sampleTime)
				tx.Change(storage.Change{By: "command", Name: "test.seed"})
				agent, err := members.CreateAgent(tx, core.AgentSpec{BaseID: "c-00000000000000000000000001", Machine: "example", Provider: "codex", Model: "example"})
				if err != nil {
					return err
				}
				bucket := owner.In(tx)
				for n := range live + historical {
					id := fmt.Sprintf("s-%026d", n)
					project, state := policy.Project, "idle"
					if n >= live {
						project, state = "example-historical", "retired"
					}
					if err := bucket.PutRecord("sessions", []any{id}, map[string]any{
						"id": id, "agent": agent, "project": project, "role": "worker", "conversation_ref": id,
						"state": state, "presence": "idle", "restriction": "none", "incarnation": 1,
						"lease_deadline": contract.FormatTime(sampleTime.Add(time.Minute)), "away_since": nil, "away_episode": 0, "retirement": nil, "returned_at": nil, "retire_deadline": nil, "seat": nil,
					}); err != nil {
						return err
					}
					if n < live {
						if err := bucket.PutRecord("acknowledgements", []any{id, "project"}, map[string]any{
							"id": id + "/project", "session": id, "scope": "project", "state": "current",
							"digest": policy.RoleDigests[worker].Digest, "acknowledged_at": contract.FormatTime(sampleTime),
						}); err != nil {
							return err
						}
					}
				}
				return nil
			}); err != nil {
				b.Fatal(err)
			}
			// Warm the live-session index before measuring steady-state publication.
			body.ExpectedRevision = 1
			invoke(b, store, "governance.publish", service.publish, body, contract.CodeOK, true)
			b.ReportAllocs()
			for b.Loop() {
				body.ExpectedRevision++
				invoke(b, store, "governance.publish", service.publish, body, contract.CodeOK, true)
			}
		})
	}
}

func TestPlanAndPublishRejectInvalidExceptionExpiry(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}})
	policy := invalidExpiryExport(t)
	projectDigest, _, err := policyDigests(policy)
	if err != nil {
		t.Fatal(err)
	}
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": policy.Project}, contract.CodeOK, true)
	request := publicationRequest{Export: marshal(t, policy), ApprovedDigest: projectDigest}
	for _, tc := range []struct {
		name   string
		handle func(*op.Call) (contract.Result, error)
	}{
		{"governance.publish", service.publish},
		{"governance.plan", service.plan},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := invoke(t, store, tc.name, tc.handle, request, contract.CodeRequestInvalid, false).Data.(map[string]any)
			if got["pointer"] != "/export/exceptions/1/valid_until" || got["reason"] != "format" {
				t.Fatalf("refusal data = %v", got)
			}
		})
	}
	if err := store.View(func(tx *storage.Tx) error {
		for _, family := range []string{"policy_current", "policies", "roles"} {
			if err := service.owned.In(tx).Scan(family, nil, func(_ []any, _ []byte) error {
				t.Errorf("invalid publication wrote to %s", family)
				return nil
			}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// Risk: timer settings incorrectly invalidate instruction acknowledgement
// (FR-001, SC-001, D95). A timer-only publication must keep every seat current
// and send no notice, while an instruction change still notifies once.
func TestTimerOnlyRepublishKeepsStandingAndNotifiesNoOne(t *testing.T) {
	store := storagetest.TempStore(t, slices.Concat(Families(), membership.Families()), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}})
	owner := store.Owner("membership")
	members := membership.New(owner, nil, membership.Deps{Effective: service, Programs: membershipPrograms{service}})
	service.SetSessions(membershipSessions{members})
	service.SetAcknowledgements(members)
	service.SetProgramStanding(membershipProgramStanding{members})
	var notices []string
	service.SetNotifier(fakeNotifier(func(_ *storage.Tx, _, session, scope, _ string) (string, error) {
		notices = append(notices, session+" "+scope)
		return "example-notification", nil
	}))
	var policy policyExport
	if err := json.Unmarshal(fixtureExport(t), &policy); err != nil {
		t.Fatal(err)
	}
	var revision uint64
	var previous string
	publish := func() {
		t.Helper()
		raw := marshal(t, policy)
		compiled := compile(t, raw)
		if compiled.ProjectDigest == previous {
			t.Fatal("the change did not alter the project (approval) digest")
		}
		if revision > 0 {
			invoke(t, store, "governance.publish", service.publish, publicationRequest{
				Export: raw, ApprovedDigest: previous, ExpectedRevision: revision,
			}, contract.CodeApprovalStale, false)
		}
		invoke(t, store, "governance.publish", service.publish, publicationRequest{
			Export: raw, ApprovedDigest: compiled.ProjectDigest, ExpectedRevision: revision,
		}, contract.CodeOK, true)
		previous = compiled.ProjectDigest
		revision++
	}
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": policy.Project}, contract.CodeOK, true)
	publish()
	program := map[string]any{"program": "example-program", "projects": []string{policy.Project}, "directives": []string{"Example directive."}}
	configured := invoke(t, store, "program.configure", service.configureProgram, program, contract.CodeOK, true).Data.(map[string]any)["program"].(ProgramView)

	sessions := map[string]string{"lead": "s-00000000000000000000000001", "worker": "s-00000000000000000000000002"}
	var agent string
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(sampleTime)
		tx.Change(storage.Change{By: "command", Name: "test.seed"})
		var err error
		agent, err = members.CreateAgent(tx, core.AgentSpec{BaseID: "c-00000000000000000000000001", Machine: "example", Provider: "codex", Model: "example"})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for role, session := range sessions {
		seedLiveMember(t, store, owner, policy.Project, role, session, agent)
		var digest string
		if err := store.View(func(tx *storage.Tx) error {
			view, _, err := service.EffectivePolicy(tx, policy.Project, role, "c-00000000000000000000000001", sampleTime)
			digest = view.Digest
			return err
		}); err != nil {
			t.Fatal(err)
		}
		acknowledgeMember(t, store, members, session, "project", digest)
	}
	// The lead also holds the program, so a program-scope notice has a recipient.
	const programScope = "program:example-program"
	acknowledgeMember(t, store, members, sessions["lead"], programScope, configured.Digest)
	assertCurrent := func(want map[string]bool) {
		t.Helper()
		if err := store.View(func(tx *storage.Tx) error {
			for role, session := range sessions {
				current, _, err := members.EffectiveStanding(tx, session)
				if err != nil {
					return err
				}
				if current != want[role] {
					t.Errorf("%s current = %v, want %v", role, current, want[role])
				}
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}

	policy.Expiry.HeartbeatSeconds++
	policy.Expiry.SessionLeaseSeconds++
	publish()
	if len(notices) != 0 {
		t.Fatalf("timer-only publication notified %v", notices)
	}
	assertCurrent(map[string]bool{"lead": true, "worker": true})
	// Ratchet (T011): resubmitting the identical program after a timer-only
	// publication must keep the directive digest and notify no program holder.
	same := invoke(t, store, "program.configure", service.configureProgram, program, contract.CodeUnchanged, false).Data.(map[string]any)["program"].(ProgramView)
	if same.Digest != configured.Digest || len(notices) != 0 {
		t.Fatalf("identical program after timer-only publication: digest %s (want %s), notices %v", same.Digest, configured.Digest, notices)
	}

	// Control: a mixed timer and instruction change notifies the changed role once.
	policy.Expiry.HeartbeatSeconds++
	i := slices.IndexFunc(policy.Roles, func(role core.RoleEntry) bool { return role.Role == "worker" })
	policy.Roles[i].Instructions += " Example change."
	publish()
	if want := []string{sessions["worker"] + " project"}; !slices.Equal(notices, want) {
		t.Fatalf("instruction change notices = %v, want %v", notices, want)
	}
	assertCurrent(map[string]bool{"lead": true, "worker": false})
	// Control: a directive change changes the program digest and notifies its holder.
	notices = nil
	program["directives"] = []string{"Changed directive."}
	if changed := invoke(t, store, "program.configure", service.configureProgram, program, contract.CodeOK, true).Data.(map[string]any)["program"].(ProgramView); changed.Digest == configured.Digest {
		t.Fatal("a directive change left the program digest unchanged")
	}
	if want := []string{sessions["lead"] + " " + programScope}; !slices.Equal(notices, want) {
		t.Fatalf("directive change notices = %v, want %v", notices, want)
	}
}

type membershipProgramStanding struct{ *membership.Service }

func (m membershipProgramStanding) ProgramHolders(tx *storage.Tx, programID string) ([]ProgramHolder, error) {
	rows, err := m.Service.ProgramHolders(tx, programID)
	holders := make([]ProgramHolder, len(rows))
	for i, row := range rows {
		holders[i] = ProgramHolder(row)
	}
	return holders, err
}

// Risk guarded (FR-012, C-8, quickstart 16; vector entry-policy-repos): a
// published repo list is silently dropped or unreadable, a repo-only
// republication asks seats to acknowledge again, or an invalid list is stored.
// The subtests are the vector's named cases. Under a vector gate they run
// against the gate's candidate executable; otherwise in this process.
func TestRepoOnlyRepublishNoAcknowledgement(t *testing.T) {
	if bin := os.Getenv("AGENT_BUS_SEAT_CANDIDATE"); bin != "" {
		repoPolicyThroughCandidate(t, bin)
		return
	}
	store := storagetest.TempStore(t, slices.Concat(Families(), membership.Families()), nil)
	service := New(store.Owner("governance"), nil, Deps{Source: SpecKittyExport{}})
	owner := store.Owner("membership")
	members := membership.New(owner, nil, membership.Deps{Effective: service, Programs: membershipPrograms{service}})
	service.SetSessions(membershipSessions{members})
	service.SetAcknowledgements(members)
	var notices []string
	service.SetNotifier(fakeNotifier(func(_ *storage.Tx, _, session, scope, _ string) (string, error) {
		notices = append(notices, session+" "+scope)
		return "example-notification", nil
	}))
	const project, base, session = "example-project", "c-00000000000000000000000001", "s-00000000000000000000000002"
	invoke(t, store, "project.configure", service.configure, map[string]any{"action": "create", "project": project}, contract.CodeOK, true)
	// plan and publish run the request through the operation's own shape, so a
	// request that the shape refuses or the handler drops fails here.
	operation := func(name string) op.Op {
		i := slices.IndexFunc(service.Ops(), func(candidate op.Op) bool { return candidate.Name == name })
		return service.Ops()[i]
	}
	publish := func(export map[string]any) map[string]any {
		t.Helper()
		body := map[string]any{"schema_version": 1, "export": export}
		if _, refusal := contract.Decode(marshal(t, body), operation("governance.plan").Shape); refusal != nil {
			t.Fatalf("plan request refused: %+v", refusal)
		}
		plan := invoke(t, store, "governance.plan", service.plan, body, contract.CodeOK, false).Data.(map[string]any)
		body["approved_digest"], body["expected_revision"] = plan["project_digest"], plan["expected_revision"]
		if _, refusal := contract.Decode(marshal(t, body), operation("governance.publish").Shape); refusal != nil {
			t.Fatalf("publish request refused: %+v", refusal)
		}
		return invoke(t, store, "governance.publish", service.publish, body, contract.CodeOK, true).Data.(map[string]any)
	}
	inspect := func() map[string]any {
		t.Helper()
		var data map[string]any
		if err := store.View(func(tx *storage.Tx) error {
			got, err := service.inspect(&op.Call{Tx: tx, Now: sampleTime, Principal: op.Principal{Kind: op.Operator},
				Query: map[string]string{"project": project, "role": "worker"}})
			data, _ = got.Data.(map[string]any)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return data
	}
	alpha := map[string]any{"repo": "example-org/alpha", "agents_md": "docs/AGENTS.md", "charter": ".kittify/charter/charter.md"}
	zeta := map[string]any{"repo": "example-org/zeta", "agents_md": "AGENTS.md"}
	// The session exists before any republication: the seed writes its record
	// directly, which the service's live-session index only sees when it is built.
	var agent string
	if err := store.Update(func(tx *storage.Tx) (err error) {
		tx.SetNow(sampleTime)
		tx.Change(storage.Change{By: "command", Name: "test.seed"})
		agent, err = members.CreateAgent(tx, core.AgentSpec{BaseID: base, Machine: "example", Provider: "codex", Model: "example"})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	seedLiveMember(t, store, owner, project, "worker", session, agent)
	// Each case publishes its own baseline, so each runs alone.
	t.Run("handwritten", func(t *testing.T) {
		publish(handWrittenExport(t, zeta, alpha))
		const want = `[{"repo":"example-org/alpha","agents_md":"docs/AGENTS.md","charter":".kittify/charter/charter.md"},{"repo":"example-org/zeta","agents_md":"AGENTS.md"}]`
		if got := string(marshal(t, inspect()["repos"])); got != want {
			t.Fatalf("inspect repos = %s, want %s", got, want)
		}
	})
	t.Run("republish", func(t *testing.T) {
		first := publish(handWrittenExport(t, zeta, alpha))
		effectiveDigest := func() (digest string) {
			t.Helper()
			if err := store.View(func(tx *storage.Tx) error {
				view, _, err := service.EffectivePolicy(tx, project, "worker", base, sampleTime)
				digest = view.Digest
				return err
			}); err != nil {
				t.Fatal(err)
			}
			return digest
		}
		acknowledged := effectiveDigest()
		acknowledgeMember(t, store, members, session, "project", acknowledged)
		current := func() (current bool) {
			t.Helper()
			if err := store.View(func(tx *storage.Tx) (err error) {
				current, _, err = members.EffectiveStanding(tx, session)
				return err
			}); err != nil {
				t.Fatal(err)
			}
			return current
		}
		moved := map[string]any{"repo": "example-org/zeta", "agents_md": "docs/AGENTS.md"}
		second := publish(handWrittenExport(t, alpha, moved))
		if second["project_digest"] == first["project_digest"] {
			t.Fatal("a repo-only change left the project (approval) digest unchanged")
		}
		if !reflect.DeepEqual(second["roles"], first["roles"]) || effectiveDigest() != acknowledged {
			t.Fatal("a repo-only change altered an acknowledgement digest")
		}
		if len(notices) != 0 || !current() {
			t.Fatalf("a repo-only republication notified %v, session current = %v", notices, current())
		}
		// Control: the same path still notifies on an instruction change.
		changed := handWrittenExport(t, alpha, moved)
		worker := changed["roles"].([]any)[2].(map[string]any)
		worker["instructions"] = worker["instructions"].(string) + " Example change."
		publish(changed)
		if want := []string{session + " project"}; !slices.Equal(notices, want) || current() {
			t.Fatalf("instruction change notices = %v, want %v", notices, want)
		}
	})
	t.Run("invalid", func(t *testing.T) {
		publish(handWrittenExport(t, zeta, alpha))
		before := inspect()
		for name, repos := range map[string][]map[string]any{
			"repeated repo":  {zeta, {"repo": "example-org/zeta", "agents_md": "other/AGENTS.md"}},
			"unknown member": {{"repo": "example-org/zeta", "agents_md": "AGENTS.md", "default_branch": "main"}},
			"parent segment": {{"repo": "example-org/zeta", "agents_md": "../AGENTS.md"}},
		} {
			body := map[string]any{"schema_version": 1, "export": handWrittenExport(t, repos...)}
			if refusal := invoke(t, store, "governance.plan", service.plan, body, contract.CodeRequestInvalid, false); refusal.Data == nil {
				t.Errorf("%s: refusal names no pointer", name)
			}
		}
		if after := inspect(); !reflect.DeepEqual(after, before) {
			t.Fatalf("an invalid plan changed the current policy: %v, was %v", after, before)
		}
	})
}

// repoPolicyThroughCandidate runs the vector's cases against the candidate
// executable: a hand-written export file through its CLI, read back through
// its inspect and join responses.
func repoPolicyThroughCandidate(t *testing.T, bin string) {
	bus := startCandidateBus(t, bin)
	inspect := func() (data struct {
		Digest string
		Repos  json.RawMessage
	}) {
		t.Helper()
		if err := json.Unmarshal(bus.ok(bus.operator, "governance", "inspect", "--project", candidateProject, "--role", "worker"), &data); err != nil {
			t.Fatal(err)
		}
		return data
	}
	standing := func(session string) string {
		t.Helper()
		var status struct {
			Sessions []struct{ Session, Standing string }
		}
		if err := json.Unmarshal(bus.ok(bus.operator, "governance", "status", "--project", candidateProject), &status); err != nil {
			t.Fatal(err)
		}
		for _, row := range status.Sessions {
			if row.Session == session {
				return row.Standing
			}
		}
		return "absent"
	}
	// same compares a served list with the wanted one, member for member.
	same := func(got json.RawMessage, want string) bool {
		var a, b any
		return json.Unmarshal(got, &a) == nil && json.Unmarshal([]byte(want), &b) == nil && reflect.DeepEqual(a, b)
	}
	alpha := map[string]any{"repo": "example-org/alpha", "agents_md": "docs/AGENTS.md", "charter": ".kittify/charter/charter.md"}
	zeta := map[string]any{"repo": "example-org/zeta", "agents_md": "AGENTS.md"}
	const sorted = `[{"repo":"example-org/alpha","agents_md":"docs/AGENTS.md","charter":".kittify/charter/charter.md"},{"repo":"example-org/zeta","agents_md":"AGENTS.md"}]`
	// Each case reports through its own subtest and stands on its own
	// publication, so each shows its own missing behaviour.
	t.Run("handwritten", func(t *testing.T) {
		bus.t = t
		// An empty list is no list: neither read shows the member.
		bus.publish(handWrittenExport(t, []map[string]any{}...))
		if got, pending := inspect(), bus.join("example-conversation-1"); got.Repos != nil || pending.Policy.Policy.Repos != nil {
			t.Fatalf("an empty list was served: inspect %s, join %s", got.Repos, pending.Policy.Policy.Repos)
		}
		bus.publish(handWrittenExport(t, zeta, alpha))
		if got := inspect(); !same(got.Repos, sorted) {
			t.Errorf("inspect repos = %s, want %s", got.Repos, sorted)
		}
		if joined := bus.join("example-conversation-2"); !same(joined.Policy.Policy.Repos, sorted) {
			t.Errorf("join repos = %s, want %s", joined.Policy.Policy.Repos, sorted)
		}
	})
	t.Run("republish", func(t *testing.T) {
		bus.t = t
		first := bus.publish(handWrittenExport(t, alpha, zeta))
		joined := bus.join("example-conversation-3")
		var acknowledged struct{ Session struct{ ID string } }
		if err := json.Unmarshal(bus.ok(bus.worker, "governance", "acknowledge", "--conversation", "example-conversation-3",
			"--intent", joined.Intent.ID, "--digest", joined.Policy.Digest), &acknowledged); err != nil || acknowledged.Session.ID == "" {
			t.Fatalf("acknowledgement created no session: %v", err)
		}
		// notices counts the instruction_changed notices in the worker's inbox.
		notices := func() int {
			t.Helper()
			var inbox struct{ Items []json.RawMessage }
			if err := json.Unmarshal(bus.ok(bus.worker, "message", "read", "--conversation", "example-conversation-3", "--kind", "instruction_changed"), &inbox); err != nil {
				t.Fatal(err)
			}
			return len(inbox.Items)
		}
		// The role digests compared below must be real: an empty plan would compare equal.
		if !slices.ContainsFunc(first.Roles, func(row struct{ Role, Digest string }) bool { return row.Role == "worker" && row.Digest != "" }) {
			t.Fatalf("the first plan has no worker digest: %+v", first.Roles)
		}
		moved := map[string]any{"repo": "example-org/zeta", "agents_md": "docs/AGENTS.md"}
		second := bus.publish(handWrittenExport(t, alpha, moved))
		if second.Digest == first.Digest {
			t.Fatal("a repo-only change left the project (approval) digest unchanged")
		}
		if !reflect.DeepEqual(second.Roles, first.Roles) || inspect().Digest != joined.Policy.Digest {
			t.Fatal("a repo-only change altered an acknowledgement digest")
		}
		if got, sent := standing(acknowledged.Session.ID), notices(); got != "current" || sent != 0 {
			t.Fatalf("after a repo-only republication the session's standing is %s with %d instruction_changed notices", got, sent)
		}
		// Control: the same path still stales the session on an instruction change.
		changed := handWrittenExport(t, alpha, moved)
		worker := changed["roles"].([]any)[2].(map[string]any)
		worker["instructions"] = worker["instructions"].(string) + " Example change."
		bus.publish(changed)
		if got, sent := standing(acknowledged.Session.ID), notices(); got != "stale" || sent != 1 {
			t.Fatalf("after an instruction change the session's standing is %s with %d instruction_changed notices", got, sent)
		}
	})
	t.Run("invalid", func(t *testing.T) {
		bus.t = t
		bus.publish(handWrittenExport(t, alpha, zeta)) // Its own baseline: the case runs alone.
		before := inspect()
		for name, repos := range map[string][]map[string]any{
			"repeated repo":  {zeta, {"repo": "example-org/zeta", "agents_md": "other/AGENTS.md"}},
			"unknown member": {{"repo": "example-org/zeta", "agents_md": "AGENTS.md", "default_branch": "main"}},
			"parent segment": {{"repo": "example-org/zeta", "agents_md": "../AGENTS.md"}},
		} {
			file := filepath.Join(t.TempDir(), "export.json")
			if err := os.WriteFile(file, marshal(t, handWrittenExport(t, repos...)), 0600); err != nil {
				t.Fatal(err)
			}
			if code, _ := bus.run(bus.operator, "governance", "plan", "--export-file", file); code != contract.CodeRequestInvalid {
				t.Errorf("%s: plan returned %s", name, code)
			}
		}
		if after := inspect(); !reflect.DeepEqual(after, before) {
			t.Fatalf("an invalid plan changed the current policy: %+v, was %+v", after, before)
		}
	})
}

// candidateBus is a real bus run from the executable a vector gate supplies
// for a seat entry check (AGENT_BUS_SEAT_CANDIDATE), with an operator and one
// registered agent. Every step goes through that executable's own CLI and
// server, so a candidate without the behaviour fails its own check.
type candidateBus struct {
	t                     *testing.T
	bin, operator, worker string
}

const candidateProject = "example-project"

func startCandidateBus(t *testing.T, bin string) *candidateBus {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	listen := listener.Addr().String()
	listener.Close()
	bus := &candidateBus{t: t, bin: bin, operator: filepath.Join(dir, "operator"), worker: filepath.Join(dir, "worker")}
	const origin, hat = "https://bus.example.test:8443", "example-hat"
	root := filepath.Join(dir, "bus")
	bus.ok(bus.operator, "controller", "configure", "--root", root, "--hat", hat, "--origin", origin, "--listen", listen)
	server := bus.command(context.Background(), bus.operator, "controller", "run", "--root", root)
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = server.Process.Kill()
		_ = server.Wait()
	})
	install := []string{"install", "configure", "--origin", origin, "--hat", hat, "--trust-root-file", filepath.Join(root, "trust-root.crt"), "--connect", listen}
	bus.ok(bus.operator, append(install, "--machine", "example-operator", "--operator-bearer-file", filepath.Join(root, "operator.bearer"))...)
	// The first operator call also waits for the server to accept connections.
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if code, _ := bus.run(bus.operator, "project", "configure", "--project", candidateProject, "--create"); code == contract.CodeOK {
			break
		} else if time.Now().After(deadline) {
			t.Fatalf("the candidate bus did not become ready: %s", code)
		}
	}
	registration := filepath.Join(dir, "registration")
	bus.ok(bus.operator, "identity", "issue", "--max-registrations", "1", "--expires-in-seconds", "3600", "--secret-out", registration)
	bus.ok(bus.worker, append(install, "--machine", "example-worker")...)
	bus.ok(bus.worker, "identity", "register", "--registration-secret-file", registration, "--provider", "claude_code", "--model", "example-model")
	return bus
}

func (bus *candidateBus) command(ctx context.Context, home string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, bus.bin, args...)
	cmd.Env = []string{"HOME=" + home, "XDG_CONFIG_HOME=" + filepath.Join(home, "config"), "XDG_STATE_HOME=" + filepath.Join(home, "state"), "PATH=" + os.Getenv("PATH")}
	return cmd
}

// run returns the code and data of one CLI command's JSON envelope.
func (bus *candidateBus) run(home string, args ...string) (contract.Code, json.RawMessage) {
	bus.t.Helper()
	// One call is bounded, so a candidate that hangs fails its check.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := bus.command(ctx, home, append(args, "--json")...)
	out, err := cmd.Output()
	if ctx.Err() != nil || err != nil && cmd.ProcessState == nil {
		bus.t.Fatalf("%s %s: the candidate did not finish: %v", args[0], args[1], err)
	}
	var reply struct {
		Code contract.Code
		Data json.RawMessage
	}
	if json.Unmarshal(out, &reply) != nil {
		bus.t.Fatalf("%s %s: no JSON envelope", args[0], args[1])
	}
	return reply.Code, reply.Data
}

// ok runs a command that must succeed and decodes its data when asked.
func (bus *candidateBus) ok(home string, args ...string) json.RawMessage {
	bus.t.Helper()
	code, data := bus.run(home, args...)
	if code != contract.CodeOK {
		bus.t.Fatalf("%s %s: %s", args[0], args[1], code)
	}
	return data
}

// publish plans and publishes a hand-written export file and returns the plan.
func (bus *candidateBus) publish(export map[string]any) (plan candidatePlan) {
	bus.t.Helper()
	raw, err := json.Marshal(export)
	if err != nil {
		bus.t.Fatal(err)
	}
	file := filepath.Join(bus.t.TempDir(), "export.json")
	if err := os.WriteFile(file, raw, 0600); err != nil {
		bus.t.Fatal(err)
	}
	if err := json.Unmarshal(bus.ok(bus.operator, "governance", "plan", "--export-file", file), &plan); err != nil {
		bus.t.Fatal(err)
	}
	bus.ok(bus.operator, "governance", "publish", "--export-file", file, "--digest", plan.Digest, "--expected-revision", strconv.Itoa(plan.Revision))
	return plan
}

type candidatePlan struct {
	Digest   string `json:"project_digest"`
	Revision int    `json:"expected_revision"`
	Roles    []struct{ Role, Digest string }
}

// candidateJoin is what a scoped worker join presents for acknowledgement.
type candidateJoin struct {
	Intent struct{ ID string }
	Policy struct {
		Digest string
		Policy struct{ Repos json.RawMessage }
	}
}

func (bus *candidateBus) join(conversation string) (joined candidateJoin) {
	bus.t.Helper()
	data := bus.ok(bus.worker, "session", "join", "--project", candidateProject, "--role", "worker", "--conversation", conversation)
	if err := json.Unmarshal(data, &joined); err != nil || joined.Policy.Digest == "" {
		bus.t.Fatalf("join presented no policy: %s", data)
	}
	return joined
}
