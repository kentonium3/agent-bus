package launcher

import (
	"cmp"
	"os/exec"
	"regexp"
	"slices"
	"strings"
)

// PlainMode is how `agent-bus claude [args...]` starts the provider
// (contracts/launcher-argv.md). Any doubt resolves to PassThrough.
type PlainMode int

const (
	PassThrough PlainMode = iota // exactly the operator's args; nothing written or printed
	Unattached                   // exactly the operator's args, after UnattachedNotice on standard error
	Attached                     // the operator's args and the bus flags
)

const (
	// ConversationEnv belongs to the launcher: set for an attached start,
	// removed from every other provider it starts.
	ConversationEnv  = "AGENT_BUS_CONVERSATION"
	UnattachedNotice = "agent-bus: bus not attached: this start does not name its conversation. Use --resume <id> to attach."

	plainMCPFlag     = "--mcp-config"
	plainChannelFlag = "--dangerously-load-development-channels"
	plainChannel     = "server:agent-bus"
)

// The value table: the root options of `claude --help` (2.1.358) that take a
// value, as listed in research.md R3 of join-from-session. Update the three
// groups from the new help text when Claude changes. A flag missing here
// leaves its value looking like a positional, which passes a bare word through.
const (
	claudeOneValue = "--agent --agents --append-system-prompt --autocompact --debug-file --effort --environment" +
		" --fallback-model --input-format --json-schema --max-budget-usd --model -n --name --output-format" +
		" --permission-mode --permission-prompts --plugin-dir --plugin-url --remote-control-session-name-prefix" +
		" --session-id --setting-sources --settings --system-prompt --system-prompt-snapshot"
	claudeOptionalValue = "--cloud -d --debug --from-pr --prompt-suggestions --remote-control -r --resume --teleport -w --worktree"
	claudeSeveralValues = "--add-dir --allowedTools --allowed-tools --betas --channels " + plainChannelFlag +
		" --disallowedTools --disallowed-tools --file " + plainMCPFlag + " --tools"
	claudePassThrough = "-p --print -h --help -v --version --bg --background --cloud --desktop --teleport --from-pr --safe-mode --bare"
)

var (
	plainBareWord = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	plainUUID     = regexp.MustCompile(`^[0-9a-fA-F]{8}(-[0-9a-fA-F]{4}){3}-[0-9a-fA-F]{12}$`)
)

// PlainPlan is the launch plan of one plain start.
type PlainPlan struct {
	Mode PlainMode
	Ref  string // the conversation the operator named; empty otherwise
	Mint bool   // Attached with no named conversation: the caller mints the ref
	// Where the launcher's value goes after the operator's own flag; 0 when
	// the operator gave none.
	mcpAt, channelAt int
}

func plainHead(args []string) int {
	if at := slices.Index(args, "--"); at >= 0 {
		return at
	}
	return len(args)
}

func plainListed(list, flag string) bool { return slices.Contains(strings.Fields(list), flag) }

// PlanPlain decides the mode from the operator's args and whether standard
// output is a terminal. It is pure and keeps no list of subcommands.
func PlanPlain(args []string, terminal bool) PlainPlan {
	head := args[:plainHead(args)]
	var plan PlainPlan
	var session, resume string
	var fork, unnamed, unmerged, positional bool
	pass := !terminal
	for i := 0; i < len(head); i++ {
		token := head[i]
		if !strings.HasPrefix(token, "-") || token == "-" {
			pass, positional = pass || !positional && plainBareWord.MatchString(token), true
			continue
		}
		flag, value, valued := strings.Cut(token, "=")
		inline, next := valued, i+1 < len(head)
		switch {
		case inline:
		case plainListed(claudeOneValue, flag) && next,
			plainListed(claudeOptionalValue, flag) && next && !strings.HasPrefix(head[i+1], "-"):
			i++
			value, valued = head[i], true
		case plainListed(claudeSeveralValues, flag):
			if flag == plainMCPFlag && plan.mcpAt == 0 {
				plan.mcpAt = i + 1
			} else if flag == plainChannelFlag && plan.channelAt == 0 {
				plan.channelAt = i + 1
			}
			for i+1 < len(head) && !strings.HasPrefix(head[i+1], "-") {
				i++
			}
		}
		named := valued && plainUUID.MatchString(value)
		switch {
		case plainListed(claudePassThrough, flag), flag == "--session-id" && !named:
			pass = true
		case flag == "--session-id":
			session = cmp.Or(session, value)
		case flag == "--fork-session":
			fork = true
		case (flag == "--resume" || flag == "-r") && named:
			resume = cmp.Or(resume, value)
		case flag == "--resume" || flag == "--continue":
			unnamed = true
		case flag == plainMCPFlag || flag == plainChannelFlag:
			unmerged = unmerged || inline
		case !strings.HasPrefix(flag, "--"): // a single-dash group
			pass = pass || strings.ContainsAny(flag, "phv")
			unnamed = unnamed || strings.ContainsAny(flag, "cr")
		}
	}
	switch {
	case pass:
		return PlainPlan{}
	case unmerged, session == "" && (fork || resume == "" && unnamed):
		return PlainPlan{Mode: Unattached}
	}
	plan.Mode, plan.Ref = Attached, cmp.Or(session, resume)
	plan.Mint = plan.Ref == ""
	return plan
}

// Argv is what the provider receives. Only an attached start differs from
// args: the bus flags follow the operator's own args, before any "--", so a
// several-value flag cannot swallow the operator's prompt. ref is used only
// for a minted conversation; Claude never gets a second session identifier.
func (p PlainPlan) Argv(args []string, ref, mcpFile string) []string {
	if p.Mode != Attached {
		return args
	}
	head := plainHead(args)
	argv := make([]string, 0, len(args)+6)
	for i, token := range args[:head] {
		argv = append(argv, token)
		switch i + 1 {
		case p.mcpAt:
			argv = append(argv, mcpFile)
		case p.channelAt:
			argv = append(argv, plainChannel)
		}
	}
	if p.Mint {
		argv = append(argv, "--session-id", ref)
	}
	if p.mcpAt == 0 {
		argv = append(argv, plainMCPFlag, mcpFile)
	}
	if p.channelAt == 0 {
		argv = append(argv, plainChannelFlag, plainChannel)
	}
	return append(argv, args[head:]...)
}

// PlainEnv is the provider's environment: base with ConversationEnv set for
// an attached start and removed otherwise, so a value inherited from an outer
// session is never taken for this one. Nothing else changes.
func PlainEnv(base []string, mode PlainMode, ref string) []string {
	env := slices.DeleteFunc(slices.Clone(base), func(entry string) bool {
		return strings.HasPrefix(entry, ConversationEnv+"=")
	})
	if mode == Attached {
		env = append(env, ConversationEnv+"="+ref)
	}
	return env
}

// StartPlain starts the provider for a plain start. It is the one place the
// program is looked up on the path. On Linux and macOS the provider replaces
// this process, so a return means the start failed; on Windows it runs on the
// same standard streams and its exit code is returned.
func StartPlain(program string, argv, env []string) (int, error) {
	path, err := exec.LookPath(program)
	if err != nil {
		return 1, err
	}
	return replaceProcess(path, argv, env)
}
