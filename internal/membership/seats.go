package membership

import (
	"cmp"
	"encoding/json"
	"errors"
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
	seatQuery = object(contract.Member{Name: "seat", Shape: slugShape}, contract.Member{Name: "menu", Shape: strEnum("true")},
		contract.Member{Name: "project", Shape: &contract.Shape{Kind: contract.String, HasMaxLen: true, MaxLen: 256}},
		contract.Member{Name: "role", Shape: &contract.Shape{Kind: contract.String, HasMaxLen: true, MaxLen: 256}})
)

var configureHostedReport func(*Service, *op.Op)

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
		post("seat.configure", versioned(seatMember, contract.RequiredMember("project", slugShape), contract.RequiredMember("role", slugShape),
			contract.RequiredMember("machine", slugShape), contract.RequiredMember("backend", strEnum("terminal", "hosted")), contract.RequiredMember("provider", strEnum("claude_code", "codex")),
			contract.Member{Name: "workspace", Shape: seatPath}, contract.Member{Name: "remove", Shape: boolShape}), s.configureSeat),
		post("seat.pause", versioned(seatMember, contract.Member{Name: "release", Shape: boolShape}), s.pauseSeat),
		report, renew, stop, start,
		{Name: "seat.status", Method: "GET", Bearers: op.Operator | op.Session, OK: 200, PureRead: true, Shape: seatQuery, Handle: s.seatStatus},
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
		Seat   string
		Remove bool
	}
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return contract.Result{}, err
	}
	r, err := s.seat(c.Tx, body.Seat)
	if err != nil {
		return contract.Result{}, err
	}
	_, exists, err := s.deps.Policies.Role(c.Tx, body.Project, body.Role)
	if err != nil {
		return contract.Result{}, err
	}
	if !exists || body.Remove && r.ID == "" {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	if body.Provider != "claude_code" && !(body.Backend == "hosted" && body.Provider == "codex") {
		return contract.Result{}, contract.Refuse(contract.CodeUnsupported).WithData(map[string]any{"supported": []string{"claude_code"}})
	}
	if r.ID == "" {
		r = seatRecord{RecordMeta: storage.RecordMeta{ID: body.Seat}, seatConfiguration: body.seatConfiguration, State: "vacant"}
	} else {
		config := r.seatConfiguration
		config.Workspace = body.Workspace
		match := config == body.seatConfiguration && (body.Workspace == nil || r.Workspace == nil || *r.Workspace == *body.Workspace)
		switch {
		case !match || body.Remove && r.State != "vacant":
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
		case body.Remove:
			r.State = "retired"
		case body.Workspace == nil || r.Workspace != nil:
			return s.seatResult(c, r, contract.CodeUnchanged)
		case r.State != "vacant":
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
		default:
			r.Workspace = body.Workspace
		}
	}
	if err := s.saveSeat(c.Tx, r); err != nil {
		return contract.Result{}, err
	}
	return s.seatResult(c, r, contract.CodeOK)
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
	view := s.seatView(c, r)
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
	seats, err := s.menuSeats(c.Tx)
	if err != nil {
		return contract.Result{}, err
	}
	choices := make([]map[string]any, 0, len(seats))
	for _, seat := range seats {
		if !valid || seat.Project == project && seat.Role == role {
			choices = append(choices, map[string]any{"number": len(choices) + 1, "seat": s.seatView(c, seat)})
		}
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"fallback": !valid, "choices": choices}}, nil
}

func (s *Service) menuSeats(tx *storage.Tx) ([]seatRecord, error) {
	var seats []seatRecord
	err := s.scanSeats(tx, func(r seatRecord) error {
		if r.State != "retired" {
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
	seats, err := s.menuSeats(tx)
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
