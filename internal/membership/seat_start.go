package membership

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"runtime"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const seatStartOp = "seat.start"

// Hosted starts carry SHA-256 of the empty input because they have no terminal proof.
const hostedPlaceholderDigest = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"

var seatStartShape = versioned(seatMember, contract.RequiredMember("mode", strEnum("new", "resume")), contract.RequiredMember("launch_proof_sha256", shaShape),
	contract.Member{Name: "launch_id", Shape: launchIDShape}, contract.Member{Name: "hold_epoch", Shape: epochShape},
	contract.Member{Name: "probe", Shape: object(contract.RequiredMember("launch_id", launchIDShape), contract.RequiredMember("hold_epoch", epochShape),
		contract.RequiredMember("outcome", strEnum("alive", "absent", "unknown")), contract.RequiredMember("observed_at", seatTimeShape))})

type seatProbe struct {
	Launch  string `json:"launch_id"`
	Epoch   uint64 `json:"hold_epoch"`
	Outcome string `json:"outcome"`
	At      string `json:"observed_at"`
}

type seatStartResult struct {
	Seat    seatView        `json:"seat"`
	Launch  *seatLaunchView `json:"launch"`
	Current *seatView       `json:"current"`
	// The restart path the server decided (D121). A first start has none.
	Disposition string `json:"disposition,omitempty"`
}

func seatStartScope(c *op.Call) ([]any, error) {
	var body struct{ Seat string }
	err := json.Unmarshal(c.Body, &body)
	return []any{"operator", c.Principal.CredentialID, body.Seat}, err
}

func (s *Service) startSeat(c *op.Call) (contract.Result, error) {
	return s.startSeatWithAdmission(c, c.HostedAdmitted)
}

// The admitted path reruns start checks in the reservation transaction.
func (s *Service) startSeatWithAdmission(c *op.Call, admitted bool) (contract.Result, error) {
	var body struct {
		Seat, Mode string
		Proof      string  `json:"launch_proof_sha256"`
		Launch     string  `json:"launch_id"`
		Epoch      *uint64 `json:"hold_epoch"`
		Probe      *seatProbe
	}
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return contract.Result{}, err
	}
	r, err := s.seat(c.Tx, body.Seat)
	if err != nil || r.ID == "" || r.State == "retired" {
		return contract.Result{}, missingSeat(err)
	}
	data := map[string]string{"seat": r.ID}
	// A pinned start names the launch and hold epoch its caller decided on.
	// An epoch alone fences a seat that was vacant at that epoch.
	stale := body.Epoch != nil && *body.Epoch != r.HoldEpoch || body.Epoch != nil && body.Launch == "" && r.State != "vacant" ||
		body.Launch != "" && (r.Reservation == nil || r.Reservation.ID != body.Launch)
	if stale {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict).WithData(data).WithCommand("agent-bus seat status --seat " + r.ID)
	}
	if r.Hold {
		return contract.Result{}, contract.Refuse(contract.CodeOperatorStopped).WithData(data).
			WithCommand("agent-bus seat pause --seat " + r.ID + " --release")
	}
	if r.State != "vacant" {
		return s.occupiedSeatStart(c, r, body.Probe)
	}
	role, ok, err := s.deps.Policies.Role(c.Tx, r.Project, r.Role)
	if err != nil || !ok {
		return contract.Result{}, missingSeat(err)
	}
	// A joined conversation is never replaced, and never run by two providers.
	// A hosted start that is not admitted yet is answered by its admission
	// first: a backend that is off says so whatever the conversation holds.
	handover := r.Backend == "hosted" && (!admitted || !core.HostedLaunchAllowed(runtime.GOOS, r.Provider))
	joined, live, err := s.conversationJoined(c, r)
	if err != nil {
		return contract.Result{}, err
	}
	if !handover && (live || joined && body.Mode == "new") {
		code := contract.CodeStateConflict
		if live {
			code = contract.CodeSessionLive
		}
		return contract.Result{}, contract.Refuse(code).WithCommand("agent-bus start --seat " + r.ID)
	}
	var resume sessionRecord
	var predecessor intentRecord
	disposition := "resume"
	if body.Mode == "resume" {
		resume, predecessor, err = s.restartSeat(c, r)
		if errors.Is(err, errSeatContinuity) {
			return contract.Result{}, contract.Refuse(contract.CodeStateConflict).WithData(data)
		}
		if err != nil {
			return contract.Result{}, err
		}
	} else if disposition, err = s.newStartDisposition(c.Tx, r); err != nil {
		return contract.Result{}, err
	}
	wait := intentChoice{Number: 1, Label: "Wait", Approver: "agent"}
	switch {
	case r.Workspace == nil:
		command := fmt.Sprintf("agent-bus seat configure --seat %s --project %s --role %s --machine %s --backend %s --provider %s --workspace <workspace>", r.ID, r.Project, r.Role, r.Machine, r.Backend, r.Provider)
		return contract.Result{}, seatChoice(r.ID, wait, &command, "Operator approves a workspace for this seat: run the command with the approved absolute directory", "operator")
	case role.NeedsApproval && body.Mode == "new" && r.RoleApproval == nil:
		command := fmt.Sprintf("agent-bus session join --conversation %s --project %s --role %s", contract.NewConversationRef(), r.Project, r.Role)
		return contract.Result{}, seatChoice(r.ID, wait, &command, "Join interactively; this role needs operator approval per conversation", "agent")
	}
	// A rule-retired session holds no slot, so its resume reclaims none.
	// TODO(agent-bus#252): check its room by roleOccupancy (reservations and
	// holders), and refuse a full role with its limit, occupancy and source.
	open, err := s.seatSlot(c.Tx, r, role.Limit, resume.ID != "" && resume.State != "retired")
	if err != nil {
		return contract.Result{}, err
	}
	if !open {
		return contract.Result{}, seatChoice(r.ID, wait, nil, "", "")
	}
	if c.CheckOnly {
		command := "agent-bus start --seat " + r.ID + " --" + body.Mode
		return contract.Result{}, seatChoice(r.ID, wait, &command, "Retry the start to check launch prerequisites", "operator")
	}
	policy, ok, err := s.deps.Policies.Current(c.Tx, r.Project)
	if err != nil || !ok {
		return contract.Result{}, missingSeat(err)
	}
	if r.Backend == "hosted" {
		if handover {
			c.HostedStartSeat = r.ID
			c.HostedStartProvider = r.Provider
			return contract.Result{}, nil
		}
		if body.Proof != hostedPlaceholderDigest {
			return contract.Result{}, invalidSeatField("/launch_proof_sha256", "format")
		}
	}
	if r.Backend == "terminal" && body.Proof == hostedPlaceholderDigest {
		return contract.Result{}, contract.Refuse(contract.CodeCouldNotCheck).WithData(data).
			WithCommand("agent-bus seat status --seat " + r.ID)
	}
	id, err := contract.NewID('l')
	if err != nil {
		return contract.Result{}, err
	}
	// A new start uses the seat's recorded, never-joined conversation (AD-10).
	// The reservation rechecks that no other seat owns it.
	conversation := resume.ConversationRef
	switch {
	case conversation == "" && r.ConversationRef == nil:
		conversation = contract.NewConversationRef()
	case conversation == "":
		conversation = *r.ConversationRef
		fallthrough
	default:
		if err := s.conversationUnowned(c.Tx, r.ID, conversation); err != nil {
			return contract.Result{}, err
		}
	}
	at := c.Now.Add(time.Duration(policy.Expiry.LaunchJoinSeconds) * time.Second)
	launch := seatLaunch{seatLaunchView: seatLaunchView{ID: id, Conversation: conversation, Mode: body.Mode,
		ReservedAt: contract.FormatTime(c.Now), Deadline: contract.FormatTime(at), Dispatch: "outstanding", Process: "unknown"},
		Launcher: c.Principal.CredentialID, Proof: body.Proof}
	if r.Backend == "hosted" && predecessor.LaunchID != nil {
		launch.PredecessorLaunchID = *predecessor.LaunchID
	}
	r.State = "starting"
	r.Reservation = &launch
	if err := s.saveSeat(c.Tx, r); err != nil {
		return contract.Result{}, err
	}
	if err := s.replaceDeadline(c.Tx, core.RuleIntentDeadline, "seat:"+r.ID, nil, &at); err != nil {
		return contract.Result{}, err
	}
	c.Pending = true
	return contract.Result{Code: contract.CodeOK, Data: seatStartResult{Seat: s.seatView(c, r), Launch: &launch.seatLaunchView, Disposition: disposition}}, nil
}

// newStartDisposition is fresh when the seat had a session, whose
// conversation a fresh decision replaced. A first start says nothing.
func (s *Service) newStartDisposition(tx *storage.Tx, r seatRecord) (string, error) {
	prior, err := s.sessions(tx, func(session sessionRecord) bool { return session.Seat != nil && *session.Seat == r.ID })
	if err != nil || len(prior) == 0 {
		return "", err
	}
	return "fresh", nil
}

func seatChoice(id string, wait intentChoice, command *string, label, approver string) error {
	choices := []intentChoice{}
	if command != nil {
		choices = append(choices, intentChoice{1, label, command, approver})
		wait.Number++
	}
	return contract.Refuse(contract.CodeChoiceRequired).WithData(map[string]any{"seat": id, "choices": append(choices, wait)})
}

func (s *Service) seatSlot(tx *storage.Tx, seat seatRecord, limit int, reclaim bool) (bool, error) {
	occupied, err := s.occupiedSlots(tx)
	if err != nil {
		return false, err
	}
	count := occupied[core.IntentScope{Project: seat.Project, Role: seat.Role}]
	if reclaim {
		count--
	}
	err = s.scanSeats(tx, func(other seatRecord) error {
		if other.ID != seat.ID && other.Project == seat.Project && other.Role == seat.Role && other.BoundSession == nil {
			if other.Reservation != nil && other.Reservation.Mode == "new" {
				count++
			}
		}
		return nil
	})
	return count < limit, err
}

func (s *Service) seatLaunchResult(c *op.Call, r seatRecord, launch *seatLaunchView, code contract.Code) (contract.Result, error) {
	return contract.Result{Code: code, Data: seatStartResult{Seat: s.seatView(c, r), Launch: launch}}, nil
}

func (s *Service) occupiedSeatStart(c *op.Call, r seatRecord, probe *seatProbe) (contract.Result, error) {
	if launch := r.Reservation; launch != nil {
		if r.State == "starting" {
			deadline, err := contract.ParseTime(launch.Deadline)
			if err != nil {
				return contract.Result{}, err
			}
			if c.Now.Before(deadline) {
				return contract.Result{}, busySeat(c.Now, r.ID, launch.seatLaunchView, false)
			}
		}
		if r.State == "ready" && probe != nil && probe.Outcome == "alive" && probe.Launch == launch.ID && probe.Epoch == r.HoldEpoch {
			at, err := contract.ParseTime(probe.At)
			if err == nil && !at.After(c.Now) && c.Now.Sub(at) <= 5*time.Second {
				view := s.seatView(c, r)
				switch s.verifiedSeatReadiness(c, r, view.Readiness) {
				case "ready":
					return contract.Result{Code: contract.CodeUnchanged, Data: seatStartResult{Seat: view, Launch: view.Launch}}, nil
				case "not_ready":
					return contract.Result{}, contract.Refuse(contract.CodeChannelNotReady).WithData(map[string]string{"seat": r.ID})
				}
			}
		}
	}
	return contract.Result{}, contract.Refuse(contract.CodeCouldNotCheck).WithData(map[string]string{"seat": r.ID}).
		WithCommand("agent-bus seat status --seat " + r.ID)
}

func (s *Service) readSeatReadiness(c *op.Call, r seatRecord) *core.ReadinessView {
	if s.deps.Readiness == nil || r.BoundSession == nil || r.Reservation == nil {
		return nil
	}
	view, err := s.deps.Readiness.ReadinessForLaunch(c.Tx, *r.BoundSession, r.Reservation.ID, c.Now)
	// Unreadable evidence is unavailable. Keep projecting the seat and launch,
	// and never use the missing evidence to confirm readiness.
	if err != nil || view.Value == nil {
		return nil
	}
	return &view
}

func (s *Service) seatReadiness(c *op.Call, r seatRecord) string {
	return s.verifiedSeatReadiness(c, r, s.readSeatReadiness(c, r))
}

func (s *Service) verifiedSeatReadiness(c *op.Call, r seatRecord, view *core.ReadinessView) string {
	if view == nil || !view.Fresh || view.ReceivedAt == nil || r.Reservation.ReadinessChallenge == "" || !s.seatLeaseCurrent(c, r) {
		return ""
	}
	// A fallback or old observer cadence must never extend readiness past
	// three missed observations at the seat's current project cadence.
	received, err := contract.ParseTime(*view.ReceivedAt)
	if err != nil {
		return ""
	}
	policy, found, err := s.deps.Policies.Current(c.Tx, r.Project)
	age := c.Now.Sub(received)
	limit := 3 * time.Duration(policy.Expiry.ObservationIntervalSeconds) * time.Second
	if err != nil || !found || age < 0 || age >= limit {
		return ""
	}
	return *view.Value
}

func busySeat(now time.Time, id string, launch seatLaunchView, own bool) error {
	until, err := contract.ParseTime(launch.Deadline)
	if err != nil {
		return err
	}
	refusal := contract.Refuse(contract.CodeBusy).WithData(map[string]any{"seat": id, "launch": launch, "own_reservation": own})
	refusal.RetryAfter = max(1, int(math.Ceil(until.Sub(now).Seconds())))
	return refusal
}

func (s *Service) replaySeatResult(c *op.Call, result contract.Result) (contract.Result, error) {
	var data seatStartResult
	if err := json.Unmarshal(result.Data.(json.RawMessage), &data); err != nil {
		return result, err
	}
	r, err := s.seat(c.Tx, data.Seat.ID)
	if err != nil {
		return result, err
	}
	if c.Pending {
		launch := r.Reservation
		if launch == nil || launch.ID != launchViewID(data.Launch) {
			return result, errors.New("pending seat receipt has no matching launch")
		}
		return result, busySeat(c.Now, r.ID, launch.seatLaunchView, true)
	}
	view := s.seatView(c, r)
	changed := data.Seat.State != view.State || data.Seat.Epoch != view.Epoch || launchViewID(data.Seat.Launch) != launchViewID(view.Launch)
	if result.Code == contract.CodeUnchanged {
		changed = changed || readinessChanged(data.Seat.Readiness, view.Readiness)
	}
	data.Current, result.Data = &view, &data
	if result.Code == contract.CodeStateConflict {
		result.Data = map[string]any{"seat": data.Seat.ID, "launch": data.Launch, "current": view}
	}
	if changed {
		result.Warnings = append(result.Warnings, contract.Warning{Code: contract.WarnSeatStateChanged})
	}
	return result, nil
}

func readinessChanged(previous, current *core.ReadinessView) bool {
	if previous == nil || current == nil {
		return previous != current
	}
	// Compare the reported state, ignoring the timestamps of repeated heartbeats.
	return previous.Fresh != current.Fresh || !sameString(previous.Value, current.Value)
}

func launchViewID(launch *seatLaunchView) string {
	if launch == nil {
		return ""
	}
	return launch.ID
}

func (s *Service) settleStart(c *op.Call, seatID, launchID string, code contract.Code) error {
	receipts, err := c.Tx.Receipts(seatStartOp)
	if err != nil {
		return err
	}
	for _, receipt := range receipts {
		if receipt.State != storage.ReceiptPending {
			continue
		}
		var prior seatStartResult
		if err := json.Unmarshal(receipt.Data, &prior); err != nil {
			return err
		}
		if prior.Seat.ID != seatID || launchViewID(prior.Launch) != launchID {
			continue
		}
		return c.Tx.SettleReceipt(receipt, storage.ReservedResult{
			Status: contract.Status(code), Code: string(code), HTTPStatus: contract.HTTPStatus(code, 200), Data: receipt.Data,
		})
	}
	// Older or synthetic seats can exist without an owning start receipt.
	return nil
}
