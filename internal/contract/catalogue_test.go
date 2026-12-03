package contract

import (
	"bytes"
	"os"
	"slices"
	"testing"
)

func TestCatalogueCopy(t *testing.T) {
	data, err := os.ReadFile("../../docs/design/slice-1-contracts/catalogue.json")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(data, catalogueJSON) {
		t.Fatal("embedded catalogue differs from contract")
	}
}

func TestInstallCatalogue(t *testing.T) {
	for _, tc := range []struct {
		code   Code
		status string
		exit   int
		http   []int
		retry  bool
	}{
		{CodeRestartRequired, "ok", 0, nil, false},
		{CodeApprovalRequired, "refused", 2, []int{409}, false},
		{CodeDowngradeRefused, "refused", 2, nil, false},
		{CodeNoPreviousRelease, "refused", 2, nil, false},
		{CodePreviousReleaseIncomplete, "refused", 2, nil, false},
		{CodeProtectedPathUnsafe, "refused", 2, nil, false},
		{CodeReleaseInvalid, "refused", 2, nil, false},
		{CodeReleaseUntrusted, "refused", 2, nil, false},
		{CodeStagingFailed, "refused", 2, nil, false},
		{CodeStagingIOFailed, "refused", 2, nil, true},
		{CodeUpdateIncomplete, "uncertain", 3, nil, false},
		{CodePostSwitchCheckFailed, "refused", 2, nil, false},
		{CodeRollbackUnverified, "uncertain", 3, nil, false},
		{CodeSourceUnreachable, "uncertain", 3, nil, true},
	} {
		t.Run(string(tc.code), func(t *testing.T) {
			row := lookup(tc.code)
			if row.Status != tc.status || row.Exit != tc.exit || !slices.Equal(row.HTTP, tc.http) ||
				row.Retry != tc.retry || row.Owner != "install" {
				t.Errorf("unexpected catalogue row: %+v", row)
			}
		})
	}
}
