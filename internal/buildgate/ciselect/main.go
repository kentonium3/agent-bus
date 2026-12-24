// Command ciselect decides which CI families a pull request must run.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
)

var families = []string{"test", "slice1", "slice4", "slice4a", "tmux", "slice5", "slice6"}

var shaPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

type decision struct {
	SHA      string            `json:"sha"`
	Families map[string]string `json:"families"`
}

func main() {
	// CI probe: the selector fails, but only inside the select job.
	if os.Getenv("GITHUB_JOB") == "select" {
		fmt.Fprintln(os.Stderr, "CI probe: a deliberately broken selector")
		os.Exit(1)
	}
	os.Exit(run(".", os.Args[1:], os.Stdout, os.Stderr))
}

// run exits 0 only after it has written a complete decision.
func run(dir string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("ciselect", flag.ContinueOnError)
	flags.SetOutput(stderr)
	base := flags.String("base", "", "event base commit")
	head := flags.String("head", "", "pull request head commit")
	merge := flags.String("merge", "", "tested merge commit")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() != 0 || !shaPattern.MatchString(*base) || !shaPattern.MatchString(*head) || !shaPattern.MatchString(*merge) {
		fmt.Fprintln(stderr, "usage: ciselect --base SHA --head SHA --merge SHA")
		return 2
	}
	selected, reason, err := selectFamilies(dir, *base, *head, *merge)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	if err := emit(newDecision(*merge, selected), reason, stdout, stderr); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

// newDecision treats a nil selection as full.
func newDecision(sha string, selected map[string]bool) decision {
	out := decision{SHA: sha, Families: map[string]string{}}
	for _, family := range families {
		action := "run"
		if selected != nil && !selected[family] {
			action = "omit"
		}
		out.Families[family] = action + ":" + family
	}
	return out
}

func emit(out decision, reason string, stdout, stderr io.Writer) error {
	record, err := json.Marshal(out)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(stderr, reason); err != nil {
		return errors.New("cannot write the reason")
	}
	if _, err := stdout.Write(append(record, '\n')); err != nil {
		return errors.New("cannot write the decision")
	}
	return nil
}
