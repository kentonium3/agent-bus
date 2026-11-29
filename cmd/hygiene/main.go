package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/kentonium3/agent-bus/internal/hygiene"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("hygiene", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	patterns := flags.String("patterns", os.Getenv("AGENT_BUS_HYGIENE_PATTERNS_FILE"), "read extra regexes from FILE")
	revisionRange := flags.String("range", "", "scan commit messages and additions in BASE..HEAD")
	advisory := flags.Bool("advisory", false, "show advisory hits in text output")
	asJSON := flags.Bool("json", false, "emit JSON")
	parseErr := flags.Parse(args)
	rangeSet := false
	flags.Visit(func(option *flag.Flag) {
		if option.Name == "range" {
			rangeSet = true
		}
	})
	if parseErr != nil || rangeSet && flags.NArg() != 0 {
		fmt.Fprintln(stderr, "usage: hygiene [--json] [--advisory] [--patterns FILE] [--range BASE..HEAD | PATH ...]")
		return 2
	}

	options := hygiene.Options{PatternsFile: *patterns}
	var result hygiene.Result
	var err error
	if rangeSet {
		result, err = hygiene.ScanRange(*revisionRange, options)
	} else {
		result, err = hygiene.Scan(flags.Args(), options)
	}
	if result.Missing > 0 {
		fmt.Fprintf(stderr, "note: skipped %d missing tracked paths\n", result.Missing)
	}
	ok := err == nil && !slices.ContainsFunc(result.Hits, func(hit hygiene.Hit) bool { return hit.Blocking })
	if *asJSON {
		response := struct {
			OK   bool           `json:"ok"`
			Data hygiene.Result `json:"data"`
		}{ok, result}
		if encodeErr := json.NewEncoder(stdout).Encode(response); encodeErr != nil {
			fmt.Fprintln(stderr, "hygiene: could not write output")
			return 2
		}
	} else {
		for _, hit := range result.Hits {
			prefix := ""
			if !hit.Blocking {
				if !*advisory {
					continue
				}
				prefix = "advisory: "
			}
			location := fmt.Sprintf("%s:%d", hit.Path, hit.Line)
			if hit.Commit != "" {
				location = hit.Commit + ":" + hit.Path
			}
			if _, writeErr := fmt.Fprintf(stdout, "%s%s: %s\n", prefix, location, hit.Detector); writeErr != nil {
				fmt.Fprintln(stderr, "hygiene: could not write output")
				return 2
			}
		}
	}
	if err != nil {
		fmt.Fprintln(stderr, "hygiene:", err)
		return 2
	}
	if ok {
		return 0
	}
	return 1
}
