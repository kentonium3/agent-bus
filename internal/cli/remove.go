package cli

import (
	"context"
	"encoding/json"
	"fmt"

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
	reply, err := run.client.callWithRotation(ctx, run.cmd, Request{Body: jsonValue(body)}, run.dst, &run.session, &run.bearer)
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

func (run *writeRun) confirmRemove(body map[string]json.RawMessage, view removeView) error {
	if run.stderr != nil {
		for _, effect := range view.Effects {
			pattern := sessionID
			switch effect.Kind {
			case "session_record", "access", "addressed_mail":
			case "work_claim":
				pattern = patternDeliveryID
			default:
				continue
			}
			if pattern.Pattern.MatchString(effect.Target) {
				if _, err := fmt.Fprintf(run.stderr, "agent-bus: %s %s\n", effect.Kind, effect.Target); err != nil {
					return err
				}
			}
		}
	}
	body["dry_run"], body["expected_effects_sha256"] = jsonValue(false), jsonValue(view.Digest)
	return nil
}

var patternDeliveryID = pattern(`^d-[0-9a-z]{26}$`)

func (run *writeRun) verifyRemoval(ctx context.Context, reply Reply, view removeView) Reply {
	_, sessions := probeSession(ctx, run.dst, run.bearer, view.Session.Project, view.Session.ID, true)
	retired := false
	for _, session := range sessions {
		retired = retired || session.ID == view.Session.ID && session.State == "retired"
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
