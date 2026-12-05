//go:build hostedintegration && (linux || darwin)

package membership

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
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
}

var attachMu sync.Mutex
var attachHandles = map[string]attachHandle{}
var redeemedProofDigests = map[string]struct{}{}

type attachReplyKey string

func init() {
	configureHostedAttach = hostedAttachOp
	redeemHostedAttach = redeemAttach
	hostedAttachOpened = func(launch *seatLaunch) bool {
		if launch == nil || launch.Proof == hostedPlaceholderDigest {
			return false
		}
		attachMu.Lock()
		defer attachMu.Unlock()
		_, redeemed := redeemedProofDigests[launch.Proof]
		return redeemed
	}
}

func hostedAttachOp(s *Service, operation *op.Op) {
	shape := *operation.Shape
	check := shape.Check
	shape.Members = append(slices.Clone(shape.Members), contract.Member{Name: "thread_id", Shape: contract.PatternedString(`^[A-Za-z0-9._:-]{1,128}$`)})
	isJoin := operation.Name == "session.join"
	replyField := "launch_proof"
	if isJoin {
		shape.Members = append(shape.Members, contract.Member{Name: "attach_handle", Shape: contract.PatternedString(`^[A-Za-z0-9_-]{43}$`)})
	} else {
		operation.Handle = s.reportOrMintAttach
		replyField = "attach_handle"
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
	}
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return contract.Result{}, err
	}
	if body.Thread == "" {
		return s.reportSeat(c)
	}
	r, err := s.seat(c.Tx, body.Seat)
	if err != nil {
		return contract.Result{}, err
	}
	launch := r.Reservation
	if r.Backend != "hosted" || r.State != "starting" || r.BoundSession != nil || launch == nil || launch.ID != body.Launch ||
		launch.Proof != hostedPlaceholderDigest || launch.Launcher != c.Principal.CredentialID || body.Epoch != r.HoldEpoch {
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict)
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
	entry := attachHandle{digest: sha256.Sum256([]byte(value)), expiry: expiry, thread: body.Thread}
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
	if c.Principal.Kind != op.Base || r.Backend != "hosted" || launch.Mode != "new" || launch.Proof != hostedPlaceholderDigest ||
		!c.Now.Before(entry.expiry) || entry.thread != body.ThreadID ||
		subtle.ConstantTimeCompare(entry.digest[:], digest[:]) != 1 {
		return contract.Refuse(contract.CodeStateConflict)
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
		redeemedProofDigests[launch.Proof] = struct{}{}
	})
	c.Tx.Scratch()[attachReplyKey(launch.ID)] = proof
	return nil
}
