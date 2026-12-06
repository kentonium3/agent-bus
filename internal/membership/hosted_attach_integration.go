//go:build linux || darwin

package membership

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
)

type attachHandle struct {
	digest [sha256.Size]byte
	expiry time.Time
	thread string
	armed  bool
}

var attachMu sync.Mutex
var attachHandles = map[string]attachHandle{}

type attachReplyKey string

func init() {
	configureHostedReport = hostedAttachOp
	if !core.HostedLaunchAllowed(runtime.GOOS, "claude_code") && !core.HostedLaunchAllowed(runtime.GOOS, "codex") {
		return
	}
	installHostedCloseout()
	configureHostedAttach = hostedAttachOp
	redeemHostedAttach = redeemAttach
	hostedAttachOpened = func(launch *seatLaunch) bool {
		return launch != nil && launch.Proof != hostedPlaceholderDigest
	}
}

func hostedAttachOp(s *Service, operation *op.Op) {
	shape := *operation.Shape
	check := shape.Check
	shape.Members = slices.Clone(shape.Members)
	isJoin := operation.Name == "session.join"
	if isJoin || configureHostedAttach != nil {
		shape.Members = append(shape.Members, contract.Member{Name: "thread_id", Shape: contract.PatternedString(`^[A-Za-z0-9._:-]{1,128}$`)})
	}
	replyField := "launch_proof"
	if isJoin {
		shape.Members = append(shape.Members, contract.Member{Name: "attach_handle", Shape: contract.PatternedString(`^[A-Za-z0-9_-]{43}$`)})
	} else {
		operation.Handle = s.reportOrMintAttach
		replyField = "attach_handle"
		shape.Members = append(shape.Members,
			contract.Member{Name: "hosted_step", Shape: strEnum("claim", "arm", "abandon")},
			contract.Member{Name: "claim", Shape: shaShape})
	}
	shape.Check = func(obj *contract.Object) *contract.Refusal {
		if isJoin && obj.Has("attach_handle") {
			if !obj.Has("launch_id") || !obj.Has("thread_id") || obj.Has("launch_proof") || obj.Has("channel_confirmation") {
				return invalidSeatField("/attach_handle", "not_allowed")
			}
			if !obj.Has("bearer_sha256") {
				return invalidSeatField("/bearer_sha256", "missing")
			}
			return nil
		}
		if obj.Has("hosted_step") || obj.Has("claim") {
			if step, _ := obj.Get("hosted_step"); configureHostedAttach == nil && (step == "arm" || step == "abandon") {
				return invalidSeatField("", "unknown_member")
			}
			return checkHostedStep(obj)
		}
		if obj.Has("thread_id") {
			if isJoin || obj.Has("dispatch") || obj.Has("process") {
				return invalidSeatField("/thread_id", "not_allowed")
			}
			return nil
		}
		return check(obj)
	}
	operation.Shape = &shape
	project := operation.Project
	operation.Project = func(c *op.Call, result contract.Result) (contract.Result, error) {
		var body joinBody
		if err := json.Unmarshal(c.Body, &body); err != nil {
			return result, err
		}
		key := attachReplyKey(body.LaunchID)
		if value, ok := c.Tx.Scratch()[key].(string); ok {
			raw, ok := result.Data.(json.RawMessage)
			if !ok {
				return result, contract.Refuse(contract.CodeInternalError)
			}
			var data map[string]json.RawMessage
			if err := json.Unmarshal(raw, &data); err != nil {
				return result, err
			}
			delete(c.Tx.Scratch(), key)
			data[replyField], _ = json.Marshal(value)
			result.Data = data
		} else if project != nil {
			return project(c, result)
		}
		return result, nil
	}
}

func (s *Service) reportOrMintAttach(c *op.Call) (contract.Result, error) {
	var body struct {
		Seat   string `json:"seat"`
		Launch string `json:"launch_id"`
		Thread string `json:"thread_id"`
		Epoch  uint64 `json:"hold_epoch"`
		Step   string `json:"hosted_step"`
		Claim  string `json:"claim"`
	}
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return contract.Result{}, err
	}
	if body.Step == "" && body.Thread == "" {
		return s.reportSeat(c)
	}
	r, err := s.seat(c.Tx, body.Seat)
	if err != nil {
		return contract.Result{}, err
	}
	launch := r.Reservation
	invalidReservation := r.Backend != "hosted" || r.State != "starting" || r.BoundSession != nil || launch == nil || launch.ID != body.Launch ||
		launch.Proof != hostedPlaceholderDigest || launch.Launcher != c.Principal.CredentialID || body.Epoch != r.HoldEpoch
	// A closed provider can fence an existing create without opening admission or attach.
	if !core.HostedLaunchAllowed(runtime.GOOS, r.Provider) && (invalidReservation || body.Step != "claim" || launch.Mode != "new") {
		return contract.Result{}, invalidSeatField("", "unknown_member")
	}
	if invalidReservation {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	if body.Step != "" {
		return s.hostedStep(c, r, body.Step, body.Claim)
	}
	expiry, err := contract.ParseTime(launch.Deadline)
	if err != nil {
		return contract.Result{}, err
	}
	if !c.Now.Before(expiry) {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
	}
	value, err := core.GenerateSecret()
	if err != nil {
		return contract.Result{}, err
	}
	entry := attachHandle{digest: sha256.Sum256([]byte(value)), expiry: expiry, thread: body.Thread, armed: launch.Mode == "new"}
	c.Tx.OnCommitted(func() {
		attachMu.Lock()
		defer attachMu.Unlock()
		attachHandles[launch.ID] = entry
	})
	c.Tx.Scratch()[attachReplyKey(launch.ID)] = value
	return s.seatResult(c, r, contract.CodeOK)
}

func redeemAttach(s *Service, c *op.Call, r seatRecord, body joinBody) error {
	launch := r.Reservation
	digest := sha256.Sum256([]byte(body.AttachHandle))
	attachMu.Lock()
	entry := attachHandles[launch.ID]
	attachMu.Unlock()
	// Thread equality is an anti-crosstalk check, not authentication.
	if r.Backend != "hosted" || !core.HostedLaunchAllowed(runtime.GOOS, r.Provider) || launch.Proof != hostedPlaceholderDigest ||
		!(launch.Mode == "new" && c.Principal.Kind == op.Base || launch.Mode == "resume" && c.Principal.Kind == op.Session) ||
		!c.Now.Before(entry.expiry) || entry.thread != body.ThreadID ||
		subtle.ConstantTimeCompare(entry.digest[:], digest[:]) != 1 {
		return contract.Refuse(contract.CodeStateConflict)
	}
	if !entry.armed {
		refusal := contract.Refuse(contract.CodeBusy)
		refusal.RetryAfter = 1
		return refusal
	}
	proof, err := core.GenerateSecret()
	if err != nil {
		return err
	}
	hash := sha256.Sum256([]byte(proof))
	launch.Proof = hex.EncodeToString(hash[:])
	if err := s.saveSeat(c.Tx, r); err != nil {
		return err
	}
	c.Tx.OnCommitted(func() {
		attachMu.Lock()
		defer attachMu.Unlock()
		delete(attachHandles, launch.ID)
	})
	c.Tx.Scratch()[attachReplyKey(launch.ID)] = proof
	return nil
}
