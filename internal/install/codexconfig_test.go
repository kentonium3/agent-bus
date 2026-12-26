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
	codexApprove = "[mcp_servers.agent-bus.tools.join_form]\napproval_mode = \"approve\"\n[mcp_servers.agent-bus.tools.join_acknowledge]\napproval_mode = \"approve\"\n"
)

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
		if got := readCodex(t, p); got != codexBefore+p.codexWant(t)+codexAfter {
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
			policy+"[mcp_servers.agent-bus.tools.join_acknowledge]\napproval_mode = \"approve\"\n")
		if got := readCodex(t, p); got != codexBefore+want+codexAfter {
			t.Fatal("the reinstall did not rewrite command, args, env and the timeout only, keeping both approval_mode values")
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
