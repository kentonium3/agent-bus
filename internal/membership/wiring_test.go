package membership

import (
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

type fakeEffective func(*storage.Tx, string, string, string, time.Time) (core.PolicyView, bool, error)

func (f fakeEffective) EffectivePolicy(tx *storage.Tx, project, role, base string, now time.Time) (core.PolicyView, bool, error) {
	return f(tx, project, role, base, now)
}

func TestGovernanceScope(t *testing.T) {
	s, store, principal := joinStore(t)
	id := seedSession(t, s, store, 1, "idle", "worker", exampleTime.Add(time.Minute))
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, id)
		r.Agent = principal.AgentID
		return s.saveSession(tx, &r)
	})
	mustView(t, store, func(tx *storage.Tx) error {
		project, role, base, _, exists, err := s.GovernanceScope(tx, id)
		if err != nil || !exists || project != exampleProject || role != "worker" || base != principal.CredentialID {
			t.Fatalf("scope = %q, %q, %q, %t, %v", project, role, base, exists, err)
		}
		_, _, _, _, exists, err = s.GovernanceScope(tx, exampleID('s', 99))
		if exists || err != nil {
			t.Fatalf("unknown scope exists = %t, err = %v", exists, err)
		}
		return nil
	})
}

func TestEffectiveStanding(t *testing.T) {
	s, store, principal := joinStore(t)
	expires := exampleTime.Add(time.Minute)
	for i, tc := range []struct {
		name, ackState                  string
		unknown, missingPolicy, unwired bool
		expired, current                bool
		grants                          []string
	}{
		{name: "unknown session", unknown: true, grants: []string{}},
		{name: "no project ack", grants: []string{"send"}},
		{name: "matching ack", ackState: "current", current: true, grants: []string{"send"}},
		{name: "stale flag with matching digest", ackState: "stale", current: true, grants: []string{"send"}},
		{name: "expired exception", ackState: "current", expired: true, grants: []string{}},
		{name: "missing policy", ackState: "current", missingPolicy: true, grants: []string{}},
		{name: "unwired effective policy", ackState: "current", unwired: true, grants: []string{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			id := exampleID('s', 99)
			if !tc.unknown {
				id = seedSession(t, s, store, i+1, "idle", "worker", expires.Add(time.Minute))
				mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
					r := readSession(t, s, tx, id)
					r.Agent = principal.AgentID
					if err := s.saveSession(tx, &r); err != nil {
						return err
					}
					if tc.ackState == "" {
						_, err := s.putAcknowledgement(tx, id, programScope("example"), exampleJoinHash, exampleTime)
						return err
					}
					return s.saveAcknowledgement(tx, &acknowledgementRecord{
						RecordMeta: storage.RecordMeta{ID: id + "/" + projectScope},
						Session:    id, Scope: projectScope, State: tc.ackState, Digest: exampleJoinHash,
						AcknowledgedAt: contract.FormatTime(exampleTime),
					})
				})
			}
			at := exampleTime
			if tc.expired {
				at = expires
			}
			s.SetEffective(nil)
			if !tc.unwired {
				s.SetEffective(fakeEffective(func(tx *storage.Tx, project, role, base string, now time.Time) (core.PolicyView, bool, error) {
					if tc.unknown || project != exampleProject || role != "worker" || base != principal.CredentialID || !now.Equal(at) {
						t.Fatalf("policy lookup = %q, %q, %q, %v", project, role, base, now)
					}
					if !now.Before(expires) {
						return core.PolicyView{Digest: exampleOtherHash}, true, nil
					}
					return core.PolicyView{Digest: exampleJoinHash, Role: core.RoleEntry{Grants: []string{"send"}}}, !tc.missingPolicy, nil
				}))
			}
			mustView(t, store, func(tx *storage.Tx) error {
				tx.SetNow(at)
				current, grants, err := s.EffectiveStanding(tx, id)
				if current != tc.current || !reflect.DeepEqual(grants, tc.grants) || (err != nil) != tc.unwired {
					t.Fatalf("effective standing = %t, %#v, %v", current, grants, err)
				}
				grants, err = s.Grants(tx, id)
				if !reflect.DeepEqual(grants, tc.grants) || (err != nil) != tc.unwired {
					t.Fatalf("session grants = %#v, %v", grants, err)
				}
				current, err = s.Current(tx, id)
				if current != tc.current || (err != nil) != tc.unwired {
					t.Fatalf("current = %t, %v", current, err)
				}
				return nil
			})
		})
	}
}

func TestProjectStanding(t *testing.T) {
	s, store, principal := joinStore(t)
	deadline := exampleTime.Add(time.Minute)
	lead := seedSession(t, s, store, 8, "gone", "lead", deadline)
	reviewer := seedSession(t, s, store, 6, "idle", "reviewer", deadline)
	laterWorker := seedSession(t, s, store, 2, "idle", "worker", deadline)
	earlierWorker := seedSession(t, s, store, 1, "idle", "worker", deadline)
	seedSession(t, s, store, 3, "left", "worker", deadline)
	seedSession(t, s, store, 4, "retired", "worker", deadline)
	outsider := seedSession(t, s, store, 5, "idle", "worker", deadline)
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, outsider)
		r.Project = "other-project"
		if err := s.saveSession(tx, &r); err != nil {
			return err
		}
		r = readSession(t, s, tx, lead)
		r.Agent = principal.AgentID
		if err := s.saveSession(tx, &r); err != nil {
			return err
		}
		_, err := s.putAcknowledgement(tx, lead, projectScope, exampleJoinHash, exampleTime)
		return err
	})
	mustView(t, store, func(tx *storage.Tx) error {
		standing, err := s.ProjectStanding(tx, exampleProject)
		want := []ProjectStanding{
			{Session: lead, Standing: "current"},
			{Session: reviewer, Standing: "none"},
			{Session: earlierWorker, Standing: "none"},
			{Session: laterWorker, Standing: "none"},
		}
		if err != nil || !reflect.DeepEqual(standing, want) {
			t.Fatalf("project standing = %#v, %v, want %#v", standing, err, want)
		}
		return nil
	})
}

func TestProjectStandingFollowsEffectiveDigest(t *testing.T) {
	s, store, principal := joinStore(t)
	expires := exampleTime.Add(time.Minute)
	id := seedSession(t, s, store, 1, "idle", "worker", expires.Add(time.Minute))
	digest := exampleJoinHash
	s.SetEffective(fakeEffective(func(_ *storage.Tx, _, _, _ string, now time.Time) (core.PolicyView, bool, error) {
		if !now.Before(expires) {
			return core.PolicyView{Digest: exampleOtherHash}, true, nil
		}
		return core.PolicyView{Digest: digest}, true, nil
	}))
	mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
		r := readSession(t, s, tx, id)
		r.Agent = principal.AgentID
		if err := s.saveSession(tx, &r); err != nil {
			return err
		}
		_, err := s.putAcknowledgement(tx, id, projectScope, exampleJoinHash, exampleTime)
		return err
	})
	check := func(t *testing.T, at time.Time, want string) {
		t.Helper()
		mustView(t, store, func(tx *storage.Tx) error {
			tx.SetNow(at)
			current, _, err := s.EffectiveStanding(tx, id)
			if err != nil || current != (want == "current") {
				t.Errorf("gate current = %t, %v, want %s", current, err, want)
			}
			rows, err := s.ProjectStanding(tx, exampleProject)
			if err != nil || !reflect.DeepEqual(rows, []ProjectStanding{{Session: id, Standing: want}}) {
				t.Errorf("project standing = %+v, %v, want %s", rows, err, want)
			}
			return nil
		})
	}
	check(t, exampleTime, "current")
	t.Run("expiry without publication", func(t *testing.T) {
		check(t, expires, "stale")
	})
	t.Run("policy returns to acknowledged digest", func(t *testing.T) {
		digest = exampleOtherHash
		mustUpdate(t, store, exampleTime, func(tx *storage.Tx) error {
			_, err := s.MarkStale(tx, exampleProject, projectScope, func(_, _ string) (string, error) {
				return digest, nil
			}, exampleTime)
			return err
		})
		check(t, exampleTime, "stale")
		digest = exampleJoinHash
		check(t, exampleTime, "current")
	})
}
