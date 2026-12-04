//go:build hostedintegration && (linux || darwin)

package contract

const CodeRePairRequired Code = "re_pair_required"

func init() {
	next := "Re-pair with T3."
	integrationCatalogue = map[Code]entry{
		CodeRePairRequired: {Code: CodeRePairRequired, Status: "refused", Exit: ExitCode(CodeUnauthenticated),
			Message: "The T3 pairing is missing or no longer valid.", NextStep: &next},
	}
}
