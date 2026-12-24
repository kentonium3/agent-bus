package cli

import (
	"fmt"
	"io"
	"strings"
)

func printHelp(w io.Writer, c command) int {
	var help strings.Builder
	if c.operation == "" {
		// The default list is an everyday surface: it takes everyday and
		// operator commands by class, so an unclassed one is never listed. Admin
		// commands appear only in the admin list, with the status read both roles use.
		title := "Commands"
		if c.class == admin {
			title = "Admin commands"
		}
		fmt.Fprintf(&help, "Usage: agent-bus <command> [options]\n\n%s\n", title)
		for _, entry := range commands {
			listed := entry.class == everyday || entry.class == operator
			if c.class == admin {
				listed = entry.class == admin || entry.operation == "controller.status"
			}
			if listed {
				fmt.Fprintln(&help, " ", entry.path())
			}
		}
		if c.class != admin {
			// `agent-bus claude --help` is the provider's own help, so the list carries the bus's line.
			fmt.Fprintf(&help, "\nclaude: %s\n", commandDescriptions["claude"])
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
		switch c.operation {
		// Each of these creates a credential, and a discard can give up its only copy.
		case "identity.issue", "signal.issue", "identity.register", "identity.renew", "session.join", "governance.acknowledge":
			help.WriteString("\n--discard gives up the attempt named by --attempt and sends nothing. If the bus already accepted the request, this can delete the only copy of the new credential. To try to recover it, run --attempt without --discard first.\n")
			if c.operation == "governance.acknowledge" {
				help.WriteString("\nFor an acknowledgement that can still recover a session, --discard is refused. Run agent-bus enroll advance --conversation C to recover the session or continue the join, or agent-bus session cancel --intent J to give up the join.\n")
			}
		}
	}
	return writeOutput(w, []byte(help.String()), 0)
}

var workDescriptions = map[string]string{
	"seat.questions":      "List the decisions a seat is waiting on. Each has numbered choices with the exact command to run and the machine it runs on. Reading a question answers nothing.",
	"seat.list":           "List every seat with its phase, session state, number of pending questions and how to reach it. --all includes retired seats.",
	"seat.attach":         "Open the running terminal of a seat, on the seat's machine. It sends nothing to the session and starts nothing.",
	"seat.start":          "start --seat S restarts a stopped seat on its recorded conversation, or on a fresh one when the bus says the old session cannot resume.",
	"work.defer":          "The current claim holder returns leased work to pending with --no-external-effect, declaring no external effect started. The obligation stays open and capacity stays reserved; the not-begun clock restarts.",
	"work.cancel":         "The current requester or current lead may cancel. Without --force, pending work closes immediately; leased or stalled work gets a cooperative cancellation request and stays open. --force closes never-begun pending work immediately; after a begin, it requires the assignee to be away, gone, left or retired, or the delivery to be stalled, and records the external effect as unknown. Add --reason to explain the cancellation.",
	"work.finish":         "The assignee closes the obligation with an honest outcome: completed, failed or cancelled. --outcome cancelled requires a recorded cancellation request. A cancellation request still permits completed or failed. Existing claim and recovery-evidence guards apply.",
	"capacity.request":    "Records an advisory proposal to change a role's capacity in your project, replacing your earlier proposal for that role. Recording it changes no capacity.",
	"capacity.read":       "Lists your project's capacity proposals with each role's effective capacity. Proposals are advisory.",
	"commitment.create":   "Records that a role or seat keeps moving toward a statement; the bus records and alerts only, and never assigns, reassigns or changes work because of a commitment.",
	"commitment.read":     "Lists your project's commitments, or the operator's --project, with each owner's live session; the bus never reassigns or changes work because of a commitment.",
	"commitment.keep":     "The owner declares a commitment kept with an opaque --evidence-ref; the bus never reassigns or changes work because of a commitment.",
	"commitment.withdraw": "The current lead, or the operator without --conversation, withdraws a commitment with a reason; the bus never reassigns or changes work because of a commitment.",
	"commitment.pause":    "The operator holds a commitment's clock while its owner is away; the bus never reassigns or changes work because of a commitment.",
	"commitment.resume":   "The operator ends a commitment's hold and restarts its clock; the bus never reassigns or changes work because of a commitment.",
	"wait.declare":        "Record a wait on a commitment or held request without changing the work, using --conversation or the operator's --project. Rerunning this command with the same retry key replays the receipt only when the request is identical, with the same absolute deadline. A +DURATION deadline changes on each run, so the rerun is refused with retry_key_reused; use --attempt to retry the original write.",
	"wait.renew":          "Set a new deadline within the wait's limits, which only the operator can extend. Rerunning this command with the same retry key replays the receipt only when the request is identical, with the same absolute deadline. A +DURATION deadline changes on each run, so the rerun is refused with retry_key_reused; use --attempt to retry the original write.",
	"wait.clear":          "Clear a wait, or use the operator's --decision-ref to record the decision that met it.",
	"wait.list":           "List open waits by default, filter by kind, or use --state all to include ended waits.",
	"event.report":        "Report an external event by exact ref in your project because the bus never polls an outside system.",
	"message.send":        "Use --relates-to M with kind question, progress or blocker to discuss a work request with its other party. Omit --to for automatic routing, or name exactly that party. Discussion never closes the obligation. Only related progress from the assignee on leased work resets the inactivity clock.",
}
