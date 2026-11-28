package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/kentonium3/agent-bus/internal/hygiene"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("hygiene", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	patterns := flags.String("patterns", os.Getenv("AGENT_BUS_HYGIENE_PATTERNS_FILE"), "read extra regexes from FILE")
	identities := flags.String("identities", os.Getenv("AGENT_BUS_HYGIENE_IDENTITIES_FILE"), "read private identities from FILE")
	asJSON := flags.Bool("json", false, "emit JSON")
	if err := flags.Parse(args); err != nil {
		fmt.Fprintln(stderr, "usage: hygiene [--json] [--patterns FILE] [--identities FILE] [PATH ...]")
		return 2
	}

	result, err := hygiene.Scan(flags.Args(), hygiene.Options{
		PatternsFile: *patterns, IdentitiesFile: *identities,
	})
	ok := err == nil && len(result.Hits) == 0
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
			if _, writeErr := fmt.Fprintf(stdout, "%s:%d: %s\n", hit.Path, hit.Line, hit.Detector); writeErr != nil {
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
