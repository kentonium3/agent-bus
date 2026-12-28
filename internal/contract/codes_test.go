package contract

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

func TestCatalogueCodes(t *testing.T) {
	expected := []Code{CodeOK, CodeUnchanged, CodeUsageInvalid, CodeRequestInvalid, CodeRequestTooLarge, CodeVersionUnsupported, CodeMethodNotAllowed, CodeUnsupported, CodeConfirmationRequired, CodeInterrupted, CodeCredentialMissing, CodeInsecureEndpoint, CodeUnauthenticated, CodeSessionExpired, CodeForbidden, CodeNotMember, CodeRootNotFound, CodeNotFound, CodeStateConflict, CodeRetryKeyReused, CodeBusy, CodeRecipientUnknown, CodeRoleVacant, CodeReplyTargetInvalid, CodeApprovalStale, CodeAcknowledgementRequired, CodePrerequisiteMissing, CodeDisabled, CodeUnsafeLocation, CodeRecordCorrupt, CodeMigrationRequired, CodeChoiceRequired, CodeOutcomeUnknown, CodeBusUnreachable, CodeResponseInvalid, CodeRedirectRefused, CodeResponseTooLarge, CodeCouldNotCheck, CodeOperatorStopped, CodeChannelNotReady, CodeConversationHeld, CodeHandshakeTimeout, CodeChannelAnswerStale, CodeChannelAnswerNotConsumed, CodeWorkspaceUnknown, CodeWorkspaceMissing, CodeWorkspaceMismatch, CodeWorkspaceExists, CodeRepoUnknown, CodeSessionLive, CodeAdminSettingsInvalid, CodeAdminSettingsMissing, CodeAdminSettingInExport, CodeRoleOwnerAmbiguous, CodeInternalError,
		CodeRestartRequired, CodeApprovalRequired, CodeDowngradeRefused, CodeNoPreviousRelease, CodePreviousReleaseIncomplete, CodeProtectedPathUnsafe, CodeReleaseInvalid, CodeReleaseUntrusted, CodeStagingFailed, CodeStagingIOFailed, CodeUpdateIncomplete, CodePostSwitchCheckFailed, CodeRollbackUnverified, CodeSourceUnreachable, CodeServiceUnavailable, CodeServiceUnverified, CodeControllerUnmanaged,
		CodeLeaseNotHeld, WarnScopeNotFound, WarnKindSynonym, WarnWakeNotObserved, WarnSeatStateChanged, WarnNoEligibleCandidate, WarnAcknowledgementStale, WarnWorkspaceUnverified}
	expected = append(expected, CodeRePairRequired, CodeAcknowledgementUnsettled, CodeSeatNameTooLong, CodeLocationNotWritable)
	expected = append(expected, joinOutcomeCodes...)
	slices.Sort(expected)
	actual := slices.Sorted(maps.Keys(catalogue))
	if !slices.Equal(expected, actual) {
		t.Fatalf("codes = %v, want %v", actual, expected)
	}
}

// D113 fixes the row and its text.
func TestAcknowledgementUnsettledCatalogue(t *testing.T) {
	row := lookup(CodeAcknowledgementUnsettled)
	if row.Status != "refused" || row.Exit != 2 || !row.Retry || row.HTTP != nil || row.Owner != "lifecycle" ||
		Message(CodeAcknowledgementUnsettled) != "The acknowledgement for this conversation is not finished on this machine." ||
		NextStepText(CodeAcknowledgementUnsettled) != "Run the command if one is given. Otherwise wait. attach continues by itself." {
		t.Errorf("unexpected acknowledgement_unsettled catalogue row: %+v", row)
	}
}

func TestUnknownCatalogueCode(t *testing.T) {
	defer func() {
		if got := recover(); got != Code("unknown catalogue code: example-unknown") {
			t.Errorf("panic = %v", got)
		}
	}()
	lookup("example-unknown")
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

func TestHostedRefusalCatalogue(t *testing.T) {
	disabled := lookup(CodeDisabled)
	if disabled.Status != "refused" || disabled.Exit != 2 || disabled.Retry || disabled.Owner != "any" ||
		!slices.Equal(disabled.HTTP, []int{409}) ||
		Message(CodeDisabled) != "The feature is turned off by configuration." ||
		NextStepText(CodeDisabled) != "Enable it with the command in `next_step.command`, if the operator agrees." {
		t.Errorf("unexpected disabled catalogue row: %+v", disabled)
	}
	if ExitCode(CodeUnsafeLocation) != 2 || !slices.Equal(lookup(CodeUnsafeLocation).HTTP, []int{500}) {
		t.Error("unsafe_location must use CLI exit 2 and explicit HTTP 500")
	}
	// Risk: the client-local refusal of D136 gains an HTTP status, a retry or another owner.
	row := lookup(CodeLocationNotWritable)
	if row.Status != "refused" || row.Exit != 2 || row.Retry || row.Owner != "cli" || row.HTTP != nil {
		t.Errorf("unexpected location_not_writable catalogue row: %+v", row)
	}
}

// The ten outcomes of the operator join form (D134).
var joinOutcomeCodes = []Code{CodeJoinFormUnavailable, CodeJoinCancelled, CodeJoinDeclined, CodeJoinNotAccepting, CodeJoinChoiceInvalid,
	CodeJoinChoiceStale, CodeJoinChoiceConflict, CodeJoinFormBusy, CodeJoinAlreadyJoined, CodeJoinAcknowledgeUnexpected}

// Risk: a join outcome reaches the model without a fixed message or next
// step, or reads as success, so the model has to decide what happened (NFR-001).
func TestJoinOutcomeCatalogue(t *testing.T) {
	if len(joinOutcomeCodes) != 10 {
		t.Fatalf("got %d join outcome codes, want 10", len(joinOutcomeCodes))
	}
	for _, code := range joinOutcomeCodes {
		row := lookup(code)
		if row.Status != "refused" || row.Exit != 2 || row.HTTP != nil || row.Owner != "lifecycle" ||
			row.Message == "" || NextStepText(code) == "" || !strings.HasPrefix(string(code), "join_") {
			t.Errorf("unexpected catalogue row for %s: %+v", code, row)
		}
	}
	// The envelope allows 300 characters, so the list of pairs goes in data.pairs.
	if Message(CodeJoinNotAccepting) != "No project is accepting more agents." {
		t.Errorf("join_not_accepting message = %q", Message(CodeJoinNotAccepting))
	}
}
