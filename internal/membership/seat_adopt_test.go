package membership

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// The fixture's hand session joins at second 0 with a 60-second lease.
var (
	adoptLive    = after(10)
	adoptAway    = after(200)
	adoptGone    = adoptAway.Add(AwayHold)
	adoptExpired = adoptGone.Add(16 * 24 * time.Hour) // retired by rule, past its resume window
)

// adoptDigest is the replacement digest. The fake credentials report it, and
// only it, as a session's current bearer.
const adoptDigest = exampleOtherHash

var adoptConfiguration = []string{"project", "role", "machine", "backend", "provider", "autostart", "workspace", "operator_profile", "role_approval"}

// adoptFixture is one hand-started, unseated worker session of a claude_code
// agent on the seat's machine, and a record of every credential replacement.
type adoptFixture struct {
	t                     *testing.T
	s                     *Service
	store                 *storage.Store
	base, subject         op.Principal
	session, conversation string
	replaced              []string
}

func adoptStore(t *testing.T) *adoptFixture {
	t.Helper()
	s, store, base := admissionStore(t, map[string]int{"worker": 1, "reviewer": 1})
	joined, err := admit(t, s, store, base, 0)
	if err != nil {
		t.Fatal(err)
	}
	f := &adoptFixture{t: t, s: s, store: store, base: base, conversation: "example-conv-0",
		session: joined.Data.(map[string]any)["session"].(core.SessionView).ID}
	f.subject = continuityPrincipal(base, f.session)
	s.deps.Credentials.(*fakeCredentials).ReplaceSessionFunc = func(_ *storage.Tx, old, hash string) (string, error) {
		f.replaced = append(f.replaced, old+">"+hash)
		return exampleID('c', 11), nil
	}
	// From here the role needs the operator's approval, and a second project exists.
	policies := s.deps.Policies.(*fakePolicies)
	role := policies.RoleFunc
	policies.RoleFunc = func(tx *storage.Tx, project, name string) (core.RoleEntry, bool, error) {
		entry, ok, err := role(tx, exampleProject, name)
		entry.NeedsApproval = true
		return entry, ok && (project == exampleProject || project == "other-project"), err
	}
	return f
}

// body is the add form for seat "desk".
func (f *adoptFixture) body(with map[string]any) map[string]any {
	body := map[string]any{"schema_version": 1, "seat": "desk", "conversation_ref": f.conversation, "session": f.session, "agent": f.base.AgentID,
		"bearer_sha256": adoptDigest, "provider_exited": false, "workspace_ref": "example-workspace",
		"project": exampleProject, "role": "worker", "machine": "example", "backend": "terminal", "provider": "claude_code",
		"autostart": false, "workspace": "/example", "operator_profile": nil, "role_approval": true}
	maps.Copy(body, with)
	return body
}

// deferred is the form a seat start sends: no seat configuration.
func (f *adoptFixture) deferred(with map[string]any) map[string]any {
	body := f.body(with)
	for _, member := range adoptConfiguration {
		delete(body, member)
	}
	return body
}

// adoptAs sends a request the registered shape accepts, as the pipeline would
// after it authenticated the operator and the session subject.
func (f *adoptFixture) adoptAs(p op.Principal, subject *op.Principal, at time.Time, body map[string]any) (contract.Result, error) {
	f.t.Helper()
	if refusal := seatShapeRefusal(f.t, f.s, "seat.adopt", body); refusal != nil {
		f.t.Fatalf("the registered seat.adopt shape refuses the request: %#v", refusal)
	}
	raw, err := json.Marshal(body)
	if err != nil {
		f.t.Fatal(err)
	}
	var result contract.Result
	err = runUpdate(f.store, at, func(tx *storage.Tx) (err error) {
		result, err = f.s.adoptSeat(&op.Call{Tx: tx, Now: at, Principal: p, Subject: subject, Body: raw})
		return err
	})
	return result, err
}

func (f *adoptFixture) adopt(at time.Time, body map[string]any) (contract.Result, error) {
	f.t.Helper()
	return f.adoptAs(seatOperator, &f.subject, at, body)
}

// accepted requires an ok reply that names the session, the outcome and the
// candidate tag, never the digest, and the mark in the view and the stored
// seat: vacant, on the conversation, bound to nothing.
func (f *adoptFixture) accepted(result contract.Result, err error, credential, reason, mark string) seatRecord {
	f.t.Helper()
	if err != nil || result.Code != contract.CodeOK {
		f.t.Fatalf("seat.adopt = %s, %v; want ok", result.Code, err)
	}
	raw := wire(f.t, result.Data)
	var data struct {
		Seat     struct{ Adoption *seatAdoptionMark }
		Adoption seatAdoption
	}
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		f.t.Fatal(err)
	}
	tag := sha256.Sum256([]byte("agent-bus seat.adopt candidate\x00" + adoptDigest))
	got, given := data.Adoption, ""
	if got.Reason != nil {
		given = *got.Reason
	}
	if got.Session != f.session || got.Credential != credential || given != reason || got.Candidate != hex.EncodeToString(tag[:]) ||
		data.Seat.Adoption == nil || *data.Seat.Adoption != (seatAdoptionMark{f.session, mark}) {
		f.t.Fatalf("adoption = %+v (reason %q), view mark %+v; want %s, reason %q, mark %s", got, given, data.Seat.Adoption, credential, reason, mark)
	}
	if strings.Contains(raw, adoptDigest) {
		f.t.Fatal("the reply carries the request's bearer_sha256")
	}
	r := readSeat(f.t, f.s, f.store, "desk")
	if r.State != "vacant" || r.BoundSession != nil || r.Reservation != nil || r.ConversationRef == nil || *r.ConversationRef != f.conversation ||
		r.PendingAdoption == nil || r.PendingAdoption.Session != f.session || r.PendingAdoption.Credential != mark {
		f.t.Fatalf("stored seat = %+v with mark %+v; want vacant on the conversation with mark %s", r, r.PendingAdoption, mark)
	}
	return r
}

// refused requires the refusal and its command, an unchanged store and no
// credential replacement.
func (f *adoptFixture) refused(at time.Time, body map[string]any, code contract.Code, command string) *contract.Refusal {
	f.t.Helper()
	before, rotations := generation(f.t, f.store), len(f.replaced)
	_, err := f.adopt(at, body)
	r := requireRefusal(f.t, err, code, false)
	if generation(f.t, f.store) != before || len(f.replaced) != rotations || r.Command != command {
		f.t.Fatalf("after %s: command %q, want %q; the store changed: %t; replacements: %d, want %d",
			code, r.Command, command, generation(f.t, f.store) != before, len(f.replaced), rotations)
	}
	return r
}

// mark records the adoption at at, with the exit proof or without it.
func (f *adoptFixture) mark(at time.Time, exited bool) seatRecord {
	f.t.Helper()
	result, err := f.adopt(at, f.body(map[string]any{"provider_exited": exited}))
	if exited {
		return f.accepted(result, err, "moved", "", "seat")
	}
	return f.accepted(result, err, "unchanged", "provider_exit_unconfirmed", "source")
}

func (f *adoptFixture) stored() (r sessionRecord) {
	f.t.Helper()
	mustView(f.t, f.store, func(tx *storage.Tx) error { r = readSession(f.t, f.s, tx, f.session); return nil })
	return r
}

// settle applies the session's due transitions at at, so a later comparison
// shows only what the adoption changed.
func (f *adoptFixture) settle(at time.Time) sessionRecord {
	f.t.Helper()
	mustUpdate(f.t, f.store, at, func(tx *storage.Tx) error {
		r := readSession(f.t, f.s, tx, f.session)
		_, err := f.s.advance(tx, &r, at)
		return err
	})
	return f.stored()
}

// recordWorkspace rewrites what the session's joined intent recorded, as a
// hand rejoin from another workspace would. "" records no reference.
func (f *adoptFixture) recordWorkspace(reference string) {
	f.t.Helper()
	mustUpdate(f.t, f.store, exampleTime, func(tx *storage.Tx) error {
		intents, err := f.s.conversationIntents(tx, f.base.AgentID, f.conversation)
		for _, intent := range intents {
			if intent.State != intentJoined {
				continue
			}
			if intent.Workspace = nil; reference != "" {
				intent.Workspace = &intentWorkspaceRecord{Reference: reference}
			}
			err = cmp.Or(err, f.s.saveIntent(tx, &intent))
		}
		return err
	})
}

func (f *adoptFixture) seatAddCommand() string {
	return "agent-bus seat add --project " + exampleProject + " --role worker --seat desk --conversation " + f.conversation + " --workspace '<workspace>'"
}

// deskBody is a seat.configure for the adopted seat's own configuration.
func deskBody(seat string, with map[string]any) map[string]any {
	body := seatBody(seat, map[string]any{"role": "worker"})
	maps.Copy(body, with)
	return body
}

// Owner of vector adopt-server (D122): each named case of the vector is a
// subtest here, with its risk beside it.
func TestSeatAdoptServer(t *testing.T) {
	// Risk (FR-006 amendment): without the operator's declaration a hand
	// provider that is only asleep is cut off from its own session.
	for name, at := range map[string]time.Time{"pending-away": adoptAway, "pending-gone": adoptGone} {
		entryCase(t, name, func(t *testing.T) {
			f := adoptStore(t)
			r := f.mark(at, false)
			// The one request also approves the workspace and the role, by the
			// operator credential and the server clock.
			if len(f.replaced) != 0 || f.stored().State != strings.TrimPrefix(name, "pending-") || r.Workspace == nil || *r.Workspace != "/example" ||
				r.RoleApproval == nil || *r.RoleApproval != (seatApproval{seatOperator.CredentialID, contract.FormatTime(at)}) ||
				r.PendingAdoption.RecordedAt != contract.FormatTime(at) {
				t.Fatalf("pending adoption: %d replacements, session %s, seat %+v", len(f.replaced), f.stored().State, r)
			}
		})
	}
	// Risk: the declaration does not move the credential, moves the operator's
	// instead of the session's, or disturbs the session it adopts.
	for name, at := range map[string]time.Time{"moved-away": adoptAway, "moved-gone": adoptGone} {
		entryCase(t, name, func(t *testing.T) {
			f := adoptStore(t)
			before := f.settle(at)
			f.mark(at, true)
			if after := f.stored(); !reflect.DeepEqual(before, after) || !slices.Equal(f.replaced, []string{f.subject.CredentialID + ">" + adoptDigest}) {
				t.Fatalf("moved: session %+v, was %+v; %d replacements, want the subject's credential replaced once by the digest", after, before, len(f.replaced))
			}
		})
	}
	// Risk (US2): recording an adoption disturbs a live provider, or the mark
	// acts as a binding. The view shows the hand session's own state.
	entryCase(t, "live-recorded", func(t *testing.T) {
		f := adoptStore(t)
		before := f.stored()
		result, err := f.adopt(adoptLive, f.body(nil))
		f.accepted(result, err, "unchanged", "session_live", "source")
		view := seatStatusView(t, f.s, f.store, "desk", adoptLive)
		if !reflect.DeepEqual(before, f.stored()) || len(f.replaced) != 0 || view["session_state"] != "idle" || view["bound_session"] != nil ||
			!reflect.DeepEqual(view["adoption"], map[string]any{"session": f.session, "credential": "source"}) {
			t.Fatalf("live adoption: %d replacements, session %+v, view %v", len(f.replaced), f.stored(), view)
		}
	})
	// Risk (security): the declaration bypasses a live lease and revokes the
	// credential of a running provider.
	entryCase(t, "live-flag-refused", func(t *testing.T) {
		f := adoptStore(t)
		f.refused(adoptLive, f.body(map[string]any{"provider_exited": true}), contract.CodeSessionLive, "")
	})
	// Risk (FR-002): a session is adopted into another project or role.
	entryCase(t, "wrong-role", func(t *testing.T) {
		f := adoptStore(t)
		for member, value := range map[string]any{"project": "other-project", "role": "reviewer"} {
			f.refused(adoptAway, f.body(map[string]any{member: value}), contract.CodeStateConflict, "")
		}
	})
	// Risk (FR-002): two seats come to own one session.
	entryCase(t, "already-seated", func(t *testing.T) {
		f := adoptStore(t)
		f.mark(adoptAway, false)
		f.refused(adoptAway, f.body(map[string]any{"seat": "second"}), contract.CodeStateConflict, "agent-bus seat status --seat desk")
		bound := adoptStore(t)
		mustUpdate(t, bound.store, exampleTime, func(tx *storage.Tx) error {
			r := readSession(t, bound.s, tx, bound.session)
			r.Seat = new("first")
			return bound.s.saveSession(tx, &r)
		})
		bound.refused(adoptLive, bound.body(nil), contract.CodeStateConflict, "agent-bus seat status --seat first")
	})
	// Risk (C-005): a terminal seat takes a conversation an attended seat adopted.
	entryCase(t, "attended-taken", func(t *testing.T) {
		f := adoptStore(t)
		configureSeatOK(t, f.s, f.store, deskBody("attended", map[string]any{"backend": "attended", "conversation_ref": f.conversation}), contract.CodeOK)
		f.refused(adoptLive, f.body(nil), contract.CodeStateConflict, "agent-bus seat status --seat attended")
	})
	// Risk (FR-002): a session is adopted under a conversation it does not hold.
	entryCase(t, "unknown-conversation", func(t *testing.T) {
		f := adoptStore(t)
		f.refused(adoptAway, f.body(map[string]any{"conversation_ref": "example-conv-unknown"}), contract.CodeNotFound, "agent-bus session status --project "+exampleProject)
	})
	// Risk (FR-003): the seat would start the conversation in another workspace.
	entryCase(t, "workspace-mismatch", func(t *testing.T) {
		f := adoptStore(t)
		r := f.refused(adoptAway, f.body(map[string]any{"workspace_ref": "other-workspace", "provider_exited": true}), contract.CodeWorkspaceMismatch, f.seatAddCommand())
		if !reflect.DeepEqual(r.Data, map[string]string{"workspace_ref": "example-workspace"}) {
			t.Fatalf("workspace_mismatch data = %#v", r.Data)
		}
	})
	// Risk (KL-5): a hand join that recorded no reference cannot be adopted,
	// or is adopted without saying its workspace was not checked.
	entryCase(t, "workspace-unverified", func(t *testing.T) {
		f := adoptStore(t)
		f.recordWorkspace("")
		result, err := f.adopt(adoptAway, f.body(nil))
		f.accepted(result, err, "unchanged", "provider_exit_unconfirmed", "source")
		if len(result.Warnings) != 1 || result.Warnings[0].Code != contract.WarnWorkspaceUnverified {
			t.Fatalf("warnings = %+v", result.Warnings)
		}
	})
	// Risk (security, round-2 item 3): a committing refusal persists a
	// half-built seat. Only the session's due transitions commit.
	entryCase(t, "refused-writes-nothing", func(t *testing.T) {
		f := adoptStore(t)
		_, err := f.adopt(adoptExpired, f.body(map[string]any{"provider_exited": true}))
		r := requireRefusal(t, err, contract.CodeNotMember, true)
		if !reflect.DeepEqual(r.Data, map[string]any{"reason": "session_retired"}) || r.Command != "agent-bus seat add --project "+exampleProject+" --role worker --seat desk" ||
			storedSeat(t, f.s, f.store, "desk") != nil || len(f.replaced) != 0 || f.stored().State != "retired" {
			t.Fatalf("refusal data %#v, command %q, stored seat %v, session %s", r.Data, r.Command, storedSeat(t, f.s, f.store, "desk"), f.stored().State)
		}
	})
	// Risk (security): a receipt replays a secret, or answers another session.
	entryCase(t, "replay-secret-free", func(t *testing.T) {
		f := adoptStore(t)
		result, err := f.adopt(adoptAway, f.body(map[string]any{"provider_exited": true}))
		f.accepted(result, err, "moved", "", "seat")
		receipt, err := contract.Canonical(result.Data)
		if err != nil || strings.Contains(string(receipt), adoptDigest) {
			t.Fatalf("the receipt carries the request's bearer_sha256, or did not encode: %v", err)
		}
		saved := contract.Result{Code: result.Code, Data: json.RawMessage(receipt)}
		if replayed, err := f.s.replayAdoption(&op.Call{Subject: &f.subject}, saved); err != nil || !reflect.DeepEqual(replayed, saved) {
			t.Fatalf("the session's own replay: %v", err)
		}
		other := continuityPrincipal(f.base, exampleID('s', 99))
		for _, subject := range []*op.Principal{nil, &other} {
			_, err := f.s.replayAdoption(&op.Call{Subject: subject}, saved)
			requireRefusal(t, err, contract.CodeUnauthenticated, false)
		}
	})
	// Risk (finding 4): a repeat downgrades the mark or rotates the credential
	// again, so the seat profile's bearer stops working.
	entryCase(t, "seat-not-downgraded", func(t *testing.T) {
		f := adoptStore(t)
		marked, before := f.mark(adoptAway, true), generation(t, f.store)
		again, err := f.adopt(adoptAway.Add(time.Second), f.body(nil))
		if r := f.accepted(again, err, "moved", "", "seat"); !reflect.DeepEqual(r, marked) || generation(t, f.store) != before || len(f.replaced) != 1 {
			t.Fatalf("the repeat wrote: seat %+v, was %+v; %d replacements", r, marked, len(f.replaced))
		}
	})
	// Risk (security, finding 4): another candidate rotates a moved credential.
	entryCase(t, "other-candidate-refused", func(t *testing.T) {
		f := adoptStore(t)
		f.mark(adoptAway, true)
		f.refused(adoptAway.Add(time.Second), f.body(map[string]any{"bearer_sha256": hashOf(99), "provider_exited": true}), contract.CodeStateConflict, "agent-bus seat status --seat desk")
	})
	// Risk (finding 4): seat.configure replaces what a pending adoption names.
	entryCase(t, "configure-pinned", func(t *testing.T) {
		f := adoptStore(t)
		f.mark(adoptAway, false)
		for member, value := range map[string]any{"conversation_ref": "example-conv-other", "project": "other-project", "role": "reviewer"} {
			refuseMembership(t, f.store, seatOperator, f.s.configureSeat, deskBody("desk", map[string]any{member: value}), contract.CodeStateConflict, "agent-bus seat status --seat desk", false)
		}
	})
	// Risk: a seat that never took the credential cannot be removed, or its
	// removal disturbs the hand provider.
	entryCase(t, "removal-source", func(t *testing.T) {
		f := adoptStore(t)
		f.mark(adoptAway, false)
		before := f.stored()
		configureSeatOK(t, f.s, f.store, deskBody("desk", map[string]any{"remove": true}), contract.CodeOK)
		if r := readSeat(t, f.s, f.store, "desk"); r.State != "retired" || r.PendingAdoption != nil || !reflect.DeepEqual(before, f.stored()) || len(f.replaced) != 0 {
			t.Fatalf("removed seat = %+v, session %+v", r, f.stored())
		}
	})
	// Risk (security, KL-1): removal strands the session's only usable credential.
	entryCase(t, "removal-seat-refused", func(t *testing.T) {
		f := adoptStore(t)
		f.mark(adoptAway, true)
		refuseMembership(t, f.store, seatOperator, f.s.configureSeat, deskBody("desk", map[string]any{"remove": true}), contract.CodeStateConflict, "agent-bus start --seat desk", false)
	})
	// Risk (round-2 item 4): the deferred form moves a credential for a seat
	// with no recorded adoption.
	entryCase(t, "deferred-needs-source", func(t *testing.T) {
		f := adoptStore(t)
		f.refused(adoptAway, f.deferred(map[string]any{"provider_exited": true}), contract.CodeStateConflict, "")
		configureSeatOK(t, f.s, f.store, deskBody("desk", map[string]any{"workspace": "/example"}), contract.CodeOK)
		f.refused(adoptAway, f.deferred(map[string]any{"provider_exited": true}), contract.CodeStateConflict, "agent-bus start --seat desk")
	})
	// Risk (round-2 item 4): the deferred form moves the credential into a
	// workspace the session has since left. Compared again, it moves.
	entryCase(t, "deferred-workspace-recheck", func(t *testing.T) {
		f := adoptStore(t)
		f.mark(adoptAway, false)
		f.recordWorkspace("moved-workspace")
		r := f.refused(adoptAway, f.deferred(map[string]any{"provider_exited": true}), contract.CodeWorkspaceMismatch, f.seatAddCommand())
		if !reflect.DeepEqual(r.Data, map[string]string{"workspace_ref": "moved-workspace"}) {
			t.Fatalf("workspace_mismatch data = %#v", r.Data)
		}
		result, err := f.adopt(adoptAway, f.deferred(map[string]any{"provider_exited": true, "workspace_ref": "moved-workspace"}))
		f.accepted(result, err, "moved", "", "seat")
	})
	// Risk (FR-009): a resumed seat add overwrites the conversation a second
	// operator profile recorded since its checkpoint.
	entryCase(t, "if-conversation", func(t *testing.T) {
		f := adoptStore(t)
		configureSeatOK(t, f.s, f.store, deskBody("plain", map[string]any{"conversation_ref": "example-conv-d"}), contract.CodeOK)
		r := refuseMembership(t, f.store, seatOperator, f.s.configureSeat, deskBody("plain", map[string]any{"if_conversation": "example-conv-c", "autostart": true}),
			contract.CodeStateConflict, "agent-bus seat status --seat plain", false)
		if !reflect.DeepEqual(r.Data, map[string]any{"reason": "conversation_changed"}) {
			t.Fatalf("if_conversation refusal data = %#v", r.Data)
		}
		configureSeatOK(t, f.s, f.store, deskBody("plain", map[string]any{"if_conversation": "example-conv-d", "autostart": true}), contract.CodeOK)
		// A seat that records no conversation passes.
		configureSeatOK(t, f.s, f.store, deskBody("empty", nil), contract.CodeOK)
		configureSeatOK(t, f.s, f.store, deskBody("empty", map[string]any{"if_conversation": "example-conv-c", "conversation_ref": "example-conv-c"}), contract.CodeOK)
		both := deskBody("plain", map[string]any{"if_conversation": "example-conv-d", "expected_conversation": "example-conv-d"})
		if refusal := seatShapeRefusal(t, f.s, "seat.configure", both); refusal == nil || refusal.Code != contract.CodeRequestInvalid {
			t.Fatalf("both fences together = %+v, want request_invalid", refusal)
		}
	})
	// Risk (FR-004): the mark's hold blocks the hand provider's own rejoin
	// while its credential is still the usable one.
	entryCase(t, "source-continuity-rejoin", func(t *testing.T) {
		f := adoptStore(t)
		f.mark(adoptAway, false)
		rejoined, err := callMembership(t, f.store, f.subject, adoptAway.Add(time.Second), f.s.join,
			map[string]any{"schema_version": 1, "conversation_ref": f.conversation, "bearer_sha256": hashOf(77)})
		if r := readSeat(t, f.s, f.store, "desk"); err != nil || rejoined.Data.(joinData).Session.ID != f.session || !f.stored().live() || len(f.replaced) != 1 ||
			r.PendingAdoption == nil || r.PendingAdoption.Credential != "source" {
			t.Fatalf("the hand provider's rejoin: %v; session %+v, %d replacements, mark %+v", err, f.stored(), len(f.replaced), r.PendingAdoption)
		}
		// Once that provider has exited and its lease has lapsed, the credential moves.
		f.mark(adoptAway.Add(time.Hour), true)
		if len(f.replaced) != 2 || f.replaced[1] != f.subject.CredentialID+">"+adoptDigest {
			t.Fatalf("%d replacements after the move", len(f.replaced))
		}
	})
	// Risk (FR-002, security): a caller that is not the operator, or that has
	// not proven the session's bearer, adopts a session.
	entryCase(t, "not-operator", func(t *testing.T) {
		f := adoptStore(t)
		before, flagged := generation(t, f.store), f.body(map[string]any{"provider_exited": true})
		_, err := f.adoptAs(f.base, &f.subject, adoptAway, flagged)
		requireRefusal(t, err, contract.CodeForbidden, false)
		other := continuityPrincipal(f.base, exampleID('s', 99))
		for _, subject := range []*op.Principal{nil, &other} {
			_, err := f.adoptAs(seatOperator, subject, adoptAway, flagged)
			requireRefusal(t, err, contract.CodeUnauthenticated, false)
		}
		ops := f.s.seatOps()
		adopt := ops[slices.IndexFunc(ops, func(o op.Op) bool { return o.Name == "seat.adopt" })]
		if generation(t, f.store) != before || len(f.replaced) != 0 || adopt.Bearers != op.Operator || !adopt.SessionSubject || adopt.Replay == nil ||
			adopt.Policy(nil, seatOperator) != (op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewNever}) {
			t.Fatalf("seat.adopt admits %v (subject %t), or a refused request wrote", adopt.Bearers, adopt.SessionSubject)
		}
	})
	// Risk: a request that is neither form is read as one of them.
	entryCase(t, "request-forms", func(t *testing.T) {
		f := adoptStore(t)
		partial, mixed := f.body(nil), f.deferred(nil)
		delete(partial, "autostart")
		mixed["project"] = exampleProject
		for name, body := range map[string]map[string]any{"a deferred form with a project": mixed,
			"an add form without autostart": partial, "an add form that withholds the approval": f.body(map[string]any{"role_approval": false})} {
			if refusal := seatShapeRefusal(t, f.s, "seat.adopt", body); refusal == nil || refusal.Code != contract.CodeRequestInvalid {
				t.Errorf("%s = %+v, want request_invalid", name, refusal)
			}
		}
	})
}
