package validate

import (
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
)

func TestDelegationExemptsLocalCodeCoverage(t *testing.T) {
	dir := copyBase(t)
	replaceIn(t, dir, "catalogue.json", `"codes": [`, `"codes": [{"code":"uncovered"},`)
	requireSingleFinding(t, validateDir(dir, Options{}).Errors, "catalogue.json", "7", "/codes",
		`catalogue code "uncovered" is not covered`)

	writeTestFile(t, dir, load.CoverageDelegationFile, `[{"code":"uncovered","owner":"missing-contracts"}]`)
	if got := validateDir(dir, Options{}).Errors; len(got) != 0 {
		t.Fatalf("got %v, want no findings for standalone package", got)
	}

	writeTestFile(t, dir, load.CoverageDelegationFile, `[
		{"code":"uncovered","owner":"missing-contracts"},
		{"code":"misspelled","owner":"missing-contracts"}
	]`)
	requireSingleFinding(t, validateDir(dir, Options{}).Errors, load.CoverageDelegationFile, "7", "/1/code",
		`delegated code "misspelled" is absent from the local catalogue`)
}
