package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
)

type removeEffect struct {
	Kind   string `json:"kind"`
	Target string `json:"target"`
	Result string `json:"result"`
}

type removeView struct {
	Session struct{ ID, Project string }
	Effects []removeEffect
	Digest  string `json:"effects_sha256"`
}

func (run *writeRun) previewRemove(ctx context.Context, body map[string]json.RawMessage) (Reply, removeView, error) {
	var view removeView
	body["dry_run"] = jsonValue(true)
	delete(body, "expected_effects_sha256")
	reply, err := run.callWithRotation(ctx, Request{Body: jsonValue(body)})
	if err != nil || reply.Code != contract.CodeOK {
		return reply, view, err
	}
	var raw map[string]json.RawMessage
	_ = json.Unmarshal(reply.Data, &raw)
	_ = json.Unmarshal(reply.Data, &view)
	canonical, err := contract.Canonical(raw["effects"])
	if err != nil || view.Digest != sha256Hex(canonical) || view.Session.ID != fieldString(body, "session") ||
		!sessionID.Pattern.MatchString(view.Session.ID) || !slugShape.Pattern.MatchString(view.Session.Project) {
		return Reply{}, view, contract.Refuse(contract.CodeResponseInvalid)
	}
	return reply, view, nil
}

func (run *writeRun) confirmRemove(body map[string]json.RawMessage, view removeView, confirm bool) error {
	var preview strings.Builder
	for _, effect := range view.Effects {
		targetOK, result := effect.Target == view.Session.ID && sessionID.Pattern.MatchString(effect.Target), "will_apply"
		switch effect.Kind {
		case "session_record", "access":
		case "addressed_mail":
			result = "will_keep"
		case "work_claim":
			targetOK = patternDeliveryID.Pattern.MatchString(effect.Target)
		default:
			targetOK = false
		}
		if !targetOK || effect.Result != result {
			return contract.Refuse(contract.CodeResponseInvalid)
		}
		fmt.Fprintf(&preview, "agent-bus: %s %s %s\n", effect.Kind, effect.Target, effect.Result)
	}
	if !confirm {
		return nil
	}
	if run.stderr == nil {
		return contract.Refuse(contract.CodeConfirmationRequired)
	}
	if n, err := io.WriteString(run.stderr, preview.String()); err != nil {
		return err
	} else if n != preview.Len() {
		return io.ErrShortWrite
	}
	body["dry_run"], body["expected_effects_sha256"] = jsonValue(false), jsonValue(view.Digest)
	return nil
}

var patternDeliveryID = contract.PatternedString(`^d-[0-9a-z]{26}$`)

func (run *writeRun) verifyRemoval(ctx context.Context, reply Reply, view removeView) Reply {
	_, sessions := probeSession(ctx, run.dst, run.bearer, view.Session.Project, view.Session.ID, true)
	retired := false
	for _, session := range sessions {
		// Removing a rule-retired session is an effect (rule becomes deliberate),
		// so only a deliberate retirement proves the removal applied.
		retired = retired || session.ID == view.Session.ID && session.State == "retired" &&
			session.Retirement != nil && session.Retirement.Cause == "deliberate"
	}
	for i := range view.Effects {
		effect := &view.Effects[i]
		effect.Result = "unknown"
		if retired && effect.Kind == "session_record" {
			effect.Result = "applied"
		}
		if retired && effect.Kind == "addressed_mail" {
			effect.Result = "kept"
		}
	}
	return localReply(reply.Operation, contract.Refuse(reply.Code).WithData(map[string]any{"effects": view.Effects}))
}
