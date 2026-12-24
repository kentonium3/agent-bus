// Command civerify reduces the results of CI jobs to one verdict, offline.
//
// "civerify shards" verifies the Slice-1 shards of one OS against an inventory
// it reads from the contracts itself. It shares no code with the worker's
// loader, classification or assignment.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
)

const usage = "usage: civerify shards --contracts DIR --goos linux|darwin|windows --count N --sha SHA --run-id ID --attempt N --workers FILE"

var (
	positivePattern = regexp.MustCompile(`^[1-9][0-9]*$`)
	shaPattern      = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }

// run returns 0 when the shards are verified, 2 for a usage error and 1 for any
// execution or evidence failure.
func run(args []string, stdout, stderr io.Writer) int {
	want, contracts, workers, err := parseShards(args)
	if err != nil {
		fmt.Fprintf(stderr, "civerify: %v\n%s\n", err, usage)
		return 2
	}
	data, err := os.ReadFile(workers)
	if err != nil {
		fmt.Fprintf(stderr, "civerify: workers file: %v\n", err)
		return 1
	}
	inventory, err := activeInventory(contracts)
	if err != nil {
		fmt.Fprintf(stderr, "civerify: inventory: %v\n", err)
		return 1
	}
	excluded, err := verifyShards(want, inventory, data)
	if err != nil {
		fmt.Fprintf(stderr, "civerify: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "verified %s: %d passed and %d excluded in %d shards\n",
		want.goos, len(inventory)-excluded, excluded, want.count)
	return 0
}

func parseShards(args []string) (want target, contracts, workers string, err error) {
	if len(args) == 0 || args[0] != "shards" {
		return want, "", "", errors.New("expected the shards command")
	}
	flags := flag.NewFlagSet("shards", flag.ContinueOnError)
	flags.SetOutput(io.Discard) // run prints the one diagnostic and the usage
	flags.StringVar(&contracts, "contracts", "", "")
	flags.StringVar(&workers, "workers", "", "")
	flags.StringVar(&want.goos, "goos", "", "")
	flags.StringVar(&want.sha, "sha", "", "")
	flags.StringVar(&want.runID, "run-id", "", "")
	count := flags.String("count", "", "")
	attempt := flags.String("attempt", "", "")
	// -h is an error too: no invocation may succeed without verifying.
	if err := flags.Parse(args[1:]); err != nil {
		return want, "", "", err
	}
	if flags.NArg() != 0 {
		return want, "", "", fmt.Errorf("unexpected argument %q", flags.Arg(0))
	}
	if contracts == "" || workers == "" {
		return want, "", "", errors.New("--contracts and --workers are required")
	}
	if want.goos != "linux" && want.goos != "darwin" && want.goos != "windows" {
		return want, "", "", fmt.Errorf("--goos %q is not linux, darwin or windows", want.goos)
	}
	if !shaPattern.MatchString(want.sha) {
		return want, "", "", errors.New("--sha must be 40 lowercase hexadecimal digits")
	}
	if !positivePattern.MatchString(want.runID) {
		return want, "", "", errors.New("--run-id must be a positive decimal integer")
	}
	if want.count, err = positive(*count); err != nil {
		return want, "", "", fmt.Errorf("--count %w", err)
	}
	if want.attempt, err = positive(*attempt); err != nil {
		return want, "", "", fmt.Errorf("--attempt %w", err)
	}
	return want, contracts, workers, nil
}

func positive(value string) (int, error) {
	n, err := strconv.Atoi(value)
	if err != nil || !positivePattern.MatchString(value) {
		return 0, errors.New("must be a positive decimal integer")
	}
	return n, nil
}
