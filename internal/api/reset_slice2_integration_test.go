package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const (
	slice2Project = "example-project"
	slice2Base    = "example-slice2-base"
)

type slice2RestoreHTTP struct {
	*restoreHTTP
	root string
}

func newSlice2RestoreHTTP(t *testing.T) *slice2RestoreHTTP {
	t.Helper()
	clock := &adjustableClock{at: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)}
	root := physicalTempDir(t)
	const operator = "example-slice2-operator"
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: testOrigin}, Families(),
		func(store *storage.Store, tx *storage.Tx) error {
			tx.SetNow(clock.Now())
			tx.Change(storage.Change{By: "command", Name: "test.seed"})
			app := wire(store, store.Owner("membership"), clock, testOrigin, "example", nil, root, Config{settings: settingsWith(t, nil)})
			_, err := app.Identity.CreateOperator(tx, restoreHash(operator), testOrigin)
			return err
		})
	requireStageB(t, err)
	requireStageB(t, store.Close())
	return &slice2RestoreHTTP{newRestoreHTTP(t, openRestoreStore(t, root), clock, root, operator), root}
}

func resetSlice2HTTP(f *slice2RestoreHTTP) *slice2RestoreHTTP {
	f.t.Helper()
	requireStageB(f.t, f.store.Close())
	candidate := openRestoreStore(f.t, f.root)
	result, err := Reset(candidate, ResetInput{Origin: testOrigin, Hat: "example", Clock: f.clock})
	requireStageB(f.t, err)
	requireStageB(f.t, candidate.Close())
	return &slice2RestoreHTTP{newRestoreHTTP(f.t, openRestoreStore(f.t, f.root), f.clock, f.root, result.OperatorSecret), f.root}
}

// Each owner handle is claimed once per open store.
func (f *slice2RestoreHTTP) withOwner(name string, run func(*storage.Store, *storage.Owned) error) {
	f.t.Helper()
	requireStageB(f.t, f.store.Close())
	store := openRestoreStore(f.t, f.root)
	requireStageB(f.t, run(store, store.Owner(name)))
	requireStageB(f.t, store.Close())
	http := newRestoreHTTP(f.t, openRestoreStore(f.t, f.root), f.clock, f.root, f.operator)
	http.nextKey = f.nextKey
	f.restoreHTTP = http
}

func registerSlice2Base(f *slice2RestoreHTTP, bearer string) string {
	f.t.Helper()
	registration := bearer + "-registration"
	f.post("identity/issue", f.operator, restoreIssue(registration), nil)
	var result struct{ Base struct{ ID string } }
	f.post("identity/register", registration, restoreRegister(bearer), &result)
	if result.Base.ID == "" {
		f.t.Fatal("registration returned no base ID")
	}
	return result.Base.ID
}

type slice2Join struct {
	Intent core.IntentView
	Policy struct{ Digest string }
}

func slice2JoinWorkspace(f *slice2RestoreHTTP, base, role, ref, workspace string) slice2Join {
	f.t.Helper()
	body := restoreJoinBody(slice2Project, role, ref, ref+"-session")
	body["workspace_ref"] = workspace
	var joined slice2Join
	f.post("session/join", base, body, &joined)
	return joined
}

func assertRestoreIntentState(f *slice2RestoreHTTP, id, state string) {
	f.t.Helper()
	f.withOwner("membership", func(store *storage.Store, owner *storage.Owned) error {
		return store.View(func(tx *storage.Tx) error {
			raw, found, err := owner.In(tx).Get("join_intents", []any{id})
			if err != nil {
				return err
			}
			var intent core.IntentView
			if !found {
				f.t.Fatalf("intent %s is missing", id)
			}
			if err := json.Unmarshal(raw, &intent); err != nil {
				return err
			}
			if intent.State != state {
				f.t.Errorf("intent %s state = %s, want %s", id, intent.State, state)
			}
			return nil
		})
	})
}

func TestRestoreSlice2CancelsPendingJoinIntents(t *testing.T) {
	live := newSlice2RestoreHTTP(t)
	live.publish(slice2Project)
	registerSlice2Base(live, slice2Base)

	const mapped = "example-mapped"
	ack := slice2JoinWorkspace(live, slice2Base, "worker", "awaiting-ack", mapped)
	choosing := slice2JoinWorkspace(live, slice2Base, "worker", "choosing", "example-unmapped")
	approval := slice2JoinWorkspace(live, slice2Base, "lead", "awaiting-approval", mapped)
	var offered, available slice2Join
	live.post("session/join", slice2Base, restoreFields{
		"conversation_ref": "offered", "workspace_ref": mapped, "bearer_sha256": restoreHash("offered-session"),
	}, &offered)
	var offeredSelection string
	requireStageB(t, live.store.View(func(tx *storage.Tx) error {
		waiting, err := live.app.Membership.Waiting(tx, slice2Project)
		if err != nil {
			return err
		}
		if len(waiting) != 1 {
			t.Fatalf("waiting selections = %d, want 1", len(waiting))
		}
		offeredSelection = waiting[0].Handle
		return nil
	}))
	live.post("session/offer", live.operator, restoreFields{
		"selection": offeredSelection, "project": slice2Project, "role": "worker",
	}, &offered)
	live.post("session/join", slice2Base, restoreFields{
		"conversation_ref": "available", "workspace_ref": mapped, "bearer_sha256": restoreHash("available-session"),
	}, &available)

	candidates := []struct {
		ref, state string
		join       slice2Join
	}{
		{"awaiting-ack", "awaiting_acknowledgement", ack},
		{"choosing", "choosing_workspace", choosing},
		{"awaiting-approval", "awaiting_approval", approval},
		{"offered", "offered", offered},
		{"available", "available", available},
	}
	for _, candidate := range candidates {
		if candidate.join.Intent.State != candidate.state {
			t.Fatalf("%s state = %s, want %s", candidate.ref, candidate.join.Intent.State, candidate.state)
		}
	}

	restored := resetSlice2HTTP(live)
	const freshBase = "example-fresh-base"
	registerSlice2Base(restored, freshBase)
	for _, candidate := range candidates {
		assertRestoreIntentState(restored, candidate.join.Intent.ID, "cancelled")
		bearer := candidate.ref + "-session"
		restored.send("POST", "/v1/session/join", freshBase, "example-probe-"+candidate.ref,
			restoreJoinBody(slice2Project, "worker", candidate.ref, bearer), contract.CodeStateConflict, nil)
	}

	// A normal cancellation still returns the intent and the instruction to start a new join.
	const ref = "example-cancelled"
	cancelled := slice2JoinWorkspace(restored, freshBase, "worker", ref, mapped).Intent
	restored.post("session/cancel", freshBase, restoreFields{"intent": cancelled.ID}, nil)
	cancelled.State = "cancelled"
	body := restoreJoinBody(slice2Project, "worker", ref, ref+"-session")
	body["workspace_ref"], body["schema_version"] = mapped, 1
	raw, err := json.Marshal(body)
	requireStageB(t, err)
	req := request("POST", "/v1/session/join", string(raw), freshBase)
	req.Header.Set("Idempotency-Key", "example-cancelled-hash")
	assertRefusal(t, respond(restored.handler, req), "session.join", contract.Refuse(contract.CodeStateConflict).
		WithData(map[string]any{"intent": cancelled}).WithCommand("agent-bus session join --conversation "+ref))
	for _, candidate := range candidates {
		restored.send("GET", "/v1/governance/inspect", candidate.ref+"-session", "", nil, contract.CodeUnauthenticated, nil)
	}
}

type restoreApproval struct {
	ID         string
	Kind       string
	State      string
	Project    string
	Role       string
	BoundTo    string `json:"bound_to"`
	ApprovedBy string `json:"approved_by"`
	Reference  string `json:"workspace_ref"`
}

func restoreApprovals(f *slice2RestoreHTTP) []restoreApproval {
	f.t.Helper()
	var approvals []restoreApproval
	f.withOwner("governance", func(store *storage.Store, owner *storage.Owned) error {
		return store.View(func(tx *storage.Tx) error {
			return owner.In(tx).Scan("approvals", nil, func(_ []any, raw []byte) error {
				var approval restoreApproval
				if err := json.Unmarshal(raw, &approval); err != nil {
					return err
				}
				approvals = append(approvals, approval)
				return nil
			})
		})
	})
	return approvals
}

func TestLegacyIntentApprovalDeliveryIsIdempotent(t *testing.T) {
	f := newSlice2RestoreHTTP(t)
	f.publish(slice2Project)
	registerSlice2Base(f, slice2Base)
	intent := slice2JoinWorkspace(f, slice2Base, "lead", "example-legacy-join", "example-mapped").Intent
	body := restoreFields{"schema_version": 1, "action": "approve_intent", "project": slice2Project, "intent": intent.ID, "role": "lead"}
	var original struct{ Approval restoreApproval }
	f.post("project/configure", f.operator, body, &original)
	f.withOwner("governance", func(store *storage.Store, owner *storage.Owned) error {
		return store.Update(func(tx *storage.Tx) error {
			tx.SetNow(f.clock.Now())
			tx.Change(storage.Change{By: "command", Name: "test.seed"})
			bucket := owner.In(tx)
			key := []any{original.Approval.ID}
			raw, _, err := bucket.Get("approvals", key)
			if err != nil {
				return err
			}
			var row map[string]json.RawMessage
			if err := json.Unmarshal(raw, &row); err != nil {
				return err
			}
			delete(row, "project")
			delete(row, "role")
			return bucket.PutRecord("approvals", key, row)
		})
	})

	raw, err := json.Marshal(body)
	requireStageB(t, err)
	deliver := func(key string, want contract.Code, replayed bool) string {
		t.Helper()
		req := request("POST", "/v1/project/configure", string(raw), f.operator)
		req.Header.Set("Idempotency-Key", key)
		res := respond(f.handler, req)
		var got struct {
			Code     contract.Code
			Replayed bool
			Data     struct {
				Approval restoreApproval
				Intent   core.IntentView
			}
		}
		requireStageB(t, json.Unmarshal(res.Body.Bytes(), &got))
		if res.Code != http.StatusOK || got.Code != want || got.Replayed != replayed ||
			got.Data.Intent.ID != intent.ID || got.Data.Intent.State != "awaiting_acknowledgement" || got.Data.Approval.ID == "" {
			t.Fatalf("approval delivery returned %d %s, want %s (replayed = %t)", res.Code, res.Body, want, replayed)
		}
		return got.Data.Approval.ID
	}
	const key = "example-legacy-reapproval"
	newID := deliver(key, contract.CodeOK, false)
	if replayedID := deliver(key, contract.CodeOK, true); newID == original.Approval.ID || replayedID != newID {
		t.Fatalf("legacy grant %s, replacement %s, replayed %s", original.Approval.ID, newID, replayedID)
	}
	if freshID := deliver("example-fresh-reapproval", contract.CodeUnchanged, false); freshID != newID {
		t.Fatalf("fresh approve returned %s, want original replacement %s", freshID, newID)
	}
	var bound []restoreApproval
	for _, row := range restoreApprovals(f) {
		if row.Kind == "intent" && row.BoundTo == intent.ID {
			bound = append(bound, row)
		}
	}
	if len(bound) != 1 || bound[0].ID != newID || bound[0].State != "approved" ||
		bound[0].Project != slice2Project || bound[0].Role != "lead" {
		t.Fatalf("stored approvals = %+v, want one scoped replacement %s", bound, newID)
	}
}

func TestRestoreSlice2ClearsIntentWorkspaceApproval(t *testing.T) {
	live := newSlice2RestoreHTTP(t)
	live.publish(slice2Project)
	registerSlice2Base(live, slice2Base)
	slice2JoinWorkspace(live, slice2Base, "worker", "example-first", "example-mapped")
	intent := slice2JoinWorkspace(live, slice2Base, "worker", "example-approved", "example-unmapped").Intent
	var mapping struct{ Approval restoreApproval }
	live.post("project/configure", live.operator, restoreFields{
		"action": "approve_workspace", "project": slice2Project, "intent": intent.ID,
	}, &mapping)
	before := restoreApprovals(live)
	if !slices.ContainsFunc(before, func(row restoreApproval) bool {
		return row.ID == mapping.Approval.ID && row.Kind == "workspace_mapping" && row.BoundTo == intent.ID && row.ApprovedBy != "first_use"
	}) {
		t.Fatalf("operator mapping = %+v, want mapping for %s", mapping.Approval, intent.ID)
	}
	assertRestoreIntentState(live, intent.ID, "awaiting_acknowledgement")
	lead := slice2JoinWorkspace(live, slice2Base, "lead", "example-lead", "example-mapped").Intent
	var roleApproval struct{ Approval restoreApproval }
	live.post("project/configure", live.operator, restoreFields{
		"action": "approve_intent", "project": slice2Project, "intent": lead.ID, "role": "lead",
	}, &roleApproval)

	restored := resetSlice2HTTP(live)
	assertRestoreIntentState(restored, intent.ID, "cancelled")
	if approvals := restoreApprovals(restored); len(approvals) != 1 || approvals[0].ID != roleApproval.Approval.ID || approvals[0].Kind != "intent" {
		t.Fatalf("remaining approvals = %+v, want only the role approval", approvals)
	}
	restored.send("POST", "/v1/project/configure", restored.operator, "example-approve-cancelled", restoreFields{
		"action": "approve_workspace", "project": slice2Project, "intent": intent.ID,
	}, contract.CodeStateConflict, nil)
}

// Restore revokes the original base. Re-enable only this fixture credential
// after checking revocation, so HTTP probes can address the same base-scoped rows.
// Clearing revocation alone still leaves the credential stale, as shown by
// identity.TestStaleEpochRefusals.
func reenableSlice2TestBase(f *slice2RestoreHTTP, id string) {
	f.t.Helper()
	f.send("POST", "/v1/session/join", slice2Base, "example-revoked-base",
		restoreJoinBody(slice2Project, "worker", "revoked", "revoked-session"), contract.CodeUnauthenticated, nil)
	f.withOwner("identity", func(store *storage.Store, owner *storage.Owned) error {
		return store.Update(func(tx *storage.Tx) error {
			tx.SetNow(f.clock.Now())
			tx.Change(storage.Change{By: "command", Name: "test.seed"})
			bucket := owner.In(tx)
			key := []any{id}
			raw, found, err := bucket.Get("credentials", key)
			if err != nil {
				return err
			}
			if !found {
				f.t.Fatal("fixture base is missing")
			}
			var row map[string]json.RawMessage
			if err := json.Unmarshal(raw, &row); err != nil {
				return err
			}
			epoch, err := tx.IdentityEpoch()
			if err != nil {
				return err
			}
			encodedEpoch, err := json.Marshal(epoch)
			if err != nil {
				return err
			}
			row["epoch"] = encodedEpoch
			row["revoked_at"] = json.RawMessage("null")
			return bucket.PutRecord("credentials", key, row)
		})
	})
}

func TestRestoreSlice2RestartsWorkspaceFirstUse(t *testing.T) {
	live := newSlice2RestoreHTTP(t)
	live.publish(slice2Project)
	baseID := registerSlice2Base(live, slice2Base)
	first := slice2JoinWorkspace(live, slice2Base, "worker", "example-first", "example-old-workspace")
	live.post("governance/acknowledge", slice2Base, restoreFields{"intent": first.Intent.ID, "digest": first.Policy.Digest}, nil)
	old := restoreApprovals(live)
	if len(old) != 1 || old[0].ApprovedBy != "first_use" {
		t.Fatalf("pre-restore approvals = %+v, want one first-use mapping", old)
	}

	restored := resetSlice2HTTP(live)
	reenableSlice2TestBase(restored, baseID)
	next := slice2JoinWorkspace(restored, slice2Base, "worker", "example-next", "example-new-workspace")
	mappings := restoreApprovals(restored)
	if next.Intent.State != "awaiting_acknowledgement" || len(mappings) != 1 ||
		mappings[0].ID == old[0].ID || mappings[0].BoundTo != next.Intent.ID ||
		mappings[0].ApprovedBy != "first_use" || mappings[0].Reference != "example-new-workspace" {
		t.Fatalf("post-restore state = %s, approvals = %+v, want one new first-use mapping", next.Intent.State, mappings)
	}
}

func TestRestoreSlice2ClearsAcknowledgements(t *testing.T) {
	live := newSlice2RestoreHTTP(t)
	digests := live.publish(slice2Project)
	const reg, name = "example-ack-registration", "example-ack-worker"
	live.post("identity/issue", live.operator, restoreIssue(reg), nil)
	session := live.join(reg, name, slice2Project, "worker", digests["worker"])
	const scope = "program:example-program"
	var program struct{ Program struct{ Digest string } }
	live.post("program/configure", live.operator, restoreFields{
		"program": "example-program", "projects": []string{slice2Project}, "directives": []string{"Example directive."},
	}, &program)
	live.post("governance/acknowledge", name+"-session", restoreFields{"scope": scope, "digest": program.Program.Digest}, nil)
	countAcks := func(f *slice2RestoreHTTP) int {
		t.Helper()
		count := 0
		requireStageB(t, f.store.View(func(tx *storage.Tx) error {
			page, err := tx.InspectRecords("membership/acknowledgements", "", 100)
			for _, row := range page.Items {
				if strings.HasPrefix(row.ID, session+"/") {
					count++
				}
			}
			return err
		}))
		return count
	}
	if count := countAcks(live); count != 2 {
		t.Fatalf("pre-restore acknowledgements = %d, want 2", count)
	}

	restored := resetSlice2HTTP(live)
	restored.send("GET", "/v1/governance/inspect", name+"-session", "", nil, contract.CodeUnauthenticated, nil)
	if count := countAcks(restored); count != 0 {
		t.Fatalf("post-restore acknowledgements = %d, want 0", count)
	}
	const freshReg, freshName = "example-fresh-registration", "example-fresh-worker"
	restored.post("identity/issue", restored.operator, restoreIssue(freshReg), nil)
	restored.join(freshReg, freshName, slice2Project, "worker", digests["worker"])
	var inspected struct{ Digest string }
	restored.send("GET", "/v1/governance/inspect?scope="+scope, freshName+"-session", "", nil, contract.CodeOK, &inspected)
	if inspected.Digest != program.Program.Digest {
		t.Fatal("restore changed the program digest")
	}
}

func TestRestoreSlice2ClearsLockoutsAndFailureCounters(t *testing.T) {
	live := newSlice2RestoreHTTP(t)
	const path = "/v1/controller/status"
	for range 5 {
		live.send("GET", path, "example-unknown", "", nil, contract.CodeUnauthenticated, nil)
	}
	live.send("GET", path, live.operator, "", nil, contract.CodeBusy, nil)
	// Seed a separate peer below the threshold and verify its count is also removed.
	other := request("GET", path, "", "example-unknown")
	other.RemoteAddr = lockoutPeer + ":1234"
	assertRefusal(t, respond(live.handler, other), "controller.status", contract.Refuse(contract.CodeUnauthenticated))
	restored := resetSlice2HTTP(live)
	requireStageB(t, restored.store.View(func(tx *storage.Tx) error {
		stats, err := tx.FamilyStats()
		for _, stat := range stats {
			if stat.Name == "identity/lockouts" && stat.Records != 0 {
				t.Errorf("%d authentication failure records survived restore", stat.Records)
			}
		}
		return err
	}))
	restored.send("GET", path, restored.operator, "", nil, contract.CodeOK, nil)
}

func restoreMarker(t *testing.T, store *storage.Store) uint64 {
	t.Helper()
	var marker uint64
	requireStageB(t, store.View(func(tx *storage.Tx) error {
		var err error
		marker, err = tx.LastRestoreGeneration()
		return err
	}))
	return marker
}

func TestRestoreSlice2D20BaseExceptions(t *testing.T) {
	live := newSlice2RestoreHTTP(t)
	baseID := registerSlice2Base(live, slice2Base)
	live.post("project/configure", live.operator, restoreFields{"action": "create", "project": slice2Project}, nil)
	expiry := core.Expiry{SessionLeaseSeconds: 60, HeartbeatSeconds: 10, RetirementSeconds: 120,
		ObservationIntervalSeconds: 10, HandoverLeaseSeconds: 30, JoinIntentSeconds: 60, LaunchJoinSeconds: 30, StallNotBegunSeconds: 20}
	exception := func(name, scope, grant, effect string) restoreFields {
		return restoreFields{"name": name, "scope": scope, "rule": restoreFields{"grant": grant, "effect": effect},
			"valid_until": contract.FormatTime(live.clock.Now().Add(time.Hour))}
	}
	policy := restoreFields{
		"schema_version": 2, "project": slice2Project, "source": restoreFields{"name": "spec-kitty", "revision": "1"},
		"roles":  []core.RoleEntry{{Role: "worker", Limit: 4, Capacity: 2, Instructions: "Example instructions.", Grants: []string{"respond"}}},
		"expiry": expiry,
		"exceptions": []restoreFields{
			exception("example-allow", "base:"+baseID, "send", "allow"),
			exception("example-deny", "base:"+baseID, "respond", "deny"),
			exception("example-project", "project", "roster", "allow"),
			exception("example-role", "role:worker", "observe", "allow"),
		},
	}
	publish := func(f *slice2RestoreHTTP) {
		t.Helper()
		var plan struct {
			Digest   string `json:"project_digest"`
			Revision int    `json:"expected_revision"`
		}
		f.send("POST", "/v1/governance/plan", f.operator, "", restoreFields{"export": policy}, contract.CodeOK, &plan)
		f.post("governance/publish", f.operator, restoreFields{
			"export": policy, "approved_digest": plan.Digest, "expected_revision": plan.Revision,
		}, nil)
	}
	mint := func(f *slice2RestoreHTTP, ref string) string {
		t.Helper()
		joined := slice2JoinWorkspace(f, slice2Base, "worker", ref, "example-workspace")
		f.post("governance/acknowledge", slice2Base, restoreFields{"intent": joined.Intent.ID, "digest": joined.Policy.Digest}, nil)
		return ref + "-session"
	}
	checkGrants := func(f *slice2RestoreHTTP, bearer string, want ...string) {
		t.Helper()
		var data struct{ Grants []string }
		f.send("GET", "/v1/governance/inspect", bearer, "", nil, contract.CodeOK, &data)
		slices.Sort(data.Grants)
		if !slices.Equal(data.Grants, want) {
			t.Errorf("effective grants = %v, want %v", data.Grants, want)
		}
	}

	publish(live)
	checkGrants(live, mint(live, "example-before"), "observe", "roster", "send")
	before := generation(t, live.store)
	restored := resetSlice2HTTP(live)
	if got := restoreMarker(t, restored.store); got != before+1 || got != generation(t, restored.store) {
		t.Errorf("restore marker = %d, want committed reset generation %d", got, before+1)
	}
	reenableSlice2TestBase(restored, baseID)
	session := mint(restored, "example-after")
	checkGrants(restored, session, "observe", "roster")
	publish(restored)
	checkGrants(restored, session, "observe", "roster", "send")
}

func TestRestoreSlice2DenyBeatsProjectAllow(t *testing.T) {
	for _, order := range []string{"deny-first", "allow-first"} {
		t.Run(order, func(t *testing.T) {
			live := newSlice2RestoreHTTP(t)
			baseID := registerSlice2Base(live, slice2Base)
			live.post("project/configure", live.operator, restoreFields{"action": "create", "project": slice2Project}, nil)

			now := live.clock.Now()
			denyUntil := now.Add(5 * time.Second)
			deny := restoreFields{
				"name": "example-base-deny-send", "scope": "base:" + baseID,
				"rule": restoreFields{"grant": "send", "effect": "deny"}, "valid_until": contract.FormatTime(denyUntil),
			}
			allow := restoreFields{
				"name": "example-project-allow-send", "scope": "project",
				"rule": restoreFields{"grant": "send", "effect": "allow"}, "valid_until": contract.FormatTime(now.Add(30 * time.Second)),
			}
			exceptions := []restoreFields{deny, allow}
			if order == "allow-first" {
				slices.Reverse(exceptions)
			}
			policy := restoreFields{
				"schema_version": 2, "project": slice2Project,
				"source": restoreFields{"name": "example-charter-export", "revision": "example-rev-1"},
				"roles":  []core.RoleEntry{{Role: "worker", Limit: 4, Capacity: 2, Instructions: "Example instructions.", Grants: []string{"respond"}}},
				"expiry": core.Expiry{
					SessionLeaseSeconds: 60, HeartbeatSeconds: 10, RetirementSeconds: 120, ObservationIntervalSeconds: 10,
					HandoverLeaseSeconds: 30, JoinIntentSeconds: 60, LaunchJoinSeconds: 30, StallNotBegunSeconds: 20,
				},
				"exceptions": exceptions,
			}
			var plan struct {
				Digest   string `json:"project_digest"`
				Revision int    `json:"expected_revision"`
			}
			live.send("POST", "/v1/governance/plan", live.operator, "", restoreFields{"export": policy}, contract.CodeOK, &plan)
			live.post("governance/publish", live.operator, restoreFields{
				"export": policy, "approved_digest": plan.Digest, "expected_revision": plan.Revision,
			}, nil)

			restored := resetSlice2HTTP(live)
			reenableSlice2TestBase(restored, baseID)
			mint := func(base, ref string) (string, string) {
				t.Helper()
				joined := slice2JoinWorkspace(restored, base, "worker", ref, "example-workspace")
				var ack struct{ Session core.SessionView }
				restored.post("governance/acknowledge", base, restoreFields{"intent": joined.Intent.ID, "digest": joined.Policy.Digest}, &ack)
				if ack.Session.ID == "" {
					t.Fatalf("join for %s did not yield a session", ref)
				}
				return ack.Session.ID, joined.Policy.Digest
			}
			const peerBase = "example-recipient-base"
			registerSlice2Base(restored, peerBase)
			recipient, _ := mint(peerBase, "example-recipient")
			const senderRef = "example-sender"
			const bearer = senderRef + "-session"
			sender, deniedDigest := mint(slice2Base, senderRef)

			body, err := json.Marshal(restoreFields{
				"schema_version": 1, "project": slice2Project, "session": sender,
				"kind": "question", "to": []string{recipient}, "body": "Example question.",
			})
			requireStageB(t, err)
			send := func(key string) *httptest.ResponseRecorder {
				req := request("POST", "/v1/message/send", string(body), bearer)
				req.Header.Set("Idempotency-Key", key)
				return respond(restored.handler, req)
			}
			assertRefusal(t, send("example-deny-live"), "message.send", forbidden("send"))

			restored.clock.at = denyUntil
			// The expired deny restores the grant; stale standing does not refuse (AD-4).
			if sent := send("example-deny-expired"); sent.Code != http.StatusCreated {
				t.Fatalf("send after deny expiry returned HTTP %d", sent.Code)
			}
			var inspected struct{ Digest string }
			restored.send("GET", "/v1/governance/inspect", bearer, "", nil, contract.CodeOK, &inspected)
			if inspected.Digest == "" || inspected.Digest == deniedDigest {
				t.Fatal("deny expiry did not yield a new effective digest")
			}
			restored.post("governance/acknowledge", bearer, restoreFields{"scope": "project", "digest": inspected.Digest}, nil)
			sent := send("example-acknowledged-expiry")
			var result struct{ Code contract.Code }
			requireStageB(t, json.Unmarshal(sent.Body.Bytes(), &result))
			if sent.Code != http.StatusCreated || result.Code != contract.CodeOK {
				t.Fatalf("send after acknowledgement returned HTTP %d, code %s", sent.Code, result.Code)
			}
		})
	}
}
