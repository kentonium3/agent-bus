//go:build hostedintegration && (linux || darwin)

package main

import (
	"cmp"
	"context"
	"crypto/rand"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/install"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// TestHostedLive runs only on Kent's go. The harness deletes nothing: Kent revokes, stops T3 and removes the base.
func TestHostedLive(t *testing.T) {
	base, environment, credential, dir, thread := hostedBase{}, t3.Environment{}, t3.Credential{}, "", ""
	var controllerLogs []string
	evidence := hostedEvidence{Machine: os.Getenv("AGENT_BUS_4E1_MACHINE"), Accounts: map[string]string{}}
	ctx, _ := hostedRun(t, func(verify context.Context) {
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
		revoked, _ := hostedLivePrompt(verify, "Revoke any unused grant and the session in the dedicated T3, leaving it running. Type revoked: ")
		pinned, err := base.witness(verify)
		evidence.GrantResolved = revoked == "revoked"
		matched, result := evidence.GrantResolved && err == nil && pinned == environment, "teardown_pending_operator_readback"
		if matched && before == nil {
			_, err = environment.Lookup(verify, credential, probe)
			evidence.BearerRejected = err == t3.AuthRefused
		}
		if matched && (credential.AccessToken() == "" || evidence.BearerRejected) {
			removed, _ := hostedLivePrompt(verify, "Stop the dedicated T3 and remove the base. Type removed: ")
			_, err := os.Lstat(base.path)
			evidence.BaseGone, result = removed == "removed" && os.IsNotExist(err), "teardown_incomplete"
		}
		if !evidence.GrantResolved || !evidence.BearerRejected || !evidence.BaseGone {
			t.Error(result)
		}
		captures := hostedLiveCaptures(dir, controllerLogs, os.Args, os.Environ(), map[string]*os.File{"stdout": os.Stdout, "stderr": os.Stderr})
		failure := writeHostedEvidence(dir, evidence, captures, credential.AccessToken())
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
	s := newHostedSuiteIn(t, ctx, p, private, controller, shipped)
	s.controllerLogs = &controllerLogs
	s.provision("127.0.0.1", nil)
	must(t, hostedConfirmation(ctx, "Start pinned T3 in the dedicated base "+base.path+
		". Put the private captures in "+dir+". Create a T3 project for the approved workspace "+s.dir+". Type ready: ", "ready"), "setup_unconfirmed")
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
	must(t, hostedConfirmation(ctx, "Use the tagged command and this suite for the live procedure. Type observed when ready to record: ", "observed"), "observations_unconfirmed")
	evidence.Rows, err = hostedPhaseRows(provider, func(prompt string) string {
		line, _ := hostedLivePrompt(ctx, prompt)
		return line
	})
	must(t, err == nil, "observation_input_refused")
	if !hostedObservationsGreen(evidence.Rows) {
		t.Error("live_observation_failed")
	}
	s.stop()
}

func hostedLivePrompt(ctx context.Context, prompt string) (string, bool) {
	return cli.ReadHostedTTY(ctx, os.Stdin, prompt, pairGetMode, pairSetAndFlush)
}

func hostedConfirmation(ctx context.Context, prompt, want string) bool {
	line, ok := hostedLivePrompt(ctx, prompt)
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
	case "C1", "C2", "C3", "C4", "O1", "O2", "O3", "O4", "O5":
		return []string{"pass", "fail", "inapplicable"}
	case "NFR-005":
		return []string{"bound", "failed"}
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
		checks = append(checks, "C1", "C2", "C3", "C4")
	}
	checks = append(checks, "O1", "O2", "O3", "O4", "O5")
	for _, id := range checks {
		if err := add(id, "Enter the runbook observation"); err != nil {
			return rows, err
		}
	}
	for _, metric := range []struct{ id, prompt string }{
		{"NFR-001", "Total provider turns from the run log"},
		{"NFR-002", "Maximum own-run detection latency in whole milliseconds"},
	} {
		value, err := strconv.Atoi(read(metric.id + " " + metric.prompt + ": "))
		if err != nil || value <= 0 {
			return rows, os.ErrInvalid
		}
		rows = append(rows, hostedEvidenceRow{Provider: provider, Checkpoint: metric.id, Measurement: value})
	}
	err := add("NFR-005", "Did the redeemed new-mode seat bind after the single controller restart?")
	return rows, err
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
		case "NFR-005":
			if row.Observation != "bound" {
				return false
			}
		case "D1", "D2", "D3", "NFR-002":
			// The probes and latency are observations for the carrier and bound decisions.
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
