package contract

import (
	"encoding/json"
	"slices"

	"github.com/kentonium3/agent-bus/docs/design/slice-1-contracts"
)

var catalogueJSON, catalogueReadError = slice1contracts.FS.ReadFile("catalogue.json")

type entry struct {
	Code     Code
	Status   string
	Exit     int
	HTTP     []int
	Retry    bool
	Message  string
	NextStep *string `json:"next_step"`
	Owner    string
}

var catalogue = loadCatalogue()
var integrationCatalogue map[Code]entry

func loadCatalogue() map[Code]entry {
	if catalogueReadError != nil {
		panic(catalogueReadError)
	}
	var document struct{ Codes, Warnings []entry }
	if err := json.Unmarshal(catalogueJSON, &document); err != nil {
		panic(err)
	}
	known := map[Code]entry{}
	for _, row := range append(document.Codes, document.Warnings...) {
		if row.Code == "" || known[row.Code].Code != "" {
			panic("invalid catalogue code: " + row.Code)
		}
		known[row.Code] = row
	}
	for _, code := range []Code{CodeOK, CodeUnchanged, CodeUsageInvalid, CodeRequestInvalid, CodeRequestTooLarge, CodeVersionUnsupported, CodeMethodNotAllowed, CodeUnsupported, CodeConfirmationRequired, CodeInterrupted, CodeCredentialMissing, CodeInsecureEndpoint, CodeUnauthenticated, CodeSessionExpired, CodeForbidden, CodeNotMember, CodeRootNotFound, CodeNotFound, CodeStateConflict, CodeRetryKeyReused, CodeBusy, CodeRecipientUnknown, CodeRoleVacant, CodeReplyTargetInvalid, CodeApprovalStale, CodeAcknowledgementRequired, CodePrerequisiteMissing, CodeDisabled, CodeUnsafeLocation, CodeRecordCorrupt, CodeMigrationRequired, CodeChoiceRequired, CodeOutcomeUnknown, CodeBusUnreachable, CodeResponseInvalid, CodeRedirectRefused, CodeResponseTooLarge, CodeCouldNotCheck, CodeLeaseNotHeld, CodeOperatorStopped, CodeChannelNotReady, CodeInternalError,
		CodeRestartRequired, CodeApprovalRequired, CodeDowngradeRefused, CodeNoPreviousRelease, CodePreviousReleaseIncomplete, CodeProtectedPathUnsafe, CodeReleaseInvalid, CodeReleaseUntrusted, CodeStagingFailed, CodeStagingIOFailed, CodeUpdateIncomplete, CodePostSwitchCheckFailed, CodeRollbackUnverified, CodeSourceUnreachable,
		WarnScopeNotFound, WarnKindSynonym, WarnWakeNotObserved, WarnSeatStateChanged, WarnNoEligibleCandidate} {
		if known[code].Code == "" {
			panic("missing catalogue code: " + code)
		}
	}
	return known
}

func lookup(code Code) entry {
	row, ok := catalogue[code]
	if !ok {
		row, ok = integrationCatalogue[code]
	}
	if !ok {
		panic("unknown catalogue code: " + code)
	}
	return row
}
func Status(code Code) string  { return lookup(code).Status }
func Message(code Code) string { return lookup(code).Message }
func NextStepText(code Code) string {
	if step := lookup(code).NextStep; step != nil {
		return *step
	}
	return ""
}
func HTTPStatuses(code Code) []int { return slices.Clone(lookup(code).HTTP) }
func ExitCode(code Code) int       { return lookup(code).Exit }
