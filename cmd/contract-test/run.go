package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/contracttest/run"
)

const runUsage = "run [(--cli PATH [--listen-host HOST] [--secondary-bin PATH] [--secondary-format4-bin PATH] [--logical-time] [--legacy-channel-meta] | --server URL)] [--only ID[,ID...]] [--json] <pkg>"

func init() {
	register("run", command{Usage: runUsage, Run: runCommand})
}

func runCommand(args []string, stdout, stderr io.Writer) int {
	return runCommandWithRunner(args, stdout, stderr, run.Run)
}

func runCommandWithRunner(args []string, stdout, stderr io.Writer, runner func(context.Context, *model.Package, run.Options) run.Report) int {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var opts run.Options
	flags.StringVar(&opts.CLI, "cli", "", "")
	flags.StringVar(&opts.SecondaryCLI, "secondary-bin", "", "")
	flags.StringVar(&opts.SecondaryFormat4CLI, "secondary-format4-bin", "", "")
	flags.StringVar(&opts.ListenHost, "listen-host", "", "")
	flags.StringVar(&opts.Server, "server", "", "")
	flags.BoolVar(&opts.LogicalTime, "logical-time", false, "")
	flags.BoolVar(&opts.LegacyChannelMeta, "legacy-channel-meta", false, "")
	only := flags.String("only", "", "")
	asJSON := flags.Bool("json", false, "")
	usage := func(message string) int {
		if message != "" {
			fmt.Fprintln(stderr, message)
		}
		fmt.Fprintln(stderr, "usage: contract-test "+runUsage)
		return 2
	}
	if flags.Parse(args) != nil || flags.NArg() != 1 {
		return usage("")
	}
	given := make(map[string]bool)
	flags.Visit(func(f *flag.Flag) { given[f.Name] = true })
	switch {
	case given["cli"] && given["server"]:
		return usage("--cli and --server are mutually exclusive")
	case given["listen-host"] && !given["cli"]:
		return usage("--listen-host requires --cli")
	case given["legacy-channel-meta"] && !given["cli"]:
		return usage("--legacy-channel-meta requires --cli")
	case given["logical-time"] && !given["cli"]:
		return usage("--logical-time requires --cli")
	case given["secondary-bin"] && !given["cli"]:
		return usage("--secondary-bin requires --cli")
	case given["secondary-format4-bin"] && (!given["cli"] || opts.SecondaryFormat4CLI == ""):
		return usage("--secondary-format4-bin requires --cli and a path")
	case given["cli"] && opts.CLI == "":
		return usage("--cli requires a path")
	case given["secondary-bin"] && opts.SecondaryCLI == "":
		return usage("--secondary-bin requires a path")
	case given["server"] && !validServerURL(opts.Server):
		return usage("--server requires an https URL with a host and port")
	}

	path := flags.Arg(0)
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		return usage("package directory is unavailable")
	}
	pkg, findings := load.Load(path)
	for _, finding := range findings {
		location := finding.File
		if finding.Pointer != "" {
			location += "[" + finding.Pointer + "]"
		}
		fmt.Fprintf(stderr, "error: %s: load: %s\n", location, finding.Message)
	}
	if len(findings) != 0 {
		return 1
	}
	ids := make(map[string]bool)
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			ids[vector.ID] = true
		}
	}
	for id := range strings.SplitSeq(*only, ",") {
		id = strings.TrimSpace(id)
		if id != "" {
			if !ids[id] {
				return usage(fmt.Sprintf("unknown vector id %q", id))
			}
			opts.Only = append(opts.Only, id)
		}
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	report := runner(ctx, pkg, opts)
	if *asJSON {
		_ = json.NewEncoder(stdout).Encode(report)
	} else if report.SetupError != "" {
		fmt.Fprintln(stderr, "setup error:", report.SetupError)
	} else {
		for _, result := range report.Results {
			fmt.Fprintf(stdout, "%s %s", result.Outcome, result.ID)
			if result.Reason != "" {
				fmt.Fprintf(stdout, " %s", result.Reason)
			}
			fmt.Fprintln(stdout)
		}
		fmt.Fprintf(stdout, "passed=%d failed=%d pending=%d total=%d\n", report.Passed, report.Failed, report.Pending, report.Total)
	}
	if ctx.Err() != nil || report.SetupError != "" || report.Failed > 0 || (report.Pending > 0 && (given["cli"] || given["server"])) {
		return 1
	}
	return 0
}

func validServerURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil {
		return false
	}
	port, err := strconv.ParseUint(u.Port(), 10, 16)
	return err == nil && port > 0
}
