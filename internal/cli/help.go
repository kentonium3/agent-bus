package cli

import (
	"fmt"
	"io"
	"strings"
)

func printHelp(w io.Writer, c command) int {
	var help strings.Builder
	if c.operation == "" {
		help.WriteString("Usage: agent-bus <command> [options]\n\nCommands\n")
		for _, entry := range commands {
			fmt.Fprintln(&help, " ", entry.path())
		}
	} else {
		fmt.Fprintf(&help, "Usage: agent-bus %s [options]\n\n", c.path())
		if c.operation == "controller.configure" {
			help.WriteString("Bootstrap: --root P --hat H --origin URL --listen HOST:PORT\n")
			help.WriteString("Provisioned suite: --root P --hosted-backend on|off\n")
			help.WriteString("First enable also requires --hosted-program P and --hosted-home P.\n\n")
		}
		description := workDescriptions[c.operation]
		if description == "" {
			description = commandDescriptions[c.operation]
		}
		if description != "" {
			fmt.Fprintf(&help, "%s\n\n", description)
		}
		help.WriteString("Options\n")
		for _, opt := range c.options {
			fmt.Fprintf(&help, "  --%s", opt.name)
			if opt.kind != "" {
				fmt.Fprintf(&help, " %s", opt.kind)
			}
			if opt.required {
				help.WriteString(" (required)")
			}
			if opt.repeat {
				help.WriteString(" (repeatable)")
			}
			help.WriteByte('\n')
		}
		if len(c.oneOf) > 0 {
			fmt.Fprintf(&help, "\nChoose one of --%s\n", strings.Join(c.oneOf, ", --"))
		}
	}
	return writeOutput(w, []byte(help.String()), 0)
}

var workDescriptions = map[string]string{
	"work.defer":       "The current claim holder returns leased work to pending with --no-external-effect, declaring no external effect started. The obligation stays open and capacity stays reserved; the not-begun clock restarts.",
	"work.cancel":      "The current requester or current lead may cancel. Without --force, pending work closes immediately; leased or stalled work gets a cooperative cancellation request and stays open. --force closes never-begun pending work immediately; after a begin, it requires the assignee to be gone, left or retired, or the delivery to be stalled, and records the external effect as unknown. Add --reason to explain the cancellation.",
	"work.finish":      "The assignee closes the obligation with an honest outcome: completed, failed or cancelled. --outcome cancelled requires a recorded cancellation request. A cancellation request still permits completed or failed. Existing claim and recovery-evidence guards apply.",
	"capacity.request": "Records an advisory proposal to change a role's capacity in your project, replacing your earlier proposal for that role. It changes nothing until the project policy is changed through the existing configuration authority.",
	"capacity.read":    "Lists your project's capacity proposals with each role's effective capacity from the current policy. Proposals are advisory.",
	"message.send":     "Use --relates-to M with kind question, progress or blocker to discuss a work request with its other party. Omit --to for automatic routing, or name exactly that party. Discussion never closes the obligation. Only related progress from the assignee on leased work resets the inactivity clock.",
}
