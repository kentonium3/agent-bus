//go:build hostedintegration && (linux || darwin)

package cli

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

var hostedRefusals = map[t3.Kind]contract.Code{
	t3.AuthRefused: contract.CodeRePairRequired, t3.Expired: contract.CodeRePairRequired,
	t3.EnvironmentChanged: contract.CodeStateConflict, t3.ProviderAmbiguous: contract.CodeStateConflict,
	t3.VersionUnsupported: contract.CodeVersionUnsupported, t3.ResponseInvalid: contract.CodeResponseInvalid,
	t3.ProviderMissing: contract.CodeNotFound, t3.ProviderDisabled: contract.CodeDisabled,
	t3.ProviderSignedOut: contract.CodeUnauthenticated,
}

func InstallHostedCreate(suiteRoot, base, cwd, provider, model, project string, checkpoint func(string),
	acquire func(root, hat, origin string) (func() error, contract.Code),
	load func(root, hat, origin, environment string) (string, time.Time, contract.Code),
) {
	crashPoint = checkpoint
	binding := new(t3.OriginBinding)
	hostedCreateHook = func(ctx context.Context, run *writeRun, root string, intent startIntent, launch seatLaunch) Reply {
		c, a, suite, root := run.client, &run.attempt, run.store.tuple(), cmp.Or(root, suiteRoot)
		result := func(code contract.Code) Reply { return hostedReply(run, code, false) }
		rpcResult := func(err error, lookup bool) Reply {
			if refusal, ok := errors.AsType[*contract.Refusal](err); ok {
				return result(refusal.Code)
			}
			kind, _ := errors.AsType[t3.Kind](err)
			code := cmp.Or(hostedRefusals[kind], contract.CodeCouldNotCheck)
			if rpc, _ := errors.AsType[t3.RPCError](err); rpc.MayHaveWritten || lookup && code != contract.CodeVersionUnsupported && code != contract.CodeRePairRequired {
				code = contract.CodeOutcomeUnknown
			}
			return hostedReply(run, code, kind == t3.TimedOut)
		}
		path, unlock, err := c.lockLaunch(launch.ID)
		if err != nil {
			return result(contract.CodeUnsafeLocation)
		}
		defer unlock()
		journal, err := readDispatchJournal(path, launch.ID)
		fresh := errors.Is(err, os.ErrNotExist)
		if !fresh && err != nil {
			refusal, _ := errors.AsType[*contract.Refusal](err)
			return result(cmp.Or(refusal, unsafeLocation("attempts")).Code)
		}
		attach := hostedAttachHook
		if attach == nil && journal.HostedTurn != nil {
			return result(contract.CodeRecordCorrupt)
		}
		if fresh && a.Dispatch != nil || !fresh && (journal.Hosted == nil || journal.Attempt != a.Ref) ||
			a.Dispatch != nil && (a.Dispatch.ID != launch.ID || a.Dispatch.State != "dispatching") {
			return result(contract.CodeStateConflict)
		}
		if journal.HostedTurn != nil {
			return result(contract.CodeOutcomeUnknown)
		}
		if fresh {
			journal = launchJournal{Version: 1, ID: launch.ID, Attempt: a.Ref, Epoch: -1,
				Hosted: &hostedCreate{Command: rand.Text(), Thread: rand.Text()}}
			if raw, err := platform.ReadOwnerFile(c.local.predecessor(a.Ref)); err != nil || json.Unmarshal(raw, &journal.Epoch) != nil || journal.Epoch < 0 {
				return result(contract.CodeStateConflict)
			}
		}
		saved := journal.Hosted
		release, code := acquire(root, suite.Hat, suite.Origin)
		if code != contract.CodeOK {
			return result(code)
		}
		defer release()
		env, err := binding.Discover(ctx, base, cwd)
		if err != nil {
			return rpcResult(err, false)
		}
		if !fresh && saved.Environment != env.ID() {
			return result(contract.CodeStateConflict)
		}
		bearer, expiry, code := load(root, suite.Hat, suite.Origin, env.ID())
		if code != contract.CodeOK {
			return result(code)
		}
		credential, err := t3.NewCredential(env.ID(), bearer, [2]string{t3.ReadGrant, t3.OperateGrant}, expiry)
		if err != nil {
			return rpcResult(err, false)
		}
		var settings string
		var dedicated []t3.DedicatedProvider
		if hostedPreallow && provider == "claude_code" {
			settings, err = writeClaudePreallow(c.local)
			if err != nil {
				return rpcResult(err, false)
			}
			dedicated = []t3.DedicatedProvider{{ID: claudePreallowInstance, LaunchArgs: `--settings "` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(settings) + `"`}}
		}
		statusCmd, _ := commandFor("seat.status")
		validate := func(ctx context.Context, instance string) ([]byte, error) {
			current, cfg, err := c.writeTarget(ctx, run.cmd, optionalString(root), "", nil)
			if err != nil || current.store.tuple() != suite || current.bearer != run.bearer {
				return nil, contract.Refuse(contract.CodeStateConflict)
			}
			account, err := launcher.ResolveLaunchAccount(cfg.LaunchAccount, true)
			if err != nil {
				return nil, contract.Refuse(contract.CodeCouldNotCheck)
			}
			fingerprint := sha256Hex(jsonValue(struct{ Account, UID string }{account.Username, account.Uid}))
			if saved.Target != "" && saved.Target != fingerprint {
				return nil, contract.Refuse(contract.CodeStateConflict)
			}
			status, err := callTarget(ctx, statusCmd, Request{Query: map[string]string{"seat": intent.Seat}}, current.dst, current.bearer)
			var data seatData
			if err != nil || status.Code != contract.CodeOK || json.Unmarshal(status.Data, &data) != nil {
				return nil, contract.Refuse(contract.CodeCouldNotCheck)
			}
			view := data.Seat
			if !fresh && view.State == "uncertain" {
				view.State = "starting"
			}
			if view.ID != intent.Seat || view.Backend != "hosted" || view.Provider != provider || view.Bound != "" ||
				dispatchFence(view, launch.ID, journal.Epoch) != contract.CodeOK || view.Launch.Mode != intent.Mode || launch.Mode != intent.Mode {
				return nil, contract.Refuse(contract.CodeStateConflict)
			}
			if instance == "" {
				instance, err = env.SelectProvider(ctx, credential, view.Provider, model, dedicated...)
				if err != nil {
					return nil, err
				}
			}
			payload, _ := t3.EncodeCreate(t3.CreateInput{CommandID: saved.Command, ThreadID: saved.Thread, ProjectID: project,
				Title:          launcher.SeatTitle(view.Project, view.Role, view.Machine, view.ID),
				ModelSelection: t3.ModelSelection{InstanceID: instance, Model: model}})
			digest := sha256Hex(payload)
			if saved.Request != "" && saved.Request != digest {
				return nil, contract.Refuse(contract.CodeRetryKeyReused)
			}
			saved.Environment, saved.Target, saved.Request = env.ID(), fingerprint, digest
			return payload, nil
		}
		if _, err := validate(ctx, ""); err != nil {
			return rpcResult(err, false)
		}
		if fresh {
			if platform.WriteAtomic(path, jsonValue(journal), 0600) != nil {
				return result(contract.CodeUnsafeLocation)
			}
			published("hosted_journal")
		}
		if a.Dispatch == nil {
			a.Dispatch = &dispatchJournal{launch.ID, "dispatching"}
			if err := c.record(a, "pending_reconciliation"); err != nil {
				return result(contract.CodeUnsafeLocation)
			}
			published("dispatching")
		}
		instance, err := env.SelectProvider(ctx, credential, provider, model, dedicated...)
		if err != nil {
			return rpcResult(err, false)
		}
		if err := env.Launch(ctx, credential, saved.Thread, func(ctx context.Context) ([]byte, error) {
			if err := checkClaudePreallow(settings); err != nil {
				return nil, err
			}
			return validate(ctx, instance)
		}); err != nil {
			return rpcResult(err, false)
		}
		published("hosted_reply")
		if _, err = env.Lookup(ctx, credential, saved.Thread); err != nil {
			return rpcResult(err, true)
		}
		if attach != nil {
			if err := attach(ctx, run, path, intent.Seat, launch, journal, env, credential); err != nil {
				return rpcResult(err, false)
			}
		}
		return result(contract.CodeOK)
	}
}

func hostedReply(run *writeRun, code contract.Code, timedOut bool) Reply {
	refusal := &contract.Refusal{Code: code, RetryAfter: map[contract.Code]int{contract.CodeBusy: 1}[code]}
	if timedOut {
		refusal.WithData(map[string]string{"reason": "timeout"})
	}
	reply := withAttempt(localReply(run.attempt.Operation, refusal), run.cmd, run.attempt.Ref, false)
	if code == contract.CodeVersionUnsupported {
		var envelope map[string]json.RawMessage
		_ = json.Unmarshal(reply.Raw, &envelope)
		envelope["next_step"] = jsonValue(map[string]string{"text": "Check that T3 supports orchestration protocol 2.", "command": reply.Command})
		reply.Raw = jsonValue(envelope)
	}
	return reply
}
