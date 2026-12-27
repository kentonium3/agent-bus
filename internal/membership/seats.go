package membership

import (
	"cmp"
	"encoding/json"
	"errors"
	"reflect"
	"slices"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var (
	seatMember    = contract.RequiredMember("seat", slugShape)
	launchIDShape = contract.PatternedString(`^l-[0-9a-z]{26}$`)
	epochShape    = &contract.Shape{Kind: contract.Integer, HasMin: true}
	seatTimeShape = contract.PatternedString(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3}Z$`)
	seatPath      = &contract.Shape{Kind: contract.String, HasMaxLen: true, MaxLen: 4096,
		Pattern: contract.PatternedString(`^/[^\r\n\x{2028}\x{2029}]*$`).Pattern}
	// The attended backend takes a native path; a server-launched seat a POSIX one.
	seatNativePath = &contract.Shape{Kind: contract.String, HasMaxLen: true, MaxLen: 4096,
		Pattern: contract.PatternedString(`^(/|[A-Za-z]:[\\/]|\\\\[^\\/\r\n\x{2028}\x{2029}]+[\\/])[^\r\n\x{2028}\x{2029}]*$`).Pattern}
	seatConversationShape = contract.PatternedString(`^[A-Za-z0-9._:-]{1,128}$`)
	seatQuery             = object(contract.Member{Name: "seat", Shape: slugShape}, contract.Member{Name: "menu", Shape: strEnum("true")}, contract.Member{Name: "all", Shape: strEnum("true")},
		contract.Member{Name: "project", Shape: &contract.Shape{Kind: contract.String, HasMaxLen: true, MaxLen: 256}},
		contract.Member{Name: "role", Shape: &contract.Shape{Kind: contract.String, HasMaxLen: true, MaxLen: 256}})
)

var configureHostedReport func(*Service, *op.Op)

// seatConfigureShape is the closed seat.configure request (C-2). Only a
// terminal seat autostarts, and only an attended seat has a non-POSIX workspace.
var seatConfigureShape = func() *contract.Shape {
	shape := versioned(seatMember, contract.RequiredMember("project", slugShape), contract.RequiredMember("role", slugShape),
		contract.RequiredMember("machine", slugShape), contract.RequiredMember("backend", strEnum("terminal", "hosted", "attended")), contract.RequiredMember("provider", strEnum("claude_code", "codex")),
		contract.Member{Name: "workspace", Shape: seatNativePath}, contract.Member{Name: "remove", Shape: boolShape},
		contract.Member{Name: "autostart", Shape: boolShape}, contract.Member{Name: "role_approval", Shape: boolShape},
		contract.Member{Name: "operator_profile", Shape: nullable(object(contract.RequiredMember("config_home", seatNativePath), contract.RequiredMember("state_home", seatNativePath)))},
		contract.Member{Name: "conversation_ref", Shape: nullable(seatConversationShape)},
		contract.Member{Name: "expected_conversation", Shape: seatConversationShape},
		contract.Member{Name: "replace_unknown_history", Shape: boolShape})
	shape.Check = func(o *contract.Object) *contract.Refusal {
		backend, _ := o.Get("backend")
		if autostart, _ := o.Get("autostart"); autostart == true && backend != "terminal" {
			return invalidSeatField("/autostart", "not_allowed")
		}
		if path, _ := o.Get("workspace"); backend != "attended" && path != nil && !seatPath.Pattern.MatchString(path.(string)) {
			return invalidSeatField("/workspace", "format")
		}
		if o.Has("replace_unknown_history") && !o.Has("expected_conversation") {
			return invalidSeatField("/replace_unknown_history", "not_allowed")
		}
		return nil
	}
	return shape
}()

// given records that a request named a member, so null differs from omitted.
type given[T any] struct {
	Set   bool
	Value T
}

func (g *given[T]) UnmarshalJSON(raw []byte) error {
	g.Set = true
	return json.Unmarshal(raw, &g.Value)
}

func (s *Service) seatOps() []op.Op {
	post := func(name string, shape *contract.Shape, handle func(*op.Call) (contract.Result, error)) op.Op {
		return op.Op{Name: name, Method: "POST", Bearers: op.Operator, Owner: "membership",
			OK: 200, Shape: shape, Handle: handle, Policy: joinPolicy}
	}
	report := post("seat.report", seatEvidenceShape(false), s.reportSeat)
	if configureHostedReport != nil {
		configureHostedReport(s, &report)
	}
	renew := post("seat.renew", hostedRenewShape, s.renewHostedSeat)
	renew.Replay = s.replayHostedRenewal
	stop := post("session.stop", seatEvidenceShape(true), s.stopSeat)
	stop.Replay = s.replaySeatResult
	start := post("seat.start", seatStartShape, s.startSeat)
	start.Scope, start.Replay = seatStartScope, s.replaySeatResult
	return []op.Op{
		post("seat.configure", seatConfigureShape, s.configureSeat),
		post("seat.pause", versioned(seatMember, contract.Member{Name: "release", Shape: boolShape}), s.pauseSeat),
		report, renew, stop, start,
		{Name: "seat.status", Method: "GET", Bearers: op.Operator | op.Session, OK: 200, PureRead: true, Shape: seatQuery, Handle: s.seatStatus},
		// The same bearer mask as seat.status, and so the same lockout (D126).
		{Name: "seat.questions", Method: "GET", Bearers: op.Operator | op.Session, OK: 200, PureRead: true, Shape: object(seatMember), Handle: s.seatQuestionsRead},
	}
}

type seatConfiguration struct {
	Project   string  `json:"project"`
	Role      string  `json:"role"`
	Machine   string  `json:"machine"`
	Backend   string  `json:"backend"`
	Provider  string  `json:"provider"`
	Workspace *string `json:"workspace"`
}

type seatLaunchView struct {
	ID                  string `json:"launch_id"`
	Conversation        string `json:"conversation_ref"`
	Mode                string `json:"mode"`
	ReservedAt          string `json:"reserved_at"`
	Deadline            string `json:"join_deadline"`
	Dispatch            string `json:"dispatch"`
	Process             string `json:"process"`
	PredecessorLaunchID string `json:"predecessor_launch_id,omitempty"`
	Redeemed            *bool  `json:"redeemed,omitempty"`
}

type seatLaunch struct {
	seatLaunchView
	Launcher           string `json:"launcher"`
	Proof              string `json:"launch_proof_sha256"`
	ReadinessChallenge string `json:"readiness_challenge,omitempty"`
	HostedCreateClaim  string `json:"hosted_create_claim,omitempty"`
}

type seatView struct {
	ID string `json:"id"`
	seatConfiguration
	State     string              `json:"state"`
	Hold      bool                `json:"hold"`
	Epoch     uint64              `json:"hold_epoch"`
	Launch    *seatLaunchView     `json:"reservation"`
	Bound     *string             `json:"bound_session"`
	Readiness *core.ReadinessView `json:"readiness"`
	// Set by status, the menu and an entry configure. A launch result keeps
	// the earlier response and leaves it nil.
	*seatEntry
}

// seatEntry is the seat entry members of a seat view (C-2). Phase and the
// session members are derived on each read; nothing stores them.
type seatEntry struct {
	Autostart       bool                    `json:"autostart"`
	RoleApproval    *seatApproval           `json:"role_approval"`
	OperatorProfile *operatorProfile        `json:"operator_profile"`
	Conversation    *string                 `json:"conversation_ref"`
	Phase           string                  `json:"phase"`
	Session         *string                 `json:"session_state"`
	Retirement      *core.SessionRetirement `json:"session_retirement,omitempty"`
	Questions       any                     `json:"questions,omitempty"`
	Reach           any                     `json:"reach,omitempty"`
}

var seatPhases = map[string]string{"vacant": "requested", "starting": "launched", "ready": "enrolled"}

func (s *Service) seatEntryView(c *op.Call, r seatRecord) (seatView, error) {
	v := s.seatView(c, r)
	v.seatEntry = &seatEntry{Autostart: r.Autostart, RoleApproval: r.RoleApproval, OperatorProfile: r.OperatorProfile,
		Conversation: r.ConversationRef, Phase: cmp.Or(seatPhases[r.State], r.State)}
	session, found, err := s.seatSession(c.Tx, r)
	if err != nil {
		return v, err
	}
	if found {
		// The state a reader sees is the effective one (D109); nothing is written.
		if _, err := s.effective(c.Tx, &session, c.Now); err != nil {
			return v, err
		}
		v.Session = new(session.State)
		// The retirement cause is the operator's to read: it decides a fresh start.
		if c.Principal.Kind == op.Operator {
			v.Retirement = session.Retirement
		}
	}
	return v, nil
}

// seatSession is the session whose history the seat carries: the newest one
// that holds the seat's recorded conversation in its project and role, bound
// here or, for an adopted conversation, not seated anywhere. That is what the
// seat discloses and adopts.
func (s *Service) seatSession(tx *storage.Tx, r seatRecord) (sessionRecord, bool, error) {
	if r.ConversationRef == nil {
		return sessionRecord{}, false, nil
	}
	sessions, err := s.sessions(tx, func(session sessionRecord) bool {
		return session.ConversationRef == *r.ConversationRef && session.Project == r.Project && session.Role == r.Role
	})
	// A session a join named is seated on its conversation's own join seat
	// (D135), which only an operator's seat adopts: a join seat carries its
	// own session alone. One seated anywhere else is another seat's.
	sessions = slices.DeleteFunc(sessions, func(session sessionRecord) bool {
		if session.Seat != nil && *session.Seat == r.ID {
			return false
		}
		joinSeat, jerr := s.isJoinSeat(tx, r.ID)
		if err = cmp.Or(err, jerr); joinSeat || session.Seat == nil {
			return joinSeat
		}
		named, jerr := s.isJoinSeat(tx, *session.Seat)
		seat, serr := s.seat(tx, *session.Seat)
		err = cmp.Or(err, jerr, serr)
		return !named || seat.ConversationRef == nil || *seat.ConversationRef != *r.ConversationRef
	})
	if err != nil || len(sessions) == 0 {
		return sessionRecord{}, false, err
	}
	return slices.MaxFunc(sessions, func(a, b sessionRecord) int { return cmp.Compare(a.CreatedAt, b.CreatedAt) }), true, nil
}

// conversationJoined answers admission, which asks anywhere: a conversation
// that has joined in any project, role or seat has joined, and it is live
// while any of those sessions is, whichever is newest.
func (s *Service) conversationJoined(c *op.Call, r seatRecord) (joined, live bool, err error) {
	if r.ConversationRef == nil {
		return false, false, nil
	}
	sessions, err := s.sessions(c.Tx, func(session sessionRecord) bool { return session.ConversationRef == *r.ConversationRef })
	// Live is judged by effective state (D109): a lapsed lease is away, not
	// live, even before the lease rule has recorded it. Nothing is written.
	for i := 0; err == nil && !live && i < len(sessions); i++ {
		_, err = s.effective(c.Tx, &sessions[i], c.Now)
		live = sessions[i].live()
	}
	return len(sessions) != 0, live, err
}

// conversationUnowned refuses a conversation that another seat owns: one a
// non-retired seat records, or one an outstanding reservation holds (C-3).
func (s *Service) conversationUnowned(tx *storage.Tx, seat, own, conversation string) error {
	return s.scanSeats(tx, func(other seatRecord) error {
		if other.ID != seat && other.ID != own && other.State != "retired" && (other.ConversationRef != nil && *other.ConversationRef == conversation ||
			other.Reservation != nil && other.Reservation.Conversation == conversation) {
			return contract.Refuse(contract.CodeStateConflict).WithData(map[string]string{"seat": other.ID})
		}
		return nil
	})
}

// SeatApproval answers governance's seat grant check: the seat's standing
// role approval and its outstanding, unbound launch. A resume launch is asked
// for only after its session's resume window is checked.
func (s *Service) SeatApproval(tx *storage.Tx, seat string) (by, at, launch, conversation string, scope core.IntentScope, err error) {
	r, err := s.seat(tx, seat)
	if err != nil || r.RoleApproval == nil || r.Reservation == nil || r.BoundSession != nil {
		return
	}
	return r.RoleApproval.By, r.RoleApproval.At, r.Reservation.ID, r.Reservation.Conversation, core.IntentScope{Project: r.Project, Role: r.Role}, nil
}

func (s *Service) seat(tx *storage.Tx, id string) (seatRecord, error) {
	r, _, err := loadMembershipRecord[seatRecord](s, tx, "seats", id)
	return r, err
}

func (s *Service) saveSeat(tx *storage.Tx, seat seatRecord) error {
	return s.owned.In(tx).PutRecord("seats", []any{seat.ID}, seat)
}

func (s *Service) scanSeats(tx *storage.Tx, visit func(seatRecord) error) error {
	return s.owned.In(tx).Scan("seats", nil, func(_ []any, raw []byte) error {
		var seat seatRecord
		if err := json.Unmarshal(raw, &seat); err != nil {
			return err
		}
		return visit(seat)
	})
}

func (s *Service) seatView(c *op.Call, r seatRecord) seatView {
	v := seatView{ID: r.ID, seatConfiguration: r.seatConfiguration, State: r.State, Hold: r.Hold, Epoch: r.HoldEpoch,
		Bound: r.BoundSession, Readiness: s.readSeatReadiness(c, r)}
	if r.Reservation != nil {
		v.Launch = &r.Reservation.seatLaunchView
	}
	return v
}

func (s *Service) seatResult(c *op.Call, r seatRecord, code contract.Code) (contract.Result, error) {
	return contract.Result{Code: code, Data: map[string]any{"seat": s.seatView(c, r)}}, nil
}

func (s *Service) configureSeat(c *op.Call) (contract.Result, error) {
	var body struct {
		seatConfiguration
		Seat            string
		Remove          bool
		Autostart       *bool
		RoleApproval    *bool                   `json:"role_approval"`
		OperatorProfile given[*operatorProfile] `json:"operator_profile"`
		Conversation    given[*string]          `json:"conversation_ref"`
		Expected        *string                 `json:"expected_conversation"`
		Replace         bool                    `json:"replace_unknown_history"`
	}
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return contract.Result{}, err
	}
	r, err := s.seat(c.Tx, body.Seat)
	if err != nil {
		return contract.Result{}, err
	}
	// A join seat is its conversation's name (D135): the operator may retire
	// it, and nothing else hands it to another conversation.
	if !body.Remove && r.ID != "" {
		if err := s.joinSeatKept(c.Tx, r.ID); err != nil {
			return contract.Result{}, err
		}
	}
	role, exists, err := s.deps.Policies.Role(c.Tx, body.Project, body.Role)
	if err != nil {
		return contract.Result{}, err
	}
	if !exists || body.Remove && r.ID == "" {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	// A join names a Codex agent's attended seat (D135). Removing it repeats
	// the provider the seat records; configure still creates none.
	if body.Provider != "claude_code" && !(body.Backend == "hosted" && body.Provider == "codex") && !(body.Remove && body.Provider == r.Provider) {
		return contract.Result{}, contract.Refuse(contract.CodeUnsupported).WithData(map[string]any{"supported": []string{"claude_code"}})
	}
	if body.Expected != nil {
		if err := s.freshFence(c, r, body.Seat, *body.Expected, body.Replace); err != nil {
			return contract.Result{}, err
		}
	}
	// Machine, backend and provider are fixed. Omitted members keep their values.
	next := r
	switch {
	case r.ID == "":
		next = seatRecord{RecordMeta: storage.RecordMeta{ID: body.Seat}, seatConfiguration: body.seatConfiguration, State: "vacant"}
	case r.Machine != body.Machine || r.Backend != body.Backend || r.Provider != body.Provider ||
		r.Workspace != nil && body.Workspace != nil && *r.Workspace != *body.Workspace:
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	default:
		if r.Project != body.Project || r.Role != body.Role {
			next.RoleApproval = nil // an approval is for one project and role
		}
		next.seatConfiguration = body.seatConfiguration
		if body.Workspace == nil {
			next.Workspace = r.Workspace
		}
	}
	if body.Autostart != nil {
		next.Autostart = *body.Autostart
	}
	if body.OperatorProfile.Set {
		next.OperatorProfile = body.OperatorProfile.Value
	}
	if body.Conversation.Set {
		next.ConversationRef = body.Conversation.Value
	}
	// The request carries a flag. The author and time are the authenticated
	// operator credential and the server clock, never supplied.
	switch {
	case body.RoleApproval == nil:
	case !*body.RoleApproval || !role.NeedsApproval:
		next.RoleApproval = nil
	case next.RoleApproval == nil:
		next.RoleApproval = &seatApproval{By: c.Principal.CredentialID, At: contract.FormatTime(c.Now)}
	}
	entry := body.Autostart != nil || body.RoleApproval != nil || body.OperatorProfile.Set || body.Conversation.Set
	switch {
	case body.Remove && (r.State != "vacant" || r.Project != body.Project || r.Role != body.Role):
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	case body.Remove:
		next = r
		next.State = "retired"
	case r.ID != "" && reflect.DeepEqual(r, next):
		return s.configureResult(c, r, contract.CodeUnchanged, entry)
	case r.State != "vacant" && r.ID != "":
		// Only a vacant seat changes. A bound conversation is never replaced.
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	case next.ConversationRef != nil && (r.ConversationRef == nil || *r.ConversationRef != *next.ConversationRef || r.Project != next.Project || r.Role != next.Role):
		// A conversation that has joined anywhere is taken only by attended
		// adoption, in the project and role it joined in. Adoption alone
		// leaves out the adopted session's own join seat (D135).
		joined, _, err := s.conversationJoined(c, next)
		session, eligible, scoped := s.seatSession(c.Tx, next)
		own := next.ID
		if adopts := joined && eligible && next.Backend == "attended"; adopts && session.Seat != nil {
			own = *session.Seat
		}
		if err := cmp.Or(err, scoped, s.conversationUnowned(c.Tx, next.ID, own, *next.ConversationRef)); err != nil {
			return contract.Result{}, err
		}
		if joined && !(eligible && next.Backend == "attended") {
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
		}
	}
	if err := s.saveSeat(c.Tx, next); err != nil {
		return contract.Result{}, err
	}
	if r.ID == "" || r.Project != next.Project || r.Role != next.Role {
		// An id that fits its new or changed pair's pattern is counted, so no join gets it.
		if err := s.bumpCounter(c.Tx, next.Project, next.Role, next.ID); err != nil {
			return contract.Result{}, err
		}
	}
	return s.configureResult(c, next, contract.CodeOK, entry)
}

// freshFence guards a fresh start's configure in the transaction that writes
// (D121): the seat still records the conversation the start was decided on,
// and that conversation's session still can never resume.
//
// replace is the operator's explicit replacement of an unknown history (D126,
// S4), an exclusive branch that never asks freshEligible: the seat is vacant
// and not held, its own session is retired with no recorded cause, that
// session's base is not revoked (D121 decides a revoked one), and no session
// that holds the recorded conversation is live anywhere.
func (s *Service) freshFence(c *op.Call, r seatRecord, seat, expected string, replace bool) error {
	if replace && c.Principal.Kind != op.Operator {
		return seatForbidden("operator")
	}
	reason, command := "conversation_changed", "agent-bus start --seat "+seat
	if r.ConversationRef != nil && *r.ConversationRef == expected {
		session, found, err := s.seatOwnSession(c.Tx, r)
		if err == nil && found {
			_, err = s.effective(c.Tx, &session, c.Now)
		}
		if err != nil {
			return err
		}
		reason = "not_fresh_eligible"
		switch {
		case replace && r.Hold:
			command = "agent-bus seat pause --seat " + seat + " --release"
		case replace:
			if r.State == "vacant" && found && session.State == "retired" && session.Retirement == nil {
				revoked, err := s.deps.Credentials.BaseRevoked(c.Tx, session.Agent)
				if err != nil {
					return err
				}
				if _, live, err := s.conversationJoined(c, r); err != nil || !revoked && !live {
					return err
				}
			}
		case found:
			if fresh, _, err := s.freshEligible(c.Tx, r, session, c.Now); err != nil || fresh != nil {
				return err
			}
		}
	}
	return contract.Refuse(contract.CodeStateConflict).WithData(map[string]any{"reason": reason}).WithCommand(command)
}

// configureResult serves the entry members to a request that names one. A
// request without them keeps the earlier response.
func (s *Service) configureResult(c *op.Call, r seatRecord, code contract.Code, entry bool) (contract.Result, error) {
	if !entry {
		return s.seatResult(c, r, code)
	}
	view, err := s.seatEntryView(c, r)
	return contract.Result{Code: code, Data: map[string]any{"seat": view}}, err
}

func (s *Service) pauseSeat(c *op.Call) (contract.Result, error) {
	var body struct {
		Seat    string
		Release bool
	}
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return contract.Result{}, err
	}
	r, err := s.seat(c.Tx, body.Seat)
	if err != nil || r.ID == "" {
		return contract.Result{}, missingSeat(err)
	}
	r.Hold, r.HoldEpoch = !body.Release, r.HoldEpoch+1
	if r.State == "ready" || r.State == "paused" {
		r.applyHold()
	}
	if err := s.saveSeat(c.Tx, r); err != nil {
		return contract.Result{}, err
	}
	return s.seatResult(c, r, contract.CodeOK)
}

func (r *seatRecord) applyHold() {
	r.State = "ready"
	if r.Hold {
		r.State = "paused"
	}
}

func missingSeat(err error) error {
	if err != nil {
		return err
	}
	return contract.Refuse(contract.CodeNotFound)
}

func (s *Service) seatStatus(c *op.Call) (contract.Result, error) {
	id := c.Query["seat"]
	if c.Query["menu"] == "true" && id == "" {
		return s.seatMenu(c)
	}
	if id == "" || len(c.Query) != 1 {
		return contract.Result{}, invalidSeatField("/seat", "format")
	}
	r, err := s.seat(c.Tx, id)
	if err != nil || r.ID == "" {
		return contract.Result{}, missingSeat(err)
	}
	if c.Principal.Kind == op.Session {
		caller, _, err := s.loadSession(c.Tx, c.Principal.SessionID)
		if err != nil {
			return contract.Result{}, err
		}
		if caller.Project != r.Project {
			return contract.Result{}, contract.Refuse(contract.CodeNotMember)
		}
		if (r.BoundSession == nil || *r.BoundSession != caller.ID) && !slices.Contains(c.Principal.Grants, "roster") {
			return contract.Result{}, seatForbidden("roster")
		}
	}
	view, err := s.seatEntryView(c, r)
	// The count and reach are the operator's; a session reads its questions.
	if err == nil && c.Principal.Kind == op.Operator {
		err = s.fillQuestions(c, r, view.seatEntry, nil)
	}
	if err != nil {
		return contract.Result{}, err
	}
	data := map[string]any{"seat": view}
	if r.Backend == "hosted" && r.Reservation != nil {
		launch := *view.Launch
		launch.Redeemed = new(r.Reservation.Proof != hostedPlaceholderDigest)
		view.Launch = &launch
		data["seat"] = view
		if claim := r.Reservation.HostedCreateClaim; claim != "" && c.Principal.Kind == op.Operator && r.Reservation.Launcher == c.Principal.CredentialID {
			type claimedReservation struct {
				seatLaunchView
				Claim string `json:"hosted_create_claim"`
			}
			data["seat"] = struct {
				seatView
				Reservation claimedReservation `json:"reservation"`
			}{view, claimedReservation{launch, claim}}
		}
	}
	return contract.Result{Code: contract.CodeOK, Data: data, Scope: &contract.Scope{Seat: r.ID}}, nil
}

func seatForbidden(capability string) error {
	return contract.Refuse(contract.CodeForbidden).WithData(map[string]string{"capability": capability})
}

func (s *Service) seatMenu(c *op.Call) (contract.Result, error) {
	if c.Principal.Kind != op.Operator {
		return contract.Result{}, seatForbidden("operator")
	}
	project, role := c.Query["project"], c.Query["role"]
	var valid bool
	if slugShape.Pattern.MatchString(project) && slugShape.Pattern.MatchString(role) {
		_, found, err := s.deps.Policies.Role(c.Tx, project, role)
		if err != nil {
			return contract.Result{}, err
		}
		valid = found
	}
	all := c.Query["all"] == "true"
	seats, err := s.menuSeats(c.Tx, all)
	if err != nil {
		return contract.Result{}, err
	}
	idx, err := s.pendingIntents(c.Tx)
	if err != nil {
		return contract.Result{}, err
	}
	choices := make([]map[string]any, 0, len(seats))
	for _, seat := range seats {
		// A join seat cannot be started, so only the full list shows it (D135).
		if joined, err := s.isJoinSeat(c.Tx, seat.ID); err != nil {
			return contract.Result{}, err
		} else if joined && !all {
			continue
		}
		if !valid || seat.Project == project && seat.Role == role {
			view, err := s.seatEntryView(c, seat)
			if err == nil {
				err = s.fillQuestions(c, seat, view.seatEntry, idx)
			}
			if err != nil {
				return contract.Result{}, err
			}
			choices = append(choices, map[string]any{"number": len(choices) + 1, "seat": view})
		}
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"fallback": !valid, "choices": choices}}, nil
}

// menuSeats lists the seats in menu order. Only all includes a retired seat.
func (s *Service) menuSeats(tx *storage.Tx, all bool) ([]seatRecord, error) {
	var seats []seatRecord
	err := s.scanSeats(tx, func(r seatRecord) error {
		if all || r.State != "retired" {
			seats = append(seats, r)
		}
		return nil
	})
	slices.SortFunc(seats, func(a, b seatRecord) int {
		return cmp.Or(cmp.Compare(a.Project, b.Project), cmp.Compare(a.Role, b.Role), cmp.Compare(a.ID, b.ID))
	})
	return seats, err
}

func (s *Service) HostedSeatSnapshot(tx *storage.Tx) ([]core.HostedSeat, error) {
	seats, err := s.menuSeats(tx, false)
	if err != nil {
		return nil, err
	}
	out := make([]core.HostedSeat, 0, len(seats))
	for _, seat := range seats {
		row := core.HostedSeat{ID: seat.ID, Backend: seat.Backend}
		if seat.Reservation != nil {
			row.Outstanding = seat.Reservation.Dispatch == "outstanding"
			row.Unresolved = seat.State == "starting" || seat.State == "uncertain"
		}
		if seat.Backend == "hosted" && seat.BoundSession != nil {
			session, found, err := s.loadSession(tx, *seat.BoundSession)
			if err != nil || !found || session.Seat == nil || *session.Seat != seat.ID {
				return nil, errors.New("cannot verify hosted session binding")
			}
			row.Live, row.Away = session.live(), session.State == "away"
		}
		out = append(out, row)
	}
	return out, nil
}

var hostedAttachOpened func(*seatLaunch) bool

func (r seatRecord) hostedLaunchClosed() bool {
	return r.Backend == "hosted" &&
		(hostedAttachOpened == nil || !hostedAttachOpened(r.Reservation))
}

func invalidSeatField(pointer, reason string) *contract.Refusal {
	return contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]string{"pointer": pointer, "reason": reason})
}
