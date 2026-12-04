//go:build hostedintegration && (linux || darwin)

package main

import (
	"cmp"
	"context"
	"crypto/rand"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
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
		// Before any thread exists (an early failure), an absent ID still proves an authenticated read: a typed miss.
		probe, before := cmp.Or(thread, "4e1-teardown-probe-"+rand.Text()), error(t3.AuthRefused)
		if credential.AccessToken() != "" {
			if _, before = environment.Lookup(verify, credential, probe); before == t3.ProjectionMissing && thread == "" {
				before = nil
			}
		}
		revoked, _ := readHostedTTY(verify, os.Stdin, "Revoke any unused grant and the session in the dedicated T3, leaving it running. Type revoked: ")
		pinned, err := base.witness(verify)
		evidence.GrantResolved = revoked == "revoked"
		matched, result := evidence.GrantResolved && err == nil && pinned == environment, "teardown_pending_operator_readback"
		if matched && before == nil {
			_, err = environment.Lookup(verify, credential, probe)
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
			own := map[string]*os.File{"stdout": os.Stdout, "stderr": os.Stderr}[channel]
			for i := 0; i < len(paths) && err == nil; i++ {
				var data []byte
				if own == nil {
					data, err = platform.ReadOwnerFile(paths[i])
				} else {
					data, err = hostedReadOwnStream(paths[i], own) // the linked file must be this run's own stream
				}
				paths[i] = string(data)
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
	parent, err := filepath.EvalSymlinks(os.Getenv("AGENT_BUS_4E1_EVIDENCE_PARENT"))
	must(t, err == nil && hostedSymbol.MatchString(evidence.Machine) && filepath.IsAbs(controller) && hostedSafeParent(parent) && !hostedProtected(parent) &&
		!strings.HasPrefix(parent+"/", hostedModuleRoot()+"/"), "live_parameters_refused")
	selection := os.Getenv("AGENT_BUS_4E1_PROVIDERS")
	selected, providers := strings.Split(selection, ","), []hostedProvider{}
	for _, p := range hostedProviders {
		if prefix := "AGENT_BUS_4E1_" + strings.ToUpper(p.driver); selection == "" || slices.Contains(selected, p.driver) {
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
		s := newHostedSuiteIn(t, ctx, p, suite, controller, controller)
		s.base, s.environment, s.credential = base.path, environment, credential
		s.provision("127.0.0.1", nil)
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
	must(t, len(providers) == len(hostedProviders) && len(evidence.Rows) == 4*len(hostedProviders), "both_providers_required") // select, create, lookup, changed_payload per provider
}

// hostedReadOwnStream reads path through one descriptor, and only if that descriptor is this process's own stream.
func hostedReadOwnStream(path string, own *os.File) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	linked, err := f.Stat()
	mine, ownErr := own.Stat()
	if err = cmp.Or(err, ownErr); err == nil && !os.SameFile(linked, mine) {
		err = os.ErrInvalid
	}
	if err != nil {
		return nil, err
	}
	data, err := io.ReadAll(io.LimitReader(f, 64<<20+1))
	if err == nil && len(data) > 64<<20 {
		err = os.ErrInvalid // too large to scan whole: unavailable, never a partial scan
	}
	return data, err
}
