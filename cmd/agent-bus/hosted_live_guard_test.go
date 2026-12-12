//go:build hostedintegration && (linux || darwin)

package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/kentonium3/agent-bus/internal/contract"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/hostedtransport/t3double"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const hostedMarker, hostedDestinationRefused = ".hosted-run", "evidence_destination_refused"

var hostedSymbol = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`)
var errHostedBase, errHostedWitness = errors.New("dedicated_base_refused"), errors.New("instance_witness_refused")

// hostedGate returns the symbolic refusal, checking the foreground terminal only after every other check passes.
func hostedGate(selector string, env func(string) string, foreground func() bool) string {
	switch {
	case selector != "^TestHostedLive$":
		return "live_selector_required"
	case env("AGENT_BUS_4E1_LIVE") != "1":
		return "live_opt_in_required"
	case env("CI") != "":
		return "live_ci_refused"
	case env("TMUX") != "" || env("STY") != "" || !foreground():
		return "private_terminal_refused"
	}
	return ""
}

// hostedForegroundTerminal checks terminal access without reading, writing or changing its mode.
func hostedForegroundTerminal() bool {
	if group, err := unix.IoctlGetInt(int(os.Stdin.Fd()), unix.TIOCGPGRP); err != nil || group != unix.Getpgrp() {
		return false
	}
	fd, err := unix.Open("/dev/tty", unix.O_RDWR|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return false
	}
	unix.Close(fd)
	return true
}

func hostedLivePrerequisite(ctx context.Context) string {
	return hostedGate(flag.Lookup("test.run").Value.String(), os.Getenv, hostedForegroundTerminal)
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
		const maxMarker = 16 << 20 // Match discovery's local file limit.
		data, err := hostedReadCapture(file, maxMarker)
		if err != nil {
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
		return err != nil || absErr != nil || hostedWithin(path, resolved)
	})
}

// For case-only variants, confirm the alias by identity on the actual volume.
func hostedWithin(path, home string) bool {
	for dir := path; ; dir = filepath.Dir(dir) {
		if dir == home {
			return true
		}
		if strings.EqualFold(dir, home) {
			a, aErr := os.Stat(dir)
			b, bErr := os.Stat(home)
			return aErr != nil || bErr != nil || os.SameFile(a, b)
		}
		if dir == filepath.Dir(dir) {
			return false
		}
	}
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
	if !filepath.IsAbs(path) || err != nil || b.nonce == "" || hostedProtected(resolved) {
		return false
	}
	marker, err := hostedReadOwnerCapture(filepath.Join(resolved, hostedMarker), len(b.nonce))
	return err == nil && string(marker) == b.nonce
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
	Observation             string `json:",omitempty"`
	Measurement             *int   `json:",omitempty"`
	Source                  string `json:"source,omitempty"`
	Provenance              string `json:"provenance,omitempty"`
	MeasurementMethod       string `json:"measurement_method,omitempty"`
}

type hostedEvidence struct {
	Rows                                    []hostedEvidenceRow
	GrantResolved, BearerRejected, BaseGone bool
	Machine                                 string
	Accounts                                map[string]string
}

func hostedEvidenceRowValid(row hostedEvidenceRow) bool {
	switch row.Checkpoint {
	case "NFR-001":
		return row.Observation == "" && row.Measurement != nil && *row.Measurement > 0 && row.MeasurementMethod == ""
	case "O4":
		if row.Observation == "fail" && row.Measurement == nil {
			return row.MeasurementMethod == ""
		}
		return slices.Contains(hostedObservationValues(row.Checkpoint), row.Observation) && row.Measurement != nil &&
			*row.Measurement >= 0 && (row.MeasurementMethod == "direct" || row.MeasurementMethod == "upper_bound")
	default:
		return row.Measurement == nil && row.MeasurementMethod == "" && slices.Contains(hostedObservationValues(row.Checkpoint), row.Observation)
	}
}

var hostedCaptureChannels = [...]string{"argv", "env", "stdout", "stderr", "controller_log", "t3_stdout", "t3_stderr"}

// writeHostedEvidence scans every required capture and the record, then exclusively creates a 0600 file in the
// harness-created 0700 directory. A missing capture leaves the criterion pending and the file unwritten.
func writeHostedEvidence(dir string, record hostedEvidence, captures map[string]string, secrets ...string) string {
	if len(secrets) == 0 || slices.Contains(secrets, "") {
		return "evidence_secrets_unavailable"
	}
	for _, channel := range hostedCaptureChannels {
		capture, ok := captures[channel]
		if failure := hostedCaptureFailure(channel, capture, ok, secrets...); failure != "" {
			return failure
		}
	}
	data, err := json.Marshal(record)
	if err != nil || len(data) > hostedCaptureLimit {
		return "evidence_unavailable"
	}
	if failure := hostedCaptureFailure("evidence", string(data), true, secrets...); failure != "" {
		return failure
	}
	for _, row := range record.Rows {
		if !slices.ContainsFunc(hostedProviders[:], func(p hostedProvider) bool { return p.driver == row.Provider }) || !hostedEvidenceRowValid(row) {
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

// TestHostedLiveGuardOperatorRead guards against aborting live setup, observation or teardown
// while the operator is still working, or continuing after terminal EOF.
func TestHostedLiveGuardOperatorRead(t *testing.T) {
	readAfterIdle := func(t *testing.T, answer string) string {
		t.Helper()
		polls := 0
		line, ok := hostedReadOperatorLine(t.Context(), 0, func(fds []unix.PollFd, timeout int) (int, error) {
			polls++
			if polls*timeout <= int((5 * time.Minute).Milliseconds()) {
				return 0, nil
			}
			fds[0].Revents = unix.POLLIN
			return 1, nil
		}, func(buf []byte) (int, error) {
			return copy(buf, answer+"\n"), nil
		})
		if !ok || line != answer || polls <= 6000 {
			t.Fatalf("operator input after five idle minutes was refused after %d polls", polls)
		}
		return line
	}
	t.Run("phase-and-teardown-after-five-minutes", func(t *testing.T) {
		// Inspect the live call sites so the injected terminal cannot pass by
		// exercising the uncapped reader while the harness still selects another one.
		calls := map[string]string{}
		for _, name := range []string{"hosted_live_test.go", "hosted_live_guard_test.go"} {
			file := hostedValue(parser.ParseFile(token.NewFileSet(), name, nil, 0))(t)
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Name.Name != "TestHostedLive" && fn.Name.Name != "hostedLivePrerequisite" {
					continue
				}
				ast.Inspect(fn.Body, func(node ast.Node) bool {
					call, ok := node.(*ast.CallExpr)
					if !ok {
						return true
					}
					switch reader := call.Fun.(type) {
					case *ast.Ident:
						if reader.Name == "hostedOperatorPrompt" || reader.Name == "hostedLivePrompt" {
							calls[types.ExprString(call.Args[0])+":"+types.ExprString(call.Args[1])] = reader.Name
						}
					case *ast.SelectorExpr:
						if reader.Sel.Name == "ReadHostedTTY" {
							calls[types.ExprString(call.Args[0])+":"+types.ExprString(call.Args[2])] = reader.Sel.Name
						}
					}
					return true
				})
			}
		}
		read := func(site, answer string) string {
			if reader := calls[site]; reader != "hostedOperatorPrompt" {
				t.Errorf("%s uses %q, want hostedOperatorPrompt", site, reader)
				return ""
			}
			return readAfterIdle(t, answer)
		}
		read("verify:"+strconv.Quote("Stop the dedicated T3 and remove the base. Type removed: "), "removed")
		read("verify:prompt", "")
		read("ctx:prompt", "a1b2c3d4")
	})
	t.Run("eof", func(t *testing.T) {
		polls := 0
		_, ok := hostedReadOperatorLine(t.Context(), 0, func(fds []unix.PollFd, _ int) (int, error) {
			polls++
			if polls > 1 {
				t.Fatal("polled again after EOF")
			}
			fds[0].Revents = unix.POLLIN
			return 1, nil
		}, func([]byte) (int, error) {
			return 0, io.EOF
		})
		if ok || polls != 1 {
			t.Fatalf("EOF: ok=%v, polls=%d, want false and one poll", ok, polls)
		}
	})
}

// TestHostedLiveGuardRunCap protects the live procedure's operator time and the offline suite's shorter budget.
func TestHostedLiveGuardRunCap(t *testing.T) {
	now := time.Now()
	check := func(name string, mode hostedRunMode, cap time.Duration) {
		t.Helper()
		work, teardown := hostedRunDeadlines(now, time.Time{}, mode)
		if got := teardown.Sub(now); got != cap {
			t.Errorf("%s run cap = %v, want %v", name, got, cap)
		}
		if got := teardown.Sub(work); got != 2*time.Minute {
			t.Errorf("%s teardown reserve = %v, want 2m", name, got)
		}
	}
	check("live", hostedLiveRun, 120*time.Minute)
	check("offline", hostedOfflineRun, 15*time.Minute)
}

// TestHostedLiveGuardRestart protects live observation recording from an unusable controller after restart.
func TestHostedLiveGuardRestart(t *testing.T) {
	t.Run("limit", func(t *testing.T) {
		reads, restarts := 0, 0
		confirmed := hostedConfirmObservations(func(string) (string, bool) {
			reads++
			return "restart", reads <= 9
		}, func() { restarts++ })
		if confirmed || reads != 9 || restarts != 8 {
			t.Fatalf("ninth restart: confirmed=%v, reads=%d, restarts=%d, want false, 9, 8", confirmed, reads, restarts)
		}
	})
	t.Run("controller", func(t *testing.T) {
		bin := filepath.Join(t.TempDir(), "agent-bus")
		build := exec.CommandContext(t.Context(), "go", "build", "-mod=readonly", "-o", bin, ".")
		must(t, build.Run() == nil, "build offline controller")
		t.Setenv("AGENT_BUS_4D_CANDIDATE_BIN", bin)
		t.Setenv("AGENT_BUS_4D_PRODUCT_BIN", bin)
		s := newHostedSuite(t, hostedProviders[0], t3double.New(nil))
		var logs []string
		s.controllerLogs = &logs
		s.start(bin)
		first := s.requestLog
		answers := []string{"restart", "observed"}
		confirmed := s.confirmObservations(bin, func(string) (string, bool) {
			must(t, len(answers) > 0, "unexpected observation prompt")
			answer := answers[0]
			answers = answers[1:]
			return answer, true
		})
		must(t, confirmed && len(answers) == 0 && s.running, "restart then observed leaves the controller running")
		s.http(http.MethodGet, "health/ready", "", "", contract.CodeOK, "")
		s.stop()
		must(t, !s.running && s.requestLog != first && slices.Equal(logs, []string{first, s.requestLog}), "clean stop and both controller logs retained")
		capture := hostedValue(hostedReadControllerLogs(logs))(t)
		must(t, capture == string(s.read(first))+"\x00"+string(s.read(s.requestLog)), "evidence includes both controller logs")
	})
}

// TestHostedLiveGuardWorkspace keeps suite state and credentials outside the seat's approved workspace.
func TestHostedLiveGuardWorkspace(t *testing.T) {
	parent := t.TempDir()
	private := hostedValue(os.MkdirTemp(parent, "hosted-private-"))(t)
	s := newHostedLiveSuite(t, t.Context(), hostedProviders[0], private, "", "")
	must(t, s.workspace != private && filepath.Dir(s.workspace) == parent &&
		strings.HasPrefix(filepath.Base(s.workspace), "hosted-workspace-"), "live seat workspace must be separate from the private suite directory")
	info := hostedValue(os.Stat(s.workspace))(t)
	entries := hostedValue(os.ReadDir(s.workspace))(t)
	must(t, info.IsDir() && info.Mode().Perm() == 0700 && len(entries) == 0, "live workspace is owner-only and contains no suite files")
	for _, path := range []string{s.root, s.state, s.key} {
		must(t, filepath.Dir(path) == private, "suite root, state and key remain private")
	}
}

// TestHostedLiveGuard keeps live refusals ahead of terminal checks and setup.
func TestHostedLiveGuard(t *testing.T) {
	const exact, live = "^TestHostedLive$", "AGENT_BUS_4E1_LIVE=1"
	for _, row := range []struct {
		selector, environment string
		foreground            bool
		refusal               string
	}{
		{"TestHostedLive", live + " CI=1", true, "live_selector_required"}, {exact, "", true, "live_opt_in_required"},
		{exact, live + " CI=1", true, "live_ci_refused"},
		{exact, live + " TMUX=1", true, "private_terminal_refused"}, {exact, live + " STY=1", true, "private_terminal_refused"},
		{exact, live, false, "private_terminal_refused"}, {exact, live, true, ""},
	} {
		checked := false
		reason := hostedGate(row.selector, func(key string) string {
			return map[bool]string{true: "1"}[slices.Contains(strings.Fields(row.environment), key+"=1")]
		}, func() bool {
			checked = true
			return row.foreground
		})
		must(t, reason == row.refusal && checked == (row.selector == exact && row.environment == live), "foreground refusal phase "+row.refusal)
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

// TestHostedLiveGuardForegroundPipe keeps redirected stdin from admitting a live run.
func TestHostedLiveGuardForegroundPipe(t *testing.T) {
	reader, writer, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdin := os.Stdin
	t.Cleanup(func() {
		os.Stdin = stdin
		reader.Close()
		writer.Close()
	})
	os.Stdin = reader
	must(t, !hostedForegroundTerminal(), "piped stdin refuses before live setup")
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

// The precedence fixtures exercise known sources. Pin the selector body as well so
// an unprovisioned new source can't silently escape the protected-home list.
func TestHostedLiveGuardDiscoveryDrift(t *testing.T) {
	path := filepath.Join(hostedModuleRoot(), "internal", "hostedtransport", "discovery.go")
	src := hostedValue(os.ReadFile(path))(t)
	fingerprint := func(src []byte) string {
		t.Helper()
		file := hostedValue(parser.ParseFile(token.NewFileSet(), "", src, 0))(t)
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && fn.Name.Name == "discoveryBase" {
				var body bytes.Buffer
				must(t, format.Node(&body, token.NewFileSet(), fn.Body) == nil, "format discovery selector")
				return fmt.Sprintf("%x", sha256.Sum256(body.Bytes()))
			}
		}
		t.Fatal("discoveryBase missing")
		return ""
	}
	const pinned = "5c215352fe96abce593e86d0dba83d28b6362004e1ba16524769bf55db0d59e5"
	got := fingerprint(src)
	must(t, got == pinned, "discovery selector changed: review protected homes, then repin "+got)
	const before = "home, err := os.UserHomeDir()"
	mutated := bytes.Replace(src, []byte(before), []byte(`if base := os.Getenv("T3CODE_FIXTURE_HOME"); base != "" {
		return base
	}
	`+before), 1)
	must(t, fingerprint(mutated) != pinned, "detect a transport-only home source")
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
	row := hostedEvidenceRow{Provider: "codex", Checkpoint: "D2", Observation: "ok"}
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
	before := string(hostedValue(hostedReadOwnerCapture(evidence, hostedCaptureLimit))(t))
	must(t, platform.CheckOwnerOnly(evidence) == nil && json.Valid([]byte(before)) && write() == hostedDestinationRefused &&
		string(hostedValue(hostedReadOwnerCapture(evidence, hostedCaptureLimit))(t)) == before, "0600 evidence exists, and a second create leaves it untouched")
}

func TestHostedLiveGuardControllerLogs(t *testing.T) {
	private := t.TempDir()
	first := filepath.Join(private, "suite-first", "controller-log-first")
	second := filepath.Join(private, "suite-second", "controller-log-second")
	for _, path := range []string{first, second} {
		must(t, os.Mkdir(filepath.Dir(path), 0700) == nil, "fixture suite")
	}
	check := func(want bool) {
		t.Helper()
		_, available := hostedLiveCaptures(t.TempDir(), []string{first, second}, nil, nil, nil)["controller_log"]
		must(t, available == want, "every expected controller log must be nonempty")
	}
	must(t, os.WriteFile(first, []byte("first"), 0600) == nil &&
		os.WriteFile(filepath.Join(filepath.Dir(second), "controller-log-other"), []byte("unrelated"), 0600) == nil, "fixture logs")
	check(false)
	must(t, os.WriteFile(second, nil, 0600) == nil, "fixture empty second log")
	check(false)
	must(t, os.WriteFile(second, []byte("second"), 0600) == nil, "fixture second log")
	check(true)
}

// TestHostedLiveGuardLaunchProof keeps a proof leak from producing clean live evidence.
func TestHostedLiveGuardLaunchProof(t *testing.T) {
	state, dir := t.TempDir(), t.TempDir()
	const firstProof, secondProof = "synthetic-first-launch-proof", "synthetic-second-launch-proof"
	for launch, proof := range map[string]string{"first": firstProof, "second": secondProof} {
		launchDir := filepath.Join(state, "launches", launch)
		must(t, os.MkdirAll(launchDir, 0700) == nil &&
			os.WriteFile(filepath.Join(launchDir, "proof"), []byte(proof), 0600) == nil, "fixture owner-only proof")
	}
	captures := make(map[string]string)
	for _, channel := range hostedCaptureChannels {
		captures[channel] = ""
	}
	must(t, os.Chmod(dir, 0700) == nil, "private evidence directory")
	const baseBearer = "synthetic-base-bearer"
	write := func() string {
		return writeHostedLiveEvidence(dir, state, hostedEvidence{Machine: "fixture-host"}, captures, "synthetic-bearer", baseBearer)
	}
	captures["stdout"], captures["controller_log"] = firstProof, secondProof
	must(t, write() == "stdout_canary", "saved launch proof in stdout must refuse evidence")
	captures["stdout"] = ""
	must(t, write() == "controller_log_canary", "second saved launch proof in controller log must refuse evidence")
	captures["controller_log"] = ""
	captures["stdout"] = baseBearer
	must(t, write() == "stdout_canary", "Base bearer in stdout must refuse evidence")
	captures["stdout"] = ""
	path := filepath.Join(state, "launches", "first", "proof")
	must(t, os.Chmod(path, 0644) == nil && write() == "evidence_secrets_unavailable" &&
		os.Chmod(path, 0600) == nil, "non-owner-only proof leaves evidence unavailable")
	_, err := os.Stat(filepath.Join(dir, "evidence.json"))
	must(t, os.IsNotExist(err) && write() == "", "only clean captures produce evidence")
}

func TestHostedLiveGuardCaptureBounds(t *testing.T) {
	const limit = hostedCaptureLimit
	for _, channel := range hostedCaptureChannels {
		t.Run(channel, func(t *testing.T) {
			dir := t.TempDir()
			capture := func(size int) bool {
				t.Helper()
				var args, environment []string
				streams := map[string]*os.File{}
				var logs []string
				switch channel {
				case "argv":
					args = []string{strings.Repeat("x", size)}
				case "env":
					environment = []string{strings.Repeat("x", size)}
				default:
					path := filepath.Join(dir, channel)
					if channel == "controller_log" {
						logs = []string{path}
					}
					file := hostedValue(os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0600))(t)
					defer file.Close()
					must(t, file.Truncate(int64(size)) == nil, "fixture capture size")
					if channel == "stdout" || channel == "stderr" {
						streams[channel] = file
					}
				}
				_, available := hostedLiveCaptures(dir, logs, args, environment, streams)[channel]
				return available
			}
			must(t, capture(1), "normal capture available")
			must(t, !capture(limit+1), "oversized capture unavailable")
		})
	}
	t.Run("evidence", func(t *testing.T) {
		dir := hostedValue(os.MkdirTemp(t.TempDir(), "evidence-"))(t)
		captures := map[string]string{}
		for _, channel := range hostedCaptureChannels {
			captures[channel] = "capture"
		}
		record := hostedEvidence{Machine: strings.Repeat("x", limit+1)}
		must(t, writeHostedEvidence(dir, record, captures, "synthetic-code", "synthetic-bearer") == "evidence_unavailable", "oversized evidence unavailable")
		record.Machine = "fixture"
		must(t, writeHostedEvidence(dir, record, captures, "synthetic-code", "synthetic-bearer") == "", "normal evidence written")
		path := filepath.Join(dir, "evidence.json")
		must(t, os.Truncate(path, limit+1) == nil, "oversized evidence file")
		data, err := hostedReadOwnerCapture(path, limit)
		must(t, data == nil && errors.Is(err, os.ErrInvalid), "oversized evidence read refuses without partial data")
	})
	t.Run("markers", func(t *testing.T) {
		parent := t.TempDir()
		base := hostedValue(newHostedBase(parent))(t)
		must(t, base.allows(base.path), "normal run marker admitted")
		must(t, os.Truncate(filepath.Join(base.path, hostedMarker), int64(len(base.nonce)+1)) == nil &&
			!base.allows(base.path), "oversized run marker refused")

		marker := filepath.Join(parent, ".git")
		must(t, os.WriteFile(marker, []byte("gitdir: fixture/worktrees/linked"), 0600) == nil &&
			len(hostedImplicitHomes(parent)) > 0, "normal discovery marker admitted")
		must(t, os.Truncate(marker, (16<<20)+1) == nil &&
			hostedImplicitHomes(parent) == nil, "oversized discovery marker refused")
	})
}

func TestHostedLiveGuardCaseAlias(t *testing.T) {
	parent := hostedValue(filepath.EvalSymlinks(t.TempDir()))(t)
	protected, alias := filepath.Join(parent, "Protected"), filepath.Join(parent, "protected")
	must(t, os.Mkdir(protected, 0700) == nil, "fixture protected home")
	if _, err := os.Stat(alias); os.IsNotExist(err) {
		t.Skip("temporary filesystem is case-sensitive")
	} else {
		must(t, err == nil, "probe temporary filesystem case behavior")
	}
	t.Setenv("T3CODE_HOME", protected)
	base := hostedBase{nonce: "synthetic-marker"}
	inner := filepath.Join(alias, "nested")
	must(t, os.Mkdir(inner, 0700) == nil, "fixture protected descendant")
	for _, path := range []string{alias, inner} {
		must(t, os.WriteFile(filepath.Join(path, hostedMarker), []byte(base.nonce), 0600) == nil, "fixture copied marker")
		resolved := hostedValue(filepath.EvalSymlinks(path))(t)
		must(t, hostedProtected(resolved) && !base.allows(path), "refuse differently cased protected path")
	}
}

// TestHostedLiveGuardPhaseRows guards against recording incomplete, unsafe or unconfirmed observations.
func TestHostedLiveGuardPhaseRows(t *testing.T) {
	ids := strings.Fields("D1 D2 D3 O1 O2 O3 O4 O5 L-attach L-ready L-stop L-release L-resume ACK-order J2 launchArgs config-0600 proof-0600 E-clear NFR-001")
	makeRows := func() []hostedEvidenceRow {
		var rows []hostedEvidenceRow
		for _, id := range ids {
			row := hostedEvidenceRow{Checkpoint: id, Observation: "pass", Source: "driver-measured", Provenance: "test log"}
			switch id {
			case "D1":
				row.Observation, row.Source, row.Provenance = "no_prompt", "operator-observed", `chat: "no prompt"`
			case "D2":
				row.Observation = "ok"
			case "D3":
				row.Observation = "inapplicable_no_baseline_prompt"
			case "O4":
				row.Measurement, row.MeasurementMethod = new(2450), "direct"
			case "NFR-001":
				row.Observation, row.Measurement = "", new(10)
			}
			rows = append(rows, row)
		}
		return rows
	}
	for _, check := range []struct {
		name, answer, reason string
		green                bool
	}{
		{"confirmed", "digest", "", true},
		{"confirmed_with_caps_and_trailing_space", "uppercase digest", "", true}, // Typing variation must not abort evidence recording.
		{"duplicate", "", "observation_rows_invalid", false},
		{"noninteger", "", "observation_rows_invalid", false},
		{"unsafe", "", "observation_rows_invalid", false},
		{"declined", "no", "observation_confirmation_declined", false},
		{"mismatch", "bad", "observation_confirmation_mismatch", false},
		{"red", "digest", "", false},
	} {
		t.Run(check.name, func(t *testing.T) {
			rows := makeRows()
			switch check.name {
			case "duplicate":
				rows[1].Checkpoint = rows[0].Checkpoint
			case "red":
				rows[7].Observation = "fail"
			}
			data := hostedValue(json.Marshal(rows))(t)
			if check.name == "noninteger" {
				data = bytes.Replace(data, []byte(`"Measurement":10`), []byte(`"Measurement":10.5`), 1)
			}
			parent := t.TempDir()
			must(t, os.Chmod(parent, 0700) == nil, "private evidence parent")
			mode := os.FileMode(0600)
			if check.name == "unsafe" {
				mode = 0644
			}
			must(t, os.WriteFile(filepath.Join(parent, "observations.json"), data, mode) == nil, "publish fixture rows")
			digest := fmt.Sprintf("%x", sha256.Sum256(data))[:8]
			var display string
			reads := 0
			got, reason := hostedRecordObservations(parent, "codex", func(prompt string, echo bool) (string, bool) {
				reads++
				display = prompt
				if !echo || !strings.Contains(prompt, digest) {
					t.Fatalf("expected one echoed digest confirmation, got %q with echo=%v", prompt, echo)
				}
				switch check.answer {
				case "digest":
					return digest, true
				case "uppercase digest":
					return strings.ToUpper(digest) + " ", true
				}
				return check.answer, true
			})
			must(t, reason == check.reason, "unexpected observation result: "+reason)
			if reason == "observation_rows_invalid" {
				must(t, reads == 0, "invalid file reached operator confirmation")
				return
			}
			must(t, reads == 1 && strings.Contains(display, "O4 pass 2450 ms (direct)") && strings.Contains(display, "NFR-001 10"), "show the rows before one confirmation")
			for _, id := range ids {
				must(t, strings.Contains(display, id+" "), "missing displayed row "+id)
			}
			if reason == "" {
				must(t, len(got) == len(rows) && got[0].Provenance == rows[0].Provenance &&
					hostedObservationsGreen(got) == check.green, "confirmed evidence retains provenance and applies acceptance criteria")
			}
		})
	}
}

// TestHostedLiveGuardTeardownA guards against confirming revocation while the run bearer still works.
func TestHostedLiveGuardTeardownA(t *testing.T) {
	for _, complete := range []bool{true, false} {
		lookups, reads := 0, 0
		rejected, confirmed := hostedConfirmTeardownA(t.Context(), true, func(context.Context) error {
			lookups++
			if complete && lookups == 2 {
				return t3.AuthRefused
			}
			return t3.ProjectionMissing
		}, func(prompt string) (string, bool) {
			reads++
			if strings.Contains(prompt, "Type revoked:") {
				if lookups != 2 || !complete {
					t.Fatal("Type revoked: appeared before the same bearer was refused")
				}
				return "revoked", true
			}
			must(t, strings.Contains(prompt, "Teardown A is not yet verified"), "show that teardown is pending")
			return "", complete
		})
		must(t, rejected == complete && confirmed == complete, "unverified teardown cannot be confirmed")
		if complete {
			must(t, lookups == 2 && reads == 2, "recheck the same probe once after Enter")
		}
	}
}
