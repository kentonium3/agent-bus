//go:build hostedintegration && (linux || darwin)

package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/hostedtransport/t3double"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func forHostedProviders(t *testing.T, test func(*testing.T, string)) {
	t.Helper()
	for _, provider := range []string{"codex", "claude"} {
		t.Run(provider, func(t *testing.T) { test(t, provider) })
	}
}

func hostedRunningFixture(t *testing.T, provider string) (*hostedFixture, launchJournal, t3.Run) {
	t.Helper()
	f := newHostedFixture(t, provider, "fresh")
	InstallHostedAttach()
	f.expect(false, contract.CodeOK, hostedCreated)
	j := f.saved(true)
	p, err := f.lookup(j.Hosted.Thread)
	f.check(err == nil && j.HostedTurn != nil, "test launch has no turn projection")
	run, ok := p.RunFor(j.HostedTurn.Message)
	f.check(ok && !run.Terminal(), "test launch has no exact live run")
	return f, j, run
}

func (f *hostedFixture) otherHome() *Client {
	f.Helper()
	return NewClient(fileFixture(f.T, f.config, f.ca).local, nil)
}

func (f *hostedFixture) expectLifecycleReport(op, dispatch, process string, lostHandle bool) {
	f.Helper()
	report := func(req *http.Request, body map[string]json.RawMessage) (int, []byte) {
		f.check(req.URL.Path == "/v1/"+map[string]string{"session.stop": "session/stop", "seat.report": "seat/report"}[op] &&
			fieldString(body, "seat") == "seat" && fieldString(body, "launch_id") == evidenceLaunch &&
			string(body["hold_epoch"]) == "3" && fieldString(body, "dispatch") == dispatch && fieldString(body, "process") == process,
			"unexpected %s evidence: %s", op, jsonValue(body))
		f.view["state"] = "uncertain"
		if process == "absent" || lostHandle {
			f.view["state"], f.view["reservation"], f.view["bound_session"] = "vacant", nil, nil
		}
		data := map[string]any{"seat": f.view}
		if op == "session.stop" {
			data["launch"], data["current"] = f.launch, nil
		}
		return 200, wpOK(op, data)
	}
	f.report = report
	f.agent = func(req *http.Request) (int, []byte) { return report(req, wpBody(f.T, req)) }
}

func stopHosted(ctx context.Context, c *Client, key string) (Reply, error) {
	return c.seatWrite(ctx, writeCommand{Request: Request{Operation: "session.stop", RetryKey: key}, Options: map[string]string{"seat": "seat"}})
}

func reconcileHosted(ctx context.Context, c *Client) (Reply, error) {
	return c.reconcileSeat(ctx, Request{Operation: "seat.status", Query: map[string]string{"seat": "seat"}})
}

func (f *hostedFixture) expectStop(c *Client, key, state string) {
	f.Helper()
	reply, err := stopHosted(f.Context(), c, key)
	f.check(err == nil && reply.Code == contract.CodeOK && f.view["state"] == state,
		"stop = %s, %v, seat %s, want %s", reply.Code, err, f.view["state"], state)
}

func (f *hostedFixture) expectLifecycleWrites(before t3double.Counts, interrupt, force int) {
	f.Helper()
	after := f.Counts()
	f.check(after.Launch == before.Launch && after.Threads == before.Threads &&
		after.Turns == before.Turns && after.Dispatch-before.Dispatch == interrupt &&
		after.Interrupt-before.Interrupt == interrupt && after.ForceStop-before.ForceStop == force,
		"unexpected T3 writes, before %+v, after %+v", before, after)
}

func hostedProjection(thread string, runs ...t3.Run) string {
	return fmt.Sprintf(`{"_tag":"Success","value":{"thread":{"id":%q},"messages":[],"runs":%s}}`, thread, jsonValue(runs))
}

func TestHostedStopRequiresExactTerminalEvidence(t *testing.T) {
	// A stop reply, including a force-stop success, cannot justify releasing
	// deliveries while a run is still live. Queued work must never be started.
	forHostedProviders(t, func(t *testing.T, provider string) {
		for _, scenario := range []struct {
			name             string
			interrupt, force int
		}{
			{"releasing", 1, 1}, {"shared", 1, 1}, {"killed", 1, 1}, {"released", 1, 1},
			{"lost interrupt reply", 1, 1}, {"superseded", 1, 1},
			{"newer live run", 1, 0}, {"queued work", 0, 0},
		} {
			t.Run(scenario.name, func(t *testing.T) {
				f, j, own := hostedRunningFixture(t, provider)
				f.view["state"], f.view["bound_session"] = "ready", wpSession
				before := f.Counts()
				var other string
				faults := hostedFault{}
				switch scenario.name {
				case "queued work":
					other = f.SeedQueuedRun(j.Hosted.Thread, "other-message", false)
				case "newer live run", "superseded":
					other = f.SeedQueuedRun(j.Hosted.Thread, "other-message", false)
					f.check(f.SetRunState(other, "running"), "could not seed the newer run")
					if scenario.name == "superseded" {
						faults["interrupt"] = func() t3double.Action { return t3double.Action{Mode: "running"} }
					}
				case "lost interrupt reply":
					faults["interrupt"] = func() t3double.Action { return t3double.Action{Mode: "drop"} }
					faults["projection"] = func() t3double.Action {
						return t3double.Action{Body: hostedProjection(j.Hosted.Thread, own)}
					}
				default:
					faults["interrupt"] = func() t3double.Action { return t3double.Action{Mode: "running"} }
					faults["force_stop"] = func() t3double.Action { return t3double.Action{Mode: scenario.name} }
				}
				f.fault.Store(&faults)
				f.expectLifecycleReport("session.stop", "unknown", "unknown", false)
				f.expectStop(f.Client, "fixture-refused-stop", "uncertain")
				f.check(f.view["reservation"] != nil && f.view["bound_session"] == wpSession, "unknown evidence discarded the binding")
				f.expectLifecycleWrites(before, scenario.interrupt, scenario.force)
				if scenario.interrupt != 0 {
					var sent map[string]string
					requests := f.InterruptPayloads()
					f.check(len(requests) == 1 && json.Unmarshal([]byte(requests[0]), &sent) == nil && sent["runId"] == own.ID,
						"stop interrupted a run other than the journaled run")
				}
				f.fault.Store(nil)
				if other != "" {
					p, err := f.lookup(j.Hosted.Thread)
					want := "running"
					if scenario.name == "queued work" {
						want = "queued"
					}
					run, ok := p.RunFor("other-message")
					f.check(err == nil && ok && run.ID == other && run.State == want, "stop changed the unrelated run")
					f.check(f.SetRunState(other, "completed"), "could not end the unrelated run")
				}
				p, err := f.lookup(j.Hosted.Thread)
				run, ok := p.RunFor(j.HostedTurn.Message)
				f.check(err == nil && ok, "exact run disappeared")
				before = f.Counts()
				f.expectLifecycleReport("session.stop", "abandoned", "absent", false)
				f.expectStop(f.Client, "fixture-affirmed-stop", "vacant")
				interrupt := 0
				if !run.Terminal() {
					interrupt = 1
				}
				f.expectLifecycleWrites(before, interrupt, 0)
			})
		}
	})
}

func TestHostedCloseoutReadsOnlyAndRequiresMatchingProjection(t *testing.T) {
	// Closing out on a partial or foreign projection could release a live
	// binding. The same journal releases only with an exact terminal match.
	forHostedProviders(t, func(t *testing.T, provider string) {
		f, j, own := hostedRunningFixture(t, provider)
		f.view["state"] = "uncertain"
		f.check(f.SetRunState(own.ID, "completed"), "could not end the exact run")
		own.State = "completed"
		other := t3.Run{ID: "other-run", UserMessageID: "other-message", State: "completed"}
		for _, scenario := range []string{"miss", "mismatch", "duplicate", "empty run ID", "queued", "waiting", "changed environment"} {
			t.Run(scenario, func(t *testing.T) {
				publication := j
				faults := hostedFault{}
				switch scenario {
				case "miss":
					faults["projection"] = func() t3double.Action { return t3double.Action{Mode: "miss"} }
				case "changed environment":
					create := *j.Hosted
					create.Environment = "other-environment"
					publication.Hosted = &create
				default:
					runs := []t3.Run{own}
					switch scenario {
					case "mismatch":
						runs[0] = other
					case "duplicate":
						duplicate := other
						duplicate.UserMessageID = own.UserMessageID
						runs = append(runs, duplicate)
					case "empty run ID":
						runs[0].ID = ""
					case "queued", "waiting":
						live := other
						live.State = scenario
						runs = append(runs, live)
					}
					faults["projection"] = func() t3double.Action {
						return t3double.Action{Body: hostedProjection(j.Hosted.Thread, runs...)}
					}
				}
				seedLaunchJournal(t, f.Client, publication)
				f.fault.Store(&faults)
				before := f.Counts()
				f.expectLifecycleReport("seat.report", "", "unknown", false)
				_, err := reconcileHosted(t.Context(), f.Client)
				refusal, ok := errors.AsType[*contract.Refusal](err)
				f.check(ok && refusal.Code == contract.CodeCouldNotCheck && f.view["state"] == "uncertain" &&
					f.view["reservation"] != nil, "closeout released without exact terminal evidence")
				f.expectLifecycleWrites(before, 0, 0)
				reads := 1
				if scenario == "changed environment" {
					reads = 0
				}
				f.check(f.Counts().Projection-before.Projection == reads, "unexpected closeout projection count")
			})
		}
		seedLaunchJournal(t, f.Client, j)
		f.fault.Store(nil)
		before := f.Counts()
		f.expectLifecycleReport("seat.report", "completed", "absent", false)
		reply, err := reconcileHosted(t.Context(), f.Client)
		f.check(err == nil && reply.Code == contract.CodeOK && f.view["state"] == "vacant", "exact closeout failed to release")
		f.expectLifecycleWrites(before, 0, 0)
		f.check(f.Counts().Projection-before.Projection == 1, "affirmative closeout did not use a single read")
	})
}

func TestHostedJournalGuard(t *testing.T) {
	// Missing or unusable local identity must never authorize contacting T3 or releasing a redeemed seat.
	forHostedProviders(t, func(t *testing.T, provider string) {
		f, j, own := hostedRunningFixture(t, provider)
		f.view["state"] = "uncertain"
		for index, scenario := range []string{"unusable journal cannot release a redeemed seat", "unsafe journal path refuses before reporting"} {
			t.Run(scenario, func(t *testing.T) {
				unsafe := index == 1
				if unsafe {
					if err := os.Remove(f.journal); err != nil {
						t.Fatal(err)
					}
					if err := os.Mkdir(f.journal, 0700); err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() {
						if err := os.Remove(f.journal); err != nil {
							t.Error(err)
						}
					})
				} else if err := os.WriteFile(f.journal, []byte("{"), 0600); err != nil {
					t.Fatal(err)
				}
				before := f.Counts()
				if unsafe {
					f.agent = func(*http.Request) (int, []byte) {
						t.Error("unsafe journal path allowed a stop report")
						return 503, wpRefused("session.stop", contract.CodeCouldNotCheck)
					}
				} else {
					f.expectLifecycleReport("session.stop", "unknown", "unknown", false)
				}
				reply, err := stopHosted(t.Context(), f.Client, fmt.Sprintf("fixture-journal-%d", index))
				if unsafe {
					if refusal, ok := errors.AsType[*contract.Refusal](err); !ok || refusal.Code != contract.CodeUnsafeLocation {
						t.Fatalf("stop = %s, %v, want unsafe_location", reply.Code, err)
					}
				} else if err != nil || reply.Code != contract.CodeOK {
					t.Fatalf("stop = %s, %v, want ok", reply.Code, err)
				}
				if f.view["state"] != "uncertain" || f.view["reservation"] == nil || f.Counts() != before {
					t.Fatal("journal guard changed the reservation or contacted T3")
				}
			})
		}
		seedLaunchJournal(t, f.Client, j)
		f.check(f.SetRunState(own.ID, "completed"), "could not end the exact run")
		f.expectLifecycleReport("session.stop", "completed", "absent", false)
		f.expectStop(f.Client, "fixture-journal-good", "vacant")
	})
}

func TestHostedLostHandleStopFromEitherHome(t *testing.T) {
	// Losing the attach handle or the entire originating home must not leave
	// an unredeemed seat reserved. Case 2 is decided by membership.
	forHostedProviders(t, func(t *testing.T, provider string) {
		for _, secondHome := range []bool{false, true} {
			t.Run(fmt.Sprintf("second-home=%t", secondHome), func(t *testing.T) {
				f, _, _ := hostedRunningFixture(t, provider)
				c, interrupt, dispatch, process := f.Client, 1, "abandoned", "absent"
				if secondHome {
					c, interrupt, dispatch, process = f.otherHome(), 0, "unknown", "unknown"
				}
				before := f.Counts()
				f.expectLifecycleReport("session.stop", dispatch, process, true)
				f.expectStop(c, "fixture-lost-handle-stop", "vacant")
				f.expectLifecycleWrites(before, interrupt, 0)
				if secondHome {
					f.check(f.Counts() == before, "second home without a journal contacted T3")
				}
			})
		}
	})
}

func TestHostedStopCrashReplaysWithoutASecondInterrupt(t *testing.T) {
	// A crash after the T3 write must leave enough intent to report the same
	// stop on retry without repeating a write against the ended run.
	forHostedProviders(t, func(t *testing.T, provider string) {
		f, _, _ := hostedRunningFixture(t, provider)
		f.view["state"] = "ready"
		before := f.Counts()
		const key = "fixture-stop-crash"
		crashWP12At(t, "hosted_interrupt", func() { _, _ = stopHosted(t.Context(), f.Client, key) })
		f.check(f.view["state"] == "ready", "stop report escaped before the crash")
		f.expectLifecycleWrites(before, 1, 0)
		f.expectLifecycleReport("session.stop", "abandoned", "absent", false)
		f.expectStop(NewClient(f.local, nil), key, "vacant")
		f.expectLifecycleWrites(before, 1, 0)
	})
}

func TestHostedStopBoundsBlockedDoubleReplyAndLaunchLock(t *testing.T) {
	// A blocked T3 reply or a concurrent create must not hang stop or closeout.
	forHostedProviders(t, func(t *testing.T, provider string) {
		f, j, _ := hostedRunningFixture(t, provider)
		f.view["state"] = "uncertain"
		for _, op := range []string{"session.stop", "seat.report"} {
			t.Run(op, func(t *testing.T) {
				call := func(ctx context.Context, key string) (Reply, error) {
					if op == "session.stop" {
						return stopHosted(ctx, f.Client, key)
					}
					return reconcileHosted(ctx, f.Client)
				}
				if op == "session.stop" {
					f.expectLifecycleReport(op, "unknown", "unknown", false)
				}
				const bound = 500 * time.Millisecond
				f.fault.Store(&hostedFault{"upgrade": func() t3double.Action { return t3double.Action{Mode: "stall"} }})
				before := f.Counts()
				ctx, cancel := context.WithTimeout(t.Context(), bound)
				started := time.Now()
				reply, err := call(ctx, "fixture-blocked-stop")
				elapsed, deadlineErr := time.Since(started), ctx.Err()
				cancel()
				if op == "session.stop" {
					f.check(err == nil && reply.Code == contract.CodeOK, "a blocked T3 reply left the controller stop unsent")
				}
				f.check(deadlineErr == context.DeadlineExceeded && elapsed <= bound+2*time.Second &&
					f.Counts().Upgrade == before.Upgrade+1, "blocked double reply did not respect the operation deadline")
				f.expectLifecycleWrites(before, 0, 0)
				f.fault.Store(nil)

				before = f.Counts()
				_, unlock, err := f.lockLaunch(j.ID)
				f.check(err == nil, "could not simulate a concurrent create")
				started = time.Now()
				_, err = call(t.Context(), "fixture-locked-stop")
				unlock()
				f.check(errors.Is(err, platform.ErrLockTimeout) && time.Since(started) <= 3*time.Second &&
					f.Counts() == before, "operation outwaited the create lock bound or contacted T3")
			})
		}
		f.expectLifecycleReport("session.stop", "abandoned", "absent", false)
		f.expectStop(f.Client, "fixture-locked-stop", "vacant")
	})
}

func TestHostedStatusBeforeAttachAvoidsRefusedReport(t *testing.T) {
	// A status check before attach must succeed even after the join deadline.
	// Redemption must restore reconciliation while the seat awaits acknowledgement.
	oldRead, oldEvidence := readDial, hostedEvidenceHook
	t.Cleanup(func() { readDial, hostedEvidenceHook = oldRead, oldEvidence })
	hostedEvidenceHook = func(context.Context, string, ProvisioningTuple, launchJournal, bool, bool) (string, launcher.Observation) {
		return "completed", launcher.Alive
	}
	for _, row := range []struct {
		name        string
		state       string
		redeemed    any
		wantReports int
	}{
		{"before_attach", "starting", false, 0},
		{"uncertain_before_attach", "uncertain", false, 0},
		{"redeemed_before_ack", "starting", true, 1},
		{"older_controller", "starting", nil, 1},
	} {
		t.Run(row.name, func(t *testing.T) {
			reports := 0
			reservation := map[string]any{"launch_id": evidenceLaunch}
			if row.redeemed != nil {
				reservation["redeemed"] = row.redeemed
			}
			view := map[string]any{"id": "seat", "backend": "hosted", "state": row.state, "bound_session": nil,
				"hold_epoch": 3, "reservation": reservation}
			wpFake(t, func(req *http.Request) (int, []byte) {
				switch req.URL.Path {
				case "/v1/seat/status":
					return http.StatusOK, wpOK("seat.status", map[string]any{"seat": view})
				case "/v1/seat/report":
					reports++
					if row.redeemed == false {
						return http.StatusConflict, wpRefused("seat.report", contract.CodeStateConflict)
					}
					body := wpBody(t, req)
					if fieldString(body, "launch_id") != evidenceLaunch || string(body["hold_epoch"]) != "3" ||
						fieldString(body, "process") != "alive" || fieldString(body, "dispatch") != "completed" {
						t.Fatal("reconciliation did not report evidence for the current launch")
					}
					return http.StatusOK, wpOK("seat.report", map[string]any{"seat": view})
				default:
					t.Fatalf("unexpected controller operation: %s", req.URL.Path)
					return 0, nil
				}
			})
			readDial = writeDial
			var stdout, stderr bytes.Buffer
			exit := Main([]string{"seat", "status", "--seat", "seat", "--json"}, nil, &stdout, &stderr)
			var response struct {
				Code contract.Code
				Data seatData
			}
			err := json.Unmarshal(stdout.Bytes(), &response)
			if err != nil || exit != 0 || response.Code != contract.CodeOK || response.Data.Seat.State != row.state || reports != row.wantReports {
				t.Fatalf("status: exit=%d code=%s state=%q reports=%d, want exit=0 code=ok state=%q reports=%d",
					exit, response.Code, response.Data.Seat.State, reports, row.state, row.wantReports)
			}
		})
	}
}

func TestHostedCreateClaimFencesSecondHome(t *testing.T) {
	// A distinct command ID from the same reservation and retry key could
	// create a second thread. A missing claim reply must never permit even a create-only launch.
	forHostedProviders(t, func(t *testing.T, provider string) {
		f := newHostedFixture(t, provider, "fresh")
		f.dropClaim = true
		f.expect(false, contract.CodeOutcomeUnknown, t3double.Counts{})
		j := f.saved(false)
		f.check(f.claim == sha256Hex([]byte(j.Hosted.Command)), "claim did not use home A's journaled command")
		f.dropClaim, f.receipt = false, ""
		// A retry launches once using the journal already claimed by home A.
		reply, err := f.start(t.Context(), true)
		saved := f.saved(true)
		f.check(err == nil && reply.Code == contract.CodeOK && sameEffects(f.Counts(), hostedCreated) &&
			saved.Hosted.Command == j.Hosted.Command && saved.HostedTurn == nil, "home A did not create its one claimed thread")

		other := f.otherHome()
		unlock, err := other.local.lockAttempt(f.ref, false)
		f.check(err == nil, "could not prepare home B's attempt directory")
		unlock()
		f.check(platform.WriteAtomic(other.local.predecessor(f.ref), jsonValue(j.Epoch), 0600) == nil,
			"could not seed the epoch from home B's overlapping preflight")
		before := f.Counts()
		reply, err = other.seatWrite(t.Context(), writeCommand{
			Request: Request{Operation: "seat.start", RetryKey: hostedKey}, Options: map[string]string{"seat": "seat"},
		})
		f.check(err == nil && reply.Code == contract.CodeStateConflict, "second home did not hit the claim fence")
		otherJournal, err := readDispatchJournal(filepath.Join(other.local.stateDir, "launches", evidenceLaunch+".journal"), evidenceLaunch)
		f.check(err == nil && otherJournal.Hosted != nil && otherJournal.Hosted.Command != j.Hosted.Command &&
			otherJournal.Attempt == j.Attempt, "second home did not journal a distinct command under the same retry key")
		f.expectLifecycleWrites(before, 0, 0)
	})
}

func TestHostedCreateRetryFencesOtherWorkAndSettlesReceipt(t *testing.T) {
	// A retry must never dispatch an attach turn into somebody else's live
	// work, and replaying a committed receipt must not dispatch again.
	forHostedProviders(t, func(t *testing.T, provider string) {
		f := newHostedFixture(t, provider, "fresh")
		InstallHostedAttach()
		crashWP12At(t, "hosted_reply", func() { _, _ = f.start(t.Context(), false) })
		j := f.saved(true)
		other := f.SeedQueuedRun(j.Hosted.Thread, "other-message", false)
		f.check(f.SetRunState(other, "running"), "could not seed existing live work")
		f.receipt = ""
		f.expect(true, contract.CodeStateConflict, t3double.Counts{Launch: 2, Threads: 1, Projection: 1})
		f.check(f.Counts().Dispatch == 0 && f.Counts().Turns == 0, "create retry dispatched into unrelated work")
		f.check(f.SetRunState(other, "completed"), "could not end unrelated work")
		reply, err := f.start(t.Context(), true)
		before := f.Counts()
		f.check(err == nil && reply.Code == contract.CodeOK && before.Launch == 3 && before.Threads == 1 &&
			before.Projection == 2 && before.Turns == 1, "clean retry failed to dispatch its one attach turn")
		f.receipt = "settled"
		reply, err = f.start(t.Context(), true)
		attempt, readErr := f.local.readAttempt(f.ref)
		f.check(err == nil && reply.Code == contract.CodeOK && reply.Replayed && readErr == nil &&
			attempt.State == "settled" && f.Counts() == before, "committed replay did not settle locally without touching T3")
	})
}
