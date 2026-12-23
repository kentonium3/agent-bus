package membership

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func seedRenewalSession(t *testing.T, s *Service, store *storage.Store, id string, deadline time.Time, change storage.Change) {
	t.Helper()
	r := sessionRecord{RecordMeta: storage.RecordMeta{ID: id}, Agent: exampleID('a', 1), ConversationRef: "example-conversation",
		Project: exampleProject, Role: "worker", State: "idle", Presence: "idle", Restriction: "none",
		LeaseDeadline: contract.FormatTime(deadline), Incarnation: 1}
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		tx.Change(change)
		if err := s.saveSession(tx, &r); err != nil {
			return err
		}
		return s.replaceLeaseDeadline(tx, id, nil, deadline)
	})
}

func checkRenewedLease(t *testing.T, s *Service, tx *storage.Tx, r sessionRecord, at time.Time, due ...core.Due) error {
	t.Helper()
	next := at.Add(90 * time.Second).Truncate(time.Millisecond)
	if r.LeaseDeadline != contract.FormatTime(next) || r.Revision != 2 ||
		r.Generation != tx.Generation() || r.UpdatedAt != contract.FormatTime(at) {
		t.Fatalf("renewed lease = %s, metadata = %+v", r.LeaseDeadline, r.RecordMeta)
	}
	idle, err := s.IdleSince(tx, r.ID)
	if err != nil || idle == nil || !idle.Equal(exampleTime) {
		t.Fatalf("idle since = %v, %v, want %v", idle, err, exampleTime)
	}
	due = append(due, core.Due{Deadline: next, Rule: core.RuleSessionLease, Subject: r.ID, Owner: "membership"})
	return checkDue(s, tx, next, due...)
}

func TestRenewReadKeepsLastChange(t *testing.T) {
	s, store := sessionStore(t)
	id := exampleID('s', 1)
	old := exampleTime.Add(time.Minute)
	joined := storage.Change{By: "command", Name: "session.join", Actor: &id}
	seedRenewalSession(t, s, store, id, old, joined)
	other := seedSession(t, s, store, 2, "idle", "lead", old)
	before := generation(t, store)
	at := exampleTime.Add(2*time.Second + 990*time.Microsecond)
	change := storage.Change{By: "command", Name: "session.status", Actor: &id}
	mustUpdate(t, store, at, func(tx *storage.Tx) error {
		tx.Change(change)
		view, err := s.RenewRead(tx, id, at)
		if err != nil {
			return err
		}
		if want := contract.FormatTime(at.Add(90 * time.Second).Truncate(time.Millisecond)); view.LeaseDeadline != want {
			t.Fatalf("renewed view deadline = %s, want %s", view.LeaseDeadline, want)
		}
		r := readSession(t, s, tx, other)
		r.State, r.Presence = "working", "working"
		return s.saveSession(tx, &r)
	})
	mustView(t, store, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, id)
		if !reflect.DeepEqual(r.LastChange, joined) {
			t.Fatalf("renewed session last_change = %+v, want %+v", r.LastChange, joined)
		}
		updated := readSession(t, s, tx, other)
		if !reflect.DeepEqual(updated.LastChange, change) || updated.State != "working" {
			t.Fatalf("other session state = %q, last_change = %+v", updated.State, updated.LastChange)
		}
		if tx.Generation() != before+1 {
			t.Fatalf("generation = %d, want %d", tx.Generation(), before+1)
		}
		return checkRenewedLease(t, s, tx, r, at, core.Due{Deadline: old, Rule: core.RuleSessionLease, Subject: other, Owner: "membership"})
	})
}

func TestRenewKeepsWriteChange(t *testing.T) {
	s, store := sessionStore(t)
	id := exampleID('s', 1)
	seedRenewalSession(t, s, store, id, exampleTime.Add(time.Minute),
		storage.Change{By: "command", Name: "session.join", Actor: &id})
	at := exampleTime.Add(2*time.Second + 990*time.Microsecond)
	change := storage.Change{By: "command", Name: "message.ack", Actor: &id}
	mustUpdate(t, store, at, func(tx *storage.Tx) error {
		tx.Change(change)
		_, err := s.Renew(tx, id, at)
		return err
	})
	mustView(t, store, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, id)
		if !reflect.DeepEqual(r.LastChange, change) {
			t.Fatalf("write renewal last_change = %+v, want %+v", r.LastChange, change)
		}
		return checkRenewedLease(t, s, tx, r, at)
	})
}

func TestRenewReadRefusesUnknownSessionWithoutWriting(t *testing.T) {
	s, store := sessionStore(t)
	id := exampleID('s', 1)
	before := generation(t, store)
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		_, err := s.RenewRead(tx, id, tx.Now())
		requireRefusal(t, err, contract.CodeNotMember, false)
		return nil
	})
	if got := generation(t, store); got != before {
		t.Fatalf("refused renewal changed generation from %d to %d", before, got)
	}
}

func TestRenewalDeadlineIndex(t *testing.T) {
	id := exampleID('s', 1)
	joined := storage.Change{By: "command", Name: "session.join", Actor: &id}
	activity := storage.Change{By: "command", Name: "session.heartbeat", Actor: &id}
	read := storage.Change{By: "command", Name: "session.status", Actor: &id}
	at := exampleTime.Add(2*time.Second + 990*time.Microsecond)
	next := exampleTime.Add(92 * time.Second)
	for _, path := range []struct {
		name       string
		renew      func(*Service, *storage.Tx, string, time.Time) (core.SessionView, error)
		change     storage.Change
		wantChange storage.Change
	}{
		// Catch Activity retaining last_change or resetting the idle origin from the prior UpdatedAt.
		{"activity", func(s *Service, tx *storage.Tx, id string, at time.Time) (core.SessionView, error) {
			idle := "idle"
			return s.Activity(tx, id, &idle, at)
		}, activity, activity},
		// Catch read renewal stamping the command over the original last_change.
		{"read", (*Service).RenewRead, read, joined},
	} {
		t.Run(path.name, func(t *testing.T) {
			for _, deadline := range []struct {
				name string
				old  time.Time
			}{
				// Catch a stale old index row or a missing replacement when the deadline moves.
				{"changed", exampleTime.Add(time.Minute)},
				// Catch losing the index row when the deadline rounds to the existing millisecond.
				{"same_millisecond", next},
			} {
				t.Run(deadline.name, func(t *testing.T) {
					s, store := sessionStore(t)
					seedRenewalSession(t, s, store, id, deadline.old, joined)
					mustView(t, store, func(tx *storage.Tx) error {
						return checkLeaseIndex(t, s, tx, id, deadline.old)
					})
					mustUpdate(t, store, at, func(tx *storage.Tx) error {
						tx.Change(path.change)
						view, err := path.renew(s, tx, id, at)
						if err == nil && (view.State != "idle" || view.Presence != "idle" || view.LeaseDeadline != contract.FormatTime(next)) {
							t.Fatalf("renewal view = %+v, want idle with deadline %s", view, next)
						}
						return err
					})
					mustView(t, store, func(tx *storage.Tx) error {
						r := readSession(t, s, tx, id)
						if !reflect.DeepEqual(r.LastChange, path.wantChange) {
							t.Errorf("last_change = %+v, want %+v", r.LastChange, path.wantChange)
						}
						// Catch changing the persisted idle state or leaving UpdatedAt at the idle origin.
						if r.State != "idle" || r.Presence != "idle" || r.UpdatedAt != contract.FormatTime(at) ||
							r.LeaseDeadline != contract.FormatTime(next) {
							t.Errorf("renewed record = %+v, want idle with updated_at %s and deadline %s", r, contract.FormatTime(at), next)
						}
						idle, err := s.IdleSince(tx, id)
						if err != nil || idle == nil || !idle.Equal(exampleTime) {
							t.Errorf("idle since = %v, %v, want %v", idle, err, exampleTime)
						}
						return checkLeaseIndex(t, s, tx, id, next)
					})
				})
			}
		})
	}
}

func checkLeaseIndex(t *testing.T, s *Service, tx *storage.Tx, id string, deadline time.Time) error {
	t.Helper()
	var keys [][]any
	err := s.owned.In(tx).Scan("deadlines", nil, func(key []any, _ []byte) error {
		keys = append(keys, key)
		return nil
	})
	want := [][]any{{uint64(deadline.UnixMilli()), core.RuleSessionLease, id}}
	if err == nil && !reflect.DeepEqual(keys, want) {
		t.Errorf("deadline index keys = %v, want %v", keys, want)
	}
	return err
}

func testLeaseWindows(t *testing.T, renew func(*testing.T, *Service, *storage.Tx, string, time.Time) error, changeName string) {
	t.Helper()
	for _, policy := range []struct {
		name    string
		seconds int
	}{
		{"fallback", 90},
		{"custom", 37},
	} {
		t.Run(policy.name, func(t *testing.T) {
			for _, boundary := range []struct {
				name    string
				offset  time.Duration
				rounded time.Duration
			}{
				{"below", 999 * time.Microsecond, 0},
				{"above", 1001 * time.Microsecond, time.Millisecond},
			} {
				t.Run(boundary.name, func(t *testing.T) {
					s, store := sessionStore(t)
					if policy.name == "custom" {
						s.deps.Policies.(*fakePolicies).CurrentFunc = func(_ *storage.Tx, project string) (core.PolicyView, bool, error) {
							if project != exampleProject {
								t.Fatalf("lease policy project = %q", project)
							}
							return core.PolicyView{Expiry: core.Expiry{SessionLeaseSeconds: policy.seconds}}, true, nil
						}
					}
					id := exampleID('s', 1)
					old := exampleTime.Add(30 * time.Second)
					joined := storage.Change{By: "command", Name: "session.join", Actor: &id}
					seedRenewalSession(t, s, store, id, old, joined)
					var before sessionRecord
					mustView(t, store, func(tx *storage.Tx) error {
						before = readSession(t, s, tx, id)
						return checkDue(s, tx, old, core.Due{Deadline: old, Rule: core.RuleSessionLease, Subject: id, Owner: "membership"})
					})
					start := exampleTime.Add(2 * time.Second)
					at := start.Add(boundary.offset)
					granted := policy.seconds
					if changeName == core.RuleSessionLeaseFloor {
						granted = max(granted, 90) // the restart floor
					}
					next := start.Add(time.Duration(granted)*time.Second + boundary.rounded)
					mustUpdate(t, store, at, func(tx *storage.Tx) error {
						return renew(t, s, tx, id, at)
					})
					mustView(t, store, func(tx *storage.Tx) error {
						after := readSession(t, s, tx, id)
						if after.LeaseDeadline != contract.FormatTime(next) {
							t.Errorf("deadline = %s, want %s", after.LeaseDeadline, next)
						}
						if after.Revision != before.Revision+1 {
							t.Errorf("revision = %d, want %d", after.Revision, before.Revision+1)
						}
						if after.Generation != before.Generation+1 || after.Generation != tx.Generation() {
							t.Errorf("generation = %d, want %d (store %d)", after.Generation, before.Generation+1, tx.Generation())
						}
						if after.UpdatedAt == before.UpdatedAt || after.UpdatedAt != contract.FormatTime(start.Add(boundary.rounded)) {
							t.Errorf("updated_at = %s, before %s, operation time %v", after.UpdatedAt, before.UpdatedAt, at)
						}
						wantChange := joined
						if changeName == core.RuleSessionLeaseFloor {
							wantChange = storage.Change{By: "rule", Name: changeName}
						} else if changeName != "" {
							wantChange = storage.Change{By: "command", Name: changeName}
						}
						if !reflect.DeepEqual(after.LastChange, wantChange) {
							t.Errorf("last_change = %+v, want %+v", after.LastChange, wantChange)
						}
						idle, err := s.IdleSince(tx, id)
						if err != nil || idle == nil || !idle.Equal(exampleTime) {
							t.Fatalf("idle origin = %v, %v, want %v", idle, err, exampleTime)
						}
						return checkDue(s, tx, next.Add(time.Second), core.Due{Deadline: next, Rule: core.RuleSessionLease, Subject: id, Owner: "membership"})
					})
				})
			}
		})
	}
}

func TestActivityLeaseWindow(t *testing.T) {
	testLeaseWindows(t, func(_ *testing.T, s *Service, tx *storage.Tx, id string, at time.Time) error {
		idle := "idle"
		_, err := s.Activity(tx, id, &idle, at)
		return err
	}, "example.command")
}

func TestRenewReadLeaseWindow(t *testing.T) {
	testLeaseWindows(t, func(_ *testing.T, s *Service, tx *storage.Tx, id string, at time.Time) error {
		_, err := s.RenewRead(tx, id, at)
		return err
	}, "")
}

// Risk (AD-4, FR-012): after the lease is lowered, or while a session holds a
// deadline the restart floor or a longer lease granted, a renewal moves the
// stored deadline earlier and the session lapses sooner than it was told.
// One case per renewal path: each fails without that path's guard.
func TestRenewalKeepsLaterStoredDeadline(t *testing.T) {
	const seat = "example-seat"
	handle := func(tx *storage.Tx, id string, at time.Time, members string, handler func(*op.Call) (contract.Result, error)) (string, error) {
		call := &op.Call{Tx: tx, Now: at, Principal: op.Principal{Kind: op.Session, SessionID: id}, Body: versionedBody(members)}
		if _, err := handler(call); err != nil {
			return "", err
		}
		return call.Renewed.LeaseDeadline, nil
	}
	shown := func(view core.SessionView, err error) (string, error) { return view.LeaseDeadline, err }
	for _, path := range []struct {
		name  string
		renew func(s *Service, tx *storage.Tx, id string, at time.Time) (string, error)
	}{
		{"ordinary read", func(s *Service, tx *storage.Tx, id string, at time.Time) (string, error) {
			return shown(s.RenewRead(tx, id, at))
		}},
		{"successful write", func(s *Service, tx *storage.Tx, id string, at time.Time) (string, error) {
			return shown(s.Renew(tx, id, at))
		}},
		{"refresh", func(s *Service, tx *storage.Tx, id string, at time.Time) (string, error) {
			return handle(tx, id, at, `,"presence":"working"`, s.refresh)
		}},
		{"work operation", func(s *Service, tx *storage.Tx, id string, at time.Time) (string, error) {
			working := "working"
			return shown(s.Activity(tx, id, &working, at))
		}},
		{"wake.configure", func(s *Service, tx *storage.Tx, id string, at time.Time) (string, error) {
			return handle(tx, id, at, `,"wake":"off"`, s.configureWake)
		}},
		{"hosted renewal", func(s *Service, tx *storage.Tx, _ string, at time.Time) (string, error) {
			deadline, _, err := renewHosted(s, tx, seat, at)
			return deadline, err
		}},
		{"restart floor", func(s *Service, tx *storage.Tx, id string, at time.Time) (string, error) {
			return readSession(t, s, tx, id).LeaseDeadline, s.RestartFloor(tx, at)
		}},
	} {
		t.Run(path.name, func(t *testing.T) {
			s, store := sessionStore(t)
			stored := exampleTime.Add(10 * time.Minute)
			id := seedSession(t, s, store, 1, "idle", "worker", stored)
			bindHostedSeat(t, s, store, seat, id)
			at := exampleTime.Add(2 * time.Second)
			mustUpdate(t, store, at, func(tx *storage.Tx) error {
				got, err := path.renew(s, tx, id, at)
				if err == nil && got != contract.FormatTime(stored) {
					t.Errorf("renewal shows deadline %s, want the stored %s", got, contract.FormatTime(stored))
				}
				return err
			})
			mustView(t, store, func(tx *storage.Tx) error {
				if got := readSession(t, s, tx, id).LeaseDeadline; got != contract.FormatTime(stored) {
					t.Errorf("stored deadline = %s, want it kept at %s", got, contract.FormatTime(stored))
				}
				return checkLeaseIndex(t, s, tx, id, stored)
			})
		})
	}
}

func versionedBody(members string) json.RawMessage {
	return json.RawMessage(`{"schema_version":1` + members + `}`)
}

// bindHostedSeat makes the session the bound session of a ready hosted seat
// that the example operator launched.
func bindHostedSeat(t *testing.T, s *Service, store *storage.Store, seat, session string) {
	t.Helper()
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		record := hostedSeatRecord(seat, "ready", "outstanding")
		record.Role, record.BoundSession = "worker", &session
		r := readSession(t, s, tx, session)
		r.Seat = &record.ID
		if err := s.saveSession(tx, &r); err != nil {
			return err
		}
		return s.saveSeat(tx, record)
	})
}

// renewHosted is the launcher's seat.renew for the seat bindHostedSeat made.
func renewHosted(s *Service, tx *storage.Tx, seat string, at time.Time) (deadline string, heartbeat int, err error) {
	result, err := s.renewHostedSeat(&op.Call{Tx: tx, Now: at, Principal: op.Principal{Kind: op.Operator, CredentialID: exampleID('c', 1)},
		Body: versionedBody(`,"seat":"` + seat + `","launch_id":"` + exampleID('l', 1) + `","thread_id":"example-thread"`)})
	if err != nil {
		return "", 0, err
	}
	data := result.Data.(map[string]any)
	return data["lease_deadline"].(string), data["heartbeat_seconds"].(int), nil
}

// Risk (FR-012, WP04 hand-over): a project with no published policy, or a
// hosted seat's renewal, takes 90 seconds, 30 seconds or 7 days from a default
// at the point of use, so an admin's setting never reaches it.
func TestTimersComeFromTheSettingsWithoutAPolicy(t *testing.T) {
	s, store := sessionStore(t)
	s.deps.Policies.(*fakePolicies).ExpiryFunc = func(_ *storage.Tx, project string) (core.Expiry, bool, error) {
		expiry := core.Expiry{SessionLeaseSeconds: 200, HeartbeatSeconds: 50, RetirementSeconds: 1000}
		if project != exampleProject {
			t.Errorf("settings read for project %q, want %q", project, exampleProject)
		}
		return expiry, true, nil
	}
	const seat = "example-seat"
	id := seedSession(t, s, store, 1, "idle", "worker", exampleTime.Add(time.Minute))
	bindHostedSeat(t, s, store, seat, id)
	at := exampleTime.Add(2 * time.Second)
	lease := contract.FormatTime(at.Add(200 * time.Second))
	mustUpdate(t, store, at, func(tx *storage.Tx) error {
		view, err := s.RenewRead(tx, id, at)
		if err == nil && view.LeaseDeadline != lease {
			t.Errorf("renewed deadline = %s, want the settings' lease %s", view.LeaseDeadline, lease)
		}
		return err
	})
	at = at.Add(time.Second)
	lease = contract.FormatTime(at.Add(200 * time.Second))
	mustUpdate(t, store, at, func(tx *storage.Tx) error {
		deadline, heartbeat, err := renewHosted(s, tx, seat, at)
		if err == nil && (deadline != lease || heartbeat != 50) {
			t.Errorf("hosted renewal = %s with heartbeat %d, want %s with 50", deadline, heartbeat, lease)
		}
		return err
	})
	stopped := at.Add(time.Second)
	mustUpdate(t, store, stopped, func(tx *storage.Tx) error {
		// The confirmed stop, through the seat-evidence release.
		record, err := s.seat(tx, seat)
		if err == nil {
			err = s.releaseLaunch(&op.Call{Tx: tx, Now: stopped}, &record, record.Reservation)
		}
		if err != nil {
			return err
		}
		r := readSession(t, s, tx, id)
		if want := contract.FormatTime(stopped.Add(1000 * time.Second)); r.State != "gone" || r.RetireDeadline == nil || *r.RetireDeadline != want {
			t.Errorf("session after the stop = %s with retirement %v, want gone with the settings' %s", r.State, r.RetireDeadline, want)
		}
		return nil
	})
}
