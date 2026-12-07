//go:build hostedintegration && (linux || darwin)

package main

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/hostedtransport/t3double"
	"github.com/kentonium3/agent-bus/internal/install"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// TestHostedLive runs only on Kent's go. The harness deletes nothing: Kent revokes, stops T3 and removes the base.
func TestHostedLive(t *testing.T) {
	base, environment, credential, dir, thread := hostedBase{}, t3.Environment{}, t3.Credential{}, "", ""
	var state, baseBearer string
	var controllerLogs []string
	evidence := hostedEvidence{Machine: os.Getenv("AGENT_BUS_4E1_MACHINE"), Accounts: map[string]string{}}
	ctx, _ := hostedRun(t, hostedLiveRun, func(verify context.Context) {
		if environment.ID() == "" {
			return
		}
		// HTTP 400/401/403 share one refusal, so rejection is proven by contrast with the same Lookup and bearer.
		// Before any thread exists (an early failure), an absent ID still proves an authenticated read: a typed miss.
		probe, before := cmp.Or(thread, "4e1-teardown-probe-"+rand.Text()), error(t3.AuthRefused)
		if credential.AccessToken() != "" {
			if _, before = environment.Lookup(verify, credential, probe); before == t3.ProjectionMissing && thread == "" {
				before = nil
			}
		}
		revoked, _ := hostedOperatorPrompt(verify, "Revoke any unused grant and the session in the dedicated T3, leaving it running. Type revoked: ")
		pinned, err := base.witness(verify)
		evidence.GrantResolved = revoked == "revoked"
		matched, result := evidence.GrantResolved && err == nil && pinned == environment, "teardown_pending_operator_readback"
		if matched && before == nil {
			_, err = environment.Lookup(verify, credential, probe)
			evidence.BearerRejected = err == t3.AuthRefused
		}
		if matched && (credential.AccessToken() == "" || evidence.BearerRejected) {
			removed, _ := hostedOperatorPrompt(verify, "Stop the dedicated T3 and remove the base. Type removed: ")
			_, err := os.Lstat(base.path)
			evidence.BaseGone, result = removed == "removed" && os.IsNotExist(err), "teardown_incomplete"
		}
		if !evidence.GrantResolved || !evidence.BearerRejected || !evidence.BaseGone {
			t.Error(result)
		}
		captures := hostedLiveCaptures(dir, controllerLogs, os.Args, os.Environ(), map[string]*os.File{"stdout": os.Stdout, "stderr": os.Stderr})
		failure := writeHostedLiveEvidence(dir, state, evidence, captures, credential.AccessToken(), baseBearer)
		must(t, failure == "", failure)
	})
	if reason := hostedLivePrerequisite(ctx); reason != "" {
		t.Skip(reason)
	}
	controller := os.Getenv("AGENT_BUS_4E1_CONTROLLER")
	parent, err := filepath.EvalSymlinks(os.Getenv("AGENT_BUS_4E1_EVIDENCE_PARENT"))
	must(t, err == nil && hostedSymbol.MatchString(evidence.Machine) && filepath.IsAbs(controller) && hostedSafeParent(parent) && !hostedProtected(parent) &&
		!strings.HasPrefix(parent+"/", hostedModuleRoot()+"/"), "live_parameters_refused")
	shipped := os.Getenv("AGENT_BUS_4D_PRODUCT_BIN")
	must(t, filepath.IsAbs(shipped), "shipped_pair_binary_required")
	provider := os.Getenv("AGENT_BUS_4E1_PROVIDERS")
	var p hostedProvider
	for _, candidate := range hostedProviders {
		if candidate.driver == provider {
			p = candidate
		}
	}
	must(t, p.driver != "", "one_provider_required")
	prefix := "AGENT_BUS_4E1_" + strings.ToUpper(p.driver)
	p.model, evidence.Accounts[p.driver] = os.Getenv(prefix+"_MODEL"), os.Getenv(prefix+"_ACCOUNT")
	must(t, p.model != "" && hostedSymbol.MatchString(evidence.Accounts[p.driver]), "live_parameters_refused")

	dir = hostedValue(os.MkdirTemp(parent, "hosted-evidence-"))(t)
	private := hostedValue(os.MkdirTemp(parent, "hosted-private-"))(t)
	base = hostedValue(newHostedBase(parent))(t)
	s := newHostedLiveSuite(t, ctx, p, private, controller, shipped)
	state = s.state
	s.controllerLogs = &controllerLogs
	s.provision("127.0.0.1", nil)
	baseBearer = s.baseBearer
	must(t, hostedConfirmation(ctx, "Start pinned T3 in the dedicated base "+base.path+
		". Put the private captures in "+dir+". Create a T3 project for the approved workspace "+s.workspace+". Type ready: ", "ready"), "setup_unconfirmed")
	environment = hostedValue(base.witness(ctx))(t)

	// The shipped command owns the code input and exchange. Its cwd and home resolve only the dedicated base.
	s.env = append(s.env, "T3CODE_HOME="+base.path)
	pair := s.command(ctx, shipped, "hosted", "pair", "--model", p.driver+"="+p.model)
	pair.Stdin, pair.Stdout, pair.Stderr = os.Stdin, os.Stdout, os.Stderr
	must(t, pair.Run() == nil, "pairing_refused")
	pinned := hostedValue(base.witness(ctx))(t)
	must(t, pinned == environment, "instance_witness_refused")
	bearer, expiry, code := install.LoadT3Pairing(s.root, managedHat, s.origin, environment.ID())
	must(t, code == contract.CodeOK, "pairing_readback_refused")
	credential = hostedValue(t3.NewCredential(environment.ID(), bearer, [2]string{t3.ReadGrant, t3.OperateGrant}, expiry))(t)
	s.start(controller)
	must(t, s.confirmObservations(controller, func(prompt string) (string, bool) {
		return hostedOperatorPrompt(ctx, prompt)
	}), "observations_unconfirmed")
	evidence.Rows, err = hostedPhaseRows(provider, func(prompt string) string {
		line, _ := hostedOperatorPrompt(ctx, prompt)
		return line
	})
	must(t, err == nil, "observation_input_refused")
	if !hostedObservationsGreen(evidence.Rows) {
		t.Error("live_observation_failed")
	}
	s.stop()
}

func newHostedLiveSuite(t *testing.T, ctx context.Context, p hostedProvider, private, controller, shipped string) *hostedSuite {
	s := newHostedSuiteIn(t, ctx, p, private, controller, shipped)
	s.live = true
	s.workspace = hostedValue(os.MkdirTemp(filepath.Dir(private), "hosted-workspace-"))(t)
	return s
}

func TestHostedLiveGuardJoinWindow(t *testing.T) {
	// Provider startup can exceed the offline join window before attach runs.
	for _, row := range []struct {
		name  string
		suite *hostedSuite
		want  int
	}{
		{"live", newHostedLiveSuite(t, t.Context(), hostedProviders[0], t.TempDir(), "", ""), 300},
		{"offline", newHostedSuiteIn(t, t.Context(), hostedProviders[0], t.TempDir(), "", ""), 30},
	} {
		t.Run(row.name, func(t *testing.T) {
			var got int
			must(t, row.suite.hostedSeat().Provision(func(path, _ string, body map[string]any) []byte {
				if path == "governance/publish" {
					got = body["export"].(map[string]any)["expiry"].(core.Expiry).LaunchJoinSeconds
				}
				return []byte(`{"data":{"project_digest":"fixture"}}`)
			}) == nil, "build hosted test policy")
			if got != row.want {
				t.Errorf("launch_join_seconds = %d, want %d", got, row.want)
			}
		})
	}
}

func TestHostedSuiteAttachJoin(t *testing.T) {
	requireHostedExecutables(t)
	// Skip only when a required fixture executable is absent.
	tagged := os.Getenv("AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN")
	if tagged == "" {
		t.Skip("managed fixture executable missing: set AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN")
	}

	// A live-provisioned CLI home must have a Base identity for the agent's first join.
	s := newHostedLiveSuite(t, t.Context(), hostedProviders[1], t.TempDir(), tagged, os.Getenv("AGENT_BUS_4D_PRODUCT_BIN"))
	s.double = t3double.New(nil)
	s.base = s.double.Base(t)
	s.double.SetProjects(t3double.Project{ID: managedProject, WorkspaceRoot: s.workspace})
	s.provision("127.0.0.1", nil)
	s.pair(s.double, s.base)
	s.env = append(s.env, "T3CODE_HOME="+s.base)
	s.start(tagged)
	s.call(tagged, contract.CodeOK, s.startArgs(s.key)...)
	turns := s.double.TurnTexts()
	must(t, len(turns) == 1, "expected one hosted attach turn")
	instruction, handle, ok := strings.Cut(turns[0], "\n")
	args, okArgs := strings.CutPrefix(instruction, "Run agent-bus hosted attach ")
	fields := strings.Fields(args)
	must(t, ok && okArgs && len(fields) >= 2 && len(handle) == 43, "expected hosted attach instructions")
	s.launchID = fields[1]
	_, thread := s.launchIdentity()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, tagged, "hosted", "attach", fields[0], s.launchID, "--json")
	cmd.Dir, cmd.Env, cmd.Stdin = s.dir, append(s.env, "T3CODE_THREAD_ID="+thread), strings.NewReader(handle+"\n")
	output, err := cmd.Output()
	if err != nil {
		var result struct{ Code contract.Code }
		if json.Unmarshal(output, &result) == nil && result.Code == contract.CodeCredentialMissing {
			t.Fatal("hosted attach join: credential_missing")
		}
		t.Fatal("hosted attach did not complete")
	}
}

func (s *hostedSuite) confirmObservations(controller string, read func(string) (string, bool)) bool {
	return hostedConfirmObservations(read, func() {
		s.stop()
		s.start(controller)
	})
}

func hostedConfirmObservations(read func(string) (string, bool), restart func()) bool {
	const maxRestarts = 8
	for restarts := 0; ; restarts++ {
		answer, ok := read("Type restart to restart the suite controller, or observed when ready to record: ")
		if !ok {
			return false
		}
		switch answer {
		case "observed":
			return true
		case "restart":
			if restarts == maxRestarts {
				return false
			}
			restart()
		default:
			return false
		}
	}
}

func writeHostedLiveEvidence(dir, state string, record hostedEvidence, captures map[string]string, secrets ...string) string {
	launches := filepath.Join(state, "launches")
	if err := platform.CheckOwnerOnly(launches); os.IsNotExist(err) {
		return writeHostedEvidence(dir, record, captures, secrets...)
	} else if err != nil {
		return "evidence_secrets_unavailable"
	}
	entries, err := os.ReadDir(launches)
	if err != nil {
		return "evidence_secrets_unavailable"
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue // Dispatch journals are siblings of the launch directories.
		}
		proof, err := hostedReadOwnerCapture(filepath.Join(launches, entry.Name(), "proof"), hostedCaptureLimit)
		if os.IsNotExist(err) {
			continue // A launch may have stopped before writing its proof.
		}
		if err != nil {
			return "evidence_secrets_unavailable"
		}
		secrets = append(secrets, string(proof))
	}
	return writeHostedEvidence(dir, record, captures, secrets...)
}

func hostedConfirmation(ctx context.Context, prompt, want string) bool {
	line, ok := hostedOperatorPrompt(ctx, prompt)
	return ok && line == want
}

func hostedObservationValues(id string) []string {
	switch id {
	case "D1":
		return []string{"prompted", "no_prompt"}
	case "D2":
		return []string{"ok", "prompted", "sandbox_refused", "failed"}
	case "D3":
		return []string{"suppressed", "still_prompted", "inapplicable_no_baseline_prompt"}
	case "O5":
		return []string{"pass", "fail"}
	case "C1", "C2", "C3", "C4", "C5", "C6", "C7", "O1", "O2", "O3", "O4",
		"L-attach", "L-ready", "L-stop", "L-release", "L-resume", "ACK-order", "J2",
		"launchArgs", "config-0600", "proof-0600", "E-clear":
		return []string{"pass", "fail", "inapplicable"}
	}
	return nil
}

func hostedPhaseRows(provider string, read func(string) string) ([]hostedEvidenceRow, error) {
	var rows []hostedEvidenceRow
	add := func(id, prompt string) error {
		allowed := hostedObservationValues(id)
		if id == "D3" {
			allowed = allowed[:2] // The recorder derives inapplicability from D1.
		}
		answer := read(id + " " + prompt + " (" + strings.Join(allowed, "/") + "): ")
		for _, want := range allowed {
			if answer == want {
				rows = append(rows, hostedEvidenceRow{Provider: provider, Checkpoint: id, Observation: answer})
				return nil
			}
		}
		return os.ErrInvalid
	}
	if provider == "codex" {
		if err := add("D1", "Did attach prompt under untrusted?"); err != nil {
			return rows, err
		}
		if err := add("D2", "What was the outcome of the bus call under readOnly?"); err != nil {
			return rows, err
		}
		if rows[0].Observation == "prompted" {
			if err := add("D3", "Did the prefix allow suppress the prompt?"); err != nil {
				return rows, err
			}
		} else {
			rows = append(rows, hostedEvidenceRow{Provider: provider, Checkpoint: "D3", Observation: "inapplicable_no_baseline_prompt"})
		}
	}
	var checks []string
	if provider == "claude_code" {
		checks = append(checks, "C1", "C2", "C3", "C4", "C5", "C6", "C7")
	}
	checks = append(checks, "O1", "O2", "O3")
	for _, id := range checks {
		if err := add(id, "Enter the runbook observation"); err != nil {
			return rows, err
		}
	}
	for _, check := range []struct{ id, prompt string }{
		{"O4", "Enter the own-run detection observation (NFR-002)"},
		{"O5", "Did the redeemed new-mode seat bind after one controller restart (NFR-005)?"},
		{"L-attach", "Did the hosted agent attach?"},
		{"L-ready", "Did the hosted seat become ready?"},
		{"L-stop", "Did the operator stop the hosted seat?"},
		{"L-release", "Was the hosted seat released?"},
		{"L-resume", "Did the hosted seat resume?"},
		{"ACK-order", "Were the role instructions presented to the agent before ACK?"},
		{"J2", "Did the hosted join and release guards pass the J2 controls?"},
		{"launchArgs", "Did first-contact launchArgs match the installed value?"},
		{"config-0600", "Was the hosted config mode 0600 and limited to models?"},
		{"proof-0600", "Was the launch proof file mode 0600?"},
		{"E-clear", "Did Phase E leave zero seats starting or uncertain?"},
	} {
		if err := add(check.id, check.prompt); err != nil {
			return rows, err
		}
		if check.id == "O4" {
			value, err := strconv.Atoi(read("O4 NFR-002 maximum own-run detection latency in whole milliseconds: "))
			if err != nil || value <= 0 {
				return rows, os.ErrInvalid
			}
			rows[len(rows)-1].Measurement = value
		}
	}
	value, err := strconv.Atoi(read("NFR-001 Total provider turns from the run log: "))
	if err != nil || value <= 0 {
		return rows, os.ErrInvalid
	}
	rows = append(rows, hostedEvidenceRow{Provider: provider, Checkpoint: "NFR-001", Measurement: value})
	return rows, nil
}

func hostedObservationsGreen(rows []hostedEvidenceRow) bool {
	for _, row := range rows {
		switch row.Checkpoint {
		case "NFR-001":
			budget := 10
			if row.Provider == "claude_code" {
				budget = 11
			}
			if row.Measurement > budget {
				return false
			}
		case "D1", "D2", "D3":
			// The probes are observations for the carrier decision.
		default:
			if row.Observation != "pass" && row.Observation != "inapplicable" {
				return false
			}
		}
	}
	return true
}

const hostedCaptureLimit = 64 << 20

func hostedLiveCaptures(dir string, controllerLogs, args, environment []string, streams map[string]*os.File) map[string]string {
	captures := map[string]string{}
	for channel, values := range map[string][]string{"argv": args, "env": environment} {
		remaining := hostedCaptureLimit - max(len(values)-1, 0)
		for _, value := range values {
			if remaining < 0 {
				break
			}
			remaining -= len(value)
		}
		if remaining >= 0 {
			captures[channel] = strings.Join(values, "\x00")
		}
	}
	for _, channel := range hostedCaptureChannels[2:] {
		if channel == "controller_log" {
			if data, err := hostedReadControllerLogs(controllerLogs); err == nil {
				captures[channel] = data
			}
			continue
		}
		path := filepath.Join(dir, channel)
		var data []byte
		var err error
		if channel == "stdout" || channel == "stderr" {
			own := streams[channel]
			if own == nil {
				continue
			}
			data, err = hostedReadOwnStream(path, own)
		} else {
			data, err = hostedReadOwnerCapture(path, hostedCaptureLimit)
		}
		if err == nil {
			captures[channel] = string(data)
		}
	}
	return captures
}

func hostedReadControllerLogs(paths []string) (string, error) {
	if len(paths) == 0 {
		return "", os.ErrInvalid
	}
	var logs strings.Builder
	for i, path := range paths {
		if i > 0 {
			logs.WriteByte(0)
		}
		data, err := hostedReadOwnerCapture(path, hostedCaptureLimit-logs.Len())
		if err != nil || len(data) == 0 {
			return "", os.ErrInvalid
		}
		logs.Write(data)
	}
	return logs.String(), nil
}

func hostedReadOwnerCapture(path string, limit int) ([]byte, error) {
	file, err := platform.OpenOwnerOnly(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return hostedReadCapture(file, limit)
}

func hostedReadCapture(file *os.File, limit int) ([]byte, error) {
	info, err := file.Stat()
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > int64(limit) {
		return nil, os.ErrInvalid
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(limit)+1))
	if err != nil || len(data) > limit {
		return nil, cmp.Or(err, os.ErrInvalid)
	}
	return data, nil
}

// hostedReadOwnStream reads path through one descriptor, and only if that descriptor is this process's own stream.
func hostedReadOwnStream(path string, own *os.File) ([]byte, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	linked, err := f.Stat()
	mine, ownErr := own.Stat()
	if err = cmp.Or(err, ownErr); err == nil && !os.SameFile(linked, mine) {
		err = os.ErrInvalid
	}
	if err != nil {
		return nil, err
	}
	return hostedReadCapture(f, hostedCaptureLimit)
}

// hostedOperatorPrompt mirrors the CLI reader's terminal handling for live operator
// prompts and waits until input, a terminal failure, or context cancellation.
func hostedOperatorPrompt(ctx context.Context, prompt string) (line string, ok bool) {
	if ctx.Err() != nil {
		return "", false
	}
	if group, err := unix.IoctlGetInt(int(os.Stdin.Fd()), unix.TIOCGPGRP); err != nil || group != unix.Getpgrp() {
		return "", false
	}
	fd, err := unix.Open("/dev/tty", unix.O_RDWR|unix.O_NONBLOCK|unix.O_CLOEXEC, 0)
	if err != nil {
		return "", false
	}
	defer unix.Close(fd)
	saved, err := unix.IoctlGetTermios(fd, pairGetMode)
	if err != nil {
		return "", false
	}
	defer func() {
		if unix.IoctlSetTermios(fd, pairSetAndFlush, saved) != nil || ctx.Err() != nil {
			line, ok = "", false
		}
	}()
	private := *saved
	private.Lflag = (private.Lflag | unix.ICANON) &^ (unix.ECHO | unix.ECHONL)
	if unix.IoctlSetTermios(fd, pairSetAndFlush, &private) != nil {
		return "", false
	}
	if n, err := unix.Write(fd, []byte(prompt)); err != nil || n != len(prompt) {
		return "", false
	}
	defer unix.Write(fd, []byte("\n"))
	return hostedReadOperatorLine(ctx, int32(fd), unix.Poll, func(buf []byte) (int, error) {
		return unix.Read(fd, buf)
	})
}

func hostedReadOperatorLine(ctx context.Context, fd int32, poll func([]unix.PollFd, int) (int, error), read func([]byte) (int, error)) (string, bool) {
	var input [129]byte
	defer clear(input[:])
	polls := []unix.PollFd{{Fd: fd, Events: unix.POLLIN}}
	for ctx.Err() == nil {
		ready, err := poll(polls, 50)
		if err == unix.EINTR || ready == 0 && err == nil {
			continue
		}
		if err != nil || polls[0].Revents&unix.POLLIN == 0 {
			break
		}
		n, err := read(input[:])
		if err == nil && n >= 2 && input[n-1] == '\n' {
			return string(input[:n-1]), true
		}
		break
	}
	return "", false
}
