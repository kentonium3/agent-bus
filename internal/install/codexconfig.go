package install

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// codexHome is the Codex home this install acts on (D7): $CODEX_HOME, else <home>/.codex.
func codexHome(home string) string {
	if dir := os.Getenv("CODEX_HOME"); dir != "" {
		return dir
	}
	return filepath.Join(home, ".codex")
}

var (
	codexEntryPath = []string{"mcp_servers", "agent-bus"}
	codexArgs      = []string{"attach", "--provider", "codex"}
	// codexApprovedTools get approval_mode "approve" when the operator has no
	// subtable for them (D136): the two join tools, then the 21 everyday tools
	// in descriptor order. A ruling moves one name between the two lists.
	codexApprovedTools = []string{"join_form", "join_acknowledge",
		"message_send", "message_reply", "reply_to_bus", "message_read", "message_ack", "message_plan",
		"message_delivery", "message_reconcile", "work_assign", "work_begin", "work_defer", "work_finish",
		"work_cancel", "work_read", "project_roster", "session_status", "governance_acknowledge",
		"governance_inspect", "governance_status", "program_status", "wake_status"}
	// codexHeldTools keep Codex's normal approval: nothing is written for them.
	codexHeldTools = []string{"wake_configure"}
	legacyPython   = regexp.MustCompile(`^python(3(\.[0-9]+)?)?$`)
	tomlBareKey    = regexp.MustCompile(`^[A-Za-z0-9_-]+`)
)

// codexNow stamps a backup's name. A test sets it.
var codexNow = time.Now

// codexRefusal names the reason and never a value of the entry (D134).
func codexRefusal(reason string) *contract.Refusal {
	return contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{"role": "codex_config", "reason": reason})
}

// codexEntry is what the run does to the mcp_servers.agent-bus entry of one
// config.toml, settled by checks that write nothing (D7, D134).
type codexEntry struct {
	file, command, result, backup string
	old, content                  []byte
	mode                          os.FileMode
}

// codexTool is one tools.<t> subtable: its approval_mode as the file has it.
type codexTool struct{ name, mode string }

// codexEnv names the variables the install resolved its profile through
// (R2-5), as platform's clientDir does. Codex passes HOME on, so none is no table.
func codexEnv() (env [][2]string) {
	if dir, selected := os.LookupEnv(platform.ClientDirVariable); selected {
		return [][2]string{{platform.ClientDirVariable, dir}}
	}
	for _, name := range []string{"XDG_CONFIG_HOME", "XDG_STATE_HOME"} {
		if dir := os.Getenv(name); dir != "" {
			env = append(env, [2]string{name, dir})
		}
	}
	return env
}

// readCodexConfig reads the file when it is a regular file. A missing file
// is empty; a link or anything else is refused, and never read through.
func readCodexConfig(path string) ([]byte, os.FileMode, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, 0600, nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return nil, 0, codexRefusal("unsupported_form")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, 0, codexRefusal("unsupported_form")
	}
	return raw, info.Mode().Perm(), nil
}

// planCodexEntry reads config.toml in the Codex home and settles the case.
// There is no TOML library (P12): the entry is found by line, and whatever
// the scanner is not sure of is refused, since a refusal changes nothing.
func planCodexEntry(home, executable string, env [][2]string) (*codexEntry, error) {
	c := &codexEntry{file: filepath.Join(home, "config.toml"), command: executable, result: "created"}
	var err error
	if c.old, c.mode, err = readCodexConfig(c.file); err != nil {
		return nil, err
	}
	newline := "\n"
	if crlf := bytes.Count(c.old, []byte("\r\n")); 2*crlf > bytes.Count(c.old, []byte("\n")) {
		newline = "\r\n"
	}
	lines := strings.SplitAfter(string(c.old), "\n")
	found, err := findCodexEntry(lines)
	if err != nil {
		return nil, err
	}
	var tools []codexTool
	if found != nil {
		// Ours is the agent-bus executable with exactly our arguments. Legacy is
		// the retired Python bus as it was started: python -m agent_bus.cli ... mcp.
		// Anything else, however close, is another program's entry and is kept.
		command, isString := tomlString(found.keys["command"])
		args, isList := tomlStrings(found.keys["args"])
		// The program's name by the host's own rules: exact on Unix; on Windows
		// without regard to case, and with or without .exe.
		base := filepath.Base(command)
		if runtime.GOOS == "windows" {
			base = strings.TrimSuffix(strings.ToLower(base), ".exe")
		}
		switch {
		case !isString || !isList:
			return nil, codexRefusal("foreign_entry")
		case slices.Equal(args, codexArgs) && (command == executable || base == "agent-bus"):
			if found.extra {
				return nil, codexRefusal("unsupported_form") // R2-6
			}
			c.result, tools = "replaced", found.tools
		case legacyPython.MatchString(base) && legacyBusArgs(args):
			if found.policy {
				return nil, codexRefusal("unsupported_form") // the rewrite would drop it and write approve (D136)
			}
			c.result, tools = "replaced_legacy", found.tools // its subtables are the operator's too (D136)
		default:
			return nil, codexRefusal("foreign_entry")
		}
	}
	for _, name := range codexApprovedTools {
		if !slices.ContainsFunc(tools, func(tool codexTool) bool { return tool.name == name }) {
			tools = append(tools, codexTool{name, `"approve"`})
		}
	}
	text := []string{"[mcp_servers.agent-bus]", "command = " + tomlQuote(executable), `args = ["attach", "--provider", "codex"]`, "tool_timeout_sec = 900"}
	if len(env) != 0 {
		text = append(text, "[mcp_servers.agent-bus.env]")
	}
	for _, variable := range env {
		text = append(text, variable[0]+" = "+tomlQuote(variable[1]))
	}
	for _, tool := range tools {
		text = append(text, "[mcp_servers.agent-bus.tools."+tool.name+"]") // a bare key: findCodexEntry refuses any other
		if tool.mode != "" {
			text = append(text, "approval_mode = "+tool.mode)
		}
	}
	entry := strings.Join(text, newline) + newline
	switch {
	case found == nil && len(c.old) != 0 && !bytes.HasSuffix(c.old, []byte("\n")):
		c.content = []byte(string(c.old) + newline + entry)
	case found == nil:
		c.content = []byte(string(c.old) + entry)
	default:
		if found.end == len(lines) && !strings.HasSuffix(lines[found.end-1], "\n") {
			entry = strings.TrimSuffix(entry, newline) // the file ended inside the entry with no newline
		}
		c.content = []byte(strings.Join(lines[:found.start], "") + entry + strings.Join(lines[found.end:], ""))
	}
	if bytes.Equal(c.content, c.old) {
		c.result = "unchanged"
	}
	return c, nil
}

// legacyBusArgs reports whether Python itself is given -m agent_bus.cli, and
// mcp after it. The arguments are read by Python's own option rules. Its
// options end at the first argument that is not one, and at -c or -m, which
// take the rest of their argument or the next one: a -m after a script path
// or after -c belongs to that program. Short options may share an argument.
// -W, -X and --check-hash-based-pycs take a value; a long option has no
// attached form, and every other long option prints and exits.
func legacyBusArgs(args []string) bool {
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--check-hash-based-pycs" {
			i++ // the option's value
			continue
		}
		if len(arg) < 2 || arg[0] != '-' || arg[1] == '-' {
			return false
		}
	cluster:
		for j := 1; j < len(arg); j++ {
			switch arg[j] {
			case 'c':
				return false
			case 'm':
				module, rest := arg[j+1:], args[i+1:]
				if module == "" && len(rest) != 0 {
					module, rest = rest[0], rest[1:]
				}
				return module == "agent_bus.cli" && slices.Contains(rest, "mcp")
			case 'W', 'X':
				if j+1 == len(arg) {
					i++ // the value is the next argument
				}
				break cluster
			}
		}
	}
	return false
}

// codexFound is the entry as the file has it: the lines from the header
// [mcp_servers.agent-bus] to the last line of its last subtable.
type codexFound struct {
	start, end int               // lines[start:end]
	keys       map[string]string // the main table's keys and their values, as written
	tools      []codexTool
	extra      bool // a key or subtable the installer does not write
	policy     bool // one of those that sets tool approval or availability: a default mode, enabled, a tool list, or anything under tools
}

// findCodexEntry finds the entry. It refuses the forms that cannot be edited
// as a whole table: an inline table, dotted keys, an array of tables, the
// entry in more than one place, a table or key given twice, a name of the
// entry written with an escape or as a quoted string that is not a bare key,
// and a value that does not end on its line. A line inside a multi-line string of another
// table is text: it is never a header or a key.
func findCodexEntry(lines []string) (*codexFound, error) {
	unsupported := codexRefusal("unsupported_form")
	var found *codexFound
	var table []string
	inside, open, seen := false, "", map[string]bool{}
	for i, line := range lines {
		// Four quotes in a row close or open a multi-line string in a way this scanner does not follow.
		if strings.Contains(line, `""""`) || strings.Contains(line, "''''") {
			return nil, unsupported
		}
		if open != "" {
			open = tomlMultiline(line, open)
			continue
		}
		line = strings.TrimSpace(line)
		if line == "" || line[0] == '#' {
			continue
		}
		if line[0] == '[' {
			brackets := 1
			if strings.HasPrefix(line, "[[") {
				brackets = 2
			}
			path, rest, plain, ok := tomlKey(line[brackets:])
			if !ok || !strings.HasPrefix(rest, "]]"[:brackets]) || !tomlLineEnds(rest[brackets:]) {
				if inside || strings.Contains(line, codexEntryPath[0]) {
					return nil, unsupported
				}
				open = tomlMultiline(line, "") // not a header: a line of a value in another table
				continue
			}
			servers := path[0] == codexEntryPath[0]
			mine := len(path) >= 2 && slices.Equal(path[:2], codexEntryPath)
			// In our entry a name is a bare key: not one written with an escape or as another quoted string.
			if mine && !plain || brackets == 2 && (mine || servers && len(path) == 1) {
				return nil, unsupported
			}
			table = path
			if !mine {
				inside = false
				continue
			}
			// The header [mcp_servers.agent-bus] comes once and first; its
			// subtables follow it with no other table between, each once.
			name := strings.Join(path, "\x00")
			if main := len(path) == 2; main != !inside || main && found != nil || seen[name] {
				return nil, unsupported
			}
			seen[name] = true
			if !inside {
				found, inside = &codexFound{start: i, keys: map[string]string{}}, true
			}
			switch sub := path[2:]; {
			case len(sub) == 0, len(sub) == 1 && sub[0] == "env":
			case len(sub) == 2 && sub[0] == "tools":
				found.tools = append(found.tools, codexTool{name: sub[1]})
			default:
				found.extra, found.policy = true, found.policy || sub[0] == "tools" && len(sub) > 2
			}
			found.end = i + 1
			continue
		}
		key, value, plain, ok := tomlKey(line)
		if ok = ok && strings.HasPrefix(value, "="); ok {
			value = strings.TrimSpace(value[1:])
		}
		if !inside {
			// An inline table or dotted keys that define the entry, or all of mcp_servers.
			full := slices.Concat(table, key)
			switch {
			case !ok && len(table) == 0 && strings.Contains(line, codexEntryPath[0]):
				return nil, unsupported
			case ok && full[0] == codexEntryPath[0] && (len(full) == 1 || full[1] == codexEntryPath[1]):
				return nil, unsupported
			case ok:
				open = tomlMultiline(value, "")
			default:
				open = tomlMultiline(line, "")
			}
			continue
		}
		name := strings.Join(slices.Concat(table, key), "\x00")
		if !ok || !plain || seen[name] || !tomlOneLine(value) {
			return nil, unsupported
		}
		seen[name] = true
		found.end = i + 1
		dropped := true
		switch sub := table[2:]; {
		case len(key) != 1:
		case len(sub) == 0:
			dropped = !slices.Contains([]string{"command", "args", "tool_timeout_sec"}, key[0])
			found.keys[key[0]] = value
		case sub[0] == "env":
			_, isString := tomlString(value)
			dropped = !isString || !slices.Contains([]string{platform.ClientDirVariable, "XDG_CONFIG_HOME", "XDG_STATE_HOME"}, key[0])
		case len(sub) == 2 && sub[0] == "tools" && key[0] == "approval_mode":
			found.tools[len(found.tools)-1].mode, dropped = value, false
		}
		first := slices.Concat(table[2:], key)[0]
		found.extra = found.extra || dropped
		found.policy = found.policy || dropped && slices.Contains([]string{"tools", "default_tools_approval_mode", "enabled", "enabled_tools", "disabled_tools"}, first)
	}
	return found, nil
}

// tomlKey reads a bare, quoted or dotted key from the start of s and returns
// what follows it. plain is false when a part is written with an escape or as
// a quoted string that is not a bare key, or is empty.
func tomlKey(s string) (path []string, rest string, plain, ok bool) {
	for plain = true; ; {
		s = strings.TrimLeft(s, " \t")
		part := tomlBareKey.FindString(s)
		if part != "" {
			s = s[len(part):]
		} else {
			from := s
			if part, s, ok = tomlReadString(s); !ok {
				return nil, "", false, false
			}
			plain = plain && tomlBareKey.FindString(part) == part && part != "" && !strings.Contains(from[:len(from)-len(s)], `\`)
		}
		path = append(path, part)
		if s = strings.TrimLeft(s, " \t"); !strings.HasPrefix(s, ".") {
			return path, s, plain, true
		}
		s = s[1:]
	}
}

// tomlMultiline follows multi-line strings through one line of text. open is
// the delimiter of the string the line starts in, or empty; the result is the
// delimiter of the string still open at its end.
func tomlMultiline(s, open string) string {
	for s != "" {
		switch {
		case open != "":
			end := strings.Index(s, open)
			if end < 0 {
				return open
			}
			if escapes := end - len(strings.TrimRight(s[:end], `\`)); open == `"""` && escapes%2 == 1 {
				s = s[end+1:] // an escaped quote does not close a basic string
				continue
			}
			s, open = s[end+3:], ""
		case s[0] == '#':
			return ""
		case strings.HasPrefix(s, `"""`), strings.HasPrefix(s, "'''"):
			open, s = s[:3], s[3:]
		case s[0] == '"' || s[0] == '\'':
			_, rest, ok := tomlReadString(s)
			if !ok {
				return ""
			}
			s = rest
		default:
			s = s[1:]
		}
	}
	return open
}

// tomlLineEnds reports whether only space or a comment is left.
func tomlLineEnds(s string) bool {
	s = strings.TrimSpace(s)
	return s == "" || s[0] == '#'
}

// tomlOneLine reports whether a value is complete on its line: no multi-line
// string, every string closed and every bracket matched.
func tomlOneLine(value string) bool {
	depth := 0
	for s := value; s != ""; {
		switch s[0] {
		case '#':
			return depth == 0 && s != value
		case '"', '\'':
			_, rest, ok := tomlReadString(s)
			if !ok {
				return false
			}
			s = rest
			continue
		case '[', '{':
			depth++
		case ']', '}':
			depth--
		}
		s = s[1:]
	}
	return depth == 0 && value != ""
}

// tomlReadString reads one single-line string from the start of s.
func tomlReadString(s string) (value, rest string, ok bool) {
	if s == "" || s[0] != '"' && s[0] != '\'' || strings.HasPrefix(s, `"""`) || strings.HasPrefix(s, `'''`) {
		return "", "", false
	}
	for end := 1; end < len(s); end++ {
		switch {
		case s[end] == '\\' && s[0] == '"':
			end++
		case s[end] == s[0] && s[0] == '\'':
			return s[1:end], s[end+1:], true
		case s[end] == s[0]:
			value, err := strconv.Unquote(s[:end+1])
			return value, s[end+1:], err == nil
		}
	}
	return "", "", false
}

// tomlString reads a value that is one string.
func tomlString(value string) (string, bool) {
	text, rest, ok := tomlReadString(value)
	return text, ok && tomlLineEnds(rest)
}

// tomlStrings reads a value that is one array of strings on one line.
func tomlStrings(value string) (list []string, ok bool) {
	if !strings.HasPrefix(value, "[") {
		return nil, false
	}
	for s := strings.TrimSpace(value[1:]); ; {
		if strings.HasPrefix(s, "]") {
			return list, tomlLineEnds(s[1:])
		}
		text, rest, ok := tomlReadString(s)
		if !ok {
			return nil, false
		}
		list = append(list, text)
		if s = strings.TrimSpace(rest); strings.HasPrefix(s, ",") {
			s = strings.TrimSpace(s[1:])
		} else if !strings.HasPrefix(s, "]") {
			return nil, false
		}
	}
}

// tomlQuote writes a TOML basic string.
func tomlQuote(s string) string {
	var quoted strings.Builder
	quoted.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			quoted.WriteByte('\\')
			quoted.WriteRune(r)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&quoted, `\u%04X`, r)
		default:
			quoted.WriteRune(r)
		}
	}
	quoted.WriteByte('"')
	return quoted.String()
}

// backUp copies the whole file before a write that changes an existing entry
// (D134, ruling Q2), and reads the copy back. The directory is opened owner-only
// and never through a link, and the copy is published through that handle
// under a name not yet taken: a backup made earlier is never replaced.
func (c *codexEntry) backUp(dir string) error {
	if c.result != "replaced" && c.result != "replaced_legacy" {
		return nil
	}
	refused := codexRefusal("unsupported_form")
	if makeParents(filepath.Dir(dir)) != nil {
		return refused
	}
	backups, err := platform.OpenPublicationDir(dir)
	if err != nil {
		return refused
	}
	defer backups.Close()
	name := "config.toml." + codexNow().UTC().Format("20060102T150405Z")
	for n := 2; ; n++ {
		err = backups.Publish(func(w io.Writer) error { _, err := w.Write(c.old); return err }, func() (string, error) { return name, nil })
		if !errors.Is(err, fs.ErrExist) || n > 100 {
			break
		}
		name = fmt.Sprintf("%s-%d", strings.SplitN(name, "-", 2)[0], n)
	}
	if err != nil {
		return refused
	}
	kept, err := backups.OpenOwnerFile(name)
	if err != nil {
		return refused
	}
	defer kept.Close()
	if copied, err := io.ReadAll(kept); err != nil || !bytes.Equal(copied, c.old) {
		return refused
	}
	c.backup = filepath.Join(dir, name)
	return nil
}

// apply writes the file when the entry changes, then reads the entry back
// through Codex. A file that changed since the checks is refused, not overwritten.
func (c *codexEntry) apply(ctx context.Context) (map[string]string, bool, error) {
	data := map[string]string{"file": platform.ToContractPath(c.file), "case": c.result}
	if c.backup != "" {
		data["backup"] = platform.ToContractPath(c.backup)
	}
	if c.result != "unchanged" {
		// Looked at again just before the write: the bytes and the mode it had at the checks.
		now, mode, err := readCodexConfig(c.file)
		if err == nil && (mode != c.mode || !bytes.Equal(now, c.old)) {
			err = os.ErrInvalid
		}
		if err == nil {
			err = makeParents(filepath.Dir(c.file))
		}
		if err == nil {
			err = platform.WriteAtomic(c.file, c.content, c.mode)
		}
		if err != nil {
			return nil, false, codexRefusal("unsupported_form")
		}
	}
	if data["readback"] = c.readback(ctx); data["readback"] == "mismatch" {
		refused := map[string]string{"role": "codex_config", "reason": "readback_mismatch"}
		if c.backup != "" {
			refused["backup"] = data["backup"]
		}
		return nil, false, contract.Refuse(contract.CodeUnsafeLocation).WithData(refused)
	}
	return data, c.result != "unchanged", nil
}

// readback asks the codex on PATH what it loads for the entry. Its output is
// compared and never shown. Only a reply that shows another command or other
// args is a mismatch; no codex, a failed run or a reply with no command is
// could_not_check, never verified.
func (c *codexEntry) readback(ctx context.Context) string {
	program, err := exec.LookPath("codex")
	if err != nil {
		return "could_not_check"
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	type server struct {
		Command *string
		Args    []string
	}
	var shown struct {
		server
		Transport *server
	}
	if out, err := exec.CommandContext(ctx, program, "mcp", "get", "agent-bus", "--json").Output(); err != nil || json.Unmarshal(out, &shown) != nil {
		return "could_not_check"
	}
	if shown.Transport != nil {
		shown.server = *shown.Transport
	}
	switch {
	case shown.Command == nil:
		return "could_not_check"
	case *shown.Command != c.command || !slices.Equal(shown.Args, codexArgs):
		return "mismatch"
	}
	return "verified"
}
