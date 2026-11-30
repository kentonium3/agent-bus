package main

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/contracttest/validate"
)

const validateUsage = "contract-test validate [--deferred] [--files p1,p2] <pkg>"

func init() {
	register("validate", command{Usage: validateUsage, Run: validateCommand})
}

func validateCommand(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("validate", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	deferred := flags.Bool("deferred", false, "")
	files := flags.String("files", "", "")
	if err := flags.Parse(args); err != nil || flags.NArg() != 1 {
		fmt.Fprintln(stderr, "usage:", validateUsage)
		return 2
	}
	options := validate.Options{Deferred: *deferred}
	for _, file := range strings.Split(*files, ",") {
		if file = strings.TrimSpace(file); file != "" {
			options.Files = append(options.Files, filepath.ToSlash(file))
		}
	}
	pkg, findings := load.Load(flags.Arg(0))
	options.LoadFindings = findings
	report := validate.Run(pkg, options)
	prefix := "error"
	if report.Deferred {
		prefix = "warning"
	}
	printFindings := func(prefix string, findings []model.Finding) {
		for _, finding := range findings {
			location := finding.File
			if finding.Pointer != "" {
				location += "[" + finding.Pointer + "]"
			}
			fmt.Fprintf(stdout, "%s: %s: check %s: %s\n", prefix, location, finding.Check, finding.Message)
		}
	}
	printFindings(prefix, report.Errors)
	printFindings("advisory", report.Advisories)
	fmt.Fprintf(stdout, "schemas=%d files=%d vectors=%d steps=%d instances=%d errors=%d\n",
		report.Schemas, report.Files, report.Vectors, report.Steps, report.Instances, len(report.Errors))
	if !report.Deferred && len(report.Errors) != 0 {
		return 1
	}
	return 0
}
