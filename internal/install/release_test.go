package install

import (
	"encoding/json"
	"errors"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func assertReleaseRefusal(t *testing.T, err error, code contract.Code) *contract.Refusal {
	t.Helper()
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != code {
		t.Fatalf("error = %v, want %s", err, code)
	}
	return refusal
}

func releaseFixtureManifest(binary []byte) releaseManifest {
	return releaseManifest{
		SchemaVersion: 1,
		Version:       "1.12.3-rc.1",
		StoreFormat:   3,
		Artefacts: []releaseArtefact{{
			OS: runtime.GOOS, Arch: runtime.GOARCH, File: "agent-bus-release.exe",
			Size: int64(len(binary)), SHA256: releaseDigest(binary),
		}},
	}
}

func marshalReleaseFixture(t *testing.T, manifest releaseManifest) []byte {
	t.Helper()
	raw, err := json.Marshal(manifest)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func TestReleaseManifest(t *testing.T) {
	manifest := releaseFixtureManifest([]byte("release bytes"))
	manifest.Commit = strings.Repeat("a", 40)
	manifest.Artefacts[0].Size = maxArtefactSize
	raw := marshalReleaseFixture(t, manifest)
	got, err := decodeReleaseManifest(raw)
	if err != nil || !reflect.DeepEqual(got, manifest) {
		t.Fatalf("decode = %+v, %v", got, err)
	}
	for _, tc := range []struct {
		name, old, new string
	}{
		{"version trailing dot", `"1.12.3-rc.1"`, `"1.12.3-rc."`},
		{"version too long", `"1.12.3-rc.1"`, `"1000000.12.3"`},
		{"schema version", `"schema_version":1`, `"schema_version":2`},
		{"duplicate key", `"schema_version":1`, `"schema_version":1,"schema_version":1`},
		{"unknown key", `"schema_version":1`, `"schema_version":1,"other":1`},
		{"invalid commit", `"commit":"` + manifest.Commit + `"`, `"commit":null`},
		{"store format", `"store_format":3`, `"store_format":0`},
		{"size above cap", `"size":268435456`, `"size":268435457`},
		{"size zero", `"size":268435456`, `"size":0`},
		{"digest uppercase", manifest.Artefacts[0].SHA256, strings.ToUpper(manifest.Artefacts[0].SHA256)},
		{"bad platform", `"os":"` + runtime.GOOS + `"`, `"os":"freebsd"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := decodeReleaseManifest([]byte(strings.Replace(string(raw), tc.old, tc.new, 1)))
			assertReleaseRefusal(t, err, contract.CodeReleaseInvalid)
		})
	}
	for _, name := range []string{"CoN.txt", "PRN", "aux.tar.gz", "nul.EXE", "COM9.x", "lpt1", "binary.", "binary ", "../binary", "one/two", `one\two`} {
		t.Run(name, func(t *testing.T) {
			manifest := releaseFixtureManifest([]byte("release bytes"))
			manifest.Artefacts[0].File = name
			_, err := decodeReleaseManifest(marshalReleaseFixture(t, manifest))
			assertReleaseRefusal(t, err, contract.CodeReleaseInvalid)
		})
	}
	manifest.Artefacts = append(manifest.Artefacts, manifest.Artefacts[0])
	_, err = decodeReleaseManifest(marshalReleaseFixture(t, manifest))
	assertReleaseRefusal(t, err, contract.CodeReleaseInvalid)
}

func TestReleasePlatformAndOrdering(t *testing.T) {
	manifest := releaseFixtureManifest([]byte("release bytes"))
	_, err := manifest.artefactFor("freebsd", "amd64")
	refusal := assertReleaseRefusal(t, err, contract.CodeUnsupported)
	want := map[string][]string{"supported": {runtime.GOOS + "/" + runtime.GOARCH}}
	if !reflect.DeepEqual(refusal.Data, want) {
		t.Fatalf("unsupported data = %v, want %v", refusal.Data, want)
	}
	for _, tc := range []struct {
		a, b string
		want int
	}{
		{"2.0.0", "11.0.0", -1},
		{"1.20.0", "1.3.9", 1},
		{"1.3.09", "1.003.9", 0},
		{"1.3.9-rc.1", "1.3.9", -1},
		{"1.3.9", "1.3.9-rc.2", 1},
		{"1.3.9-rc.1", "1.3.9-rc.2", -1},
	} {
		if got := compareReleaseVersions(tc.a, tc.b); got != tc.want {
			t.Errorf("compare(%q, %q) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestTrustedReleaseIDAndPrune(t *testing.T) {
	for _, tc := range []struct {
		version, want string
	}{
		{"1.12.3", "1.12.3-0123456789ab"},
		{"1.12.3-rc.1", "1.12.3-rc.1-0123456789ab"},
	} {
		release := trustedRelease{
			Manifest:       releaseManifest{Version: tc.version},
			ManifestSHA256: "0123456789ab" + strings.Repeat("c", 52),
		}
		if id := release.ID(); id != tc.want || !pruneReleaseID(id) {
			t.Errorf("release ID = %q, want prunable ID %q", id, tc.want)
		}
		for _, suffix := range []string{"0123456789a", "0123456789abc", "0123456789aB", "0123456789ag"} {
			if pruneReleaseID(tc.version + "-" + suffix) {
				t.Errorf("prune accepted invalid digest suffix %q", suffix)
			}
		}
	}
}
