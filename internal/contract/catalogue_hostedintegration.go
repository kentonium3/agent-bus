//go:build hostedintegration && (linux || darwin)

package contract

const CodeRePairRequired Code = "re_pair_required"

func init() {
	catalogue[CodeRePairRequired] = entry{Code: CodeRePairRequired, Status: "refused", Exit: ExitCode(CodeUnauthenticated),
		Message: "The T3 pairing is missing or no longer valid.", NextStep: new("Re-pair with T3.")}
}
