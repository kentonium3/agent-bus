package membership

import (
	"errors"
	"strconv"
	"strings"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// An agent's name is the id of its join seat (D135):
// <machine>-<project>-<role>-<N>. seat_numbers holds the highest N given for
// a project and role, and join_seats lists the seats a join created, the one
// way to tell a vacant join seat from an operator's attended seat.
const (
	seatNumbersFamily = "seat_numbers"
	joinSeatsFamily   = "join_seats"
	seatNameLimit     = 48
)

type seatNumberRecord struct {
	storage.RecordMeta
	Project string `json:"project"`
	Role    string `json:"role"`
	Highest int    `json:"highest"`
}

// nextName previews the name the next join of the pair from machine would
// get: the smallest number above the counter whose id no seat has, in any
// state. It writes nothing. A name that would not fit a seat id is refused.
func (s *Service) nextName(tx *storage.Tx, machine, project, role string) (string, int, error) {
	counter, _, err := loadMembershipRecord[seatNumberRecord](s, tx, seatNumbersFamily, project, role)
	for n := counter.Highest + 1; err == nil; n++ {
		name := machine + "-" + project + "-" + role + "-" + strconv.Itoa(n)
		if len(name) > seatNameLimit {
			return "", 0, contract.Refuse(contract.CodeSeatNameTooLong)
		}
		var taken seatRecord
		if taken, err = s.seat(tx, name); err == nil && taken.ID == "" {
			return name, n, nil
		}
	}
	return "", 0, err
}

// nextAgentName is nextName for the machine of a registered agent.
func (s *Service) nextAgentName(tx *storage.Tx, agentID, project, role string) (agentRecord, string, int, error) {
	agent, _, err := loadMembershipRecord[agentRecord](s, tx, "agents", agentID)
	if err != nil {
		return agent, "", 0, err
	}
	name, n, err := s.nextName(tx, agent.Machine, project, role)
	return agent, name, n, err
}

// raiseCounter keeps the pair's counter at n or above. It never lowers it, so
// a number is never given twice. Only the store's serialized writer runs it.
func (s *Service) raiseCounter(tx *storage.Tx, project, role string, n int) error {
	counter, _, err := loadMembershipRecord[seatNumberRecord](s, tx, seatNumbersFamily, project, role)
	if err != nil || n <= counter.Highest {
		return err
	}
	counter.ID, counter.Project, counter.Role, counter.Highest = project+"/"+role, project, role, n
	return s.owned.In(tx).PutRecord(seatNumbersFamily, []any{project, role}, counter)
}

// bumpCounter counts an operator's seat id that fits the pair's name pattern,
// <slug>-<project>-<role>-<n> with n positive and no leading zero.
func (s *Service) bumpCounter(tx *storage.Tx, project, role, id string) error {
	cut := strings.LastIndexByte(id, '-')
	prefix, fits := strings.CutSuffix(id[:max(cut, 0)], "-"+project+"-"+role)
	n, err := strconv.Atoi(id[cut+1:])
	if !fits || prefix == "" || err != nil || n < 1 || strconv.Itoa(n) != id[cut+1:] {
		return nil
	}
	return s.raiseCounter(tx, project, role, n)
}

func (s *Service) isJoinSeat(tx *storage.Tx, id string) (bool, error) {
	_, listed, err := s.owned.In(tx).Get(joinSeatsFamily, []any{id})
	return listed, err
}

// joinSeatKept refuses an operator's configure or start of a join seat. The
// name, and what its conversation owns by it, is never another conversation's.
func (s *Service) joinSeatKept(tx *storage.Tx, id string) error {
	if named, err := s.isJoinSeat(tx, id); err != nil || !named {
		return err
	}
	return contract.Refuse(contract.CodeStateConflict).WithData(map[string]string{"seat": id})
}

// JoinSeat is isJoinSeat for the manager: a name must not add authority.
func (s *Service) JoinSeat(tx *storage.Tx, id string) (bool, error) { return s.isJoinSeat(tx, id) }

// operatorSeatOwns refuses a conversation that a reservation of an operator's
// seat holds, and reports one that an operator's seat only records: an
// adopted conversation, which joins with no name, as before D135. Join seats
// are left out: the holder rule for a join is conversationFree, per agent, so
// two agents may use one reference and a conversation may enrol again once
// its window has closed.
func (s *Service) operatorSeatOwns(tx *storage.Tx, conversation string) (recorded bool, err error) {
	err = s.scanSeats(tx, func(other seatRecord) error {
		reserved := other.Reservation != nil && other.Reservation.Conversation == conversation
		if other.State == "retired" || !(reserved || other.ConversationRef != nil && *other.ConversationRef == conversation) {
			return nil
		}
		if joined, err := s.isJoinSeat(tx, other.ID); err != nil || joined {
			return err
		}
		if recorded = true; !reserved {
			return nil
		}
		return contract.Refuse(contract.CodeStateConflict).WithData(map[string]string{"seat": other.ID})
	})
	return recorded, err
}

// nameSeat creates the join seat of a session minted without a launch, in the
// mint's transaction: attended, ready, bound to the session, with no
// reservation for its whole life, so it never goes through bindSeat. A
// conversation an operator's seat records gets no join seat and no number.
func (s *Service) nameSeat(c *op.Call, r *intentRecord, session *sessionRecord) error {
	if recorded, err := s.operatorSeatOwns(c.Tx, r.ConversationRef); err != nil || recorded {
		return err
	}
	agent, name, n, err := s.nextAgentName(c.Tx, r.Principal.Agent, r.Scope.Project, r.Scope.Role)
	if err != nil {
		return err
	}
	if err := s.raiseCounter(c.Tx, r.Scope.Project, r.Scope.Role, n); err != nil {
		return err
	}
	seat := seatRecord{RecordMeta: storage.RecordMeta{ID: name}, seatConfiguration: seatConfiguration{
		Project: r.Scope.Project, Role: r.Scope.Role, Machine: agent.Machine, Backend: "attended", Provider: agent.Provider}}
	bindJoinSeat(&seat, session)
	if err := s.saveSeat(c.Tx, seat); err != nil {
		return err
	}
	return s.owned.In(c.Tx).PutIndex(joinSeatsFamily, []any{name}, nil)
}

// bindJoinSeat binds a join seat to its conversation's session. A held seat
// stays paused.
func bindJoinSeat(seat *seatRecord, session *sessionRecord) {
	session.Seat, seat.BoundSession, seat.ConversationRef = &seat.ID, &session.ID, &session.ConversationRef
	seat.applyHold()
}

// ownJoinSeat returns the join seat the session may bind or end: the one it
// names, when a join created it, it is not retired, it records the session's
// conversation, and no other session is bound to it. An operator's seat is
// never returned, so it is never bound without a launch.
func (s *Service) ownJoinSeat(tx *storage.Tx, session sessionRecord) (seatRecord, bool, error) {
	if session.Seat == nil {
		return seatRecord{}, false, nil
	}
	seat, err := s.seat(tx, *session.Seat)
	if err != nil || seat.State == "retired" || seat.ConversationRef == nil || *seat.ConversationRef != session.ConversationRef ||
		seat.BoundSession != nil && *seat.BoundSession != session.ID {
		return seat, false, err
	}
	joined, err := s.isJoinSeat(tx, seat.ID)
	return seat, joined, err
}

// endJoinSeat unbinds the session's join seat. A session that is gone leaves
// it vacant, because its conversation may come back; one that has departed
// for good retires it. The seat keeps its conversation and its id.
func (s *Service) endJoinSeat(tx *storage.Tx, session sessionRecord, retire bool) error {
	seat, own, err := s.ownJoinSeat(tx, session)
	if err != nil || !own {
		return err
	}
	seat.State, seat.BoundSession = "vacant", nil
	if retire {
		seat.State = "retired"
	}
	return s.saveSeat(tx, seat)
}

// nameRefused answers a mint whose name no longer fits, because the number
// gained a digit since the join was presented: the intent goes back to the
// menu, and nothing is counted or joined.
func (s *Service) nameRefused(tx *storage.Tx, r *intentRecord, err error) error {
	if !nameTooLong(err) {
		return err
	}
	if _, err := s.resetToMenu(tx, r); err != nil {
		return err
	}
	return contract.Refuse(contract.CodeSeatNameTooLong).Committing()
}

func nameTooLong(err error) bool {
	var refusal *contract.Refusal
	return errors.As(err, &refusal) && refusal.Code == contract.CodeSeatNameTooLong
}
