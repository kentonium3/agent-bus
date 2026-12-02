package contract

import (
	"maps"
	"slices"
	"testing"
)

func TestCatalogueCodes(t *testing.T) {
	expected := []Code{CodeOK, CodeUnchanged, CodeUsageInvalid, CodeRequestInvalid, CodeRequestTooLarge, CodeVersionUnsupported, CodeMethodNotAllowed, CodeUnsupported, CodeConfirmationRequired, CodeInterrupted, CodeCredentialMissing, CodeInsecureEndpoint, CodeUnauthenticated, CodeSessionExpired, CodeForbidden, CodeNotMember, CodeRootNotFound, CodeNotFound, CodeStateConflict, CodeRetryKeyReused, CodeBusy, CodeRecipientUnknown, CodeRoleVacant, CodeReplyTargetInvalid, CodeApprovalStale, CodeAcknowledgementRequired, CodePrerequisiteMissing, CodeUnsafeLocation, CodeRecordCorrupt, CodeMigrationRequired, CodeChoiceRequired, CodeOutcomeUnknown, CodeBusUnreachable, CodeResponseInvalid, CodeRedirectRefused, CodeResponseTooLarge, CodeCouldNotCheck, CodeOperatorStopped, CodeChannelNotReady, CodeInternalError,
		CodeRestartRequired, CodeApprovalRequired, CodeDowngradeRefused, CodeNoPreviousRelease, CodePreviousReleaseIncomplete, CodeReleaseInvalid, CodeReleaseUntrusted, CodeStagingFailed, CodeStagingIOFailed, CodeUpdateIncomplete, CodePostSwitchCheckFailed, CodeRollbackUnverified, CodeSourceUnreachable,
		WarnScopeNotFound, WarnKindSynonym, WarnWakeNotObserved, WarnSeatStateChanged, WarnNoEligibleCandidate}
	slices.Sort(expected)
	actual := slices.Sorted(maps.Keys(catalogue))
	if !slices.Equal(expected, actual) {
		t.Fatalf("codes = %v, want %v", actual, expected)
	}
}
