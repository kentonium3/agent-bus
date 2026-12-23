package governance

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
)

func TestCanonicalPolicyDigests(t *testing.T) {
	const expiry = `{"handover_lease_seconds":4,"heartbeat_seconds":2,"join_intent_seconds":120,"launch_join_seconds":4,"observation_interval_seconds":2,"retirement_seconds":12,"session_lease_seconds":6,"stall_not_begun_seconds":8}`
	const lead = `{"capacity":0,"grants":["send","respond","assign","roster","remove","reconcile","observe"],"instructions":"Example lead instructions.","limit":1,"needs_approval":true,"role":"lead"}`
	const reviewer = `{"capacity":0,"grants":[],"instructions":"Example reviewer instructions.","limit":1,"needs_approval":false,"role":"reviewer"}`
	const worker = `{"capacity":2,"grants":["send","respond","work","observe","wake","reconcile"],"instructions":"Example worker instructions.","limit":3,"needs_approval":false,"role":"worker"}`
	// D95: a role digest excludes the expiry object; the project digest keeps it.
	const rolePolicy = `{"project":"example-project","role":` + lead + `,"schema_version":1}`
	const projectPolicy = `{"expiry":` + expiry + `,"project":"example-project","roles":[` + lead + `,` + reviewer + `,` + worker + `],"schema_version":1}`

	raw := fixtureExport(t)
	compiled := compile(t, raw)
	// Captured from the unchanged slice-1 implementation before republication.
	const pinned = "896d9777a96a606b6a7c08fe342bc4dc3bf1e4e3c82c1f455154451363b7b9e2"
	if compiled.ProjectDigest != pinned {
		t.Fatalf("slice-1 digest = %s, want %s", compiled.ProjectDigest, pinned)
	}
	if want := fmt.Sprintf("%x", sha256.Sum256([]byte(rolePolicy))); compiled.RoleDigests[0] != (RoleDigest{Role: "lead", Digest: want}) || !strings.HasPrefix(want, "5fada2aa") {
		t.Fatalf("lead digest = %+v, want %s", compiled.RoleDigests[0], want)
	}
	if want := fmt.Sprintf("%x", sha256.Sum256([]byte(projectPolicy))); compiled.ProjectDigest != want {
		t.Fatalf("project digest = %s, want %s", compiled.ProjectDigest, want)
	}
	var policy policyExport
	if err := json.Unmarshal(raw, &policy); err != nil {
		t.Fatal(err)
	}
	slices.Reverse(policy.Roles)
	policy.Source.Revision = "example-revision"
	reordered := compile(t, marshal(t, policy))
	if reordered.ProjectDigest != compiled.ProjectDigest || !slices.Equal(reordered.RoleDigests, compiled.RoleDigests) {
		t.Fatal("role order or source affected digests")
	}
	// An omitted inactivity member must preserve existing digests and still monitor begun work.
	for _, tc := range []struct {
		name    string
		seconds int
		found   bool
		want    int
	}{
		{"absent policy defaults", 0, false, 3600},
		{"omitted member defaults without digest churn", 0, true, 3600},
		{"explicit threshold", 90, true, 90},
	} {
		t.Run(tc.name, func(t *testing.T) {
			candidate := policy
			candidate.Expiry.StallInactiveSeconds = tc.seconds
			if got := core.InactiveSeconds(candidate.Expiry, tc.found); got != tc.want {
				t.Fatalf("inactive seconds = %d, want %d", got, tc.want)
			}
			got := compile(t, marshal(t, candidate))
			if (got.ProjectDigest == compiled.ProjectDigest) != (tc.seconds == 0) {
				t.Fatal("inactivity member changed digest incorrectly")
			}
		})
	}
	// Commitment thresholds (commitments WP01) are optional expiry members.
	for _, tc := range []struct {
		name  string
		set   func(*core.Expiry)
		valid bool
	}{
		// Risk: a missing omitempty changes every digest and notifies every holder.
		{"omitted commitment members keep the digest", func(*core.Expiry) {}, true},
		// Risk: the shape rejects a member the contract publishes.
		{"all commitment members accepted", func(e *core.Expiry) {
			e.CommitmentWindowSeconds, e.CommitmentUnresponsiveWindows, e.CommitmentAbandonedSeconds = 3600, 100, 86400
			e.CommitmentAwayLimitSeconds, e.LeadAbsentSeconds = 259200, 600
		}, true},
		// Risk: an out-of-range threshold is stored.
		{"unresponsive windows above 100 refused", func(e *core.Expiry) { e.CommitmentUnresponsiveWindows = 101 }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			candidate := policy
			tc.set(&candidate.Expiry)
			got, err := (SpecKittyExport{}).Compile(marshal(t, candidate))
			if (err == nil) != tc.valid {
				t.Fatalf("compile error = %v, want valid %v", err, tc.valid)
			}
			if tc.valid && (got.ProjectDigest == compiled.ProjectDigest) != (candidate.Expiry == policy.Expiry) {
				t.Fatal("commitment members changed digest incorrectly")
			}
		})
	}
	changedRole := policy.Roles[0].Role
	policy.Roles[0].Instructions += " Example change."
	changed := compile(t, marshal(t, policy))
	if changed.ProjectDigest == compiled.ProjectDigest {
		t.Fatal("project digest did not change")
	}
	for i, role := range changed.RoleDigests {
		if (role != compiled.RoleDigests[i]) != (role.Role == changedRole) {
			t.Errorf("unexpected digest change for %s", role.Role)
		}
	}
}

// Risk: a timer setting invalidates instruction acknowledgement (FR-001, D95),
// or dropping timers from acknowledgement also drops them from the approval binding.
func TestTimerOnlyChangeKeepsAcknowledgementDigests(t *testing.T) {
	var policy policyExport
	if err := json.Unmarshal(fixtureExport(t), &policy); err != nil {
		t.Fatal(err)
	}
	policy.Version = 2
	policy.Exceptions = []policyException{{
		Name: "example-exception", Scope: "role:worker", Rule: exceptionRuleData{Grant: "assign", Effect: "allow"},
		ValidUntil: contract.FormatTime(sampleTime.Add(time.Hour)),
	}}
	digests := func(policy policyExport) (Compiled, string) {
		t.Helper()
		compiled := compile(t, marshal(t, policy))
		i := slices.IndexFunc(policy.Roles, func(role core.RoleEntry) bool { return role.Role == "worker" })
		view, err := effective(policy, policy.Roles[i], "c-"+strings.Repeat("1", 26), sampleTime, 1, 0)
		if err != nil {
			t.Fatal(err)
		}
		return compiled, view.Digest
	}
	before, beforeEffective := digests(policy)
	fields := reflect.TypeFor[core.Expiry]()
	for i := range fields.NumField() {
		t.Run(fields.Field(i).Name, func(t *testing.T) {
			changed := policy
			reflect.ValueOf(&changed.Expiry).Elem().Field(i).SetInt(int64(reflect.ValueOf(policy.Expiry).Field(i).Int() + 7))
			got, gotEffective := digests(changed)
			if !slices.Equal(got.RoleDigests, before.RoleDigests) || gotEffective != beforeEffective {
				t.Fatal("a timer-only change altered an acknowledgement digest")
			}
			if got.ProjectDigest == before.ProjectDigest {
				t.Fatal("the project (approval) digest no longer covers the timer")
			}
		})
	}
	// Control: a live exception change still changes the effective digest.
	policy.Exceptions[0].Rule.Grant = "remove"
	if _, got := digests(policy); got == beforeEffective {
		t.Fatal("an exception change left the effective digest unchanged")
	}
}

// Risk guarded (AD-11, C-8): the repo list enters an acknowledgement digest
// and every seat is asked to acknowledge again, or it misses the approval
// digest and an operator approves a list they never saw.
func TestRepoListEntersOnlyTheApprovalDigest(t *testing.T) {
	digests := func(export map[string]any) (Compiled, string) {
		t.Helper()
		raw := marshal(t, export)
		var policy policyExport
		if err := json.Unmarshal(raw, &policy); err != nil {
			t.Fatal(err)
		}
		i := slices.IndexFunc(policy.Roles, func(role core.RoleEntry) bool { return role.Role == "worker" })
		view, err := effective(policy, policy.Roles[i], "c-"+strings.Repeat("1", 26), sampleTime, 1, 0)
		if err != nil {
			t.Fatal(err)
		}
		return compile(t, raw), view.Digest
	}
	before, beforeEffective := digests(handWrittenExport(t))
	// An empty list is no list, so adding the member alone moves nothing.
	if empty, _ := digests(handWrittenExport(t, []map[string]any{}...)); empty.ProjectDigest != before.ProjectDigest {
		t.Fatal("an empty repo list changed the project digest")
	}
	zeta := map[string]any{"repo": "example-org/zeta", "agents_md": "AGENTS.md"}
	listed, listedEffective := digests(handWrittenExport(t, zeta))
	moved, _ := digests(handWrittenExport(t, map[string]any{"repo": "example-org/zeta", "agents_md": "docs/AGENTS.md"}))
	if listed.ProjectDigest == before.ProjectDigest || moved.ProjectDigest == listed.ProjectDigest {
		t.Fatal("the project (approval) digest does not cover the repo list")
	}
	if !slices.Equal(listed.RoleDigests, before.RoleDigests) || listedEffective != beforeEffective {
		t.Fatal("the repo list altered an acknowledgement digest")
	}
	// The acknowledgement input itself carries no repo member, whatever is listed.
	var policy policyExport
	if err := json.Unmarshal(listed.Policy, &policy); err != nil || len(policy.Repos) != 1 {
		t.Fatalf("stored repos = %+v, err = %v", policy.Repos, err)
	}
	if _, has := acknowledgementFields(policy)["repos"]; has {
		t.Fatal("the acknowledgement fields carry the repo list")
	}
	alpha := map[string]any{"repo": "example-org/alpha", "agents_md": "AGENTS.md"}
	if a, b := compile(t, marshal(t, handWrittenExport(t, zeta, alpha))), compile(t, marshal(t, handWrittenExport(t, alpha, zeta))); a.ProjectDigest != b.ProjectDigest {
		t.Fatal("the order the repos were written in changed the project digest")
	}
}
