package governance

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

const (
	canonicalLead     = `{"grants":["send","respond","assign","roster","remove","reconcile","observe"],"instructions":"Example lead instructions.","needs_approval":true,"role":"lead"}`
	canonicalReviewer = `{"grants":[],"instructions":"Example reviewer instructions.","needs_approval":false,"role":"reviewer"}`
	canonicalWorker   = `{"grants":["send","respond","work","observe","wake","reconcile"],"instructions":"Example worker instructions.","needs_approval":false,"role":"worker"}`
)

func sha(text string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(text))) }

// Risk: a digest covers something other than the team rules, so an admin
// value or the export version changes an approval or an acknowledgement.
func TestCanonicalPolicyDigests(t *testing.T) {
	// A version 3 export without exceptions or programs states digest version 1.
	const rolePolicy = `{"project":"example-project","role":` + canonicalLead + `,"schema_version":1}`
	const projectPolicy = `{"project":"example-project","roles":[` + canonicalLead + `,` + canonicalReviewer + `,` + canonicalWorker + `],"schema_version":1}`

	raw := fixtureExport(t)
	compiled := compile(t, raw)
	if want := sha(rolePolicy); compiled.RoleDigests[0] != (RoleDigest{Role: "lead", Digest: want}) {
		t.Fatalf("lead digest = %+v, want %s", compiled.RoleDigests[0], want)
	}
	if want := sha(projectPolicy); compiled.ProjectDigest != want {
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

// Risk: version 3 falls outside the version 2 rule, so exceptions and program
// directives leave every digest and a changed exception stales nobody (AD-8).
func TestVersion3DigestsKeepExceptionsAndPrograms(t *testing.T) {
	var policy policyExport
	if err := json.Unmarshal(fixtureExport(t), &policy); err != nil {
		t.Fatal(err)
	}
	until := contract.FormatTime(sampleTime.Add(time.Hour))
	policy.Exceptions = []policyException{{Name: "example-exception", Scope: "role:worker", Rule: exceptionRuleData{Grant: "assign", Effect: "allow"}, ValidUntil: until}}
	policy.Programs = []exportProgram{{Program: "example-program", Directives: []string{"Example directive."}}}
	const exception = `{"name":"example-exception","rule":{"effect":"allow","grant":"assign"},"scope":"role:worker","valid_until":"`
	const program = `"programs":[{"directives":["Example directive."],"program":"example-program"}]`
	published := `{"exceptions":[` + exception + until + `"}],` + program + `,"project":"example-project","role":` + canonicalWorker + `,"schema_version":2}`
	compiled := compile(t, marshal(t, policy))
	if got := compiled.RoleDigests[2]; got != (RoleDigest{Role: "worker", Digest: sha(published)}) {
		t.Fatalf("published worker digest = %+v, want the version 2 form with exceptions and programs", got)
	}
	effectiveDigest := func(policy policyExport, at time.Time) string {
		t.Helper()
		i := slices.IndexFunc(policy.Roles, func(role PolicyRole) bool { return role.Role == "worker" })
		view, err := effective(policy, policy.Roles[i], "c-"+strings.Repeat("1", 26), at, 1, 0)
		if err != nil {
			t.Fatal(err)
		}
		return view.Digest
	}
	// The effective digest covers the live exception with its grant applied,
	// and not the program directives, which have their own standing.
	withGrant := strings.Replace(canonicalWorker, `"reconcile"]`, `"reconcile","assign"]`, 1)
	live := `{"exceptions":[` + exception + until + `"}],"project":"example-project","role":` + withGrant + `,"schema_version":2}`
	if got := effectiveDigest(policy, sampleTime); got != sha(live) {
		t.Fatalf("effective digest = %s, want the version 2 form with the live exception", got)
	}
	// Once it expires the role is back on its version 1 digest.
	expired := `{"project":"example-project","role":` + canonicalWorker + `,"schema_version":1}`
	if got := effectiveDigest(policy, sampleTime.Add(2*time.Hour)); got != sha(expired) {
		t.Fatalf("effective digest after expiry = %s, want the version 1 form", got)
	}
	changed := policy
	changed.Exceptions = []policyException{policy.Exceptions[0]}
	changed.Exceptions[0].Rule.Grant = "remove"
	if effectiveDigest(changed, sampleTime) == effectiveDigest(policy, sampleTime) {
		t.Fatal("an exception change left the effective digest unchanged")
	}
}

// Risk: a digest made after the cutover equals one made before it, so an
// approval or an acknowledgement of the old policy passes for the new one
// (review question 2). The old forms always covered a role's limit and
// capacity, and the project digest also covered the timers.
func TestNoDigestEqualsOneFromBeforeTheCutover(t *testing.T) {
	compiled := compile(t, fixtureExport(t))
	oldLead := strings.Replace(canonicalLead, `{"grants"`, `{"capacity":0,"grants"`, 1)
	oldLead = strings.Replace(oldLead, `"needs_approval"`, `"limit":1,"needs_approval"`, 1)
	// Captured from the build before D112; the fixture then stated these values.
	const pinnedOldLead = "5fada2aa2187d05ec776e483f7604eb59d1039f901169ab65f47637359442a33"
	if got := sha(`{"project":"example-project","role":` + oldLead + `,"schema_version":1}`); got != pinnedOldLead {
		t.Fatalf("the old lead form hashes to %s, want the pinned %s", got, pinnedOldLead)
	}
	const pinnedOldProject = "896d9777a96a606b6a7c08fe342bc4dc3bf1e4e3c82c1f455154451363b7b9e2"
	for _, digest := range append([]RoleDigest{{Role: "project", Digest: compiled.ProjectDigest}}, compiled.RoleDigests...) {
		if digest.Digest == pinnedOldLead || digest.Digest == pinnedOldProject {
			t.Errorf("%s digest equals one from before the cutover", digest.Role)
		}
	}
	// The same holds for every policy, not just the fixture: the role form has
	// no limit member to hash, so no value of it can be reproduced.
	raw := marshal(t, PolicyRole{Role: "lead", Grants: []string{}})
	if strings.Contains(string(raw), "limit") || strings.Contains(string(raw), "capacity") {
		t.Fatalf("the hashed role form carries an admin value: %s", raw)
	}
	if raw := marshal(t, policyExport{}); strings.Contains(string(raw), "expiry") {
		t.Fatalf("the hashed policy form carries the timers: %s", raw)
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
		i := slices.IndexFunc(policy.Roles, func(role PolicyRole) bool { return role.Role == "worker" })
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
