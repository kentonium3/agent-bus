package membership

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func seatEvidenceShape(stop bool) *contract.Shape {
	process := contract.Member{Name: "process", Shape: strEnum("alive", "absent", "unknown"), Required: stop}
	dispatch := contract.Member{Name: "dispatch", Shape: strEnum("outstanding", "completed", "abandoned")}
	shape := versioned(seatMember, contract.RequiredMember("launch_id", launchIDShape), contract.RequiredMember("hold_epoch", epochShape), dispatch, process)
	if stop {
		dispatch.Shape, dispatch.Required = strEnum("completed", "abandoned", "unknown"), true
		// The binding an unwitnessed stop decided on (a session, or none), and the
		// launch proof that witnesses the attended launcher's foreground exit.
		shape = versioned(seatMember, contract.RequiredMember("launch_id", launchIDShape), contract.RequiredMember("hold_epoch", epochShape), dispatch, process,
			contract.Member{Name: "bound_session", Shape: nullable(sessionIDShape)}, contract.Member{Name: "launch_proof", Shape: contract.PatternedString(`^[A-Za-z0-9_-]{43}$`)},
			contract.Member{Name: "release", Shape: strEnum("restart")})
	}
	shape.Check = func(obj *contract.Object) *contract.Refusal {
		if !obj.Has("dispatch") && !obj.Has("process") {
			return invalidSeatField("/dispatch", "missing")
		}
		// The restart release (D121) is allowed only on proven absence.
		if process, _ := obj.Get("process"); obj.Has("release") && process != "absent" {
			return invalidSeatField("/process", "not_allowed")
		}
		return nil
	}
	return shape
}

func (s *Service) reportSeat(c *op.Call) (contract.Result, error) {
	return s.applySeatEvidence(c, false)
}
func (s *Service) stopSeat(c *op.Call) (contract.Result, error) { return s.applySeatEvidence(c, true) }

var hostedEvidenceGate func(seatRecord, *op.Call, bool) (allowed, lostHandle bool)
var pruneHostedAttach func(*storage.Tx, *seatLaunch)

func (s *Service) applySeatEvidence(c *op.Call, stop bool) (contract.Result, error) {
	var body struct {
		Seat string
		core.SeatReport
		Bound   given[*string] `json:"bound_session"`
		Proof   string         `json:"launch_proof"`
		Release string         `json:"release"`
	}
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return contract.Result{}, err
	}
	r, err := s.seat(c.Tx, body.Seat)
	if err != nil || r.ID == "" {
		return contract.Result{}, missingSeat(err)
	}
	lostHandle := false
	if r.Backend == "hosted" {
		var allowed bool
		if hostedEvidenceGate != nil {
			allowed, lostHandle = hostedEvidenceGate(r, c, stop)
		}
		if !allowed {
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
		}
	}
	launch := r.Reservation
	// Only the attended launcher's witnessed exit, proven by its own credential
	// and the launch proof it reserved with, stops whatever session is bound.
	// Any other stop applies to the binding it names, or, naming none, only
	// where no lease is current.
	digest := sha256.Sum256([]byte(body.Proof))
	witnessed := launch != nil && r.Backend == "attended" && launch.Launcher == c.Principal.CredentialID && body.Proof != "" && subtle.ConstantTimeCompare([]byte(launch.Proof), []byte(hex.EncodeToString(digest[:]))) == 1
	body.Applied = launch != nil && launch.ID == body.LaunchID && r.HoldEpoch == body.HoldEpoch && (!stop || witnessed ||
		body.Bound.Set && sameString(body.Bound.Value, r.BoundSession) || !body.Bound.Set && !s.seatLeaseCurrent(c, r))
	// A restart decided on stale pins changes nothing (D121): its evidence
	// must not replace the newer launch's seat observation.
	if !body.Applied && body.Release == "restart" {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict).Committing()
	}
	// The seat report format has no "unknown" dispatch enum. A stop without
	// dispatch-end evidence records no dispatch fact.
	report := body.SeatReport
	if report.Dispatch != nil && *report.Dispatch == "unknown" {
		report.Dispatch = nil
	}
	if s.deps.SeatEvidence != nil {
		if err := s.deps.SeatEvidence(c.Tx, r.ID, report); err != nil {
			return contract.Result{}, err
		}
	}
	if !body.Applied {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict).Committing()
	}
	dispatch, process := "", ""
	if report.Dispatch != nil {
		dispatch = *report.Dispatch
		launch.Dispatch = dispatch
	}
	if report.Process != nil {
		process = *report.Process
		launch.Process = process
	}
	// A hosted report comes only from the reserving launcher (hostedEvidenceGate)
	// and reads the T3 run projection, so it may release an uncertain hosted seat,
	// as before WP05. Any other unwitnessed report cannot release a current-lease
	// uncertain seat (m-sctk3mp9fdeabejfta9ahz7120 must-fix 2).
	if lostHandle || (process == "absent" && (dispatch == "completed" || dispatch == "abandoned") &&
		(stop || r.State == "starting" || r.State == "uncertain" && r.Backend == "hosted" || !s.seatLeaseCurrent(c, r))) {
		// Only the start command's own stop carries the restart release
		// (D121). Every other release ends the session as before.
		end := s.stop
		if body.Release == "restart" {
			end = s.restartRelease
		}
		if err := s.releaseLaunchWith(c, &r, launch, end); err != nil {
			return contract.Result{}, err
		}
	} else {
		if stop {
			r.State = "uncertain"
		}
		switch {
		case !stop && (r.State == "starting" || r.State == "uncertain" && (r.Backend != "hosted" || r.BoundSession == nil)) && process == "alive" && s.seatReadiness(c, r) == "ready":
			err = s.readySeat(c, &r, launch)
		default:
			err = s.saveSeat(c.Tx, r)
		}
		if err != nil {
			return contract.Result{}, err
		}
	}
	if stop {
		return s.seatLaunchResult(c, r, &launch.seatLaunchView, contract.CodeOK)
	}
	return s.seatResult(c, r, contract.CodeOK)
}

func (s *Service) releaseLaunch(c *op.Call, r *seatRecord, launch *seatLaunch) error {
	return s.releaseLaunchWith(c, r, launch, s.stop)
}

// releaseLaunchWith vacates the seat after end has settled its bound session
// at the evidence time: stop, or restartRelease for a restart.
func (s *Service) releaseLaunchWith(c *op.Call, r *seatRecord, launch *seatLaunch, end func(*storage.Tx, *sessionRecord, time.Time) error) error {
	if r.BoundSession != nil {
		session, _, err := s.loadSession(c.Tx, *r.BoundSession)
		if err != nil {
			return err
		}
		// The stop judges the session as it stands at the evidence time, not
		// as stored. A rule transition that ends the hold marks the seat
		// uncertain first; the release below settles it in this transaction.
		if err := end(c.Tx, &session, c.Now); err != nil {
			return err
		}
	}
	r.State, r.BoundSession = "vacant", nil
	r.Reservation = nil
	if pruneHostedAttach != nil && r.Backend == "hosted" {
		pruneHostedAttach(c.Tx, launch)
	}
	return s.finishSeatLaunch(c, *r, launch, contract.CodeStateConflict)
}

func (s *Service) readySeat(c *op.Call, r *seatRecord, launch *seatLaunch) error {
	r.applyHold()
	return s.finishSeatLaunch(c, *r, launch, contract.CodeOK)
}

func (s *Service) finishSeatLaunch(c *op.Call, r seatRecord, launch *seatLaunch, code contract.Code) error {
	if err := s.saveSeat(c.Tx, r); err != nil {
		return err
	}
	if err := s.clearSeatDeadline(c.Tx, r, launch); err != nil {
		return err
	}
	return s.settleStart(c, r.ID, launch.ID, code)
}

func (s *Service) clearSeatDeadline(tx *storage.Tx, r seatRecord, launch *seatLaunch) error {
	at, err := contract.ParseTime(launch.Deadline)
	if err != nil {
		return err
	}
	return s.replaceDeadline(tx, core.RuleIntentDeadline, "seat:"+r.ID, &at, nil)
}

func (s *Service) applySeatDeadline(tx *storage.Tx, due core.Due) error {
	r, err := s.seat(tx, strings.TrimPrefix(due.Subject, "seat:"))
	if err != nil {
		return err
	}
	if launch := r.Reservation; launch != nil && r.State == "starting" && launch.Deadline == contract.FormatTime(due.Deadline) {
		defer ruleChange(tx, "join_deadline")()
		r.State = "uncertain"
		if err := s.saveSeat(tx, r); err != nil {
			return err
		}
	}
	return s.owned.In(tx).Delete("deadlines", deadlineKey(due.Deadline, due.Rule, due.Subject))
}

func (s *Service) seatSessionEnded(tx *storage.Tx, session sessionRecord) error {
	if session.Seat == nil {
		return nil
	}
	r, err := s.seat(tx, *session.Seat)
	if err == nil && r.Reservation == nil {
		// No launch, so no stop evidence would ever release it (D135).
		return s.endJoinSeat(tx, session, session.departed())
	}
	if err != nil || r.BoundSession == nil || *r.BoundSession != session.ID || r.State == "uncertain" {
		return err
	}
	r.State = "uncertain"
	return s.saveSeat(tx, r)
}

func (s *Service) seatLeaseCurrent(c *op.Call, r seatRecord) bool {
	if r.BoundSession == nil {
		return false
	}
	session, _, err := s.loadSession(c.Tx, *r.BoundSession)
	if err != nil || !session.live() || session.Seat == nil || *session.Seat != r.ID {
		return false
	}
	deadline, err := contract.ParseTime(session.LeaseDeadline)
	return err == nil && deadline.After(c.Now)
}

func (s *Service) SeatHold(tx *storage.Tx, sessionID string) (string, bool, error) {
	r, err := s.boundSeatForHold(tx, sessionID)
	return r.State, r.Hold, err
}

// HandoverSeatHold returns the bound seat ID and hold in the caller’s transaction.
func (s *Service) HandoverSeatHold(tx *storage.Tx, sessionID string) (string, bool, error) {
	r, err := s.boundSeatForHold(tx, sessionID)
	return r.ID, r.Hold, err
}

func (s *Service) boundSeatForHold(tx *storage.Tx, sessionID string) (seatRecord, error) {
	session, err := s.requireLive(tx, sessionID)
	if err != nil || session.Seat == nil {
		return seatRecord{}, err
	}
	r, err := s.seat(tx, *session.Seat)
	if err != nil {
		return seatRecord{}, err
	}
	if r.BoundSession == nil || *r.BoundSession != sessionID {
		return seatRecord{}, contract.Refuse(contract.CodeStateConflict)
	}
	return r, nil
}

// ReadinessAllowed authenticates positive readiness from the current launch.
// A session with no launch reports without one: a session with no seat, or
// one bound to a seat that has no reservation, which is its join seat (D135).
func (s *Service) ReadinessAllowed(c *op.Call, positive bool) (bool, error) {
	launchID, confirmation, nonce := c.Query["launch_id"], c.Query["launch_confirmation"], c.Query["launch_nonce"]
	session, found, err := s.loadSession(c.Tx, c.Principal.SessionID)
	if err != nil || !found {
		return false, err
	}
	var seat seatRecord
	var launch *seatLaunch
	unlaunched := session.Seat == nil
	if !unlaunched {
		if seat, launch, err = s.boundLaunch(c.Tx, session); err != nil {
			return false, err
		}
		if launch == nil && seat.BoundSession != nil && *seat.BoundSession == session.ID {
			if unlaunched, err = s.isJoinSeat(c.Tx, seat.ID); err != nil {
				return false, err
			}
		}
	}
	if unlaunched {
		return launchID == "" && confirmation == "" && nonce == "", nil
	}
	if launch == nil || launchID == "" || launch.ID != launchID || seat.hostedLaunchClosed() {
		return false, nil
	}
	if !positive {
		return true, nil
	}
	if launch.ReadinessChallenge == "" || subtle.ConstantTimeCompare([]byte(launch.ReadinessChallenge), []byte(nonce)) != 1 ||
		!s.seatLeaseCurrent(c, seat) {
		return false, nil
	}
	expected, err := core.LaunchReadinessConfirmation(launch.Proof, launch.ID, session.ID, launch.ReadinessChallenge, c.Body)
	return err == nil && subtle.ConstantTimeCompare([]byte(expected), []byte(confirmation)) == 1, err
}

func (s *Service) boundLaunch(tx *storage.Tx, session sessionRecord) (seatRecord, *seatLaunch, error) {
	r, err := s.seat(tx, *session.Seat)
	if err != nil || r.BoundSession == nil || *r.BoundSession != session.ID {
		return r, nil, err
	}
	return r, r.Reservation, nil
}

// ApplyLaunchReadiness settles only a confirmed observation in the same write.
func (s *Service) ApplyLaunchReadiness(tx *storage.Tx, sessionID, launchID string, now time.Time) error {
	session, _, err := s.loadSession(tx, sessionID)
	if err != nil || session.Seat == nil {
		return err
	}
	r, launch, err := s.boundLaunch(tx, session)
	if err != nil || launch == nil || launch.ID != launchID {
		return err
	}
	if r.State != "starting" || r.hostedLaunchClosed() {
		return nil
	}
	deadline, err := contract.ParseTime(launch.Deadline)
	if err != nil {
		return err
	}
	if !now.Before(deadline) {
		// The readiness report and deadline sweep can race. An overdue
		// reservation needs live process evidence before it can recover.
		return s.applySeatDeadline(tx, core.Due{Deadline: deadline, Rule: core.RuleIntentDeadline, Subject: "seat:" + r.ID})
	}
	c := &op.Call{Tx: tx, Now: now}
	if s.seatReadiness(c, r) == "ready" {
		return s.readySeat(c, &r, launch)
	}
	return nil
}
