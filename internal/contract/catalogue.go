package contract

import (
	_ "embed"
	"encoding/json"
	"slices"
)

//go:embed catalogue.json
var catalogueJSON []byte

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

func loadCatalogue() map[Code]entry {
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
	for _, code := range []Code{CodeOK, CodeUnchanged, CodeUsageInvalid, CodeRequestInvalid, CodeRequestTooLarge, CodeVersionUnsupported, CodeMethodNotAllowed, CodeUnsupported, CodeConfirmationRequired, CodeInterrupted, CodeCredentialMissing, CodeInsecureEndpoint, CodeUnauthenticated, CodeSessionExpired, CodeForbidden, CodeNotMember, CodeRootNotFound, CodeNotFound, CodeStateConflict, CodeRetryKeyReused, CodeBusy, CodeRecipientUnknown, CodeRoleVacant, CodeReplyTargetInvalid, CodeApprovalStale, CodePrerequisiteMissing, CodeUnsafeLocation, CodeRecordCorrupt, CodeMigrationRequired, CodeChoiceRequired, CodeOutcomeUnknown, CodeBusUnreachable, CodeResponseInvalid, CodeRedirectRefused, CodeResponseTooLarge, CodeCouldNotCheck, CodeInternalError, WarnScopeNotFound, WarnKindSynonym, WarnWakeNotObserved, WarnSeatStateChanged, WarnNoEligibleCandidate} {
		if known[code].Code == "" {
			panic("missing catalogue code: " + code)
		}
	}
	return known
}

func lookup(code Code) entry {
	row, ok := catalogue[code]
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

// LookupNextStepText returns the catalogue text and whether the code is known.
func LookupNextStepText(code Code) (string, bool) {
	row, known := catalogue[code]
	if row.NextStep == nil {
		return "", known
	}
	return *row.NextStep, known
}
func HTTPStatuses(code Code) []int { return slices.Clone(lookup(code).HTTP) }
func ExitCode(code Code) int       { return lookup(code).Exit }
