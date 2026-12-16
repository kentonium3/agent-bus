package match

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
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
	if exp.StderrCode != nil {
		return Result{}, matchStderrCode(exp, res, opt)
	}
	if exp.Exit == nil {
		return Result{}, Mismatch{"/exit", "expected CLI exit code missing"}
	}
	if res.Exit != *exp.Exit {
		return Result{}, Mismatch{"/exit", resultMismatch("CLI exit code differs", *exp.Exit, res.Exit, res.Stdout, opt.Catalogue)}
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

func resultMismatch(prefix string, expected, actual int, body []byte, catalogue *model.Catalogue) string {
	reason := fmt.Sprintf("%s (expected %d, actual %d", prefix, expected, actual)
	var reply struct {
		Code     string          `json:"code"`
		NextStep json.RawMessage `json:"next_step"`
	}
	if json.Unmarshal(body, &reply) != nil || reply.Code == "" {
		return reason + ")"
	}
	// Only emit values from the package catalogue. A target can put arbitrary
	// data into any envelope field, including next_step.command.
	code, text := "<redacted>", ""
	if catalogue != nil {
		if entry, known := catalogue.Code(reply.Code); known {
			code = entry.Code
			if entry.NextStep != nil {
				text = *entry.NextStep
			}
		}
	}
	reason += "; code=" + code
	if len(reply.NextStep) != 0 {
		var step struct{ Text string }
		switch {
		case bytes.Equal(reply.NextStep, []byte("null")):
			reason += "; next_step=null"
		case text != "" && json.Unmarshal(reply.NextStep, &step) == nil && step.Text == text:
			reason += "; next_step=" + strconv.Quote(text)
		default:
			reason += "; next_step=<redacted>"
		}
	}
	return reason + ")"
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

// matchStderrCode checks a refusal reported before any protocol output: the
// expected exit, nothing on stdout, and a stderr line "agent-bus: <code>: ...".
func matchStderrCode(exp Expectation, res CLIResult, opt Options) error {
	code := *exp.StderrCode
	if opt.Catalogue != nil {
		if _, known := opt.Catalogue.Code(code); !known {
			return Mismatch{"/stderr_code", "stderr_code is not in the catalogue"}
		}
	}
	if exp.Exit == nil || res.Exit != *exp.Exit {
		want := -1
		if exp.Exit != nil {
			want = *exp.Exit
		}
		return Mismatch{"/exit", fmt.Sprintf("CLI exit code differs (expected %d, actual %d)", want, res.Exit)}
	}
	if exp.StdoutEmpty != nil && *exp.StdoutEmpty && len(res.Stdout) != 0 {
		return Mismatch{"/stdout_empty", "expected no stdout"}
	}
	prefix := []byte("agent-bus: " + code + ":")
	for line := range bytes.Lines(res.Stderr) {
		if bytes.HasPrefix(line, prefix) {
			return nil
		}
	}
	return Mismatch{"/stderr_code", "no stderr line reports the expected code"}
}
