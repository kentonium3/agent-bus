package gates

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
)

const (
	supersededPinPath    = "testdata/frozen-superseded-d109.txt"
	supersededPinComment = "# Frozen vectors whose expectations D109 (away and resume) supersedes: id, then the SHA-256 of the vector.\n" +
		"# Add or remove an id by hand with its reason in the commit; refresh digests with\n" +
		"# go test ./internal/contracttest/gates -run TestFrozenSupersededPins -update-frozen-superseded\n"
)

//go:embed testdata/frozen-superseded-d109.txt
var supersededPins string

var updateSupersededFlag = flag.Bool("update-frozen-superseded", false, "rewrite the digests of the D109 superseded-vector pins")

// D109 changes what a lapse does, so the frozen expectations of the listed
// vectors no longer hold field by field. A listed vector skips the field
// comparison and is held to the digest of its whole body instead: any later
// edit to it still fails until the pin is refreshed on purpose.
func supersededD109() map[string]string {
	pins := make(map[string]string)
	for _, line := range strings.Split(supersededPins, "\n") {
		if fields := strings.Fields(line); len(fields) == 2 && !strings.HasPrefix(line, "#") {
			pins[fields[0]] = fields[1]
		}
	}
	return pins
}

func frozenVectorDigest(vector map[string]any) string {
	body, _ := json.Marshal(vector)
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// checkSupersededD109 reports whether id is pinned, and records a failure when
// the current vector differs from its pin.
func checkSupersededD109(id string, current map[string]any, failures *[]string) bool {
	want, pinned := supersededD109()[id]
	if pinned && frozenVectorDigest(current) != want {
		*failures = append(*failures, "frozen vector "+id+": changed from its D109 pin; refresh with -update-frozen-superseded")
	}
	return pinned
}

func TestFrozenSupersededPins(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	var failures []string
	testdata := filepath.Join(root, "internal", "contracttest", "gates", "testdata")
	sliceOneBaseline, _ := frozenDocuments(filepath.Join(testdata, "pre-slice-2"), true, &failures)
	sliceFiveBaseline, _ := frozenDocuments(filepath.Join(testdata, "pre-slice-5-integration"), true, &failures)
	sliceOneNow, _ := frozenDocuments(filepath.Join(root, sliceOne), false, &failures)
	sliceFiveNow, _ := frozenDocuments(filepath.Join(root, sliceFive), false, &failures)
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	pins := supersededD109()
	ids := make([]string, 0, len(pins))
	for id := range pins {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var out strings.Builder
	out.WriteString(supersededPinComment)
	for _, id := range ids {
		var current map[string]any
		switch {
		case sliceOneBaseline[id] != nil:
			current = sliceOneNow[id]
		case sliceFiveBaseline[id] != nil:
			current = sliceFiveNow[id]
		default:
			t.Errorf("%s: not a frozen vector; only a frozen vector can be pinned", id)
			continue
		}
		if current == nil {
			t.Errorf("%s: missing from the current package", id)
			continue
		}
		fmt.Fprintf(&out, "%s %s\n", id, frozenVectorDigest(current))
	}
	if *updateSupersededFlag && !t.Failed() {
		if err := os.WriteFile(filepath.Join(testdata, filepath.Base(supersededPinPath)), []byte(out.String()), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	if out.String() != supersededPins && !t.Failed() {
		t.Errorf("%s is stale or not in canonical order; refresh with -update-frozen-superseded", supersededPinPath)
	}
}

// Risk: a pinned vector could drift unnoticed once it leaves the field comparison.
func TestFrozenSupersededPinRejectsDrift(t *testing.T) {
	pins := supersededD109()
	if len(pins) == 0 {
		t.Skip("no pinned vector")
	}
	var failures []string
	for id := range pins {
		if !checkSupersededD109(id, map[string]any{"id": id, "steps": []any{}}, &failures) {
			t.Fatalf("%s: not treated as pinned", id)
		}
		want := []string{"frozen vector " + id + ": changed from its D109 pin; refresh with -update-frozen-superseded"}
		if !slices.Equal(failures, want) {
			t.Fatalf("failures = %q, want %q", failures, want)
		}
		break
	}
	if checkSupersededD109("control-id", nil, &failures) {
		t.Fatal("an unlisted vector was treated as pinned")
	}
}
