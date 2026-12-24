package gates

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// D63, D69–D71, D74 and D79 pin the Slice 4 vectors to their exact suites.
var sliceFourVectors = map[string]string{
	"seat-entry.json": `
		entry-format-six
		entry-configure
		entry-role-grant
		entry-attended
		entry-process
		entry-mode
		entry-pins
		entry-provision
		entry-profile
		entry-policy-repos
		entry-questions
		entry-credential
		entry-list
		entry-unready
		entry-consent
		entry-restart
		entry-repo-unknown
		entry-foreign-directory
		entry-live-adoption
		entry-adopt-attended
		entry-live-new
		entry-attended-preflight
		entry-question-access
		entry-question-busy
		entry-seated-mismatch
		entry-terminal-required
		entry-admission`,
	"hosted.json": `
		hc-seat-configure-reopen hc-switch-disabled hc-switch-refused hc-switch-unsafe hc-status-reopen hc-hosted-preflight
		hc-hosted-transport-pairing hc-hosted-pairing-restore hc-launch-lost-reply hc-launch-lookup-reopen hc-hosted-create-closed-control
		hc-hosted-create-open-control hc-hosted-origin-mismatch hc-hosted-re-pair-required`,
	"cli-start.json": `
		start-happy start-launch-boundary start-launch-account-required start-overlap start-attempt start-attempt-paused start-paused
		start-no-multiplexer start-provider-logged-out start-workspace-unusable start-probe-denied start-workspace-unset start-unknown-seat
		start-consent-pending start-hint-held start-attempt-competing`,
	"commitments-seat.json": "commitment-create-seat roster-commitments", // Commitments WP02, WP07 (D104): seat-owned commitments need seat operations.
	"handover.json":         "ho-case-f ho-guards ho-uncertain ho-retry-same-key ho-reconcile-scope ho-program-excluded",
	"join.json":             "join-launch-wrong-principal",
	"seat-acceptance.json": `
		accept-occupied-process-exited accept-occupied-probe-stale accept-occupied-probe-future accept-stop-scope
		accept-stop-not-found accept-stop-stale-launch accept-menu-order accept-menu-fallback accept-stop-lost-reply-replacement
		accept-start-abandonment-receipt accept-start-stop-receipt accept-waiter-exit-deadline accept-waiting-cli-abandonment
		accept-waiting-cli-stop accept-menu-select-cli accept-resume-capacity-and-title`,
	"seat-pipeline.json": `
		seat-http-pipeline seat-cli-usage seat-cli-server-error seat-cli-transport seat-cli-trust seat-cli-interrupt-control
		seat-http-retry-key-conflict seat-status-not-member seat-status-session-expired seat-cli-probe-unknown`,
	"seat-ready.json": `
		sr-unchanged sr-negative-wake sr-stale-wake sr-hold-epoch sr-case-g sr-release-uncertain roster-away-seated sr-launch-taken sr-remove-busy-seat sr-claim-paused`,
	// D122: one fixed test per adoption vector. adopt-wire-codes is parked.
	"seat-adoption.json": `
		adopt-session-credential adopt-format adopt-server adopt-restart adopt-client adopt-recovery-start adopt-seat-add
		adopt-secret-scan adopt-wire-codes`,
	"seat.json": `
		seat-configure seat-decisions seat-workspace-approval seat-overlap seat-late-dispatch seat-report-guards seat-stale-launch-ack`,
	"store-seat.json": "st-h",
	"store.json":      "st-c2 st-i",
	"wake-wait.json":  "wake-status-ack-saving", // D113: the saving state needs the relay request barrier, which only this slice's vector schema allows.
}

// D121 turns entry-restart and entry-mode on. Its attended adoption case is
// parked as entry-adopt-attended until agent-bus#338.
var parkedSliceFourVectors = strings.Fields(`
	entry-attended
	entry-pins
	entry-provision
	entry-profile
	entry-questions
	entry-credential
	entry-list
	entry-unready
	entry-consent
	entry-live-adoption
	entry-adopt-attended
	entry-attended-preflight
	entry-question-access
	entry-question-busy
	adopt-wire-codes
`)

type vectorLocation struct {
	path string
	ci   *bool
}

type schemaStep struct {
	RequestSchema string `json:"request_schema"`
	Expect        struct{ Schema string }
	Store         struct{ Records []struct{ Schema string } }
	Harness       struct{ Args struct{ Steps []schemaStep } }
}

func (s schemaStep) referencesParkedSchema() bool {
	const parked = "urn:agent-bus:contract:parked."
	return strings.HasPrefix(s.RequestSchema, parked) || strings.HasPrefix(s.Expect.Schema, parked) ||
		slices.ContainsFunc(s.Store.Records, func(record struct{ Schema string }) bool { return strings.HasPrefix(record.Schema, parked) }) ||
		slices.ContainsFunc(s.Harness.Args.Steps, schemaStep.referencesParkedSchema)
}

func readVectorIDs(root, dir string, failures *[]string) map[string]string {
	ids := make(map[string]string)
	for id, location := range readVectorLocations(root, dir, failures) {
		ids[id] = location.path
	}
	return ids
}

func readVectorLocations(root, dir string, failures *[]string) map[string]vectorLocation {
	locations := make(map[string]vectorLocation)
	walkFiles(root, dir, failures, func(path string) {
		if !strings.HasSuffix(path, ".json") {
			return
		}
		data, ok := readFile(root, path, failures)
		if !ok {
			return
		}
		var suite struct {
			Vectors []struct {
				ID    string
				CI    *bool
				Steps []schemaStep
			}
		}
		if err := json.Unmarshal(data, &suite); err != nil {
			*failures = append(*failures, path+": invalid vector JSON")
			return
		}
		for _, vector := range suite.Vectors {
			if _, duplicate := locations[vector.ID]; duplicate {
				*failures = append(*failures, path+": duplicate vector id")
			}
			locations[vector.ID] = vectorLocation{path, vector.CI}
			if (vector.CI == nil || *vector.CI) && slices.ContainsFunc(vector.Steps, schemaStep.referencesParkedSchema) {
				*failures = append(*failures, path+": active vector "+vector.ID+" references a parked schema")
			}
		}
	})
	return locations
}

func checkMoves(root string) []string {
	var failures []string
	retained := readVectorIDs(root, sliceOne+"/vectors", &failures)
	vectors := readVectorLocations(root, sliceFour+"/vectors", &failures)
	for suite, ids := range sliceFourVectors {
		wantPath := sliceFour + "/vectors/" + suite
		for _, id := range strings.Fields(ids) {
			if path, exists := retained[id]; exists {
				failures = append(failures, path+": moved vector left in slice 1: "+id)
			}
			location, exists := vectors[id]
			switch {
			case !exists:
				failures = append(failures, wantPath+": missing slice-4 vector "+id)
			case location.path != wantPath:
				failures = append(failures, location.path+": vector "+id+" belongs in "+wantPath)
			default:
				active := !slices.Contains(parkedSliceFourVectors, id)
				if location.ci == nil || *location.ci != active {
					failures = append(failures, fmt.Sprintf("%s: vector %s requires ci: %t", wantPath, id, active))
				}
			}
			delete(vectors, id)
		}
	}
	for id, location := range vectors {
		failures = append(failures, location.path+": unexpected slice-4 vector "+id)
	}
	const fixture = "/vectors/fixtures/seated.json"
	if _, err := os.Lstat(filepath.Join(root, sliceOne+fixture)); !errors.Is(err, os.ErrNotExist) {
		failures = append(failures, sliceOne+fixture+": deferred fixture still present or inaccessible")
	}
	if info, err := os.Stat(filepath.Join(root, sliceFour+fixture)); err != nil || !info.Mode().IsRegular() {
		failures = append(failures, sliceFour+fixture+": missing deferred fixture")
	}
	slices.Sort(failures)
	return failures
}

func TestMoves(t *testing.T) {
	checkRealTree(t, checkMoves)
	root := copySliceOne(t)
	// Reuse the small Slice 1 control to put an old moved ID back.
	retained := sliceOne + "/vectors/control.json"
	source := filepath.Join("testdata", "moves", retained)
	data, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, retained), data, 0o644); err != nil {
		t.Fatal(err)
	}
	copyFrozenPackage(t, root, sliceFour)
	const suite = sliceFour + "/vectors/seat-pipeline.json"
	editFrozenVector(t, root, sliceFour, "vectors/seat-pipeline.json", "seat-http-pipeline", "seat-unknown", false)
	want := []string{
		retained + ": moved vector left in slice 1: seat-configure",
		suite + ": missing slice-4 vector seat-http-pipeline",
		suite + ": unexpected slice-4 vector seat-unknown",
	}
	if got := checkMoves(root); !slices.Equal(got, want) {
		t.Fatalf("failures = %q, want %q", got, want)
	}
}
