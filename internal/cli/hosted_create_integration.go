//go:build hostedintegration && (linux || darwin)

package cli

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"os/user"
	"strconv"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const rePairRequired contract.Code = "re_pair_required"

var hostedRefusals = map[t3.Kind]contract.Code{
	t3.AuthRefused: rePairRequired, t3.Expired: rePairRequired,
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
	hostedCreateHook = func(ctx context.Context, run *writeRun, root string, intent startIntent, launch seatLaunch) Reply {
		c, a, suite, root := run.client, &run.attempt, run.store.tuple(), cmp.Or(root, suiteRoot)
		result := func(code contract.Code) Reply { return hostedReply(run, code, false) }
		rpcResult := func(err error, lookup bool) Reply {
			kind, _ := errors.AsType[t3.Kind](err)
			code := cmp.Or(hostedRefusals[kind], contract.CodeCouldNotCheck)
			if rpc, _ := errors.AsType[t3.RPCError](err); rpc.MayHaveWritten || lookup && code != contract.CodeVersionUnsupported && code != rePairRequired {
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
		if fresh && a.Dispatch != nil || !fresh && (journal.Hosted == nil || journal.Attempt != a.Ref) ||
			a.Dispatch != nil && (a.Dispatch.ID != launch.ID || a.Dispatch.State != "dispatching") {
			return result(contract.CodeStateConflict)
		}
		if fresh {
			journal = launchJournal{Version: 1, ID: launch.ID, Attempt: a.Ref, Epoch: -1,
				Hosted: &hostedCreate{Command: rand.Text(), Thread: rand.Text()}}
			if raw, err := readOwnerFile(c.local.predecessor(a.Ref)); err != nil || json.Unmarshal(raw, &journal.Epoch) != nil || journal.Epoch < 0 {
				return result(contract.CodeStateConflict)
			}
		}
		saved := journal.Hosted
		release, code := acquire(root, suite.Hat, suite.Origin)
		if code != contract.CodeOK {
			return result(code)
		}
		defer release()
		env, err := t3.Discover(ctx, base, cwd)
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
		statusCmd, _ := commandFor("seat.status")
		validate := func() ([]byte, Reply) {
			current, cfg, err := c.writeTarget(ctx, run.cmd, optionalString(root), "", nil)
			if err != nil || current.store.tuple() != suite || current.bearer != run.bearer {
				return nil, result(contract.CodeStateConflict)
			}
			status, err := callTarget(ctx, statusCmd, Request{Query: map[string]string{"seat": intent.Seat}}, current.dst, current.bearer)
			var data seatData
			if err != nil || status.Code != contract.CodeOK || json.Unmarshal(status.Data, &data) != nil {
				return nil, result(contract.CodeCouldNotCheck)
			}
			view := data.Seat
			if !fresh && view.State == "uncertain" {
				view.State = "starting"
			}
			if view.ID != intent.Seat || view.Backend != "hosted" || view.Provider != provider || view.Bound != "" ||
				dispatchFence(view, launch.ID, journal.Epoch) != contract.CodeOK || view.Launch.Mode != intent.Mode || launch.Mode != intent.Mode {
				return nil, result(contract.CodeStateConflict)
			}
			account, err := user.LookupId(strconv.Itoa(os.Geteuid()))
			if cfg.LaunchAccount != nil {
				account, err = user.Lookup(*cfg.LaunchAccount)
			}
			if err != nil {
				return nil, result(contract.CodeCouldNotCheck)
			}
			fingerprint := sha256Hex(jsonValue(struct{ Account, UID string }{account.Username, account.Uid}))
			if saved.Target != "" && saved.Target != fingerprint {
				return nil, result(contract.CodeStateConflict)
			}
			instance, err := env.SelectProvider(ctx, credential, view.Provider, model)
			if err != nil {
				return nil, rpcResult(err, false)
			}
			payload, _ := t3.EncodeCreate(t3.CreateInput{CommandID: saved.Command, ThreadID: saved.Thread, ProjectID: project,
				Title:          launcher.SeatTitle(view.Project, view.Role, view.Machine, view.ID),
				ModelSelection: t3.ModelSelection{InstanceID: instance, Model: model}})
			digest := sha256Hex(payload)
			if saved.Request != "" && saved.Request != digest {
				return nil, result(contract.CodeRetryKeyReused)
			}
			saved.Environment, saved.Target, saved.Request = env.ID(), fingerprint, digest
			return payload, Reply{}
		}
		if _, refusal := validate(); refusal.Code != "" {
			return refusal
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
		payload, refusal := validate()
		if refusal.Code != "" {
			return refusal
		}
		if _, err = env.Launch(ctx, credential, saved.Thread, payload); err != nil {
			return rpcResult(err, false)
		}
		published("hosted_reply")
		if _, err = env.Lookup(ctx, credential, saved.Thread); err != nil {
			return rpcResult(err, true)
		}
		return result(contract.CodeOK)
	}
}

func hostedReply(run *writeRun, code contract.Code, timedOut bool) Reply {
	refusal := &contract.Refusal{Code: code, RetryAfter: map[contract.Code]int{contract.CodeBusy: 1}[code]}
	if code == rePairRequired {
		refusal.Code = contract.CodeUnauthenticated
	}
	if timedOut {
		refusal.WithData(map[string]string{"reason": "timeout"})
	}
	reply := withAttempt(localReply(run.attempt.Operation, refusal), run.cmd, run.attempt.Ref, false)
	if text := (map[contract.Code]string{rePairRequired: "Re-pair with T3.",
		contract.CodeVersionUnsupported: "Check that T3 supports orchestration protocol 2."})[code]; text != "" {
		var envelope map[string]json.RawMessage
		_ = json.Unmarshal(reply.Raw, &envelope)
		envelope["code"], envelope["next_step"] = jsonValue(code), jsonValue(map[string]string{"text": text, "command": reply.Command})
		reply.Raw = jsonValue(envelope)
	}
	return reply
}
