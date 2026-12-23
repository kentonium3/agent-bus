//go:build hostedintegration && (linux || darwin)

package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/fixture"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/hostedtransport/t3double"
	"github.com/kentonium3/agent-bus/internal/install"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// TestHostedLive runs only on Kent's go. The harness deletes nothing: Kent revokes, stops T3 and removes the base.
func TestHostedLive(t *testing.T) {
	base, environment, credential, dir := hostedBase{}, t3.Environment{}, t3.Credential{}, ""
	probe := "4e1-teardown-probe-" + rand.Text()
	var baseline bool
	lookupProbe := func(ctx context.Context) error {
		pinned, err := base.witness(ctx)
		if err != nil || pinned != environment {
			return errHostedWitness
		}
		_, err = pinned.Lookup(ctx, credential, probe)
		return err
	}
	var state, baseBearer string
	var controllerLogs []string
	evidence := hostedEvidence{Machine: os.Getenv("AGENT_BUS_4E1_MACHINE"), Accounts: map[string]string{}}
	ctx, _ := hostedRun(t, hostedLiveRun, func(verify context.Context) {
		if environment.ID() == "" {
			return
		}
		evidence.BearerRejected, evidence.GrantResolved = hostedConfirmTeardownA(verify, baseline, lookupProbe, func(prompt string) (string, bool) {
			return hostedOperatorPrompt(verify, prompt, false)
		})
		result := "teardown_a_unverified"
		if evidence.BearerRejected {
			result = "teardown_pending_operator_readback"
		}
		if evidence.GrantResolved {
			removed, _ := hostedOperatorPrompt(verify, "Stop the dedicated T3 and remove the base. Type removed: ", false)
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
	must(t, err == nil && hostedSymbol.MatchString(evidence.Machine) && filepath.IsAbs(controller) && hostedSafeParent(parent) &&
		platform.CheckOwnerOnly(parent) == nil && !hostedProtected(parent) &&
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
	// A typed miss proves this run-specific lookup authenticated before revocation.
	err = lookupProbe(ctx)
	baseline = err == nil || err == t3.ProjectionMissing
	must(t, baseline, "teardown_a_unverified")
	s.start(controller)
	must(t, s.confirmObservations(controller, func(prompt string) (string, bool) {
		return hostedOperatorPrompt(ctx, prompt, false)
	}), "observations_unconfirmed")
	rows, failure := hostedRecordObservations(parent, provider, func(prompt string, echo bool) (string, bool) {
		return hostedOperatorPrompt(ctx, prompt, echo)
	})
	must(t, failure == "", failure)
	evidence.Rows = rows
	if !hostedObservationsGreen(evidence.Rows) {
		t.Error("live_observation_failed")
	}
	s.stop()
}

func hostedConfirmTeardownA(ctx context.Context, baseline bool, lookup func(context.Context) error, read func(string) (string, bool)) (bool, bool) {
	for baseline && ctx.Err() == nil {
		if lookup(ctx) == t3.AuthRefused && ctx.Err() == nil {
			answer, ok := read("Teardown A verified. Confirm the unused grant is resolved and the session revoked. Type revoked: ")
			return true, ok && answer == "revoked"
		}
		answer, ok := read("Teardown A is not yet verified. Revoke any unused grant and the session, leave T3 running, then press Enter to recheck: ")
		if !ok || answer != "" {
			break
		}
	}
	return false, false
}

func newHostedLiveSuite(t *testing.T, ctx context.Context, p hostedProvider, private, controller, shipped string) *hostedSuite {
	s := newHostedSuiteIn(t, ctx, p, private, controller, shipped)
	s.live = true
	s.workspace = hostedValue(os.MkdirTemp(filepath.Dir(private), "hosted-workspace-"))(t)
	return s
}

func TestHostedLiveGuardJoinWindow(t *testing.T) {
	// Provider startup can exceed the offline join window before attach runs.
	// Codex O3 needs time for the operator to clear the held queue before retirement.
	for _, row := range []struct {
		name           string
		suite          *hostedSuite
		wantJoin       int
		wantRetirement int
	}{
		{"live_claude_code", newHostedLiveSuite(t, t.Context(), hostedProviders[0], t.TempDir(), "", ""), 300, 120},
		{"live_codex", newHostedLiveSuite(t, t.Context(), hostedProviders[1], t.TempDir(), "", ""), 300, 600},
		{"offline", newHostedSuiteIn(t, t.Context(), hostedProviders[1], t.TempDir(), "", ""), 30, 120},
	} {
		t.Run(row.name, func(t *testing.T) {
			// The timers are admin settings: the seat writes them into the
			// root's settings file, and its export states none.
			root := t.TempDir()
			path := filepath.Join(root, "admin-settings.json")
			const configured = `{"schema_version":1,"hat":"example","defaults":{"launch_join_seconds":30,"retirement_seconds":120},"projects":{},"program_floors":{}}`
			must(t, os.WriteFile(path, []byte(configured), 0600) == nil, "write fixture settings")
			seat := row.suite.hostedSeat()
			must(t, seat.ApplyTimers(root) == nil, "apply hosted test timers")
			var got struct {
				Defaults struct {
					LaunchJoinSeconds int `json:"launch_join_seconds"`
					RetirementSeconds int `json:"retirement_seconds"`
				}
			}
			must(t, json.Unmarshal(hostedValue(os.ReadFile(path))(t), &got) == nil, "read fixture settings")
			if got.Defaults.LaunchJoinSeconds != row.wantJoin {
				t.Errorf("launch_join_seconds = %d, want %d", got.Defaults.LaunchJoinSeconds, row.wantJoin)
			}
			if got.Defaults.RetirementSeconds != row.wantRetirement {
				t.Errorf("retirement_seconds = %d, want %d", got.Defaults.RetirementSeconds, row.wantRetirement)
			}
			must(t, seat.Provision(func(path, _ string, body map[string]any) []byte {
				if export, ok := body["export"].(map[string]any); ok && export["expiry"] != nil {
					t.Error("the hosted test export states timers")
				}
				return []byte(`{"data":{"project_digest":"fixture"}}`)
			}) == nil, "build hosted test policy")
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
	s := newHostedLiveSuite(t, t.Context(), hostedProviders[1], hostedValue(filepath.EvalSymlinks(t.TempDir()))(t), tagged, os.Getenv("AGENT_BUS_4D_PRODUCT_BIN"))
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
	command, thread := s.launchIdentity()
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

	// D82 risk: an O2 read can miss the persisted claim, leak it across actors, or write the seat.
	const claimKey = "hosted_create_claim"
	want := fmt.Sprintf("%x", sha256.Sum256([]byte(command)))
	seatBytes := func(rows hostedStore) []byte {
		raw, found, err := rows.membership.Get("seats", []any{managedSeat})
		must(t, err == nil && found && rows.seat["reservation"].(map[string]any)[claimKey] == want, "stored create claim")
		return bytes.Clone(raw)
	}
	var before []byte
	s.stop()
	s.store(false, func(rows hostedStore) error {
		before = seatBytes(rows)
		return nil
	})
	s.start(tagged)
	type statusData struct {
		Seat struct{ Reservation map[string]any }
	}
	owner := hostedDecode[struct{ Data statusData }](t, s.call(tagged, contract.CodeOK, "seat", "status", "--seat", managedSeat))
	must(t, owner.Data.Seat.Reservation[claimKey] == want, "launcher seat.status: stored hosted_create_claim missing or incorrect")
	session := hostedDecode[struct{ Data statusData }](t, s.call(tagged, contract.CodeOK, "seat", "status", "--seat", managedSeat, "--conversation", fields[0]))
	_, leaked := session.Data.Seat.Reservation[claimKey]
	must(t, session.Data.Seat.Reservation != nil && !leaked, "session seat.status exposed hosted_create_claim")
	checkOmission := func(query, label string) {
		step := model.HTTPStep{Method: http.MethodGet, Path: "/v1/seat/status", Auth: fmt.Appendf(nil, `{"literal":%q}`, s.bearer)}
		reply, err := fixture.SendHTTP(t.Context(), s.client, s.origin, &step, query, false, nil, "")
		must(t, err == nil && reply.Status == http.StatusOK && bytes.Contains(reply.Body, []byte(s.launchID)) &&
			!bytes.Contains(reply.Body, []byte(claimKey)), label+" exposed hosted_create_claim")
	}
	checkOmission("menu=true", "menu")
	s.stop()
	s.store(true, func(rows hostedStore) error {
		must(t, bytes.Equal(before, seatBytes(rows)), "seat.status changed the stored seat bytes")
		// A reservation may outlive its launcher credential. Keep the current operator valid.
		rows.seat["reservation"].(map[string]any)["launcher"] = s.id('c')
		if err := rows.membership.PutRecord("seats", []any{managedSeat}, rows.seat); err != nil {
			return err
		}
		before = seatBytes(rows)
		return nil
	})
	s.start(tagged)
	checkOmission("seat="+managedSeat, "other operator seat.status")
	s.stop()
	s.store(false, func(rows hostedStore) error {
		must(t, bytes.Equal(before, seatBytes(rows)), "foreign seat.status changed the stored seat bytes")
		return nil
	})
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
	line, ok := hostedOperatorPrompt(ctx, prompt, false)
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

func hostedRecordObservations(parent, provider string, read func(string, bool) (string, bool)) ([]hostedEvidenceRow, string) {
	const invalid = "observation_rows_invalid"
	if platform.CheckOwnerOnly(parent) != nil {
		return nil, invalid
	}
	data, err := hostedReadOwnerCapture(filepath.Join(parent, "observations.json"), 64<<10)
	var rows []hostedEvidenceRow
	if err != nil || json.Unmarshal(data, &rows) != nil {
		return nil, invalid
	}
	required := strings.Fields("O1 O2 O3 O4 O5 L-attach L-ready L-stop L-release L-resume ACK-order J2 launchArgs config-0600 proof-0600 E-clear NFR-001")
	switch provider {
	case "claude_code":
		required = append(required, "C1", "C2", "C3", "C4", "C5", "C6", "C7")
	case "codex":
		required = append(required, "D1", "D2", "D3")
	default:
		return nil, invalid
	}
	if len(rows) != len(required) {
		return nil, invalid
	}
	seen := make(map[string]string, len(rows))
	for i := range rows {
		row := &rows[i]
		if _, duplicate := seen[row.Checkpoint]; duplicate || !slices.Contains(required, row.Checkpoint) ||
			row.Provider != "" && row.Provider != provider || !hostedEvidenceRowValid(*row) ||
			(row.Source != "driver-measured" && row.Source != "operator-observed") || strings.TrimSpace(row.Provenance) == "" {
			return nil, invalid
		}
		row.Provider = provider
		seen[row.Checkpoint] = row.Observation
	}
	if provider == "codex" && (seen["D1"] == "no_prompt") != (seen["D3"] == "inapplicable_no_baseline_prompt") ||
		(seen["O3"] == "inapplicable") != (provider == "claude_code") {
		return nil, invalid
	}
	var display strings.Builder
	for _, row := range rows {
		display.WriteString(row.Checkpoint)
		if row.Observation != "" {
			fmt.Fprintf(&display, " %s", row.Observation)
		}
		if row.Measurement != nil {
			fmt.Fprintf(&display, " %d", *row.Measurement)
			if row.MeasurementMethod != "" {
				fmt.Fprintf(&display, " ms (%s)", row.MeasurementMethod)
			}
		}
		fmt.Fprintf(&display, " [%s]\n", row.Source)
	}
	fmt.Fprintln(&display, "J2 checks that a join lacking both the attach handle and launch proof is refused at decode (request_invalid /launch_proof, reason missing) and leaves the seat unaffected.")
	digest := fmt.Sprintf("%x", sha256.Sum256(data))[:8]
	fmt.Fprintf(&display, "Type %s to confirm the observations, or no to decline: ", digest)
	answer, ok := read(display.String(), true)
	if !ok || answer == "no" {
		return nil, "observation_confirmation_declined"
	}
	if strings.ToLower(strings.TrimSpace(answer)) != digest {
		return nil, "observation_confirmation_mismatch"
	}
	return rows, ""
}

func hostedObservationsGreen(rows []hostedEvidenceRow) bool {
	for _, row := range rows {
		switch row.Checkpoint {
		case "NFR-001":
			budget := 10
			if row.Provider == "claude_code" {
				budget = 11
			}
			if *row.Measurement > budget {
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
func hostedOperatorPrompt(ctx context.Context, prompt string, echo bool) (line string, ok bool) {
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
	if echo {
		private.Lflag |= unix.ECHO
	}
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
		if err == nil && n >= 1 && input[n-1] == '\n' {
			return string(input[:n-1]), true
		}
		break
	}
	return "", false
}
