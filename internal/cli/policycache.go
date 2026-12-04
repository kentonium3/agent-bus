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
	return path, checkProvisioningPath(path, role, false)
}

var cacheExpiryShape = func() *contract.Shape {
	members := make([]contract.Member, 0, len(expiryResult.Members))
	for _, member := range expiryResult.Members {
		maximum := int64(31536000)
		if member.Name == "heartbeat_seconds" || member.Name == "observation_interval_seconds" {
			maximum = 3600
		}
		members = append(
			members,
			contract.RequiredMember(member.Name, &contract.Shape{
				Kind:   contract.Integer,
				HasMin: true,
				Min:    1,
				HasMax: true,
				Max:    maximum,
			}),
		)
	}
	return open(members...)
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

func (run *writeRun) cachePolicy(reply Reply) {
	if run.attempt.Scope.Conversation == nil ||
		run.cmd.bearer != joinBearer && !(run.cmd.bearer == acknowledgeBearer && run.attempt.Scope.Session == nil) {
		return
	}
	var data struct {
		Policy *struct {
			Policy struct{ Expiry json.RawMessage }
		}
	}
	_ = json.Unmarshal(reply.Data, &data)
	if data.Policy != nil {
		err := run.client.local.writePolicy(*run.attempt.Scope.Conversation, data.Policy.Policy.Expiry)
		if err != nil && run.stderr != nil {
			fmt.Fprintln(run.stderr, "agent-bus: could not update the policy cache.")
		}
	}
}
