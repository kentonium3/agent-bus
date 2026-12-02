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
		if description := commandDescriptions[c.operation]; description != "" {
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
