package install

import (
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestInstallPlanPinNormalization(t *testing.T) {
	source, raw := directoryReleaseFixture(t, []byte("release bytes"))
	digest := releaseDigest(raw)
	options := map[string]string{
		"install-root": tempInstallRoot(t),
		"source":       source,
		"sha256":       strings.ToUpper(digest),
	}
	data, release, err := buildInstallPlan(t.Context(), options)
	if err != nil {
		t.Fatal(err)
	}
	if release.ManifestSHA256 != digest || data.Plan.Release.ManifestSHA256 != digest {
		t.Fatalf("release pin = %q, plan pin = %q, want %q", release.ManifestSHA256, data.Plan.Release.ManifestSHA256, digest)
	}

	for _, pin := range []string{digest[:63], ""} {
		options["sha256"] = pin
		_, _, err := buildInstallPlan(t.Context(), options)
		assertReleaseRefusal(t, err, contract.CodeUsageInvalid)
	}
}
