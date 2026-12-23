//go:build hostedintegration && contractclock && (linux || darwin)

package cli_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/clockwire"
	"github.com/kentonium3/agent-bus/internal/hostedtransport/t3double"
	"github.com/kentonium3/agent-bus/internal/membership"
)

func TestHostedMaintain(t *testing.T) {
	bin := os.Getenv("AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN")
	if bin == "" {
		bin = filepath.Join(t.TempDir(), "agent-bus")
		cmd := exec.Command("go", "build", "-tags", "hostedintegration,contractclock", "-o", bin, "../../cmd/agent-bus")
		shippedMust(t, cmd.Run())
	}
	t.Run("target_failure_is_visible_and_sanitized", func(t *testing.T) {
		t.Log("A misconfigured keeper could silently let leases lapse or disclose local paths.")
		home := t.TempDir()
		cmd := exec.Command(bin, "hosted", "maintain", "--root", filepath.Join(home, "missing-root"), "--once")
		cmd.Env = []string{"HOME=" + home, "XDG_CONFIG_HOME=" + home, "XDG_STATE_HOME=" + home}
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		failed, ok := err.(*exec.ExitError)
		want := "hosted maintain: controller target failed (credential_missing)\n"
		if !ok || failed.ExitCode() != contract.ExitCode(contract.CodeCredentialMissing) || stdout.Len() != 0 || stderr.String() != want || strings.Contains(stderr.String(), home) {
			t.Fatalf("target failure: err=%v stdout=%q stderr=%q", err, stdout.String(), stderr.String())
		}
	})
	t.Run("controller_outage_makes_seat_status_failure_visible", func(t *testing.T) {
		t.Log("A controller outage after bootstrap could leave a one-shot keeper looking healthy.")
		f, _, _, _ := bootstrapHostedSeat(t, bin, "claude_code", "claude-model", false)
		f.stop()
		cmd := f.command(f.ctx, bin, "hosted", "maintain", "--root", f.root, "--once")
		var stdout, stderr bytes.Buffer
		cmd.Stdout, cmd.Stderr = &stdout, &stderr
		err := cmd.Run()
		failed, ok := err.(*exec.ExitError)
		if !ok || failed.ExitCode() != contract.ExitCode(contract.CodeBusUnreachable) || stdout.Len() != 0 || stderr.String() != "hosted maintain: seat=fixture-seat status failed (bus_unreachable)\n" {
			t.Fatalf("seat status failure: err=%v stdout=%q stderr=%q", err, stdout.String(), stderr.String())
		}
	})
	for _, tc := range []struct{ name, risk, decision string }{
		{"idle", "An idle attached seat could expire despite healthy T3.", "renewed"},
		{"deleted", "A deleted thread could retain its lease, lose its seat before the away hold ends or strand it after.", "skipped:missing"},
		{"archived", "An archived thread could keep its lease, or its seat past the away hold.", "skipped:archived"},
		{"unreachable", "A T3 outage could extend the lease, change the seat during the away hold or release a live thread after it.", "skipped:could_not_check"},
		{"stopped_status", "Status reconciliation could revive an inconclusive stop.", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Log(tc.risk)
			wire := clockwire.Wire(t.TempDir())
			at := time.Now().UTC().Truncate(time.Millisecond)
			shippedMust(t, wire.Mark(clockwire.Time, at))
			var mode atomic.Int32
			fault := func(stage string) t3double.Action {
				if stage == "projection" {
					switch mode.Load() {
					case 1:
						return t3double.Action{Mode: "miss"}
					case 2:
						return t3double.Action{Mode: "drop"}
					case 3:
						return t3double.Action{Mode: "archived"}
					}
				}
				return t3double.Action{}
			}
			f, launch, _, _ := bootstrapHostedSeatWith(t, bin, "claude_code", "claude-model", false, wire, fault)
			const seat = "fixture-seat"
			thread := f.thread(launch)
			status := func(want, bound string) string {
				t.Helper()
				var data struct {
					Seat struct {
						State string
						Bound string `json:"bound_session"`
					}
				}
				raw := f.request(http.MethodGet, "seat/status?seat="+seat, "", f.operator, nil, contract.CodeOK)
				shippedMust(t, json.Unmarshal(raw, &data))
				if data.Seat.State != want || (bound != "" && data.Seat.Bound != bound) || (want == "vacant" && data.Seat.Bound != "") {
					t.Fatalf("seat state = %s, want %s with expected binding", data.Seat.State, want)
				}
				return data.Seat.Bound
			}
			bound := status("ready", "")
			deadline := func() time.Time {
				t.Helper()
				var data struct {
					Sessions []struct {
						Deadline time.Time `json:"lease_deadline"`
					}
				}
				raw := f.request(http.MethodGet, "session/status?project=fixture-project&session="+bound, "", f.operator, nil, contract.CodeOK)
				shippedMust(t, json.Unmarshal(raw, &data))
				if len(data.Sessions) != 1 || data.Sessions[0].Deadline.IsZero() {
					t.Fatal("missing bound lease deadline")
				}
				return data.Sessions[0].Deadline
			}
			sweep := func(next time.Time) {
				t.Helper()
				shippedMust(t, wire.Mark(clockwire.Time, next))
				shippedMust(t, wire.Mark(clockwire.Sweep, next))
				_, err := wire.Wait(f.ctx, clockwire.Swept, next)
				shippedMust(t, err)
			}
			switch tc.name {
			case "stopped_status":
				f.post("session/stop", "inconclusive-stop", f.operator, map[string]any{
					"seat": seat, "launch_id": launch, "bound_session": bound, "hold_epoch": 0, "dispatch": "unknown", "process": "unknown",
				}, contract.CodeOK)
				f.call(bin, nil, contract.CodeCouldNotCheck, "seat", "status", "--seat", seat)
				status("uncertain", bound)
				f.post("seat/renew", "post-status-renew", f.operator, map[string]any{
					"seat": seat, "launch_id": launch, "thread_id": thread,
				}, contract.CodeStateConflict)
				return
			case "deleted":
				mode.Store(1)
			case "archived":
				mode.Store(3)
			case "unreachable":
				mode.Store(2)
			}
			if !f.double.SetRunState("run-1", "completed") {
				t.Fatal("could not settle the attach turn")
			}
			initial := deadline()
			for step := 1; step <= 36; step++ {
				sweep(at.Add(time.Duration(step) * 10 * time.Second))
				out, err := f.command(f.ctx, bin, "hosted", "maintain", "--root", f.root, "--once").Output()
				want := fmt.Sprintf("seat=%s launch=%s decision=%s", seat, launch, tc.decision)
				if err != nil || strings.TrimSpace(string(out)) != want {
					t.Fatalf("maintain tick did not log %s (exit error %v)", tc.decision, err)
				}
				if tc.name != "idle" {
					if !deadline().Equal(initial) {
						t.Fatal("negative probe advanced the lease")
					}
					sweep(initial.Add(time.Millisecond))
					// The lapse makes the session away and leaves the seat alone (AD-5, D109).
					f.call(bin, nil, contract.CodeOK, "seat", "status", "--seat", seat)
					status("ready", bound)
					var away struct {
						Sessions []struct{ State string }
					}
					raw := f.request(http.MethodGet, "session/status?project=fixture-project&session="+bound, "", f.operator, nil, contract.CodeOK)
					shippedMust(t, json.Unmarshal(raw, &away))
					if len(away.Sessions) != 1 || away.Sessions[0].State != "away" {
						t.Fatal("lapsed session is not away")
					}
					// The seat follows the session at held_until; reconciliation starts then.
					sweep(initial.Add(membership.AwayHold + time.Millisecond))
					if tc.name == "unreachable" {
						f.call(bin, nil, contract.CodeCouldNotCheck, "seat", "status", "--seat", seat)
						status("uncertain", bound)
					} else {
						f.call(bin, nil, contract.CodeOK, "seat", "status", "--seat", seat)
						status("vacant", "")
					}
					return
				}
				status("ready", bound)
				if !deadline().After(initial) {
					t.Fatal("positive probe did not extend the lease")
				}
				initial = deadline()
			}
		})
	}
}
