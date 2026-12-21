package fakeprovider

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// ConsentScreen stands in for the provider's dev-channels prompt. Only the
// selected line is the pinned text (M3); the rest is filler.
const ConsentScreen = "fake provider: loading development channels\n\n" +
	"❯ 1. I am using this for local development\n  2. Exit\n"

const consentReady = "fake provider ready"

// consent renders one screen case and creates the ready file once the
// provider could go on. In "visible" that needs a bare Enter: the prompt
// stays up, and nothing else is accepted, until it arrives.
func consent(args []string, stdin io.Reader, stdout io.Writer) int {
	if len(args) != 2 {
		return 2
	}
	input := bufio.NewReader(stdin)
	switch args[0] {
	case "visible":
		fmt.Fprint(stdout, ConsentScreen)
		for bare := true; ; {
			key, err := input.ReadByte()
			if err != nil {
				return 1
			}
			if key != '\r' && key != '\n' {
				bare = false
			} else if bare {
				break
			} else {
				bare = true
			}
		}
		fmt.Fprint(stdout, "\x1b[2J\x1b[H")
	case "scrollback":
		fmt.Fprint(stdout, ConsentScreen+strings.Repeat("\n", 200))
	case "none":
	default:
		return 2
	}
	fmt.Fprintln(stdout, consentReady)
	if err := os.WriteFile(args[1], nil, 0600); err != nil {
		return 1
	}
	_, _ = io.Copy(io.Discard, input)
	return 0
}
