package cli

import (
	"encoding/json"
	"fmt"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func (l *Local) stateFile(role, conversation, suffix string, writing bool) (string, error) {
	if !conversationRef.Pattern.MatchString(conversation) || !filepath.IsLocal(conversation+suffix) {
		return "", unsafeLocation(role)
	}
	dir := filepath.Join(l.stateDir, role)
	for _, path := range []string{l.stateDir, dir} {
		if writing {
			if err := ensureDirectory(path, role); err != nil {
				return "", err
			}
		} else if err := checkProvisioningPath(path, role, true); err != nil {
			return "", err
		}
	}
	path := filepath.Join(dir, conversation+suffix)
	// A worker can remove a journal file while a reader checks it; that file is missing, not unsafe.
	return path, checkPath(path, role, false, !writing)
}

var cacheExpiryShape = func() *contract.Shape {
	expiry := resultDefs["expiry"]
	shape := open()
	for _, name := range expiry.Required {
		field := expiry.Properties[name]
		bounded := &contract.Shape{Kind: contract.Integer}
		if field.Minimum != nil {
			bounded.HasMin, bounded.Min = true, *field.Minimum
		}
		if field.Maximum != nil {
			bounded.HasMax, bounded.Max = true, *field.Maximum
		}
		shape.Members = append(shape.Members, contract.RequiredMember(name, bounded))
	}
	return shape
}()

func (l *Local) ReadPolicy(conversation string) (core.Expiry, error) {
	var expiry core.Expiry
	path, err := l.stateFile("policy", conversation, ".json", false)
	if err != nil {
		return expiry, err
	}
	raw, err := platform.ReadOwnerFile(path)
	if err != nil {
		return expiry, err
	}
	err = decodeMachine(raw, cacheExpiryShape, &expiry, contract.Refuse(contract.CodeRecordCorrupt))
	return expiry, err
}

func (l *Local) WritePolicy(conversation string, expiry core.Expiry) error {
	return l.writePolicy(conversation, jsonValue(expiry))
}

func (l *Local) writePolicy(conversation string, raw json.RawMessage) error {
	if _, invalid := contract.Decode(raw, cacheExpiryShape); invalid != nil {
		return invalid
	}
	data, err := contract.Canonical(raw)
	if err != nil {
		return err
	}
	path, err := l.stateFile("policy", conversation, ".json", true)
	if err != nil {
		return err
	}
	return platform.WriteAtomic(path, data, 0600)
}

// cachePolicy keeps the timer cache current from a presented policy, or from
// the current expiry a refresh or continuity rejoin carries (D103).
func (run *writeRun) cachePolicy(reply Reply) {
	if run.attempt.Scope.Conversation == nil {
		return
	}
	var data struct {
		Policy *struct {
			Policy struct{ Expiry json.RawMessage }
		}
		Expiry json.RawMessage
	}
	_ = json.Unmarshal(reply.Data, &data)
	expiry, conversation := data.Expiry, *run.attempt.Scope.Conversation
	if data.Policy != nil && (run.cmd.bearer == joinBearer || run.cmd.bearer == acknowledgeBearer && run.attempt.Scope.Session == nil) {
		expiry = data.Policy.Policy.Expiry
	} else if expiry == nil || reply.Operation != "session.refresh" && reply.Operation != "session.join" {
		return
	} else if cached, err := run.client.local.ReadPolicy(conversation); err == nil {
		var next core.Expiry
		if json.Unmarshal(expiry, &next) == nil && next == cached {
			return // unchanged: no rewrite
		}
	}
	if err := run.client.local.writePolicy(conversation, expiry); err != nil && run.stderr != nil {
		fmt.Fprintln(run.stderr, "agent-bus: could not update the policy cache.")
	}
}
