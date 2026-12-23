package membership

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// RoleCommitments tells admission that a role owns active commitments, paused
// ones included. The lead hook implements it (manager).
type RoleCommitments interface {
	RoleOwnsCommitments(tx *storage.Tx, project, role string) (bool, error)
}

// occupancy is what a role holds: Holders are its live, away and gone
// sessions, Reserved the seat launches that would add one.
type occupancy struct{ Limit, Holders, Reserved int }

func (o occupancy) count() int { return o.Holders + o.Reserved }
func (o occupancy) open() bool { return o.count() < o.Limit }

// data is what every refusal for a full role states (FR-015).
func (o occupancy) data() map[string]any {
	return map[string]any{"limit": o.Limit, "occupancy": o.count(), "source": "admin_settings"}
}

// holders lists the sessions that hold a slot at now, by id. Each is judged by
// its effective state, so one past its retirement deadline that the sweep has
// not reached holds none.
func (s *Service) holders(tx *storage.Tx, now time.Time) ([]sessionRecord, error) {
	records, err := s.sessions(tx, func(r sessionRecord) bool { return !r.departed() })
	held := records[:0]
	for i := range records {
		if err != nil {
			return nil, err
		}
		if _, err = s.effective(tx, &records[i], now); !records[i].departed() {
			held = append(held, records[i])
		}
	}
	return held, err
}

// occupancies is the one count behind every admission and every menu (AD-2).
// A reservation counts once, and only until its stored launch deadline: after
// that the seat keeps the launch and its evidence but not the slot. One that
// resumes a session already counted adds no holder. Seat exclude's reservation,
// the caller's own at redemption, is left out.
func (s *Service) occupancies(tx *storage.Tx, exclude string, now time.Time) (map[core.IntentScope]occupancy, error) {
	held, err := s.holders(tx, now)
	if err != nil {
		return nil, err
	}
	counts := make(map[core.IntentScope]occupancy)
	seated := make(map[[2]string]bool)
	for _, r := range held {
		scope := core.IntentScope{Project: r.Project, Role: r.Role}
		o := counts[scope]
		o.Holders++
		counts[scope] = o
		if r.Seat != nil {
			seated[[2]string{*r.Seat, r.ConversationRef}] = true
		}
	}
	err = s.scanSeats(tx, func(seat seatRecord) error {
		launch := seat.Reservation
		if launch == nil || seat.ID == exclude || seat.BoundSession != nil || seated[[2]string{seat.ID, launch.Conversation}] {
			return nil
		}
		deadline, err := contract.ParseTime(launch.Deadline)
		if err == nil && deadline.After(now) {
			scope := core.IntentScope{Project: seat.Project, Role: seat.Role}
			o := counts[scope]
			o.Reserved++
			counts[scope] = o
		}
		return err
	})
	return counts, err
}

// roleOccupancy answers every admission that adds a holder to scope: a new
// join, an offer, a mint, a new seat reservation, a launch redemption and the
// resume of a rule-retired session. A session that already holds its slot is
// never compared, so a lowered limit removes nobody (FR-014). The limit is the
// admin setting, 1 while the role owns commitments, and 0 for a role the
// policy no longer has, which is therefore full.
func (s *Service) roleOccupancy(tx *storage.Tx, scope core.IntentScope, exclude string, now time.Time) (occupancy, error) {
	counts, err := s.occupancies(tx, exclude, now)
	if err != nil {
		return occupancy{}, err
	}
	o := counts[scope]
	role, ok, err := s.deps.Policies.Role(tx, scope.Project, scope.Role)
	if err != nil || !ok {
		return o, err
	}
	o.Limit = role.Limit
	if hook, ok := s.deps.LeadHook.(RoleCommitments); ok && o.Limit > 1 {
		owns, err := hook.RoleOwnsCommitments(tx, scope.Project, scope.Role)
		if err != nil || owns {
			o.Limit = 1
		}
		return o, err
	}
	return o, nil
}

// RoleHolders lists the role's actual holders at `at`, never reservations: id
// and seat only.
func (s *Service) RoleHolders(tx *storage.Tx, project, role string, at time.Time) ([]core.SessionView, error) {
	held, err := s.holders(tx, at)
	var views []core.SessionView
	for _, r := range held {
		if r.Project == project && r.Role == role {
			views = append(views, core.SessionView{ID: r.ID, Seat: r.Seat})
		}
	}
	return views, err
}
