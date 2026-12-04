//go:build hostedintegration && (linux || darwin)

package main

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/hostedtransport/t3double"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const hostedMarker, hostedDestinationRefused = ".hosted-run", "evidence_destination_refused"

var hostedSymbol = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)
var hostedProjectID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`) // T3 project ids are opaque (often UUIDs), so not the symbol pattern
var errHostedBase, errHostedWitness = errors.New("dedicated_base_refused"), errors.New("instance_witness_refused")

// hostedGate returns the symbolic refusal, asking for the typed confirmation only after every other check passes.
func hostedGate(selector string, env func(string) string, confirm func() bool) string {
	switch {
	case selector != "^TestHostedLive$":
		return "live_selector_required"
	case env("AGENT_BUS_4E1_LIVE") != "1":
		return "live_opt_in_required"
	case env("CI") != "":
		return "live_ci_refused"
	case env("TMUX") != "" || env("STY") != "" || !confirm():
		return "private_terminal_refused"
	}
	return ""
}

func hostedLivePrerequisite(ctx context.Context) string {
	return hostedGate(flag.Lookup("test.run").Value.String(), os.Getenv, func() bool {
		line, err := readHostedTTY(ctx, os.Stdin, "If this terminal is private and unrecorded, type private-unrecorded: ")
		return err == nil && line == "private-unrecorded"
	})
}

type hostedBase struct{ path, nonce, envID string }

// hostedImplicitHomes follows discovery precedence and retains shadowed homes.
func hostedImplicitHomes(cwd string) []string {
	dir, err := filepath.Abs(cwd)
	if err != nil {
		return nil
	}
	var bases []string
	for remaining := len(dir) + 1; remaining > 0; remaining, dir = remaining-1, filepath.Dir(dir) {
		marker := filepath.Join(dir, ".git")
		info, err := os.Lstat(marker)
		if os.IsNotExist(err) {
			if dir == filepath.Dir(dir) {
				break
			}
			continue
		}
		if err != nil {
			return nil
		}
		if info.IsDir() {
			break
		}
		file, err := os.OpenFile(marker, os.O_RDONLY|syscall.O_NONBLOCK, 0)
		if err != nil {
			return nil
		}
		defer file.Close()
		if info, err := file.Stat(); err != nil || !info.Mode().IsRegular() {
			return nil
		}
		const maxMarker = 16 << 20 // Match discovery's local file limit.
		data, err := io.ReadAll(io.LimitReader(file, maxMarker+1))
		if err != nil || len(data) > maxMarker {
			return nil
		}
		target, ok := strings.CutPrefix(strings.TrimSpace(string(data)), "gitdir:")
		gitdir := filepath.Clean(strings.ReplaceAll(strings.TrimSpace(target), "\\", "/"))
		if ok && filepath.Base(filepath.Dir(gitdir)) == "worktrees" {
			bases = append(bases, filepath.Join(dir, ".t3"))
		}
		break
	}
	if base := os.Getenv("T3CODE_HOME"); base != "" {
		bases = append(bases, base)
	}
	if home, err := os.UserHomeDir(); err == nil {
		bases = append(bases, filepath.Join(home, ".t3"))
	}
	return bases
}

// hostedProtected reports whether the resolved path equals or is inside ~/.t3, T3CODE_HOME or the linked-worktree .t3.
func hostedProtected(path string) bool {
	_, err := os.UserHomeDir()
	repo := hostedModuleRoot()
	bases := hostedImplicitHomes(".")
	if err != nil || repo == "" || len(bases) == 0 {
		return true
	}
	return slices.ContainsFunc(append(bases, filepath.Join(repo, ".t3")), func(other string) bool {
		resolved, err := filepath.EvalSymlinks(other)
		if os.IsNotExist(err) {
			return false
		}
		resolved, absErr := filepath.Abs(resolved)
		sep := string(filepath.Separator)
		return err != nil || absErr != nil || path == resolved || strings.HasPrefix(path, strings.TrimSuffix(resolved, sep)+sep)
	})
}

// hostedModuleRoot walks up from the working directory to the nearest go.mod, or returns "" at the filesystem root.
func hostedModuleRoot() string {
	dir, err := os.Getwd()
	for remaining := len(dir); err == nil && remaining > 0 && dir != filepath.Dir(dir); remaining, dir = remaining-1, filepath.Dir(dir) {
		if _, statErr := os.Stat(filepath.Join(dir, "go.mod")); statErr == nil {
			return dir
		}
	}
	return ""
}

// hostedSafeParent checks the resolved evidence parent through HOME, or
// through the filesystem root if HOME is outside that ancestry.
func hostedSafeParent(parent string) bool {
	home, err := os.UserHomeDir()
	if err != nil || !filepath.IsAbs(parent) {
		return false
	}
	home, err = filepath.EvalSymlinks(home)
	if err != nil || !filepath.IsAbs(home) {
		return false
	}
	for remaining := len(parent); remaining > 0; remaining, parent = remaining-1, filepath.Dir(parent) {
		info, err := os.Stat(parent)
		if err != nil || !info.IsDir() || info.Mode().Perm()&0022 != 0 {
			return false
		}
		if parent == home || parent == filepath.Dir(parent) {
			return true
		}
	}
	return false
}

// newHostedBase exclusively creates a random 0700 base carrying a nonce marker.
func newHostedBase(parent string) (hostedBase, error) {
	dir, err := filepath.EvalSymlinks(parent)
	if err != nil || !filepath.IsAbs(dir) || hostedProtected(dir) {
		return hostedBase{}, errHostedBase
	}
	base := hostedBase{nonce: rand.Text()}
	base.path, err = os.MkdirTemp(dir, "hosted-dedicated-")
	if err != nil || os.WriteFile(filepath.Join(base.path, hostedMarker), []byte(base.nonce), 0600) != nil {
		return hostedBase{}, errHostedBase
	}
	return base, nil
}

// allows admits an absolute base carrying this run's marker whose resolved path is outside every protected home.
func (b hostedBase) allows(path string) bool {
	resolved, err := filepath.EvalSymlinks(path)
	if !filepath.IsAbs(path) || err != nil || hostedProtected(resolved) {
		return false
	}
	marker, err := platform.ReadOwnerFile(filepath.Join(resolved, hostedMarker))
	return err == nil && b.nonce != "" && string(marker) == b.nonce
}

// witness discovers the instance through 4d's runtime-record check. The first witness records the
// environment ID; every later one must match it. A refusal comes before any pairing or credential use.
func (b *hostedBase) witness(ctx context.Context) (t3.Environment, error) {
	if !b.allows(b.path) {
		return t3.Environment{}, errHostedWitness
	}
	env, err := t3.Discover(ctx, b.path, "")
	if err != nil || b.envID != "" && env.ID() != b.envID {
		return t3.Environment{}, errHostedWitness
	}
	b.envID = env.ID()
	return env, nil
}

type hostedEvidenceRow struct {
	Provider, Checkpoint    string
	Outcome                 contract.Code
	Match, Dedup            bool
	Threads, Messages, Runs int
}

type hostedEvidence struct {
	Rows                                    []hostedEvidenceRow
	GrantResolved, BearerRejected, BaseGone bool
	Machine                                 string
	Accounts                                map[string]string
}

var hostedCaptureChannels = [...]string{"argv", "env", "stdout", "stderr", "controller_log", "t3_stdout", "t3_stderr"}

// writeHostedEvidence scans every required capture and the record, then exclusively creates a 0600 file in the
// harness-created 0700 directory. A missing capture leaves the criterion pending and the file unwritten.
func writeHostedEvidence(dir string, record hostedEvidence, captures map[string]string, code, bearer string) string {
	if code == "" || bearer == "" {
		return "evidence_secrets_unavailable"
	}
	for _, channel := range hostedCaptureChannels {
		capture, ok := captures[channel]
		if failure := hostedCaptureFailure(channel, capture, ok, code, bearer); failure != "" {
			return failure
		}
	}
	data, err := json.Marshal(record)
	if err != nil || hostedCaptureFailure("evidence", string(data), true, code, bearer) != "" {
		return "evidence_canary"
	}
	for _, row := range record.Rows {
		if !slices.ContainsFunc(hostedProviders[:], func(p hostedProvider) bool { return p.driver == row.Provider }) ||
			!slices.Contains([]string{"select", "create", "lookup", "changed_payload", "hosted_journal", "hosted_reply"}, row.Checkpoint) ||
			!slices.Contains([]contract.Code{contract.CodeOK, contract.CodeRetryKeyReused, contract.CodeOutcomeUnknown}, row.Outcome) {
			return "evidence_symbol_refused"
		}
	}
	free := func(label string) bool { return !hostedSymbol.MatchString(label) }
	if slices.ContainsFunc(append(slices.Collect(maps.Values(record.Accounts)), record.Machine), free) {
		return "evidence_symbol_refused"
	}
	allowed := []string{"stdout", "stderr", "t3_stdout", "t3_stderr", "evidence.json"} // only the file-backed captures; argv, env and controller_log are in-memory
	if entries, err := os.ReadDir(dir); err != nil || slices.ContainsFunc(entries, func(e os.DirEntry) bool { return !e.Type().IsRegular() || !slices.Contains(allowed, e.Name()) }) {
		return "evidence_dir_foreign"
	}
	if platform.CheckOwnerOnly(dir) != nil {
		return hostedDestinationRefused
	}
	file, err := os.OpenFile(filepath.Join(dir, "evidence.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return hostedDestinationRefused
	}
	if _, err = file.Write(data); errors.Join(err, file.Close()) != nil {
		return "evidence_write_failed"
	}
	return ""
}

func TestHostedLiveGuard(t *testing.T) {
	const exact, live = "^TestHostedLive$", "AGENT_BUS_4E1_LIVE=1"
	for _, row := range [][4]string{ // selector, environment, typed confirmation, refusal
		{"TestHostedLive", live + " CI=1", "yes", "live_selector_required"}, {exact, "", "yes", "live_opt_in_required"},
		{exact, live + " CI=1", "yes", "live_ci_refused"}, {exact, live, "", "private_terminal_refused"},
		{exact, live + " TMUX=1", "yes", "private_terminal_refused"}, {exact, live + " STY=1", "yes", "private_terminal_refused"},
		{exact, live, "yes", ""},
	} {
		asked := false
		reason := hostedGate(row[0], func(key string) string {
			return map[bool]string{true: "1"}[slices.Contains(strings.Fields(row[1]), key+"=1")]
		}, func() bool {
			asked = true
			return row[2] != ""
		})
		must(t, reason == row[3] && asked == (row[0] == exact && row[1] == live), "interactive refusal phase "+row[3])
	}
	// A temporary HOME reached through a symlink, and a fake module, hold marker-carrying directories inside a .t3.
	parent := hostedValue(filepath.EvalSymlinks(t.TempDir()))(t)
	module := filepath.Join(parent, "module")
	must(t, os.Symlink("home", filepath.Join(parent, "home-link")) == nil && os.MkdirAll(filepath.Join(module, "cmd", "agent-bus"), 0700) == nil &&
		os.Symlink(filepath.Join(parent, "home", ".t3", "inner"), filepath.Join(parent, "into-t3")) == nil && os.WriteFile(filepath.Join(module, "go.mod"), nil, 0600) == nil, "fixture protected homes")
	t.Setenv("HOME", filepath.Join(parent, "home-link"))
	t.Setenv("T3CODE_HOME", "")
	home, nested := filepath.Join(parent, "home"), filepath.Join(parent, "home", "nested")
	evidenceParent := filepath.Join(nested, "captures")
	must(t, os.MkdirAll(evidenceParent, 0700) == nil && hostedSafeParent(evidenceParent), "private evidence ancestry")
	for _, dir := range []string{evidenceParent, nested, home} {
		for _, mode := range []os.FileMode{0720, 0702} {
			must(t, os.Chmod(dir, mode) == nil && !hostedSafeParent(evidenceParent) && os.Chmod(dir, 0700) == nil, "writable evidence ancestry refused")
		}
	}
	base := hostedValue(newHostedBase(parent))(t)
	for _, dir := range []string{filepath.Join(parent, "home", ".t3", "inner"), filepath.Join(parent, "home", ".t3"), filepath.Join(module, ".t3")} {
		must(t, os.MkdirAll(dir, 0700) == nil && os.WriteFile(filepath.Join(dir, hostedMarker), []byte(base.nonce), 0600) == nil, "fixture copied marker")
	}
	for path, want := range map[string]bool{base.path: true, "": false, "relative": false, filepath.Join(parent, "into-t3"): false,
		filepath.Join(parent, "home", ".t3"): false, filepath.Join(parent, "home", ".t3", "inner"): false} {
		must(t, base.allows(path) == want, "dedicated base decision")
	}
	for _, cwd := range []string{filepath.Join(module, "cmd", "agent-bus"), module} {
		t.Chdir(cwd)
		must(t, base.allows(base.path) && !base.allows(filepath.Join(module, ".t3")), "module .t3 protected from "+cwd)
	}
	_, refused := newHostedBase(filepath.Join(parent, "into-t3"))
	must(t, refused == errHostedBase, "no base is created inside a protected home")
	configured := filepath.Join(parent, "configured")
	t.Setenv("T3CODE_HOME", configured)
	must(t, os.Mkdir(configured, 0700) == nil &&
		os.WriteFile(filepath.Join(module, ".git"), []byte("gitdir: /fixture/worktrees/linked"), 0600) == nil &&
		hostedProtected(configured) && hostedProtected(filepath.Join(home, ".t3")), "linked worktree cannot shadow protected homes")
}

// Keep these precedence cases in sync with hostedtransport.TestDiscoveryBasePrecedence.
func TestHostedLiveGuardHomesPrecedence(t *testing.T) {
	worktree, home, configured := t.TempDir(), t.TempDir(), t.TempDir()
	cwd := filepath.Join(worktree, "nested")
	must(t, os.Mkdir(cwd, 0700) == nil, "nested discovery directory")
	defaultBase := filepath.Join(home, ".t3")
	t.Setenv("HOME", home)
	t.Setenv("T3CODE_HOME", "")
	must(t, slices.Equal(hostedImplicitHomes(cwd), []string{defaultBase}), "default home precedence")
	t.Setenv("T3CODE_HOME", configured)
	must(t, slices.Equal(hostedImplicitHomes(cwd), []string{configured, defaultBase}), "configured home precedence")
	must(t, os.WriteFile(filepath.Join(worktree, ".git"), []byte("gitdir: /fixture/worktrees/linked"), 0600) == nil, "discovery worktree marker")
	must(t, slices.Equal(hostedImplicitHomes(cwd), []string{filepath.Join(worktree, ".t3"), configured, defaultBase}), "linked worktree precedence")
}

func TestHostedLiveGuardWitness(t *testing.T) {
	base := hostedValue(newHostedBase(t.TempDir()))(t)
	double := t3double.New(nil)
	defer double.Close()
	must(t, double.WriteRuntime(base.path, "userdata") == nil, "fixture runtime")
	pinned, wrong := base, base
	wrong.envID, pinned.nonce = "other-environment", rand.Text()
	_, wrongErr := wrong.witness(t.Context())
	_, markerErr := pinned.witness(t.Context())
	env, err := base.witness(t.Context())
	_, again := base.witness(t.Context())
	must(t, wrongErr == errHostedWitness && markerErr == errHostedWitness && err == nil && again == nil &&
		env.ID() == double.EnvironmentID() && base.envID == env.ID() && double.Counts().Exchange == 0, "instance witness")
}

func TestHostedLiveGuardEvidence(t *testing.T) {
	dir, code, bearer := hostedValue(os.MkdirTemp(t.TempDir(), "evidence-"))(t), "synthetic-pairing-code", "synthetic-bearer"
	evidence := filepath.Join(dir, "evidence.json")
	row := hostedEvidenceRow{Provider: "codex", Checkpoint: "hosted_journal", Outcome: contract.CodeOK}
	record, captures := hostedEvidence{Rows: []hostedEvidenceRow{row}, Machine: "fixture-host", Accounts: map[string]string{"codex": "fixture-login"}}, map[string]string{}
	write := func() string { return writeHostedEvidence(dir, record, captures, code, bearer) }
	must(t, hostedCaptureChannels == [...]string{"argv", "env", "stdout", "stderr", "controller_log", "t3_stdout", "t3_stderr"}, "in-process capture set; worker args and IPC move to 4e.2")
	for _, channel := range hostedCaptureChannels {
		captures[channel] = ""
	}
	for _, channel := range append(hostedCaptureChannels[:], "evidence") {
		for _, plant := range hostedCanaryForms(code, bearer) {
			record.Rows[0].Provider, captures[channel] = map[bool]string{true: plant, false: row.Provider}[channel == "evidence"], plant
			must(t, write() == channel+"_canary", "canary refused before evidence creation")
		}
		captures[channel], record.Rows[0] = "", row
	}
	delete(captures, "stderr")
	must(t, write() == "stderr_unavailable", "missing capture leaves the criterion pending")
	captures["stderr"] = ""
	record.Accounts["codex"] = "operator@example.invalid"
	must(t, write() == "evidence_symbol_refused", "free-form label refused")
	record.Accounts["codex"] = "fixture-login"
	for _, entry := range []string{"t3-pairing.json", "argv", "controller_log", "env/t3-pairing.json", "stdout/."} { // in-memory channels and directories are never on-disk captures
		path, top := filepath.Join(dir, entry), filepath.Join(dir, strings.Split(entry, "/")[0])
		must(t, os.MkdirAll(filepath.Dir(path), 0700) == nil && (filepath.Base(entry) == "." && os.Mkdir(path, 0700) == nil || os.WriteFile(path, nil, 0600) == nil) && write() == "evidence_dir_foreign" && os.RemoveAll(top) == nil, "foreign entry in the evidence directory")
	}
	must(t, write() == "", "clean evidence created, so no earlier refusal created it")
	before := string(hostedValue(os.ReadFile(evidence))(t))
	must(t, platform.CheckOwnerOnly(evidence) == nil && json.Valid([]byte(before)) && write() == hostedDestinationRefused &&
		string(hostedValue(os.ReadFile(evidence))(t)) == before, "0600 evidence exists, and a second create leaves it untouched")
}
