package governance

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"
	"testing"
)

func TestCanonicalPolicyDigests(t *testing.T) {
	const expiry = `{"handover_lease_seconds":4,"heartbeat_seconds":2,"join_intent_seconds":120,"launch_join_seconds":4,"observation_interval_seconds":2,"retirement_seconds":12,"session_lease_seconds":6,"stall_not_begun_seconds":8}`
	const lead = `{"capacity":0,"grants":["send","respond","assign","roster","remove","reconcile","observe"],"instructions":"Example lead instructions.","limit":1,"needs_approval":true,"role":"lead"}`
	const reviewer = `{"capacity":0,"grants":[],"instructions":"Example reviewer instructions.","limit":1,"needs_approval":false,"role":"reviewer"}`
	const worker = `{"capacity":2,"grants":["send","respond","work","observe","wake","reconcile"],"instructions":"Example worker instructions.","limit":3,"needs_approval":false,"role":"worker"}`
	const rolePolicy = `{"expiry":` + expiry + `,"project":"example-project","role":` + lead + `,"schema_version":1}`
	const projectPolicy = `{"expiry":` + expiry + `,"project":"example-project","roles":[` + lead + `,` + reviewer + `,` + worker + `],"schema_version":1}`

	raw := fixtureExport(t)
	compiled := compile(t, raw)
	// Captured from the unchanged slice-1 implementation before republication.
	const pinned = "896d9777a96a606b6a7c08fe342bc4dc3bf1e4e3c82c1f455154451363b7b9e2"
	if compiled.ProjectDigest != pinned {
		t.Fatalf("slice-1 digest = %s, want %s", compiled.ProjectDigest, pinned)
	}
	if want := fmt.Sprintf("%x", sha256.Sum256([]byte(rolePolicy))); compiled.RoleDigests[0] != (RoleDigest{Role: "lead", Digest: want}) {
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
