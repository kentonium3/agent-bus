package launcher

import (
	"slices"
	"strings"
	"testing"
)

// Risk: an everyday `claude` use breaks behind the alias (FR-004, FR-011): a
// subcommand, a print run or a pipe gains bus flags, an operator's own
// argument is moved, dropped or swallowed, Claude gets a second session
// identifier, or an outer session's conversation leaks into this one.
func TestPlainArgs(t *testing.T) {
	const (
		id      = "5f0c1e2a-3b4d-4c5e-8f60-718293a4b5c6"
		minted  = "0a1b2c3d-0000-4000-8000-00000000abcd"
		file    = "/state/claude/run.json"
		mcp     = "--mcp-config"
		channel = "--dangerously-load-development-channels"
		server  = "server:agent-bus"
	)
	type row struct {
		name  string
		args  []string
		piped bool // standard output is not a terminal
		mode  PlainMode
		ref   string   // the id the operator named
		want  []string // nil: exactly args
	}
	bus := func(head ...string) []string { return append(head, "--session-id", minted, mcp, file, channel, server) }
	named := func(head ...string) []string { return append(head, mcp, file, channel, server) }
	rows := []row{
		// The contract's examples, and plain starts with a prompt and options.
		{name: "plain", mode: Attached, want: bus()},
		{name: "prompt and options", args: []string{"--model", "opus", "fix the tests"}, mode: Attached, want: bus("--model", "opus", "fix the tests")},
		{name: "options after the prompt", args: []string{"fix the tests", "--verbose", "--add-dir", "src", "lib"}, mode: Attached, want: bus("fix the tests", "--verbose", "--add-dir", "src", "lib")},
		{name: "several values", args: []string{"--add-dir", "src", "lib"}, mode: Attached, want: bus("--add-dir", "src", "lib")},
		{name: "own mcp config", args: []string{mcp, "./mine.json"}, mode: Attached, want: []string{mcp, file, "./mine.json", "--session-id", minted, channel, server}},
		{name: "own channels", args: []string{channel, "server:mine", "--verbose"}, mode: Attached, want: []string{channel, server, "server:mine", "--verbose", "--session-id", minted, mcp, file}},
		{name: "double dash", args: []string{"--model", "opus", "--", "-p fails", "mcp"}, mode: Attached, want: append(bus("--model", "opus"), "--", "-p fails", "mcp")},
		{name: "print with prompt", args: []string{"-p", "summarise"}},
		{name: "model then subcommand", args: []string{"--model", "opus", "mcp", "list"}},
		// Standard output is not a terminal.
		{name: "piped plain", piped: true},
		{name: "piped prompt", args: []string{"--model", "opus", "fix the tests"}, piped: true},
		// --session-id: the launcher never adds a second one.
		{name: "session id without value", args: []string{"--session-id"}},
		{name: "session id not a uuid", args: []string{"--session-id", "not-a-uuid"}},
		{name: "session id = not a uuid", args: []string{"--session-id=nope", "--verbose"}},
		{name: "session id", args: []string{"--session-id", id}, mode: Attached, ref: id, want: named("--session-id", id)},
		{name: "session id =", args: []string{"--session-id=" + id}, mode: Attached, ref: id, want: named("--session-id=" + id)},
		// --resume with an id names the conversation.
		{name: "resume id", args: []string{"--resume", id}, mode: Attached, ref: id, want: named("--resume", id)},
		{name: "short resume id", args: []string{"-r", id, "go on"}, mode: Attached, ref: id, want: named("-r", id, "go on")},
		{name: "resume = id", args: []string{"--resume=" + id}, mode: Attached, ref: id, want: named("--resume=" + id)},
		// The conversation is not named: start without the channel.
		{name: "fork", args: []string{"--fork-session"}, mode: Unattached},
		{name: "fork of a resume", args: []string{"--resume", id, "--fork-session"}, mode: Unattached},
		{name: "bare resume", args: []string{"--resume"}, mode: Unattached},
		{name: "resume by name", args: []string{"--resume", "my-session"}, mode: Unattached},
		{name: "continue", args: []string{"--continue"}, mode: Unattached},
		{name: "short continue", args: []string{"-c"}, mode: Unattached},
		{name: "group with c", args: []string{"-dc"}, mode: Unattached},
		{name: "group with r", args: []string{"-dr"}, mode: Unattached},
		{name: "mcp config =", args: []string{mcp + "=./mine.json"}, mode: Unattached},
		{name: "channels =", args: []string{channel + "=server:mine"}, mode: Unattached},
	}
	// Every command name of claude --help 2.1.358 (research.md R3) and one
	// invented word, alone and after a value option. The planner has no list.
	for _, word := range strings.Fields("accept-program agents attach auth auto-mode doctor gateway import install logs mcp plugin plugins purge respawn rm setup-token stop kill ultrareview update upgrade frobnicate") {
		rows = append(rows, row{name: word, args: []string{word}},
			row{name: "option then " + word, args: []string{"--model", "opus", word, "list"}})
	}
	for _, flag := range strings.Fields("-p --print -h --help -v --version -dp -dh -dv") {
		rows = append(rows, row{name: flag, args: []string{flag}})
	}
	for _, flag := range strings.Fields("--bg --background --cloud --desktop --teleport --from-pr --safe-mode --bare") {
		rows = append(rows, row{name: flag, args: []string{"--verbose", flag}},
			row{name: flag + "=", args: []string{flag + "=value", "fix the tests"}})
	}
	for _, tc := range rows {
		t.Run(tc.name, func(t *testing.T) {
			before := slices.Clone(tc.args)
			plan := PlanPlain(tc.args, !tc.piped)
			if plan.Mode != tc.mode || plan.Ref != tc.ref || plan.Mint != (tc.mode == Attached && tc.ref == "") {
				t.Fatalf("plan = %+v, want mode %d ref %q", plan, tc.mode, tc.ref)
			}
			ref := tc.ref
			if plan.Mint {
				ref = minted
			}
			got := plan.Argv(tc.args, ref, file)
			want := tc.want
			if want == nil {
				want = before
			}
			if !slices.Equal(got, want) {
				t.Fatalf("argv = %q, want %q", got, want)
			}
			if !slices.Equal(tc.args, before) {
				t.Fatalf("the operator's args were changed: %q", tc.args)
			}
			// The operator's own args keep their order and values.
			rest := got
			for _, arg := range before {
				at := slices.Index(rest, arg)
				if at < 0 {
					t.Fatalf("argv %q lost or moved %q", got, arg)
				}
				rest = rest[at+1:]
			}
			sessions := 0
			for _, arg := range got {
				if arg == "--strict-mcp-config" {
					t.Fatalf("argv %q holds --strict-mcp-config", got)
				}
				if flag, _, _ := strings.Cut(arg, "="); flag == "--session-id" || flag == "--resume" || flag == "-r" {
					sessions++
				}
			}
			if sessions > 1 {
				t.Fatalf("argv %q names %d sessions", got, sessions)
			}
			// Only an attached start names its conversation to the provider.
			wantEnv := []string{"KEEP=1", "OTHER=" + ConversationEnv + "=x"}
			if tc.mode == Attached {
				wantEnv = append(wantEnv, ConversationEnv+"="+ref)
			}
			base := []string{ConversationEnv + "=outer", "KEEP=1", "OTHER=" + ConversationEnv + "=x"}
			if env := PlainEnv(base, plan.Mode, ref); !slices.Equal(env, wantEnv) {
				t.Fatalf("environment = %q, want %q", env, wantEnv)
			}
		})
	}
}
