package instructions

import (
	"fmt"
	"strings"
)

var lineBreaks = strings.NewReplacer("\r\n", "\n", "\r", "\n", "\u0085", "\n", "\u2028", "\n", "\u2029", "\n")

// Quote renders a D68 role-instruction block.
func Quote(role, project, instructions string) string {
	var block strings.Builder
	fmt.Fprintf(&block, "agent-bus: your instructions as %s in %s are quoted below, one \"> \" prefix per line.\n", role, project)
	for line := range strings.SplitSeq(lineBreaks.Replace(instructions), "\n") {
		block.WriteByte('>')
		if line != "" {
			block.WriteByte(' ')
			block.WriteString(line)
		}
		block.WriteByte('\n')
	}
	block.WriteString("\n(end of instructions)")
	return block.String()
}
