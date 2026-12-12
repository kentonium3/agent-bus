//go:build linux || darwin

package cli

import (
	"cmp"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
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

var hostedResumeHook func(context.Context, *writeRun, string, string, seatLaunch, launchJournal, t3.Environment, t3.Credential) Reply

type hostedCreateInputs func(context.Context, *Local, seatView, t3.Environment, t3.Credential) (project, model string, err error)

func InstallNativeHostedCreate(
	acquire func(root, hat, origin string) (func() error, contract.Code),
	load func(root, hat, origin, environment string) (string, time.Time, contract.Code),
	enableLifecycle bool,
) {
	installHostedCreate("", "", "", nil, acquire, load, nativeHostedCreateInputs, enableLifecycle)
}

func installHostedCreate(suiteRoot, base, cwd string, checkpoint func(string),
	acquire func(root, hat, origin string) (func() error, contract.Code),
	load func(root, hat, origin, environment string) (string, time.Time, contract.Code),
	inputs hostedCreateInputs, enableLifecycle bool,
) {
	crashPoint = checkpoint
	binding := new(t3.OriginBinding)
	hostedLookup := func(ctx context.Context, root string, suite ProvisioningTuple, journal launchJournal,
		probe func(t3.Environment, t3.Credential)) {
		if journal.Hosted == nil {
			return
		}
		release, code := acquire(cmp.Or(root, suiteRoot), suite.Hat, suite.Origin)
		if code != contract.CodeOK {
			return
		}
		defer release()
		env, err := binding.Discover(ctx, base, cwd)
		if err != nil || env.ID() != journal.Hosted.Environment {
			return
		}
		bearer, expiry, code := load(cmp.Or(root, suiteRoot), suite.Hat, suite.Origin, env.ID())
		credential, err := t3.NewCredential(env.ID(), bearer, [2]string{t3.ReadGrant, t3.OperateGrant}, expiry)
		if code != contract.CodeOK || err != nil {
			return
		}
		probe(env, credential)
	}
	hostedProbe = hostedLookup
	if !enableLifecycle {
		return
	}
	hostedEvidenceHook = func(ctx context.Context, root string, suite ProvisioningTuple, journal launchJournal, interrupt, redeemed bool) (string, launcher.Observation) {
		dispatch, observation := "unknown", launcher.Unknown
		if journal.HostedTurn != nil || !interrupt && redeemed {
			hostedLookup(ctx, root, suite, journal, func(env t3.Environment, credential t3.Credential) {
				dispatch, observation = hostedEvidence(ctx, env, credential, journal, interrupt, redeemed)
			})
		}
		return dispatch, observation
	}
	hostedCreateHook = func(ctx context.Context, run *writeRun, root string, intent startIntent, launch seatLaunch) Reply {
		c, a, suite, root := run.client, &run.attempt, run.store.tuple(), cmp.Or(root, suiteRoot)
		result := func(code contract.Code) Reply { return hostedReply(run, code, false) }
		resume := intent.Mode == "resume"
		if resume {
			if hostedResumeHook == nil || hostedAttachHook == nil {
				return result(contract.CodeStateConflict)
			}
			deadline, cancel := context.WithDeadline(ctx, launch.Deadline)
			defer cancel()
			ctx = deadline
		}
		rpcResult := func(err error, lookup bool) Reply {
			if guidance, ok := errors.AsType[hostedCreateGuidance](err); ok {
				return hostedNextStep(result(guidance.code), guidance.text, guidance.command)
			}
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
		lock := c.lockLaunch
		if resume {
			lock = func(id string) (string, func(), error) { return c.lockEvidence(ctx, id) }
		}
		path, unlock, err := lock(launch.ID)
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
		if resume {
			return hostedResumeHook(ctx, run, path, intent.Seat, launch, journal, env, credential)
		}
		var project, model, provider, workspace, settings string
		var dedicated []t3.DedicatedProvider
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
			if !core.HostedLaunchAllowed(runtime.GOOS, view.Provider) {
				return nil, contract.Refuse(contract.CodeStateConflict)
			}
			if !fresh && view.State == "uncertain" {
				view.State = "starting"
			}
			if view.ID != intent.Seat || view.Backend != "hosted" || view.Bound != "" ||
				dispatchFence(view, launch.ID, journal.Epoch) != contract.CodeOK || view.Launch.Mode != intent.Mode || launch.Mode != intent.Mode {
				return nil, contract.Refuse(contract.CodeStateConflict)
			}
			if instance == "" {
				provider, workspace = view.Provider, view.Workspace
				project, model, err = inputs(ctx, c.local, view, env, credential)
				if err != nil {
					return nil, err
				}
				if hostedPreallow && provider == "claude_code" {
					settings, err = writeClaudePreallow(c.local)
					if err != nil {
						return nil, err
					}
					dedicated = []t3.DedicatedProvider{{ID: claudePreallowInstance, LaunchArgs: claudePreallowArgs(settings)}}
				}
				instance, err = env.SelectProvider(ctx, credential, view.Provider, model, dedicated...)
				if err != nil {
					return nil, err
				}
			} else if view.Provider != provider || view.Workspace != workspace {
				return nil, contract.Refuse(contract.CodeStateConflict)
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
		claimed, err := hostedClaim(ctx, run, intent.Seat, journal)
		if err != nil {
			return result(contract.CodeOutcomeUnknown)
		}
		if claimed.Code != contract.CodeOK {
			return result(claimed.Code)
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
		projection, err := env.Lookup(ctx, credential, saved.Thread)
		if err != nil {
			return rpcResult(err, true)
		}
		// A journaled turn already fences redispatch above. Any live run here belongs to other work.
		if attach != nil && slices.ContainsFunc(projection.Runs, func(run t3.Run) bool { return !run.Terminal() }) {
			return result(contract.CodeStateConflict)
		}
		if attach != nil {
			if err := attach(ctx, run, path, intent.Seat, launch, &journal, env, credential); err != nil {
				return rpcResult(err, false)
			}
		}
		return result(contract.CodeOK)
	}
}

const hostedConfigFile = "hosted.json"

type localHostedConfig struct {
	Models map[string]string `json:"models"`
}

func readHostedConfig(path string) (localHostedConfig, *contract.Refusal) {
	raw, err := platform.ReadOwnerFile(path)
	var config localHostedConfig
	switch {
	case errors.Is(err, os.ErrNotExist):
		config.Models = make(map[string]string)
	case err != nil:
		return localHostedConfig{}, unsafeLocation("config")
	case json.Unmarshal(raw, &config) != nil || config.Models == nil:
		return localHostedConfig{}, contract.Refuse(contract.CodeRecordCorrupt)
	}
	return config, nil
}

type hostedCreateGuidance struct {
	code          contract.Code
	text, command string
}

func (e hostedCreateGuidance) Error() string { return contract.Message(e.code) }

func nativeHostedCreateInputs(ctx context.Context, local *Local, seat seatView, env t3.Environment, credential t3.Credential) (string, string, error) {
	config, refusal := readHostedConfig(filepath.Join(local.configDir, hostedConfigFile))
	if refusal != nil {
		return "", "", refusal
	}
	model := config.Models[seat.Provider]
	if model == "" {
		return "", "", hostedCreateGuidance{contract.CodePrerequisiteMissing, "Set the hosted model for the seat provider.",
			"agent-bus hosted pair --model " + seat.Provider + "=<model>"}
	}
	projects, err := env.Projects(ctx, credential)
	if err != nil {
		return "", "", err
	}
	if projects == nil {
		return "", "", t3.ResponseInvalid
	}
	project := hostedProject(seat.Workspace, projects)
	if project == "" {
		return "", "", hostedCreateGuidance{code: contract.CodeChoiceRequired, text: "Create or select a T3 project for " + seat.Workspace + "."}
	}
	return project, model, nil
}

func hostedProject(workspace string, projects []t3.Project) string {
	if !filepath.IsAbs(workspace) {
		return ""
	}
	workspace = filepath.Clean(workspace)
	var match string
	for _, project := range projects {
		if filepath.IsAbs(project.WorkspaceRoot) && filepath.Clean(project.WorkspaceRoot) == workspace {
			if match != "" || project.ID == "" {
				return ""
			}
			match = project.ID
		}
	}
	return match
}

func hostedNextStep(reply Reply, text, command string) Reply {
	var envelope map[string]json.RawMessage
	_ = json.Unmarshal(reply.Raw, &envelope)
	envelope["next_step"] = jsonValue(struct {
		Text    string  `json:"text"`
		Command *string `json:"command"`
	}{text, optionalString(command)})
	reply.Raw, reply.Command = jsonValue(envelope), command
	return reply
}

func hostedReply(run *writeRun, code contract.Code, timedOut bool, successData ...map[string]json.RawMessage) Reply {
	refusal := &contract.Refusal{Code: code, RetryAfter: map[contract.Code]int{contract.CodeBusy: 1}[code]}
	if code == contract.CodeOK && len(successData) != 0 {
		return localReply(run.attempt.Operation, refusal.WithData(successData[0]))
	}
	if timedOut {
		refusal.WithData(map[string]string{"reason": "timeout"})
	}
	reply := withAttempt(localReply(run.attempt.Operation, refusal), run.cmd, run.attempt.Ref, false)
	if code == contract.CodeVersionUnsupported {
		return hostedNextStep(reply, "Check that T3 supports orchestration protocol 2.", reply.Command)
	}
	return reply
}
