//go:build hostedintegration && (linux || darwin)

package main

import (
	"cmp"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/clockwire"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/install"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// TestHostedLive runs only on Kent's go. The harness deletes nothing: Kent revokes, stops T3 and removes the base.
func TestHostedLive(t *testing.T) {
	base, environment, credential, dir, private, code, thread := hostedBase{}, t3.Environment{}, t3.Credential{}, "", "", "", ""
	evidence := hostedEvidence{Machine: os.Getenv("AGENT_BUS_4E1_MACHINE"), Accounts: map[string]string{}}
	ctx, _ := hostedRun(t, func(verify context.Context) {
		if environment.ID() == "" {
			return
		}
		// HTTP 400/401/403 share one refusal, so rejection is proven by contrast with the same Lookup and bearer.
		before := error(t3.ProjectionMissing)
		if thread != "" {
			_, before = environment.Lookup(verify, credential, thread)
		}
		revoked, _ := readHostedTTY(verify, os.Stdin, "Revoke any unused grant and the session in the dedicated T3, leaving it running. Type revoked: ")
		pinned, err := base.witness(verify)
		evidence.GrantResolved = revoked == "revoked"
		matched, result := evidence.GrantResolved && err == nil && pinned == environment, "teardown_pending_operator_readback"
		if matched && before == nil {
			_, err = environment.Lookup(verify, credential, thread)
			evidence.BearerRejected = err == t3.AuthRefused
		}
		if matched && (credential.AccessToken() == "" || evidence.BearerRejected) {
			removed, _ := readHostedTTY(verify, os.Stdin, "Stop the dedicated T3 and remove the base. Type removed: ")
			_, err := os.Lstat(base.path)
			evidence.BaseGone, result = removed == "removed" && os.IsNotExist(err), "teardown_incomplete"
		}
		if !evidence.GrantResolved || !evidence.BearerRejected || !evidence.BaseGone {
			t.Error(result)
		}
		captures := map[string]string{"argv": strings.Join(os.Args, "\x00"), "env": strings.Join(os.Environ(), "\x00")}
		for _, channel := range hostedCaptureChannels[2:] {
			paths, err := filepath.Glob(cmp.Or(map[string]string{"controller_log": filepath.Join(private, "suite-*", "controller-log-*")}[channel], filepath.Join(dir, channel)))
			for i := 0; i < len(paths) && err == nil; i++ {
				data, readErr := platform.ReadOwnerFile(paths[i])
				paths[i], err = string(data), readErr
			}
			if err == nil && len(paths) > 0 {
				captures[channel] = strings.Join(paths, "\x00")
			}
		}
		failure := writeHostedEvidence(dir, evidence, captures, code, credential.AccessToken())
		must(t, failure == "", failure)
	})
	if reason := hostedLivePrerequisite(ctx); reason != "" {
		t.Skip(reason)
	}
	controller := os.Getenv("AGENT_BUS_4E1_CONTROLLER")
	parent := hostedValue(filepath.EvalSymlinks(os.Getenv("AGENT_BUS_4E1_EVIDENCE_PARENT")))(t)
	must(t, hostedSymbol.MatchString(evidence.Machine) && filepath.IsAbs(controller) && filepath.IsAbs(parent) &&
		!strings.HasPrefix(parent+"/", hostedModuleRoot()+"/"), "live_parameters_refused")
	selected, providers := strings.Split(cmp.Or(os.Getenv("AGENT_BUS_4E1_PROVIDERS"), "claude_code,codex"), ","), []hostedProvider{}
	for _, p := range hostedProviders {
		if prefix := "AGENT_BUS_4E1_" + strings.ToUpper(p.driver); slices.Contains(selected, p.driver) {
			p.model, p.instance, evidence.Accounts[p.driver] = os.Getenv(prefix+"_MODEL"), os.Getenv(prefix+"_INSTANCE"), os.Getenv(prefix+"_ACCOUNT")
			must(t, p.model != "" && p.instance != "" && hostedSymbol.MatchString(evidence.Accounts[p.driver]), "live_parameters_refused")
			providers = append(providers, p)
		}
	}
	dir = hostedValue(os.MkdirTemp(parent, "hosted-evidence-"))(t)
	private = hostedValue(os.MkdirTemp(parent, "hosted-private-"))(t)
	base = hostedValue(newHostedBase(parent))(t)
	must(t, hostedValue(readHostedTTY(ctx, os.Stdin, "Start the pinned T3 with --base-dir "+base.path+" and sign in. Private captures go in "+dir+". Type ready: "))(t) == "ready", "setup_unconfirmed")
	project := hostedValue(readHostedTTY(ctx, os.Stdin, "Create a disposable project in the dedicated T3 and type its id: "))(t) // the project can only exist once the base does
	must(t, hostedProjectID.MatchString(project), "live_parameters_refused")
	environment = hostedValue(base.witness(ctx))(t)
	code = hostedValue(readHostedTTY(ctx, os.Stdin, "Run t3 pair for the dedicated base with read and operate scopes, then type its code: "))(t)
	credential = hostedValue(environment.Exchange(ctx, code))(t)
	t.Cleanup(func() { hostedLoad = install.LoadT3Pairing })
	hostedLoad = func(root, hat, origin, id string) (string, time.Time, contract.Code) {
		if current, _ := base.witness(ctx); current != environment {
			return "", time.Time{}, contract.CodeStateConflict
		}
		return install.LoadT3Pairing(root, hat, origin, id)
	}
	for _, p := range providers {
		suite := hostedValue(os.MkdirTemp(private, "suite-"))(t)
		s := (&hostedSuite{t: t, ctx: ctx, dir: suite, hostedProvider: p, base: base.path, environment: environment, credential: credential, stop: func() {},
			root: filepath.Join(suite, "root"), candidate: controller, release: controller, key: filepath.Join(suite, "key"), childLog: filepath.Join(suite, "children"),
			state: filepath.Join(suite, "agent-bus"), clock: clockwire.Wire(suite), now: time.Now().UTC().Truncate(time.Millisecond),
			env: []string{"HOME=" + suite, "XDG_CONFIG_HOME=" + suite, "XDG_STATE_HOME=" + suite, "PATH=" + os.Getenv("PATH")}}).provision("127.0.0.1", nil)
		must(t, install.PublishT3Pairing(s.root, "", "", func() (string, string, time.Time, contract.Code) {
			return environment.ID(), credential.AccessToken(), credential.ExpiresAt, contract.CodeOK
		}, func() (string, contract.Code) {
			return hostedValue(base.witness(ctx))(t).ID(), contract.CodeOK
		}) == contract.CodeOK, "pairing_publication_refused")
		s.reserveHostedAttempt(nil)
		evidence.Rows = append(evidence.Rows, hostedEvidenceRow{Provider: p.driver, Checkpoint: "create", Outcome: contract.CodeOutcomeUnknown})
		evidence.Rows = append(evidence.Rows[:len(evidence.Rows)-1], s.providerSequence(ctx, p, project)...)
		thread, _ = s.launchPayload()
		s.stop()
	}
	must(t, len(evidence.Rows) == 8, "both_providers_required")
}
