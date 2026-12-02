package install

import (
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestInstallApprovalDigest(t *testing.T) {
	root := "/example/bus"
	sha := strings.Repeat("a", 64)
	plan := approvalPlan{
		Operation:   applyOperation,
		InstallRoot: "/example/install",
		Scope:       installScope{Kind: "binary+store", BusRoot: &root},
		Store:       &storeStamp{Format: 2, Generation: 10, Hat: "example", BusOrigin: "https://bus.example.test"},
		Release: planRelease{ID: "1.1.0-aaaaaaaaaaaa", Version: "1.1.0", StoreFormat: 3,
			ManifestSHA256: sha, ArtefactSHA256: sha, Source: "github:v1.1.0"},
		From:         &releaseRef{ReleaseID: "1.0.0-aaaaaaaaaaaa", ManifestSHA256: sha},
		TargetFormat: 3,
		Steps:        []string{"stage", "switch", "migrate", "check"},
	}
	const canonical = `{"from":{"manifest_sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","release_id":"1.0.0-aaaaaaaaaaaa"},"install_root":"/example/install","operation":"install.apply","release":{"artefact_sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","id":"1.1.0-aaaaaaaaaaaa","manifest_sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","source":"github:v1.1.0","store_format":3,"version":"1.1.0"},"scope":{"bus_root":"/example/bus","kind":"binary+store"},"steps":["stage","switch","migrate","check"],"store":{"bus_origin":"https://bus.example.test","format":2,"generation":10,"hat":"example"},"target_format":3}`
	digest, err := digestPlan(plan)
	if err != nil || digest != releaseDigest([]byte(canonical)) {
		t.Fatalf("digest = %q, %v", digest, err)
	}
	data := planData{Plan: digestedPlan{plan, digest}}
	_, err = checkPlanApproval(data, digest, false)
	assertReleaseRefusal(t, err, contract.CodeApprovalRequired)
	_, err = checkPlanApproval(data, "", true)
	assertReleaseRefusal(t, err, contract.CodeApprovalRequired)
	if _, err := checkPlanApproval(data, digest, true); err != nil {
		t.Fatal(err)
	}
	root = "/example/other"
	data.Plan.Digest, err = digestPlan(plan)
	if err != nil {
		t.Fatal(err)
	}
	_, err = checkPlanApproval(data, digest, true)
	assertReleaseRefusal(t, err, contract.CodeApprovalStale)
}
