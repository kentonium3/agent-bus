package membership

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestLoadAcknowledgementPartialDecode(t *testing.T) {
	s, store := sessionStore(t)
	id := exampleID('s', 1)
	seedPartialRecord(t, s, store, "acknowledgements", []any{id, projectScope}, `{"scope":"project","digest":false}`)
	mustView(t, store, func(tx *storage.Tx) error {
		// Catch decode errors that discard the partial acknowledgement, clear found, or hide the bad field.
		record, found, err := s.loadAcknowledgement(tx, id, projectScope)
		if record.Scope != projectScope || record.Digest != "" || !found {
			t.Fatalf("loadAcknowledgement = %+v, %t, %v; want a found partial acknowledgement", record, found, err)
		}
		requireDecodeTypeError(t, err, "digest")
		return nil
	})
}

func digestsByRole(digests map[string]string) func(string, string) (string, error) {
	return func(_ string, role string) (string, error) { return digests[role], nil }
}

func TestMarkStaleAndAcknowledge(t *testing.T) {
	s, store, base := joinStore(t)
	lead := seedSession(t, s, store, 1, "idle", "lead", exampleTime.Add(time.Minute))
	worker := seedSession(t, s, store, 2, "idle", "worker", exampleTime.Add(time.Minute))
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		session, _, err := s.loadSession(tx, worker)
		if err != nil {
			return err
		}
		session.Agent = base.AgentID
		if err := s.saveSession(tx, &session); err != nil {
			return err
		}
		for _, id := range []string{lead, worker} {
			if _, err := s.putAcknowledgement(tx, id, projectScope, exampleOtherHash, exampleTime); err != nil {
				return err
			}
		}
		changed, err := s.MarkStale(tx, exampleProject, projectScope, digestsByRole(map[string]string{"lead": exampleOtherHash, "worker": exampleJoinHash}), exampleTime)
		if err != nil {
			return err
		}
		if !reflect.DeepEqual(changed, []string{worker}) {
			t.Fatalf("first republication affected %v, want only %s", changed, worker)
		}
		return nil
	})
	mustUpdate(t, store, exampleTime.Add(time.Second), func(tx *storage.Tx) error {
		before, _, err := s.loadAcknowledgement(tx, worker, projectScope)
		if err != nil {
			return err
		}
		changed, err := s.MarkStale(tx, exampleProject, projectScope, digestsByRole(map[string]string{"worker": exampleJoinHash}), exampleTime.Add(time.Second))
		if err != nil {
			return err
		}
		after, _, err := s.loadAcknowledgement(tx, worker, projectScope)
		if err == nil && (len(changed) != 0 || !reflect.DeepEqual(after, before)) {
			t.Fatalf("second republication affected %v and wrote acknowledgement %v", changed, !reflect.DeepEqual(after, before))
		}
		return err
	})
	p := op.Principal{Kind: op.Session, SessionID: worker}
	body := map[string]any{"schema_version": 1, "digest": exampleOtherHash}
	refuseMembership(t, store, p, s.acknowledge, body, contract.CodeStateConflict, "agent-bus governance inspect --conversation example-conversation", false)
	body["digest"] = exampleJoinHash
	body["intent"] = exampleID('j', 1)
	refuseMembership(t, store, p, s.acknowledge, body, contract.CodeForbidden, "", false)
	delete(body, "intent")
	res, err := callMembership(t, store, p, exampleTime, s.acknowledge, body)
	if err != nil || len(res.Warnings) != 0 {
		t.Fatalf("re-ack = %#v, %v", res, err)
	}
	mustView(t, store, func(tx *storage.Tx) error {
		for id, digest := range map[string]string{lead: exampleOtherHash, worker: exampleJoinHash} {
			state, got, ok, err := s.Standing(tx, id, projectScope)
			if err != nil {
				return err
			}
			if !ok || state != "current" || got != digest {
				t.Fatalf("standing = %s %s %t", state, got, ok)
			}
		}
		state, digest, ok, err := s.Standing(tx, worker, programScope("project"))
		if err == nil && (state != "none" || digest != "" || ok) {
			t.Fatalf("missing standing = %s %s %t", state, digest, ok)
		}
		return err
	})
}

func TestMarkStaleNotifiesSessionJoinedInRestartFloorTransaction(t *testing.T) {
	s, store, base := joinStore(t)
	intent, _ := mustJoin(t, s, store, base, 1, joinRequest("worker"))
	enableMint(s)
	var session string
	mustUpdate(t, store, exampleTime.Add(2*time.Second), func(tx *storage.Tx) error {
		if err := s.RestartFloor(tx, tx.Now()); err != nil {
			return err
		}
		session = finishNoticeJoin(t, s, tx, base, intent.Intent.ID)
		if s.liveByProject != nil {
			t.Fatal("restart floor installed the live-session index before commit")
		}
		return nil
	})

	at := exampleTime.Add(3 * time.Second)
	mustUpdate(t, store, at, func(tx *storage.Tx) error {
		var evaluated []string
		recipients, err := s.MarkStale(tx, exampleProject, projectScope, func(id, role string) (string, error) {
			evaluated = append(evaluated, id)
			if role != "worker" {
				t.Errorf("evaluated role %q, want worker", role)
			}
			return exampleOtherHash, nil
		}, at)
		if err != nil {
			return err
		}
		want := []string{session}
		if !reflect.DeepEqual(evaluated, want) || !reflect.DeepEqual(recipients, want) {
			t.Fatalf("republication evaluated %v and notified %v, want %v for both", evaluated, recipients, want)
		}
		return nil
	})
}

func TestMarkStaleSeesJoinInPublicationTransaction(t *testing.T) {
	for _, name := range []string{"commit", "rollback"} {
		t.Run(name, func(t *testing.T) {
			s, store, base := joinStore(t)
			intent, _ := mustJoin(t, s, store, base, 1, joinRequest("worker"))
			enableMint(s)
			mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
				return s.RestartFloor(tx, tx.Now())
			})
			var session string
			rollback := errors.New("example rollback")
			err := runUpdate(store, exampleTime.Add(2*time.Second), func(tx *storage.Tx) error {
				session = finishNoticeJoin(t, s, tx, base, intent.Intent.ID)
				ids, err := s.MarkStale(tx, exampleProject, projectScope, digestsByRole(map[string]string{"worker": exampleOtherHash}), tx.Now())
				if err != nil {
					return err
				}
				if !reflect.DeepEqual(ids, []string{session}) {
					t.Fatalf("publication notified %v, want [%s]", ids, session)
				}
				if len(s.liveByProject) != 0 {
					t.Fatal("publication changed the committed index before commit")
				}
				if name == "rollback" {
					return rollback
				}
				return nil
			})
			if name == "rollback" {
				if !errors.Is(err, rollback) || len(s.liveByProject) != 0 {
					t.Fatalf("rollback left index %v with error %v", s.liveByProject, err)
				}
				mustView(t, store, func(tx *storage.Tx) error {
					_, _, found, err := s.Standing(tx, session, projectScope)
					if found {
						t.Fatalf("rollback left standing for %s", session)
					}
					_, found, sessionErr := s.State(tx, session)
					if found {
						t.Fatalf("rollback left session %s", session)
					}
					return errors.Join(err, sessionErr)
				})
				return
			}
			if _, indexed := s.liveByProject[exampleProject][session]; err != nil || !indexed {
				t.Fatalf("commit indexed session = %v, error = %v", indexed, err)
			}
		})
	}
}

func finishNoticeJoin(t *testing.T, s *Service, tx *storage.Tx, base op.Principal, intent string) string {
	t.Helper()
	body, err := json.Marshal(ackRequest(intent))
	if err != nil {
		t.Fatal(err)
	}
	result, err := s.acknowledge(&op.Call{Tx: tx, Now: tx.Now(), Principal: base, Body: body})
	if err != nil || result.Code != contract.CodeOK {
		t.Fatalf("acknowledge = %#v, %v", result, err)
	}
	return result.Data.(map[string]any)["session"].(core.SessionView).ID
}

func TestMarkStaleTracksNotifiedDigest(t *testing.T) {
	s, store, _ := joinStore(t)
	worker := seedSession(t, s, store, 1, "idle", "worker", exampleTime.Add(time.Minute))
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		_, err := s.putAcknowledgement(tx, worker, projectScope, exampleOtherHash, exampleTime)
		return err
	})
	const thirdDigest = "0000000000000000000000000000000000000000000000000000000000000017"
	for i, step := range []struct {
		effective, state, notified string
		notice, write              bool
	}{
		{exampleOtherHash, "current", "", false, false},
		{exampleJoinHash, "stale", exampleJoinHash, true, true},
		{thirdDigest, "stale", thirdDigest, true, true},
		{exampleOtherHash, "current", thirdDigest, false, true},
		{thirdDigest, "stale", thirdDigest, false, true},
		{thirdDigest, "stale", thirdDigest, false, false},
	} {
		at := exampleTime.Add(time.Duration(i+1) * time.Second)
		mustUpdate(t, store, at, func(tx *storage.Tx) error {
			before, _, err := s.loadAcknowledgement(tx, worker, projectScope)
			if err != nil {
				return err
			}
			ids, err := s.MarkStale(tx, exampleProject, projectScope, func(_, _ string) (string, error) {
				return step.effective, nil
			}, at)
			if err != nil {
				return err
			}
			if step.notice && !reflect.DeepEqual(ids, []string{worker}) || !step.notice && len(ids) != 0 {
				t.Fatalf("step %d: notice recipients = %v, want notice %t", i, ids, step.notice)
			}
			ack, _, err := s.loadAcknowledgement(tx, worker, projectScope)
			if err != nil {
				return err
			}
			if wrote := ack.Revision != before.Revision; wrote != step.write {
				t.Fatalf("step %d: wrote = %t, want %t", i, wrote, step.write)
			}
			if ack.State != step.state || ack.Digest != exampleOtherHash || ack.NotifiedDigest != step.notified || ack.AcknowledgedAt != contract.FormatTime(exampleTime) {
				t.Fatalf("step %d: acknowledgement = %+v", i, ack)
			}
			return nil
		})
	}
	at := exampleTime.Add(10 * time.Second)
	mustUpdate(t, store, at, func(tx *storage.Tx) error {
		if _, err := s.putAcknowledgement(tx, worker, projectScope, exampleOtherHash, at); err != nil {
			return err
		}
		ids, err := s.MarkStale(tx, exampleProject, projectScope, digestsByRole(map[string]string{"worker": thirdDigest}), at)
		if err == nil && !reflect.DeepEqual(ids, []string{worker}) {
			t.Fatalf("after acknowledging A again, publication of C notified %v", ids)
		}
		return err
	})
}

func TestMintRechecksPresentedDigest(t *testing.T) {
	s, store, p := joinStore(t)
	policies := s.deps.Policies.(*fakePolicies)
	original := policies.CurrentFunc
	intent, _ := mustJoin(t, s, store, p, 1, joinRequest("lead"))
	approval := enableApproval(t, s, store, intent.Intent.ID)
	policies.CurrentFunc = func(tx *storage.Tx, project string) (core.PolicyView, bool, error) {
		policy, ok, err := original(tx, project)
		policy.RoleDigests["lead"] = exampleOtherHash
		return policy, ok, err
	}
	refuseMembership(t, store, p, s.acknowledge, ackRequest(intent.Intent.ID), contract.CodeChoiceRequired, "", true)
	mustView(t, store, func(tx *storage.Tx) error {
		r := readIntent(t, s, tx, intent.Intent.ID)
		if r.State != intentAck || r.Session != nil || r.Approval == nil || *r.Approval != approval.ID || approval.State != "approved" || *r.PresentedDigest != exampleOtherHash || r.Workspace.MappingID == nil {
			t.Fatalf("refreshed intent = %#v", r)
		}
		return nil
	})
	got, _ := mustJoin(t, s, store, p, 11, joinRequest("lead"))
	if got.Policy.(map[string]any)["digest"].(*string) == nil || *got.Policy.(map[string]any)["digest"].(*string) != exampleOtherHash {
		t.Fatalf("replacement policy = %#v", got.Policy)
	}
	enableMint(s)
	s.SetLeadHook(&fakeLeadHook{LeadArrivedFunc: func(*storage.Tx, string, string, time.Time) error { return nil }})
	body := ackRequest(intent.Intent.ID)
	body["digest"] = exampleOtherHash
	if _, err := callMembership(t, store, p, exampleTime.Add(12*time.Second), s.acknowledge, body); err != nil {
		t.Fatal(err)
	}
	if approval.State != "consumed" {
		t.Fatalf("approval = %#v", approval)
	}
}

func TestProgramStatusStanding(t *testing.T) {
	s, store, _ := joinStore(t)
	lease := exampleTime.Add(time.Minute)
	worker := seedSession(t, s, store, 2, "idle", "worker", lease)
	lead := seedSession(t, s, store, 1, "idle", "lead", exampleTime.Add(time.Minute))
	seedSession(t, s, store, 3, "retired", "worker", exampleTime)
	outsider := seedSession(t, s, store, 4, "idle", "worker", exampleTime.Add(time.Minute))
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, outsider)
		r.Project = "other-project"
		if err := s.saveSession(tx, &r); err != nil {
			return err
		}
		_, err := s.putAcknowledgement(tx, worker, projectScope, exampleJoinHash, exampleTime)
		return err
	})
	program := ProgramView{ID: "project", Projects: []string{exampleProject}, Directives: []string{"Example instructions."}, Digest: exampleOtherHash, Revision: 1}
	programs := fakePrograms{program.ID: program}
	s.SetPrograms(programs)
	var status func(*op.Call) (contract.Result, error)
	for _, d := range s.Ops() {
		if d.Name == "program.status" {
			if d.Bearers != op.Session|op.Operator || d.Method != "GET" || d.Shape != programStatusShape || d.Policy(nil, op.Principal{Kind: op.Session}).Renew != op.RenewOnSuccess {
				t.Fatalf("program.status descriptor = %#v", d)
			}
			status = d.Handle
		}
	}
	if status == nil {
		t.Fatal("program.status missing")
	}
	check := func(want, digest string) {
		t.Helper()
		mustView(t, store, func(tx *storage.Tx) error {
			result, err := status(&op.Call{Tx: tx, Now: exampleTime, Principal: op.Principal{Kind: op.Operator}, Query: map[string]string{"program": program.ID}})
			if err != nil {
				return err
			}
			var data struct {
				Program  ProgramView
				Sessions []struct{ Session, Standing string }
			}
			raw, err := json.Marshal(result.Data)
			if err != nil {
				return err
			}
			if err := json.Unmarshal(raw, &data); err != nil {
				return err
			}
			if data.Program.Digest != digest || len(data.Sessions) != 2 || data.Sessions[0].Session != lead ||
				data.Sessions[0].Standing != "none" || data.Sessions[1].Session != worker || data.Sessions[1].Standing != want {
				t.Fatalf("program status = %s", raw)
			}
			state, _, _, err := s.Standing(tx, worker, projectScope)
			if state != "current" {
				t.Fatalf("project standing = %q", state)
			}
			return err
		})
	}
	check("none", exampleOtherHash)
	p := op.Principal{Kind: op.Session, SessionID: worker}
	body := map[string]any{"schema_version": 1, "scope": programScope(program.ID), "digest": exampleOtherHash}
	if _, err := callMembership(t, store, p, exampleTime, s.acknowledge, body); err != nil {
		t.Fatal(err)
	}
	check("current", exampleOtherHash)
	mustUpdate(t, store, lease, func(tx *storage.Tx) error {
		return lapseToGone(tx, s, worker, lease)
	})
	program.Directives = []string{"Updated example instructions."}
	program.Digest, program.Revision = exampleJoinHash, 2
	programs[program.ID] = program
	check("stale", exampleJoinHash)
	mustView(t, store, func(tx *storage.Tx) error {
		call := &op.Call{Tx: tx, Now: exampleTime, Principal: op.Principal{Kind: op.Session, SessionID: outsider}, Query: map[string]string{"program": program.ID}}
		_, err := status(call)
		requireRefusal(t, err, contract.CodeNotMember, false)
		call.Query["program"] = "unknown-program"
		_, err = status(call)
		requireRefusal(t, err, contract.CodeNotFound, false)
		return nil
	})
}

// Risk: an away session is treated as present (D109). It gets no program
// fan-out and no policy-change notice; a live peer gets both.
func TestAwaySessionGetsNoFanOutOrNotice(t *testing.T) {
	s, store, _ := joinStore(t)
	live := seedSession(t, s, store, 1, "idle", "worker", exampleTime.Add(time.Minute))
	away := seedSession(t, s, store, 2, "away", "worker", exampleTime.Add(-time.Minute))
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		for _, id := range []string{live, away} {
			for _, scope := range []string{projectScope, programScope("project")} {
				if _, err := s.putAcknowledgement(tx, id, scope, exampleOtherHash, exampleTime); err != nil {
					return err
				}
			}
		}
		holders, err := s.ProgramHolders(tx, "project")
		if err != nil {
			return err
		}
		notified, err := s.MarkStale(tx, exampleProject, projectScope, digestsByRole(map[string]string{"worker": exampleJoinHash}), exampleTime)
		if err == nil && (len(holders) != 1 || holders[0].Session != live || !reflect.DeepEqual(notified, []string{live})) {
			t.Fatalf("program holders = %+v, notice recipients = %v, want only the live session %s", holders, notified, live)
		}
		return err
	})
}

// Risk (FR-020): a joined session acknowledges a digest that is no longer the
// current one, in either order of the change and its read, and the refusal
// names no command, so the session can't find what is current. The command
// reads the instructions and never carries a digest: an agent must not be
// handed a digest for instructions it has not read.
func TestStaleDigestFromASessionNamesTheInstructionsRead(t *testing.T) {
	s, store, base := joinStore(t)
	worker := seedSession(t, s, store, 2, "idle", "worker", exampleTime.Add(time.Minute))
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		session, _, err := s.loadSession(tx, worker)
		if err != nil {
			return err
		}
		session.Agent = base.AgentID
		return s.saveSession(tx, &session)
	})
	p := op.Principal{Kind: op.Session, SessionID: worker}
	body := map[string]any{"schema_version": 1, "digest": exampleOtherHash}
	const inspect = "agent-bus governance inspect --conversation example-conversation"
	refuseMembership(t, store, p, s.acknowledge, body, contract.CodeStateConflict, inspect, false)
	changeJoinDigest(s)
	body["digest"] = exampleJoinHash
	refuseMembership(t, store, p, s.acknowledge, body, contract.CodeStateConflict, inspect, false)
}
