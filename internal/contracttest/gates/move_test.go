package gates

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var movedVectors = strings.Fields(`
	seat-configure seat-decisions seat-workspace-approval seat-overlap seat-late-dispatch seat-report-guards seat-stale-launch-ack
	sr-unchanged sr-negative-wake sr-stale-wake sr-hold-epoch sr-case-g sr-release-uncertain sr-launch-taken sr-remove-busy-seat sr-claim-paused
	st-h
	ho-case-f ho-guards ho-uncertain ho-retry-same-key ho-reconcile-scope
	start-happy start-launch-boundary start-launch-account-required start-overlap start-attempt start-attempt-paused start-paused
	start-no-multiplexer start-provider-logged-out start-workspace-unusable start-probe-denied start-workspace-unset start-unknown-seat
	start-consent-pending start-hint-held start-attempt-competing
	st-c2 st-i
	join-launch-wrong-principal
`)

func readVectorIDs(root, dir string, failures *[]string) map[string]string {
	ids := make(map[string]string)
	walkFiles(root, dir, failures, func(path string) {
		if !strings.HasSuffix(path, ".json") {
			return
		}
		data, ok := readFile(root, path, failures)
		if !ok {
			return
		}
		var suite struct {
			Vectors []struct{ ID string }
		}
		if err := json.Unmarshal(data, &suite); err != nil {
			*failures = append(*failures, path+": invalid vector JSON")
			return
		}
		for _, vector := range suite.Vectors {
			if _, duplicate := ids[vector.ID]; duplicate {
				*failures = append(*failures, path+": duplicate vector id")
			}
			ids[vector.ID] = path
		}
	})
	return ids
}

func checkMoves(root string) []string {
	var failures []string
	retained := readVectorIDs(root, sliceOne+"/vectors", &failures)
	deferred := readVectorIDs(root, sliceFour+"/vectors", &failures)
	for _, id := range movedVectors {
		if path, exists := retained[id]; exists {
			failures = append(failures, path+": moved vector left in slice 1: "+id)
		}
		if _, exists := deferred[id]; !exists {
			failures = append(failures, sliceFour+"/vectors: missing moved vector "+id)
		}
		delete(deferred, id)
	}
	for _, path := range deferred {
		failures = append(failures, path+": unexpected slice-4 vector")
	}
	const fixture = "/vectors/fixtures/seated.json"
	if _, err := os.Lstat(filepath.Join(root, sliceOne+fixture)); !errors.Is(err, os.ErrNotExist) {
		failures = append(failures, sliceOne+fixture+": deferred fixture still present or inaccessible")
	}
	if info, err := os.Stat(filepath.Join(root, sliceFour+fixture)); err != nil || !info.Mode().IsRegular() {
		failures = append(failures, sliceFour+fixture+": missing deferred fixture")
	}
	return failures
}

func TestMoves(t *testing.T) {
	checkRealTree(t, checkMoves)
	checkControl(t, checkMoves, "moves", "moved vector left in slice 1: seat-configure")
}
