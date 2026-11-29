package match

import (
	"bytes"
	"strconv"
	"time"
)

// CLIResult holds process status, output, elapsed time, and the runner's
// killed and stdout-closed observations.
type CLIResult struct {
	Exit         int
	Stdout       []byte
	Stderr       []byte
	Killed       bool
	StdoutClosed bool
	Elapsed      time.Duration
}

// MatchCLI checks the killed, stdout-closed, or JSON stdout expectation.
// Normal stdout must contain one JSON document followed by one newline.
func MatchCLI(exp Expectation, res CLIResult, env Env, opt Options) (Result, error) {
	if err := checkElapsed(exp.ElapsedMinSeconds, res.Elapsed); err != nil {
		return Result{}, err
	}
	if exp.Killed != nil && *exp.Killed {
		if !res.Killed {
			return Result{}, Mismatch{"/killed", "process was not killed"}
		}
		return Result{}, StderrNotContains(res.Stderr, exp.StderrNotContains)
	}
	if exp.StdoutClosed != nil && *exp.StdoutClosed {
		if exp.Exit == nil || *exp.Exit != 1 || res.Exit != 1 || !res.StdoutClosed {
			return Result{}, Mismatch{"/stdout_closed", "expected exit 1 with stdout closed"}
		}
		return Result{}, nil
	}
	if exp.Exit == nil {
		return Result{}, Mismatch{"/exit", "expected CLI exit code missing"}
	}
	if res.Exit != *exp.Exit {
		return Result{}, Mismatch{"/exit", "CLI exit code differs"}
	}
	if err := StderrNotContains(res.Stderr, exp.StderrNotContains); err != nil {
		return Result{}, err
	}
	doc, ok := bytes.CutSuffix(res.Stdout, []byte("\n"))
	if !ok || len(doc) == 0 || len(bytes.Trim(doc, " \t\r\n")) != len(doc) {
		return Result{}, Mismatch{"/stdout", "expected one JSON document followed by one newline"}
	}
	return MatchBody(exp, doc, env, opt)
}

// StderrNotContains implements stderr_not_contains and stderr_assert.
// On a hit the diagnostic gives the zero-based needle index.
func StderrNotContains(stderr []byte, needles []string) error {
	for i, needle := range needles {
		if bytes.Contains(stderr, []byte(needle)) {
			return Mismatch{indexPointer("/stderr_not_contains", i), "forbidden stderr entry at index " + strconv.Itoa(i)}
		}
	}
	return nil
}
