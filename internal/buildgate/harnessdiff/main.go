// Command harnessdiff compares recordings of the contract harness: two runs of
// the reference and one candidate. It says for every single observation whether
// it is equal. When in doubt it fails. See the README for the rules.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"text/tabwriter"
	"unicode/utf8"
)

const usage = "usage: harnessdiff --reference DIR --reference DIR --candidate DIR --expect FILE --noise FILE"

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// run returns 0 if everything is equal, 1 if something is different,
// undecidable or missing, and 2 for wrong use.
func run(args []string, stdout, stderr io.Writer) int {
	dirs, expect, rules, err := setup(args)
	if err != nil {
		fmt.Fprintf(stderr, "harnessdiff: %v\n%s\n", err, usage)
		return 2
	}
	want, err := inventory(dirs, expect)
	if err != nil {
		fmt.Fprintf(stdout, "inventory:\n%v\nverdict: NOT EQUAL\n", hide(err.Error()))
		return 1
	}
	for _, id := range expect.Batch {
		if !slices.Contains(want.Vectors, id) && !slices.Contains(want.Excluded, id) {
			fmt.Fprintf(stderr, "harnessdiff: %s must batch, but this system does not list it\n", id)
			return 2
		}
	}
	for _, r := range rules {
		r.active = slices.Contains(want.Vectors, r.Vector)
	}
	var results []*result
	for _, id := range want.Vectors {
		results = append(results, compareVector(dirs, id, slices.Contains(expect.Batch, id), rules))
	}
	if !report(stdout, results, want.Excluded, rules) {
		return 1
	}
	return 0
}

func compareVector(dirs [3]string, id string, mustBatch bool, rules []*noiseRule) *result {
	var runs [3]*recording
	broken := &result{id: id, mustBatch: mustBatch}
	for i, dir := range dirs {
		var err error
		if runs[i], err = readRecording(dir, id); err != nil {
			broken.differ("inventory", runNames[i], err.Error())
		}
	}
	if broken.different != 0 {
		return broken
	}
	return compare(id, runs, mustBatch, rules)
}

// expectation is written by a person and never taken from a recording.
type expectation struct {
	Version int                       `json:"schema_version"`
	Batch   []string                  `json:"batch"`
	Systems map[string]*systemVectors `json:"systems"`
}

type systemVectors struct {
	Vectors  []string `json:"vectors"`
	Excluded []string `json:"excluded"`
}

type directories []string

func (d *directories) String() string { return strings.Join(*d, ", ") }

func (d *directories) Set(dir string) error {
	*d = append(*d, dir)
	return nil
}

func setup(args []string) (dirs [3]string, expect expectation, rules []*noiseRule, err error) {
	flags := flag.NewFlagSet("harnessdiff", flag.ContinueOnError)
	flags.SetOutput(io.Discard) // run prints the one diagnostic and the usage.
	var references, candidates directories
	flags.Var(&references, "reference", "recording of the reference, given twice")
	flags.Var(&candidates, "candidate", "recording to compare")
	expectFile := flags.String("expect", "", "vectors that must be there and vectors that must batch")
	noiseFile := flags.String("noise", "", "noise rules")
	if err = flags.Parse(args); err != nil {
		return dirs, expect, nil, err
	}
	if len(references) != 2 || len(candidates) != 1 || *expectFile == "" || *noiseFile == "" || flags.NArg() != 0 {
		return dirs, expect, nil, errors.New("two references, one candidate, --expect and --noise are required")
	}
	dirs = [3]string{references[0], references[1], candidates[0]}
	var infos []os.FileInfo
	for _, dir := range dirs {
		info, err := os.Stat(dir)
		if err != nil {
			return dirs, expect, nil, err
		}
		if slices.ContainsFunc(infos, func(known os.FileInfo) bool { return os.SameFile(known, info) }) {
			return dirs, expect, nil, fmt.Errorf("%s is given twice", dir)
		}
		infos = append(infos, info)
	}
	if err = readStrict(*expectFile, &expect); err == nil {
		err = expect.check()
	}
	if err != nil {
		return dirs, expect, nil, fmt.Errorf("--expect: %w", err)
	}
	var noise struct {
		Version int          `json:"schema_version"`
		Rules   []*noiseRule `json:"rules"`
	}
	if err = readStrict(*noiseFile, &noise); err == nil && (noise.Version != 1 || noise.Rules == nil) {
		err = errors.New("schema_version 1 and rules are required")
	}
	for i, r := range noise.Rules {
		if err == nil && r == nil {
			err = fmt.Errorf("rule %d is null", i+1)
		}
		if err == nil {
			if err = r.check(); err != nil {
				err = fmt.Errorf("rule %d: %w", i+1, err)
			} else if !expect.runs(r.Vector) {
				err = fmt.Errorf("rule %d: no system runs the vector %s", i+1, r.Vector)
			}
		}
	}
	if err != nil {
		err = fmt.Errorf("--noise: %w", err)
	}
	return dirs, expect, noise.Rules, err
}

func (e *expectation) check() error {
	if e.Version != 1 || e.Batch == nil || len(e.Systems) == 0 {
		return errors.New("schema_version 1, batch and systems are required")
	}
	if repeated(e.Batch) {
		return errors.New("batch names a vector twice")
	}
	for name, system := range e.Systems {
		if system == nil || len(system.Vectors) == 0 || system.Excluded == nil || repeated(slices.Concat(system.Vectors, system.Excluded)) {
			return fmt.Errorf("%s: vectors and excluded are required, and no vector may appear twice", name)
		}
	}
	return nil
}

func (e *expectation) runs(id string) bool {
	for _, system := range e.Systems {
		if slices.Contains(system.Vectors, id) {
			return true
		}
	}
	return false
}

func repeated(list []string) bool {
	return len(slices.Compact(slices.Sorted(slices.Values(list)))) != len(list)
}

// readStrict refuses repeated and unknown keys.
func readStrict(file string, into any) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	if _, err := decode(data); err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	return decoder.Decode(into)
}

// inventory checks that each run holds exactly the expected vectors, and that
// the runs belong to one system.
func inventory(dirs [3]string, expect expectation) (*systemVectors, error) {
	var problems []error
	var system string
	var want *systemVectors
	for i, dir := range dirs {
		problem := func(format string, args ...any) {
			problems = append(problems, fmt.Errorf(runNames[i]+": "+format, args...))
		}
		var recorded struct {
			Kind       string   `json:"kind"`
			Version    int      `json:"schema_version"`
			OS         string   `json:"os"`
			Vectors    []string `json:"vectors"`
			Complete   bool     `json:"complete"`
			Incomplete []string `json:"incomplete"`
		}
		if err := readStrict(filepath.Join(dir, "run.json"), &recorded); err != nil {
			problem("run.json: %w", err)
			continue
		}
		if recorded.Kind != "run" || recorded.Version != 1 {
			problem("run.json is not the list of a recording")
			continue
		}
		if !recorded.Complete || len(recorded.Incomplete) != 0 {
			problem("the recording is not complete: %s", strings.Join(recorded.Incomplete, ", "))
		}
		if system == "" {
			system, want = recorded.OS, expect.Systems[recorded.OS]
		}
		if recorded.OS != system || want == nil {
			problem("system %q is not expected", recorded.OS)
			continue
		}
		if repeated(recorded.Vectors) {
			problem("a vector appears twice")
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			problem("%w", err)
			continue
		}
		var files []string
		for _, entry := range entries {
			if id, ok := strings.CutSuffix(entry.Name(), ".jsonl"); ok && entry.Type().IsRegular() {
				files = append(files, id)
			} else if entry.Name() != "run.json" {
				problem("unexpected file %s", entry.Name())
			}
		}
		for _, list := range []struct {
			name string
			ids  []string
		}{{"run.json", recorded.Vectors}, {"files", files}} {
			for _, id := range want.Vectors {
				if !slices.Contains(list.ids, id) {
					problem("%s: vector %s is missing", list.name, id)
				}
			}
			for _, id := range list.ids {
				if !slices.Contains(want.Vectors, id) {
					problem("%s: vector %s is not expected", list.name, id)
				}
			}
		}
	}
	return want, errors.Join(problems...)
}

// report prints the result and says whether everything is equal.
func report(out io.Writer, results []*result, excluded []string, rules []*noiseRule) bool {
	equal, weak := true, []string{}
	table := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(table, "vector\tobservations\tequal\tmeasured\tnoise\tundecidable\tdifferent\tbatches\tties moved\tresult")
	for _, r := range results {
		verdict := "equal"
		switch {
		case !r.passed():
			equal, verdict = false, "NOT EQUAL"
		case r.weak:
			verdict = "weak evidence"
			weak = append(weak, r.id)
		case r.undecidable != 0:
			verdict = "partly undecidable"
		}
		fmt.Fprintf(table, "%s\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%d\t%s\n", r.id, r.total, r.equal, r.measured, r.noise, r.undecidable, r.different, r.batches, r.ties, verdict)
	}
	_ = table.Flush()
	for _, r := range results {
		for _, f := range r.differences {
			fmt.Fprintf(out, "\ndifferent: %s, %s, %d in this part, the first at\n  %s\n  %s\n", r.id, hide(f.part), f.count, hide(f.place), hide(f.detail))
		}
		for _, f := range r.open {
			fmt.Fprintf(out, "\nundecidable: %s, field %s, %d times, first at\n  %s\n  %s\n", r.id, hide(f.part), f.count, hide(f.place), hide(f.detail))
		}
	}
	fmt.Fprintln(out, "\nnoise rules (differences covered, of these between the references):")
	for i, r := range rules {
		kind := "noise between the references"
		if forms[r.Form].measured {
			kind = "measured, not compared"
		}
		if !r.active {
			fmt.Fprintf(out, "  %d. not used, %s is not in this comparison: %s\n", i+1, r.Vector, r.Reason)
			continue
		}
		fmt.Fprintf(out, "  %d. %s (%s): %s\n", i+1, kind, r.Form, r.Reason)
		for n, field := range r.Fields {
			fmt.Fprintf(out, "     %s: %d, %d", field, r.used[n], r.proven[n])
			for _, key := range slices.Sorted(maps.Keys(r.When)) {
				fmt.Fprintf(out, ", only if %s is %s", key, r.When[key])
			}
			fmt.Fprintln(out)
		}
	}
	for _, problem := range ruleErrors(rules) {
		equal = false
		fmt.Fprintln(out, "different:", problem)
	}
	fmt.Fprintln(out, "\nweak evidence, not proven equal (no controller and no store was recorded):", list(weak))
	fmt.Fprintln(out, "excluded, not compared:", list(excluded))
	verdict := "EQUAL"
	if !equal {
		verdict = "NOT EQUAL"
	}
	fmt.Fprintln(out, "verdict:", verdict)
	return equal
}

func list(ids []string) string {
	if len(ids) == 0 {
		return "none"
	}
	return strings.Join(ids, ", ")
}

var longWord = regexp.MustCompile(`[A-Za-z0-9_-]{20,}`)

// hide replaces a word that could be a credential by a short hash. Recordings
// hold none by design, but only the report may leave the machine.
func hide(value string) string {
	return longWord.ReplaceAllStringFunc(value, func(word string) string {
		mixed := strings.ContainsAny(word, "0123456789") && strings.ToLower(word) != word && strings.ToUpper(word) != word
		if len(word) < 32 && !mixed {
			return word
		}
		return fmt.Sprintf("<hidden:%.4x>", sha256.Sum256([]byte(word)))
	})
}

// around cuts a long value to the part near the byte at.
func around(value string, at int) string {
	from, to := max(0, at-60), min(len(value), at+100)
	for from > 0 && !utf8.RuneStart(value[from]) {
		from--
	}
	for to < len(value) && !utf8.RuneStart(value[to]) {
		to++
	}
	cut := value[from:to]
	if from > 0 {
		cut = "..." + cut
	}
	if to < len(value) {
		cut += "..."
	}
	return cut
}
