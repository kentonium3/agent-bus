package contract

import (
	"maps"
	"slices"
	"testing"
)

func TestCatalogueCodes(t *testing.T) {
	expected := []Code{CodeOK, CodeUnchanged, CodeUsageInvalid, CodeRequestInvalid, CodeRequestTooLarge, CodeVersionUnsupported, CodeMethodNotAllowed, CodeUnsupported, CodeConfirmationRequired, CodeInterrupted, CodeCredentialMissing, CodeInsecureEndpoint, CodeUnauthenticated, CodeSessionExpired, CodeForbidden, CodeNotMember, CodeRootNotFound, CodeNotFound, CodeStateConflict, CodeRetryKeyReused, CodeBusy, CodeRecipientUnknown, CodeRoleVacant, CodeReplyTargetInvalid, CodeApprovalStale, CodeAcknowledgementRequired, CodePrerequisiteMissing, CodeUnsafeLocation, CodeRecordCorrupt, CodeMigrationRequired, CodeChoiceRequired, CodeOutcomeUnknown, CodeBusUnreachable, CodeResponseInvalid, CodeRedirectRefused, CodeResponseTooLarge, CodeCouldNotCheck, CodeOperatorStopped, CodeChannelNotReady, CodeInternalError,
		CodeRestartRequired, CodeApprovalRequired, CodeDowngradeRefused, CodeNoPreviousRelease, CodePreviousReleaseIncomplete, CodeProtectedPathUnsafe, CodeReleaseInvalid, CodeReleaseUntrusted, CodeStagingFailed, CodeStagingIOFailed, CodeUpdateIncomplete, CodePostSwitchCheckFailed, CodeRollbackUnverified, CodeSourceUnreachable, CodeServiceUnavailable, CodeServiceUnverified, CodeControllerUnmanaged,
		WarnScopeNotFound, WarnKindSynonym, WarnWakeNotObserved, WarnSeatStateChanged, WarnNoEligibleCandidate}
	slices.Sort(expected)
	actual := slices.Sorted(maps.Keys(catalogue))
	if !slices.Equal(expected, actual) {
		t.Fatalf("codes = %v, want %v", actual, expected)
	}
}

func TestServiceCatalogue(t *testing.T) {
	for _, want := range []entry{
		{Code: CodeServiceUnavailable, Status: "refused", Exit: 2},
		{Code: CodeServiceUnverified, Status: "uncertain", Exit: 3},
		{Code: CodeControllerUnmanaged, Status: "refused", Exit: 2},
	} {
		got := lookup(want.Code)
		if got.Status != want.Status || got.Exit != want.Exit || got.Retry || got.HTTP != nil || got.Owner != "install" {
			t.Errorf("unexpected catalogue row for %s: %+v", want.Code, got)
		}
	}
}
