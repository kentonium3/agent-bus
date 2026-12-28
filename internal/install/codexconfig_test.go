package install

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// Risk: a test run reaches a real Codex home (~/.codex, ~/.codex-work) or the
// real HOME. The sentinels stand for the operator's own values: the shared
// fixture must replace both before any installer code resolves a path.
func TestCodexHomePinned(t *testing.T) {
	t.Setenv("CODEX_HOME", "/example-outside/codex-home")
	t.Setenv("HOME", "/example-outside/home")
	t.Setenv("USERPROFILE", "/example-outside/home")
	// A stand-in for the operator's own codex is on PATH before the fixture: the
	// fixture's PATH pin must hide it, or the readback of any test would run it.
	outside := t.TempDir()
	writeTestFile(t, filepath.Join(outside, "codex"), "#!/bin/sh\nexit 0\n", 0700)
	writeTestFile(t, filepath.Join(outside, "codex.exe"), "", 0700)
	t.Setenv("PATH", outside)
	if _, err := exec.LookPath("codex"); err != nil {
		t.Fatal("the stand-in codex is not found before the fixture, so the PATH check below proves nothing")
	}
	p := agentsFixture(t)
	if _, err := exec.LookPath("codex"); err == nil {
		t.Error("PATH: a codex outside the fixture is still found after the fixture")
	}
	under := func(path string) bool {
		root, err := filepath.Abs(filepath.Clean(p.home))
		maintenanceOK(t, err)
		path, err = filepath.Abs(filepath.Clean(path))
		maintenanceOK(t, err)
		return path == root || strings.HasPrefix(path, root+string(filepath.Separator))
	}
	home, err := platform.ClientHome()
	maintenanceOK(t, err)
	if !under(home) {
		t.Error("HOME: the client home is outside the fixture's temporary root")
	}
	if !under(codexHome(home)) {
		t.Error("CODEX_HOME: the Codex home is outside the fixture's temporary root")
	}
}

// Every value of an entry that was in the file before the run carries this
// marker, so one scan shows whether any of them reached an output.
const codexOldMarker = "example-old-"

const (
	codexBefore = "# example-leading comment\nmodel = \"example-model\"\n\n[mcp_servers.example-other]\ncommand = \"example-other-command\"\n\n" +
		"[mcp_servers.example-other.env]\nEXAMPLE_OTHER = \"example-other-value\"\n\n# example-comment between tables\n"
	// The file ends without a newline: the writer neither adds nor drops one outside the entry.
	codexAfter  = "\n# example-comment before the last table\n[example-trailing]\nkey = \"example-trailing-value\""
	codexLegacy = "[mcp_servers.agent-bus]\ncommand = \"/example-old-venv/bin/python3\"\nargs = [\"-m\", \"agent_bus.cli\", \"mcp\", \"--example-old-flag\"]\n" +
		"# example-old-comment\n\n[mcp_servers.agent-bus.env]\nAGENT_BUS_TOKEN_FILE = \"/example-old-token-path\"\n\n" +
		"[mcp_servers.agent-bus.tools.example-old-read]\napproval_mode = \"approve\"\n\n[mcp_servers.agent-bus.tools.example-old-send]\napproval_mode = \"prompt\"\n"
	// codexJoinApprove is the tools text of an entry from before D136.
	codexJoinApprove = "[mcp_servers.agent-bus.tools.join_form]\napproval_mode = \"approve\"\n[mcp_servers.agent-bus.tools.join_acknowledge]\napproval_mode = \"approve\"\n"
	// codexPreApproved is D136's list, written out by hand and not read from the product.
	codexPreApproved = "join_form join_acknowledge message_send message_reply reply_to_bus message_read message_ack message_plan " +
		"message_delivery message_reconcile work_assign work_begin work_defer work_finish work_cancel work_read project_roster " +
		"session_status governance_acknowledge governance_inspect governance_status program_status wake_status"
	codexHeld = "wake_configure"
)

// codexToolText is one tools.<t> subtable; mode is the value as written, or empty for a bare subtable.
func codexToolText(name, mode string) string {
	text := "[mcp_servers.agent-bus.tools." + name + "]\n"
	if mode != "" {
		text += "approval_mode = " + mode + "\n"
	}
	return text
}

// codexApproveExcept is the approve subtable of each pre-approved tool, in
// list order, but for the names given.
func codexApproveExcept(except ...string) (text string) {
	for _, name := range strings.Fields(codexPreApproved) {
		if !slices.Contains(except, name) {
			text += codexToolText(name, `"approve"`)
		}
	}
	return text
}

// codexApprove is the tools text of a created entry: 23 values, none for wake_configure.
var codexApprove = codexApproveExcept()

// codexFixture is the shared scratch profile with codex alone named.
func codexFixture(t *testing.T) *agentsProfile {
	t.Helper()
	p := agentsFixture(t)
	p.opts["agents"] = "codex"
	return p
}

func (p *agentsProfile) codexConfig() string { return filepath.Join(p.codexHome, "config.toml") }

func (p *agentsProfile) codexBackups() string {
	return filepath.Join(p.client, "codex-config-backups")
}

// codexEntryText is the entry as the contract states it, written out by hand.
func codexEntryText(command, env, tools string) string {
	return "[mcp_servers.agent-bus]\ncommand = " + strconv.Quote(command) + "\nargs = [\"attach\", \"--provider\", \"codex\"]\ntool_timeout_sec = 900\n" + env + tools
}

// codexWant is the entry this fixture's install writes.
func (p *agentsProfile) codexWant(t *testing.T) string {
	t.Helper()
	executable, err := cli.InvokedExecutable()
	maintenanceOK(t, err)
	return codexEntryText(executable, "[mcp_servers.agent-bus.env]\nAGENT_BUS_CLIENT_DIR = "+strconv.Quote(p.client)+"\n", codexApprove)
}

type codexOut struct {
	File, Case, Backup, Readback string
}

// codexRun runs the install. It returns the codex_config member or the
// refusal's data, and fails when a value of the old entry is in the output.
func (p *agentsProfile) codexRun(t *testing.T) (codexOut, map[string]string) {
	t.Helper()
	result, err := Configure(context.Background(), p.opts, nil)
	var refusal *contract.Refusal
	shown := any(result)
	if errors.As(err, &refusal) {
		shown = []any{refusal.Data, refusal.Command, refusal.Error()}
	} else if err != nil {
		t.Fatal("install configure failed without a refusal")
	}
	raw, err := json.Marshal(shown)
	maintenanceOK(t, err)
	if strings.Contains(string(raw), codexOldMarker) {
		t.Fatal("a value of the old entry is in the output")
	}
	if refusal != nil {
		data, _ := refusal.Data.(map[string]string)
		if refusal.Code != contract.CodeUnsafeLocation || data["role"] != "codex_config" {
			t.Fatalf("refused %s for role %q, want unsafe_location for codex_config", refusal.Code, data["role"])
		}
		return codexOut{}, data
	}
	var out struct {
		Entry *codexOut `json:"codex_config"`
	}
	maintenanceOK(t, json.Unmarshal(raw, &struct{ Data any }{&out}))
	if out.Entry == nil {
		t.Fatal("the result has no codex_config")
	}
	for _, path := range []string{out.Entry.File, out.Entry.Backup} {
		if native, err := platform.FromContractPath(path); path != "" && err != nil {
			t.Fatalf("a codex_config path is not a contract path: %v", native)
		}
	}
	if native, _ := platform.FromContractPath(out.Entry.File); native != p.codexConfig() {
		t.Fatal("codex_config.file is not the config.toml of the selected CODEX_HOME")
	}
	return *out.Entry, nil
}

// codexBackup reads the one backup the result names.
func (p *agentsProfile) codexBackup(t *testing.T, contractPath string) string {
	t.Helper()
	native, err := platform.FromContractPath(contractPath)
	maintenanceOK(t, err)
	if filepath.Dir(native) != p.codexBackups() || !strings.HasPrefix(filepath.Base(native), "config.toml.") {
		t.Fatal("the backup is not config.toml.<stamp> under the client state directory's codex-config-backups")
	}
	if _, err := time.Parse("20060102T150405Z", strings.TrimPrefix(filepath.Base(native), "config.toml.")); err != nil {
		t.Fatal("the backup's name does not end in a UTC stamp")
	}
	requireOwners(t, native)
	kept, err := os.ReadFile(native)
	maintenanceOK(t, err)
	return string(kept)
}

func readCodex(t *testing.T, p *agentsProfile) string {
	t.Helper()
	raw, err := os.ReadFile(p.codexConfig())
	maintenanceOK(t, err)
	return string(raw)
}

// unsetEnv removes a variable for the test; the value is restored after it and never printed.
func unsetEnv(t *testing.T, name string) {
	t.Helper()
	t.Setenv(name, "")
	maintenanceOK(t, os.Unsetenv(name))
}

// TestCodexConfigEntry owns the Codex server entry (D7, D134, R2-5, R2-6).
// Risk: the operator's Codex config is damaged, a value of a replaced entry
// leaks, or an entry the installer does not own is edited.
func TestCodexConfigEntry(t *testing.T) {
	// again runs the install a second time: a no-op that makes no backup.
	again := func(t *testing.T, p *agentsProfile) {
		t.Helper()
		before := p.listing(t)
		if out, _ := p.codexRun(t); out.Case != "unchanged" || out.Backup != "" {
			t.Errorf("a second run = case %q, want unchanged with no backup", out.Case)
		}
		if changed := p.changed(t, before); len(changed) != 0 {
			t.Errorf("a second run changed %v", changed)
		}
	}

	// Risk: a first install adds more than the entry, or leaves a file others can read.
	t.Run("absent", func(t *testing.T) {
		p := codexFixture(t)
		out, _ := p.codexRun(t)
		if out.Case != "created" || out.Backup != "" || out.Readback != "could_not_check" {
			t.Fatalf("no file: %+v, want created, no backup, could_not_check", out)
		}
		if got := readCodex(t, p); got != p.codexWant(t) {
			t.Fatalf("the new file is not exactly the entry:\n%s", got)
		}
		requireOwners(t, p.codexConfig())
		again(t, p)

		// A file with no entry: the entry is appended after one separator.
		for _, old := range []string{codexBefore + codexAfter, codexBefore + codexAfter + "\n"} {
			p = codexFixture(t)
			p.place(t, p.codexConfig(), old)
			if out, _ := p.codexRun(t); out.Case != "created" || out.Backup != "" {
				t.Fatalf("no entry: %+v, want created and no backup", out)
			}
			if got := readCodex(t, p); got != strings.TrimSuffix(old, "\n")+"\n"+p.codexWant(t) {
				t.Fatal("an appended entry changed the bytes before it")
			}
			requireMissing(t, p.codexBackups())
			again(t, p)
		}
	})

	// Risk: text inside a multi-line string that looks like the entry is
	// edited as if it were the entry, and no server entry is installed.
	t.Run("a sample entry inside a multi-line string", func(t *testing.T) {
		for _, quote := range []string{`"""`, "'''"} {
			p := codexFixture(t)
			old := "developer_instructions = " + quote + "\nexample-instructions with a sample:\n[mcp_servers.agent-bus]\ncommand = \"/example-sample/python3\"\n" +
				"args = [\"-m\", \"agent_bus.cli\", \"mcp\"]\n[example-sample]\n" + quote + "\n\n[example-trailing]\nkey = \"example-trailing-value\"\n"
			p.place(t, p.codexConfig(), old)
			if out, _ := p.codexRun(t); out.Case != "created" || out.Backup != "" {
				t.Fatalf("%s: case %q, want created: the sample is text, not an entry", quote, out.Case)
			}
			if got := readCodex(t, p); got != old+p.codexWant(t) {
				t.Fatalf("%s: the multi-line string changed, or the entry was not appended", quote)
			}
			again(t, p)
		}
	})

	// Risk: another server's quoted name stops the install, or is rewritten (review r2, 3).
	t.Run("another server's quoted names", func(t *testing.T) {
		for _, old := range []string{
			"[mcp_servers.\"example server\"]\ncommand = \"example-other-command\"\n",
			"[mcp_servers.github]\ncommand = \"example-github\"\n\n[mcp_servers.github.tools.\"search.code\"]\napproval_mode = \"approve\"\n",
		} {
			p := codexFixture(t)
			p.place(t, p.codexConfig(), old)
			if out, _ := p.codexRun(t); out.Case != "created" {
				t.Fatalf("case %q, want created: a quoted name of another server is not ours to refuse", out.Case)
			}
			if got := readCodex(t, p); got != old+p.codexWant(t) {
				t.Fatal("the other server's tables were not kept byte for byte")
			}
			again(t, p)
		}
	})

	// Risk: an install that changes nothing still rewrites the file.
	t.Run("ours identical", func(t *testing.T) {
		p := codexFixture(t)
		p.place(t, p.codexConfig(), codexBefore+p.codexWant(t)+codexAfter)
		before := p.listing(t)["codex-home/config.toml"] // the bytes and the modification time
		if out, _ := p.codexRun(t); out.Case != "unchanged" || out.Backup != "" || p.listing(t)["codex-home/config.toml"] != before {
			t.Fatalf("an identical entry: case %q, want unchanged, no backup and the file not written", out.Case)
		}
		requireMissing(t, p.codexBackups())
		again(t, p)
	})

	// Risk: replacing the installer's own entry touches a line outside it, or
	// changes the file with no copy of what was there.
	t.Run("ours differing", func(t *testing.T) {
		p := codexFixture(t)
		oldCommand := filepath.Join(p.home, codexOldMarker+"bin", "agent-bus")
		old := codexBefore + codexEntryText(oldCommand, "", codexApprove) + codexAfter
		p.place(t, p.codexConfig(), old)
		out, _ := p.codexRun(t)
		if out.Case != "replaced" || p.codexBackup(t, out.Backup) != old {
			t.Fatalf("an old entry of ours: case %q, want replaced with a backup of the old bytes", out.Case)
		}
		if got := readCodex(t, p); got != codexBefore+p.codexWant(t)+codexAfter {
			t.Fatal("a replaced entry changed bytes outside the entry")
		}
		again(t, p)

		// CRLF lines stay CRLF, and the entry is written with them.
		crlf := func(text string) string { return strings.ReplaceAll(text, "\n", "\r\n") }
		p = codexFixture(t)
		p.place(t, p.codexConfig(), crlf(old))
		if out, _ := p.codexRun(t); out.Case != "replaced" {
			t.Fatalf("a CRLF file: case %q, want replaced", out.Case)
		}
		if got := readCodex(t, p); got != crlf(codexBefore+p.codexWant(t)+codexAfter) {
			t.Fatal("a CRLF file did not keep its line endings")
		}
		again(t, p)

		if runtime.GOOS == "windows" {
			return // The mode case below is a POSIX mode.
		}
		// The file keeps its mode.
		p = codexFixture(t)
		p.place(t, p.codexConfig(), old)
		maintenanceOK(t, os.Chmod(p.codexConfig(), 0640))
		p.codexRun(t)
		if info, err := os.Stat(p.codexConfig()); err != nil || info.Mode().Perm() != 0640 {
			t.Error("a replaced config.toml did not keep its mode")
		}
	})

	// Risk: part of the legacy Python-bus entry survives, one of its values
	// (a token path) reaches the output, or the file is changed with no copy.
	t.Run("legacy", func(t *testing.T) {
		p := codexFixture(t)
		old := codexBefore + codexLegacy + codexAfter
		p.place(t, p.codexConfig(), old)
		out, _ := p.codexRun(t)
		if out.Case != "replaced_legacy" || p.codexBackup(t, out.Backup) != old {
			t.Fatalf("the legacy entry: case %q, want replaced_legacy with a backup of the old bytes", out.Case)
		}
		// The comment and blank line that closed the old entry's last table stay: they are outside it.
		// Its tools subtables are the operator's and are kept, values and all (D136).
		executable, err := cli.InvokedExecutable()
		maintenanceOK(t, err)
		want := codexEntryText(executable, "[mcp_servers.agent-bus.env]\nAGENT_BUS_CLIENT_DIR = "+strconv.Quote(p.client)+"\n",
			codexToolText("example-old-read", `"approve"`)+codexToolText("example-old-send", `"prompt"`)+codexApprove)
		if got := readCodex(t, p); got != codexBefore+want+codexAfter {
			t.Fatal("the legacy entry was not replaced as a whole, or bytes outside it changed")
		}
		again(t, p)
		if entries, err := os.ReadDir(p.codexBackups()); err != nil || len(entries) != 1 {
			t.Error("the runs did not leave exactly one backup")
		}

		// The text output shows no value of the old entry either.
		p = codexFixture(t)
		p.place(t, p.codexConfig(), old)
		var stdout, stderr bytes.Buffer
		exit := cli.MainWithHandlers([]string{"install", "configure", "--origin", p.opts["origin"], "--hat", p.opts["hat"], "--machine", p.opts["machine"],
			"--trust-root-file", p.opts["trust-root-file"], "--agents", "codex"}, nil, &stdout, &stderr, cli.Handlers{"install.configure": Configure})
		if text := stdout.String() + stderr.String(); exit != 0 || !strings.Contains(text, "replaced_legacy") || strings.Contains(text, codexOldMarker) {
			t.Errorf("text output: exit %d; it must name replaced_legacy and show no value of the old entry", exit)
		}

		// Post-merge review F3: Python's own options before -m are read by
		// Python's rules. An option that takes a value takes the next argument
		// (--check-hash-based-pycs, -W and -X), or the rest of its own.
		for _, args := range []string{`"--check-hash-based-pycs", "always", "-m", "agent_bus.cli", "example-old-flag", "mcp"`,
			`"-Wignore", "-X", "example-old-dev", "-Bm", "agent_bus.cli", "mcp"`} {
			p = codexFixture(t)
			p.place(t, p.codexConfig(), "[mcp_servers.agent-bus]\ncommand = \"/example-old-venv/bin/python3\"\nargs = ["+args+"]\n")
			if out, _ := p.codexRun(t); out.Case != "replaced_legacy" {
				t.Errorf("python with the arguments %s: case %q, want replaced_legacy", args, out.Case)
			}
		}
	})

	// Risk: an entry the installer does not own, or one in a form it cannot
	// edit safely, is changed instead of refused.
	t.Run("refused", func(t *testing.T) {
		python := "command = \"/example-old-venv/bin/python3\"\nargs = [\"-m\", \"agent_bus.cli\", \"mcp\"]\n"
		for name, row := range map[string]struct{ reason, config string }{
			"foreign":                      {"foreign_entry", codexBefore + "[mcp_servers.agent-bus]\ncommand = \"/example-old-foreign/server\"\nargs = [\"example-old-arg\"]\n" + codexAfter},
			"foreign, python without mcp":  {"foreign_entry", "[mcp_servers.agent-bus]\ncommand = \"/example-old-venv/bin/python3\"\nargs = [\"-m\", \"example-old-module\"]\n"},
			"inline table":                 {"unsupported_form", "mcp_servers.agent-bus = { command = \"example-old-inline\" }\n" + codexAfter},
			"inline table under the table": {"unsupported_form", "[mcp_servers]\nagent-bus = { command = \"example-old-inline\" }\n"},
			"dotted key at the root":       {"unsupported_form", "mcp_servers.agent-bus.command = \"example-old-dotted\"\n"},
			"dotted key under the table":   {"unsupported_form", "[mcp_servers]\nagent-bus.command = \"example-old-dotted\"\n"},
			"array of tables":              {"unsupported_form", "[[mcp_servers.agent-bus]]\n" + python},
			"a subtable with no table":     {"unsupported_form", "[mcp_servers.agent-bus.env]\nEXAMPLE = \"example-old-value\"\n"},
			"the entry in two places":      {"unsupported_form", "[mcp_servers.agent-bus]\n" + python + "[example-between]\n[mcp_servers.agent-bus.env]\nEXAMPLE = \"example-old-value\"\n"},
			"a value over several lines":   {"unsupported_form", "[mcp_servers.agent-bus]\ncommand = \"/example-old-venv/bin/python3\"\nargs = [\n  \"-m\", \"agent_bus.cli\",\n  \"mcp\",\n]\n"},
			// A live server of another program that happens to take our arguments, or a
			// Python program that is not the retired bus, is never replaced (review r1, 3).
			"foreign router with our args": {"foreign_entry", "[mcp_servers.agent-bus]\ncommand = \"/example-old-router/bin/example-router\"\nargs = [\"attach\", \"--provider\", \"codex\"]\n"},
			"python, another module":       {"foreign_entry", "[mcp_servers.agent-bus]\ncommand = \"/example-old-venv/bin/python3\"\nargs = [\"-m\", \"example-old-module\", \"agent_bus.cli\", \"mcp\"]\n"},
			// A header that names the entry through an escape is not skipped and then duplicated (review r1, 7).
			"an escaped quoted header": {"unsupported_form", "[mcp_servers.\"\\u0061gent-bus\"]\n" + python},
			// -m after a script path is the script's own argument, not Python's module option (review r2, 1).
			"python, a script before -m": {"foreign_entry", "[mcp_servers.agent-bus]\ncommand = \"/example-old-venv/bin/python3\"\nargs = [\"/example-old-router.py\", \"-m\", \"agent_bus.cli\", \"mcp\"]\n"},
			// -c with its program in the same argument ends Python's options too: the -m after it
			// is the program's own argument (post-merge review F3).
			"python, -c with its text attached": {"foreign_entry", "[mcp_servers.agent-bus]\ncommand = \"/example-old-venv/bin/python3\"\nargs = [\"-cpass\", \"-m\", \"agent_bus.cli\", \"mcp\"]\n"},
			// Four quotes in a row end a multi-line string in a way the scanner does not follow (review r2, 2).
			"four quotes in a row":       {"unsupported_form", "example = [\"\"\"example-old-first\"\"\"\", \"\"\"example-old-second\n[mcp_servers.agent-bus]\n" + python + "[example-old-sample]\n\"\"\"]\n"},
			"legacy, a table twice":      {"unsupported_form", "[mcp_servers.agent-bus]\n" + python + "[mcp_servers.agent-bus.env]\nA = \"example-old-1\"\n[mcp_servers.agent-bus.env]\nB = \"example-old-2\"\n"},
			"legacy, a key twice":        {"unsupported_form", "[mcp_servers.agent-bus]\n" + python + "command = \"/example-old-second/python3\"\n"},
			"ours, an empty tool name":   {"unsupported_form", "OURS" + "[mcp_servers.agent-bus.tools.\"\"]\napproval_mode = \"approve\"\n"},
			"ours with another key":      {"unsupported_form", "OURS" + "startup_timeout_sec = 5\n"},
			"ours with another tool key": {"unsupported_form", "OURS" + "[mcp_servers.agent-bus.tools.example-old-tool]\nenabled = false\n"},
			"ours with another subtable": {"unsupported_form", "OURS" + "[mcp_servers.agent-bus.example-old-table]\n"},
			// Risk: an operator's choice for every tool is overridden tool by tool by the 23 approve values (D136).
			"ours with a default approval mode": {"unsupported_form", "OURS" + "default_tools_approval_mode = \"prompt\"\n"},
			// Risk: a tool value in a form the reader skips is dropped and replaced by approve (D136).
			"ours, a tool value as a dotted key":         {"unsupported_form", "OURS" + "tools.message_send.approval_mode = \"prompt\"\n"},
			"ours, a tool value dotted under tools":      {"unsupported_form", "OURS" + "[mcp_servers.agent-bus.tools]\nmessage_send.approval_mode = \"prompt\"\n"},
			"ours, a tool value as an inline table":      {"unsupported_form", "OURS" + "[mcp_servers.agent-bus.tools]\nmessage_send = { approval_mode = \"prompt\" }\n"},
			"ours, the tools table as an inline table":   {"unsupported_form", "OURS" + "tools = { message_send = { approval_mode = \"prompt\" } }\n"},
			"ours, a tool value dotted inside its table": {"unsupported_form", "OURS" + "[mcp_servers.agent-bus.tools.message_send]\napproval_mode.example-old = \"prompt\"\n"},
			// Risk: a legacy entry's approval policy that the rewrite cannot keep is dropped, and
			// the installer then writes approve where the operator asked for a prompt (post-merge r1, 1).
			"legacy with a default approval mode":  {"unsupported_form", "[mcp_servers.agent-bus]\n" + python + "default_tools_approval_mode = \"prompt\"\n"},
			"legacy, a tool value as a dotted key": {"unsupported_form", "[mcp_servers.agent-bus]\n" + python + "tools.message_send.approval_mode = \"prompt\"\n"},
			"legacy, a tool value as inline table": {"unsupported_form", "[mcp_servers.agent-bus]\n" + python + "[mcp_servers.agent-bus.tools]\nmessage_send = { approval_mode = \"prompt\" }\n"},
			// Risk: a tool the operator disabled on the legacy entry comes back, pre-approved (post-merge r2, 1).
			"legacy with a tool denylist":  {"unsupported_form", "[mcp_servers.agent-bus]\n" + python + "disabled_tools = [\"message_send\"]\n"},
			"legacy with a tool allowlist": {"unsupported_form", "[mcp_servers.agent-bus]\n" + python + "enabled_tools = [\"message_read\"]\n"},
			"legacy, the server disabled":  {"unsupported_form", "[mcp_servers.agent-bus]\n" + python + "enabled = false\n"},
			// Risk: a reinstall of our own entry drops the same controls instead of refusing.
			"ours with a tool denylist":             {"unsupported_form", "OURS" + "disabled_tools = [\"message_send\"]\n"},
			"legacy, another key in a tool's table": {"unsupported_form", "[mcp_servers.agent-bus]\n" + python + "[mcp_servers.agent-bus.tools.message_send]\nexample-old-key = \"prompt\"\n"},
		} {
			p := codexFixture(t)
			ours := codexEntryText(filepath.Join(p.home, codexOldMarker+"bin", "agent-bus"), "", "")
			p.place(t, p.codexConfig(), strings.Replace(row.config, "OURS", ours, 1))
			before := p.listing(t)
			if _, refused := p.codexRun(t); !reflect.DeepEqual(refused, map[string]string{"role": "codex_config", "reason": row.reason}) {
				t.Errorf("%s: refusal data has reason %q and %d members, want only the role and %s", name, refused["reason"], len(refused), row.reason)
			}
			if changed := p.changed(t, before); len(changed) != 0 {
				t.Errorf("%s: the refused run changed %v", name, changed)
			}
		}

		// On Unix a program's name is exact: AGENT-BUS is another program (review r2, 1).
		if runtime.GOOS != "windows" {
			p := codexFixture(t)
			p.place(t, p.codexConfig(), codexEntryText(filepath.Join(p.home, codexOldMarker+"bin", "AGENT-BUS"), "", ""))
			before := p.listing(t)
			if _, refused := p.codexRun(t); refused["reason"] != "foreign_entry" {
				t.Errorf("AGENT-BUS on Unix: reason %q, want foreign_entry", refused["reason"])
			}
			if changed := p.changed(t, before); len(changed) != 0 {
				t.Errorf("AGENT-BUS on Unix: the refused run changed %v", changed)
			}
		}

		// A config.toml that is a link is not read through, followed or replaced.
		p := codexFixture(t)
		p.place(t, filepath.Join(p.home, "elsewhere.toml"), codexBefore)
		maintenanceOK(t, os.Mkdir(p.codexHome, 0700))
		if err := os.Symlink(filepath.Join(p.home, "elsewhere.toml"), p.codexConfig()); err != nil {
			t.Skip("this account cannot make a symbolic link")
		}
		before := p.listing(t)
		if _, refused := p.codexRun(t); refused["reason"] != "unsupported_form" {
			t.Errorf("a linked config.toml: reason %q, want unsupported_form", refused["reason"])
		}
		if changed := p.changed(t, before); len(changed) != 0 {
			t.Errorf("a linked config.toml: the refused run changed %v", changed)
		}
	})

	// Risk: the whole config.toml is copied through a link to somewhere else
	// (a synced folder), or a backup made earlier is overwritten.
	newOld := func(p *agentsProfile) string {
		return codexBefore + codexEntryText(filepath.Join(p.home, codexOldMarker+"bin", "agent-bus"), "", codexApprove) + codexAfter
	}
	t.Run("backup name taken", func(t *testing.T) {
		// A backup already at this second's name is kept; the new one gets another name.
		p := codexFixture(t)
		old := newOld(p)
		p.place(t, p.codexConfig(), old)
		stamp := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
		codexNow = func() time.Time { return stamp }
		t.Cleanup(func() { codexNow = time.Now })
		// Owner-only as the product makes them: Windows refuses a plain MkdirAll's inherited access.
		maintenanceOK(t, platform.CreateOwnerOnlyDir(p.client))
		maintenanceOK(t, platform.CreateOwnerOnlyDir(p.codexBackups()))
		earlier := filepath.Join(p.codexBackups(), "config.toml.20260102T030405Z")
		writeTestFile(t, earlier, "example-earlier backup\n", 0600)
		out, _ := p.codexRun(t)
		native, err := platform.FromContractPath(out.Backup)
		maintenanceOK(t, err)
		if kept, _ := os.ReadFile(earlier); out.Case != "replaced" || native == earlier || string(kept) != "example-earlier backup\n" {
			t.Fatalf("a backup name already taken: case %q; want replaced, a fresh name and the earlier backup untouched", out.Case)
		}
		if kept, _ := os.ReadFile(native); filepath.Dir(native) != p.codexBackups() || string(kept) != old {
			t.Error("the backup under a fresh name does not hold the old bytes")
		}
		requireOwners(t, native)
	})
	t.Run("backups directory is a link", func(t *testing.T) {
		// Refused, and nothing is written through the link.
		p := codexFixture(t)
		p.place(t, p.codexConfig(), newOld(p))
		maintenanceOK(t, os.MkdirAll(filepath.Join(p.home, "example-synced"), 0700))
		maintenanceOK(t, platform.CreateOwnerOnlyDir(p.client)) // owner-only on Windows too
		if err := os.Symlink(filepath.Join(p.home, "example-synced"), p.codexBackups()); err != nil {
			t.Skip("this account cannot make a symbolic link")
		}
		before := p.listing(t)
		if _, refused := p.codexRun(t); refused["reason"] != "unsupported_form" {
			t.Errorf("a linked backups directory: reason %q, want unsupported_form", refused["reason"])
		}
		if changed := p.changed(t, before); len(changed) != 0 {
			t.Errorf("a linked backups directory: the refused run changed %v", changed)
		}
	})

	// Risk: a reinstall resets an approval the operator chose (R2-6).
	t.Run("reinstall keeps operator policy", func(t *testing.T) {
		p := codexFixture(t)
		policy := "[mcp_servers.agent-bus.tools.join_form]\napproval_mode = \"prompt\"\n[mcp_servers.agent-bus.tools.message_read]\napproval_mode = \"approve\"\n"
		p.place(t, p.codexConfig(), codexBefore+codexEntryText(filepath.Join(p.home, codexOldMarker+"bin", "agent-bus"),
			"[mcp_servers.agent-bus.env]\nAGENT_BUS_CLIENT_DIR = \"/example-old-client\"\n", policy)+codexAfter)
		if out, _ := p.codexRun(t); out.Case != "replaced" {
			t.Fatalf("case %q, want replaced", out.Case)
		}
		executable, err := cli.InvokedExecutable()
		maintenanceOK(t, err)
		want := codexEntryText(executable, "[mcp_servers.agent-bus.env]\nAGENT_BUS_CLIENT_DIR = "+strconv.Quote(p.client)+"\n",
			policy+codexApproveExcept("join_form", "message_read"))
		if got := readCodex(t, p); got != codexBefore+want+codexAfter {
			t.Fatal("the reinstall did not rewrite command, args, env and the timeout only, keeping both approval_mode values")
		}
		// The second reinstall keeps the operator's prompt too (FR-006, SC-002).
		again(t, p)
		if got := readCodex(t, p); got != codexBefore+want+codexAfter {
			t.Fatal("a second reinstall changed an operator value")
		}
	})

	// ours places the installer's own entry, as this fixture's install writes
	// it but for the tools text, runs the install and returns the tools text after it.
	ours := func(t *testing.T, tools string) (p *agentsProfile, out codexOut, after string) {
		t.Helper()
		p = codexFixture(t)
		head := strings.TrimSuffix(p.codexWant(t), codexApprove)
		p.place(t, p.codexConfig(), codexBefore+head+tools+codexAfter)
		out, _ = p.codexRun(t)
		after, found := strings.CutPrefix(readCodex(t, p), codexBefore+head)
		after, closed := strings.CutSuffix(after, codexAfter)
		if !found || !closed {
			t.Fatal("the run changed bytes outside the tools subtables")
		}
		return p, out, after
	}

	// Risk: an install from before D136 is not upgraded, is upgraded with no
	// copy of the old file, or is rewritten again on every later run
	// (FR-007, NFR-002). Risk: the upgrade writes a sandbox, network or
	// permission key, or a file other than config.toml and its backup (C-001, C-002).
	t.Run("an entry from before D136 gains the list", func(t *testing.T) {
		p := codexFixture(t)
		old := codexBefore + strings.TrimSuffix(p.codexWant(t), codexApprove) + codexJoinApprove + codexAfter
		p.place(t, p.codexConfig(), old)
		before := p.listing(t)
		out, _ := p.codexRun(t)
		if out.Case != "replaced" || p.codexBackup(t, out.Backup) != old {
			t.Fatalf("case %q, want replaced with a backup of the old bytes", out.Case)
		}
		got := readCodex(t, p)
		if got != codexBefore+p.codexWant(t)+codexAfter {
			t.Fatal("the upgraded entry is not the join values followed by the 21 new ones")
		}
		for _, key := range []string{"sandbox", "writable_roots", "network_access", "permission", "approval_policy", "rules"} {
			if strings.Contains(strings.TrimSuffix(strings.TrimPrefix(got, codexBefore), codexAfter), key) {
				t.Errorf("the entry carries %q", key)
			}
		}
		for _, path := range p.changed(t, before) {
			if path != "codex-home/config.toml" && !strings.HasPrefix(path, "client") && !strings.HasPrefix(path, ".agents") {
				t.Errorf("the run wrote %s", path)
			}
		}
		if entries, err := os.ReadDir(p.codexHome); err != nil || len(entries) != 1 {
			t.Error("the Codex home holds more than config.toml: no rules file is ever written")
		}
		again(t, p)
	})

	// Risk: the held tool is pre-approved by the installer (FR-004).
	t.Run("the held tool is never written", func(t *testing.T) {
		_, _, replaced := ours(t, codexJoinApprove)
		created := codexFixture(t)
		created.codexRun(t)
		for name, text := range map[string]string{"created": readCodex(t, created), "replaced": replaced} {
			if strings.Contains(text, codexHeld) || strings.Count(text, `approval_mode = "approve"`) != 23 {
				t.Errorf("a %s entry names wake_configure, or has other than 23 approve values", name)
			}
		}
	})

	// Risk: an operator's own approve on the held tool is removed, or the
	// installer writes something more for it (FR-006 on the held tool).
	t.Run("an operator value on the held tool is kept", func(t *testing.T) {
		kept := codexToolText(codexHeld, `"approve"`)
		p, out, after := ours(t, kept)
		if out.Case != "replaced" || after != kept+codexApprove {
			t.Fatalf("case %q; the operator's wake_configure value was not kept as the only text for it", out.Case)
		}
		again(t, p)
	})

	// Risk: the installer turns an operator's bare subtable into pre-approval.
	t.Run("a bare subtable stays bare", func(t *testing.T) {
		kept := codexToolText("message_send", "")
		p, out, after := ours(t, kept)
		if out.Case != "replaced" || after != kept+codexApproveExcept("message_send") {
			t.Fatalf("case %q; a bare message_send subtable gained an approval_mode", out.Case)
		}
		again(t, p)
	})

	// Risk: a comment after the operator's value makes it unreadable, and approve replaces it.
	t.Run("a value with a trailing comment is kept", func(t *testing.T) {
		kept := codexToolText("work_begin", `"prompt" # keep`)
		p, out, after := ours(t, kept)
		if out.Case != "replaced" || after != kept+codexApproveExcept("work_begin") {
			t.Fatalf("case %q; the commented work_begin value was not kept", out.Case)
		}
		again(t, p)
	})

	// Risk: an operator's prompt under the legacy entry is replaced by approve (FR-006, D136).
	t.Run("legacy keeps an operator value", func(t *testing.T) {
		p := codexFixture(t)
		old := "[mcp_servers.agent-bus]\ncommand = \"/example-old-venv/bin/python3\"\nargs = [\"-m\", \"agent_bus.cli\", \"mcp\"]\n" +
			codexToolText("message_send", `"prompt"`)
		p.place(t, p.codexConfig(), old)
		out, _ := p.codexRun(t)
		want := strings.TrimSuffix(p.codexWant(t), codexApprove) + codexToolText("message_send", `"prompt"`) + codexApproveExcept("message_send")
		if got := readCodex(t, p); out.Case != "replaced_legacy" || p.codexBackup(t, out.Backup) != old || got != want {
			t.Fatalf("case %q; want replaced_legacy, a backup, the prompt kept and the other 22 at approve", out.Case)
		}
		again(t, p)
	})

	// Risk: the Codex server opens another profile than the one installed,
	// or the entry carries a variable the install did not resolve through (R2-5).
	t.Run("env", func(t *testing.T) {
		executable, err := cli.InvokedExecutable()
		maintenanceOK(t, err)
		p := codexFixture(t)
		unsetEnv(t, platform.ClientDirVariable)
		p.codexRun(t)
		xdg := "[mcp_servers.agent-bus.env]\nXDG_CONFIG_HOME = " + strconv.Quote(filepath.Join(p.home, "xdg-config")) +
			"\nXDG_STATE_HOME = " + strconv.Quote(filepath.Join(p.home, "xdg-state")) + "\n"
		if got := readCodex(t, p); got != codexEntryText(executable, xdg, codexApprove) {
			t.Error("without AGENT_BUS_CLIENT_DIR the env table is not exactly the two XDG variables")
		}

		p = codexFixture(t)
		for _, name := range []string{platform.ClientDirVariable, "XDG_CONFIG_HOME", "XDG_STATE_HOME"} {
			unsetEnv(t, name)
		}
		p.codexRun(t)
		if got := readCodex(t, p); got != codexEntryText(executable, "", codexApprove) {
			t.Error("with no profile variable set the entry still has an env table")
		}
	})

	// Risk: an entry Codex does not load as written is reported as installed;
	// or the readback's own output is trusted when it shows nothing.
	t.Run("readback", func(t *testing.T) {
		if runtime.GOOS == "windows" {
			t.Skip("the stand-in codex is a shell script")
		}
		executable, err := cli.InvokedExecutable()
		maintenanceOK(t, err)
		// fake puts a stand-in codex on the fixture's PATH. It answers only the readback command.
		fake := func(p *agentsProfile, reply string) {
			writeTestFile(t, filepath.Join(p.home, "codex-reply.json"), reply, 0600)
			writeTestFile(t, filepath.Join(p.home, "bin", "codex"), "#!/bin/sh\n[ \"$*\" = \"mcp get agent-bus --json\" ] || exit 64\nexec /bin/cat '"+
				filepath.Join(p.home, "codex-reply.json")+"'\n", 0700)
		}
		reply := func(command string) string {
			raw, err := json.Marshal(map[string]any{"name": "agent-bus", "transport": map[string]any{"type": "stdio", "command": command,
				"args": []string{"attach", "--provider", "codex"}}})
			maintenanceOK(t, err)
			return string(raw)
		}
		old := codexBefore + codexEntryText(filepath.Join(t.TempDir(), codexOldMarker+"bin", "agent-bus"), "", codexApprove) + codexAfter

		p := codexFixture(t)
		fake(p, reply(executable))
		if out, _ := p.codexRun(t); out.Case != "created" || out.Readback != "verified" {
			t.Errorf("a matching readback: %+v, want created and verified", out)
		}

		// Another command: refused after the write, and the backup is named.
		p = codexFixture(t)
		fake(p, reply("example-other-command"))
		p.place(t, p.codexConfig(), old)
		_, refused := p.codexRun(t)
		if refused["reason"] != "readback_mismatch" || len(refused) != 3 || p.codexBackup(t, refused["backup"]) != old {
			t.Errorf("a mismatch after a replace: reason %q with %d members, want readback_mismatch and the backup of the old bytes", refused["reason"], len(refused))
		}
		if got := readCodex(t, p); got != codexBefore+p.codexWant(t)+codexAfter {
			t.Error("a mismatch is found after the write: the file holds the new entry")
		}
		// After created there is no backup to name.
		p = codexFixture(t)
		fake(p, reply("example-other-command"))
		if _, refused := p.codexRun(t); !reflect.DeepEqual(refused, map[string]string{"role": "codex_config", "reason": "readback_mismatch"}) {
			t.Errorf("a mismatch after created: reason %q with %d members, want readback_mismatch alone", refused["reason"], len(refused))
		}

		// A reply that shows no command is not a pass.
		p = codexFixture(t)
		fake(p, `{"name": "agent-bus"}`)
		if out, _ := p.codexRun(t); out.Readback != "could_not_check" {
			t.Errorf("a reply with no command: readback %q, want could_not_check", out.Readback)
		}
	})

	// Risk: a config.toml edited between the checks and the write is overwritten.
	t.Run("changed during the run", func(t *testing.T) {
		p := codexFixture(t)
		p.serveRegistration(t, http.StatusCreated, contract.CodeOK)
		writeTestFile(t, p.input("registration.secret"), "example-registration-0123456789abcdef\n", 0600)
		p.opts["registration-secret-file"], p.opts["model"] = p.input("registration.secret"), "example-model"
		edited := codexBefore + "# example-edit during the registration\n"
		p.place(t, p.codexConfig(), codexBefore)
		p.duringRegistration = func() { writeTestFile(t, p.codexConfig(), edited, 0600) }
		if _, refused := p.codexRun(t); refused["reason"] != "unsupported_form" {
			t.Errorf("reason %q, want unsupported_form", refused["reason"])
		}
		if got := readCodex(t, p); got != edited {
			t.Error("the edited config.toml was overwritten")
		}
		if runtime.GOOS == "windows" {
			return // The case below is a POSIX mode.
		}
		// The operator tightens the mode during the run: the write would put the old mode back.
		p = codexFixture(t)
		p.serveRegistration(t, http.StatusCreated, contract.CodeOK)
		writeTestFile(t, p.input("registration.secret"), "example-registration-0123456789abcdef\n", 0600)
		p.opts["registration-secret-file"], p.opts["model"] = p.input("registration.secret"), "example-model"
		p.place(t, p.codexConfig(), codexBefore)
		maintenanceOK(t, os.Chmod(p.codexConfig(), 0644))
		p.duringRegistration = func() { maintenanceOK(t, os.Chmod(p.codexConfig(), 0600)) }
		if _, refused := p.codexRun(t); refused["reason"] != "unsupported_form" {
			t.Errorf("a mode changed during the run: reason %q, want unsupported_form", refused["reason"])
		}
		if info, err := os.Stat(p.codexConfig()); err != nil || info.Mode().Perm() != 0600 || readCodex(t, p) != codexBefore {
			t.Error("a config.toml whose mode changed during the run was written, or its mode put back")
		}
	})
}

// Risk: the created entry drifts from the frozen text (D136, FR-002 to
// FR-004), or the FR-005 probe runs on an entry the installer does not write.
// With CODEX_ENTRY_PROBE_OUT set, the planner's own created entry for an
// empty Codex home is written to that file for the probe.
func TestCodexCreatedEntry(t *testing.T) {
	entry, err := planCodexEntry(t.TempDir(), "<executable>", nil)
	maintenanceOK(t, err)
	want := codexEntryText("<executable>", "", codexApprove)
	if entry.result != "created" || string(entry.content) != want {
		t.Fatalf("case %q; the created entry is not the frozen text:\n%s", entry.result, entry.content)
	}
	if strings.Count(want, `approval_mode = "approve"`) != 23 || strings.Contains(want, codexHeld) {
		t.Fatal("the frozen text has other than 23 approve values, or names wake_configure")
	}
	if out := os.Getenv("CODEX_ENTRY_PROBE_OUT"); out != "" {
		maintenanceOK(t, os.WriteFile(out, entry.content, 0600))
	}
}

// Risk: a served tool is pre-approved by accident, or a new tool is in
// neither list, so nobody decided whether Codex may run it unasked (NFR-001).
func TestCodexToolListsCoverServedTools(t *testing.T) {
	raw, err := os.ReadFile("../../docs/design/slice-4a-contracts/schemas/local/mcp-tools.schema.json")
	maintenanceOK(t, err)
	var frozen struct {
		Properties struct {
			Tools struct {
				Const []struct{ Name string }
			}
		}
	}
	maintenanceOK(t, json.Unmarshal(raw, &frozen))
	var served []string
	for _, tool := range frozen.Properties.Tools.Const {
		served = append(served, tool.Name)
	}
	if !slices.Equal(codexApprovedTools, strings.Fields(codexPreApproved)) || !slices.Equal(codexHeldTools, []string{codexHeld}) {
		t.Fatal("the installer's lists are not D136's 23 approved names and the held wake_configure")
	}
	for _, name := range codexHeldTools {
		if slices.Contains(codexApprovedTools, name) {
			t.Errorf("%s is both approved and held", name)
		}
	}
	listed := slices.Sorted(slices.Values(slices.Concat(codexApprovedTools, codexHeldTools)))
	slices.Sort(served)
	if len(served) != 24 || !slices.Equal(listed, served) {
		t.Errorf("approved and held together are %v, want exactly the %d served tools %v", listed, len(served), served)
	}
}

// Risk: a removal path starts to edit the operator's Codex config (FR-008).
// Removal has no Codex code at all; this fails when a removal file gains some.
func TestRemovalDoesNotTouchCodexConfig(t *testing.T) {
	files, err := filepath.Glob("remove*.go")
	maintenanceOK(t, err)
	if len(files) == 0 {
		t.Fatal("no removal source file found")
	}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(file)
		maintenanceOK(t, err)
		if text := strings.ToLower(string(raw)); strings.Contains(text, "codex") || strings.Contains(text, "config.toml") {
			t.Errorf("%s refers to the Codex config", file)
		}
	}
}
