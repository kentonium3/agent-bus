//go:build hostedintegration && (linux || darwin)

package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"maps"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/api"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/clockwire"
	"github.com/kentonium3/agent-bus/internal/contracttest/fixture"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/core"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/hostedtransport/t3double"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/install"
	"github.com/kentonium3/agent-bus/internal/launcher"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

// Workers run the CLI, or explicit attempt recovery, with the hosted hook installed.
func TestMain(m *testing.M) {
	args := os.Args
	if len(args) < 6 || args[1] != "--hosted-worker" {
		os.Exit(m.Run())
	}
	installHostedWorker(context.Background(), args[2], args[3], func(stage string) {
		if stage == args[4] {
			_, _ = os.Stdout.WriteString(stage)
			time.Sleep(15 * time.Second)
			os.Exit(125)
		}
	})
	if args[5] != "replay" {
		os.Exit(run(args[5:], nil, os.Stdout, os.Stderr, commandMain, attachMain))
	}
	if local, err := cli.DefaultLocal(); err == nil {
		if reply, err := cli.NewClient(local, commandClock).ReplayAttempt(context.Background(), args[6]); err == nil {
			fmt.Println(string(reply.Raw))
			os.Exit(contract.ExitCode(reply.Code))
		}
	}
	os.Exit(125)
}

func installHostedWorker(ctx context.Context, root, base string, checkpoint func(string)) {
	cli.InstallHostedCreate(root, base, "", checkpoint, func(root, hat, origin string) (func() error, contract.Code) {
		if ctx.Err() != nil {
			return nil, contract.CodeCouldNotCheck
		}
		_, _, release, err := install.AcquireHostedFeature(root, hat, origin)
		if refusal, ok := errors.AsType[*contract.Refusal](err); ok {
			return nil, refusal.Code
		}
		if err != nil {
			return nil, contract.CodeCouldNotCheck
		}
		return release, contract.CodeOK
	}, hostedLoad)
}

type hostedProvider struct{ driver, model, instance string }

var hostedProviders = [...]hostedProvider{{"claude_code", "claude-model", "claude-instance"}, {"codex", "codex-model", "codex-instance"}}
var hostedLoad = install.LoadT3Pairing

type hostedRunMode bool

const (
	hostedOfflineRun hostedRunMode = false
	hostedLiveRun    hostedRunMode = true
)

func hostedRunDeadlines(now, outer time.Time, mode hostedRunMode) (work, teardown time.Time) {
	runCap := 15 * time.Minute
	if mode == hostedLiveRun {
		runCap = 120 * time.Minute
	}
	teardown = now.Add(runCap)
	if cutoff := outer.Add(-time.Second); !outer.IsZero() && cutoff.Before(teardown) {
		teardown = cutoff
	}
	return teardown.Add(-2 * time.Minute), teardown
}

// hostedRun reserves the last two minutes for verification, even after a signal.
func hostedRun(t *testing.T, mode hostedRunMode, verify func(context.Context)) (context.Context, context.CancelFunc) {
	signals, stop := signal.NotifyContext(t.Context(), syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT)
	outer, _ := t.Deadline()
	work, deadline := hostedRunDeadlines(time.Now(), outer, mode)
	ctx, cancel := context.WithDeadline(signals, work)
	t.Cleanup(func() {
		cancel()
		defer stop()
		verifyCtx, end := context.WithDeadline(context.Background(), deadline)
		defer end()
		verify(verifyCtx)
	})
	return ctx, cancel
}

// providerSequence replays one primed, owned attempt in a paired suite. Its
// callers run serially because the tagged CLI and transport hooks are global.
func (s *hostedSuite) providerSequence(ctx context.Context, p hostedProvider, project string) []hostedEvidenceRow {
	t := s.t
	instance, err := s.environment.SelectProvider(ctx, s.credential, p.driver, p.model)
	must(t, err == nil && instance != "" && instance == p.instance && project != "", "select refused")

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	client := cli.NewClient(cli.NewLocal(s.state, s.state), commandClock)
	// Match the private transport decoder by its structural type.
	type launchReply = struct {
		ThreadID   string
		Projection t3.Projection
		Resumed    *bool
		Sequence   json.RawMessage
	}
	var create *launchReply
	var thread string
	trips, armed := 0, false
	previous := t3.BeforeLaunchWrite
	defer func() { t3.BeforeLaunchWrite = previous }()
	t3.BeforeLaunchWrite = func(payload []byte, reply *launchReply) error {
		if armed {
			trips++
			return t3.RPCError{Kind: t3.Unavailable, MayHaveWritten: false}
		}
		var input t3.CreateInput
		if json.Unmarshal(payload, &input) != nil || input.ModelSelection != (t3.ModelSelection{InstanceID: instance, Model: p.model}) ||
			input.ProjectID != project || input.ThreadID == "" {
			return contract.Refuse(contract.CodeStateConflict)
		}
		thread, create = input.ThreadID, reply
		return nil
	}
	replay := func(want contract.Code) {
		installHostedWorker(ctx, s.root, s.base, nil)
		reply, err := client.ReplayAttempt(ctx, s.attemptRef)
		must(t, err == nil && reply.Code == want && string(reply.Attempt) == strconv.Quote(s.attemptRef), "provider attempt outcome: "+string(want))
		must(t, s.double == nil || s.double.CleanText(string(reply.Raw)+s.double.RequestLog()), "provider reply and request log canary")
	}
	if f := s.double; f != nil {
		armed = true
		replay(contract.CodeCouldNotCheck)
		must(t, trips == 1 && f.Counts().Launch == 0 && f.Counts().Threads == 0, "tripwire positive control")
		trips, armed = 0, false
	}
	replay(contract.CodeOK)
	projection, err := s.environment.Lookup(ctx, s.credential, thread)
	// Match the double's projection and first launch result using this row's thread ID.
	empty := t3.Projection{Messages: []struct{}{}, Runs: []t3.Run{}}
	empty.Thread.ID = thread
	empty.Thread.ArchivedAt = json.RawMessage("null")
	must(t, err == nil && thread != "" && reflect.DeepEqual(projection, empty) && create != nil &&
		reflect.DeepEqual(*create, launchReply{ThreadID: thread, Projection: empty, Resumed: new(bool)}), "create or exact lookup shape")
	armed = true
	if s.double != nil {
		s.double.SetProjects(t3double.Project{ID: project + "-changed", WorkspaceRoot: s.dir})
	} else {
		// Compare with a different retained digest without changing the live project.
		path := filepath.Join(s.state, "launches", s.launchID+".journal")
		body := s.read(path)
		journal := hostedDecode[map[string]json.RawMessage](t, body)
		create := hostedDecode[map[string]json.RawMessage](t, journal["hosted_create"])
		create["request_sha256"] = json.RawMessage(strconv.Quote(strings.Repeat("0", 64)))
		journal["hosted_create"] = hostedValue(json.Marshal(create))(t)
		must(t, os.WriteFile(path, hostedValue(json.Marshal(journal))(t), 0600) == nil, "changed request digest")
		defer func() { must(t, os.WriteFile(path, body, 0600) == nil, "restore request digest") }()
	}
	replay(contract.CodeRetryKeyReused)
	must(t, trips == 0, "changed payload reached the write")
	return []hostedEvidenceRow{
		{Provider: p.driver, Checkpoint: "select", Outcome: contract.CodeOK, Match: true},
		{Provider: p.driver, Checkpoint: "create", Outcome: contract.CodeOK, Match: true, Threads: 1},
		{Provider: p.driver, Checkpoint: "lookup", Outcome: contract.CodeOK, Match: true, Threads: 1},
		{Provider: p.driver, Checkpoint: "changed_payload", Outcome: contract.CodeRetryKeyReused, Dedup: true},
	}
}

func requireHostedExecutables(t *testing.T) {
	t.Helper()
	if os.Getenv("AGENT_BUS_4D_CANDIDATE_BIN") == "" || os.Getenv("AGENT_BUS_4D_PRODUCT_BIN") == "" {
		t.Skip("managed fixture executables missing: set AGENT_BUS_4D_CANDIDATE_BIN and AGENT_BUS_4D_PRODUCT_BIN")
	}
}

func TestHostedProviderSequence(t *testing.T) {
	requireHostedExecutables(t)
	var work context.Context
	ctx, cancel := hostedRun(t, hostedOfflineRun, func(verify context.Context) {
		outer, outerOK := t.Deadline()
		end, endOK := verify.Deadline()
		cutoff, workOK := work.Deadline()
		must(t, work.Err() != nil && verify.Err() == nil && endOK && workOK &&
			end.Sub(cutoff) == 2*time.Minute && (!outerOK || end.Before(outer)), "teardown has a fresh deadline before test timeout")
	})
	work = ctx
	for _, p := range hostedProviders {
		t.Run(p.driver, func(t *testing.T) {
			f := t3double.New(nil)
			s := newHostedSuiteContext(t, ctx, p, f)
			s.reserveFixture(nil)
			processLog := hostedValue(os.CreateTemp(s.dir, "provider-log-"))(t)
			previous := log.Writer()
			log.SetOutput(processLog)
			defer func() { log.SetOutput(previous); _ = processLog.Close() }()
			s.providerSequence(ctx, p, managedProject)
			_, payload := s.launchPayload()
			s.effects(1, 1, 2, payload)
			s.stop()
			must(t, f.CleanText(string(s.read(processLog.Name()))+string(s.read(s.requestLog))+f.RequestLog()), "process, controller and request log canaries")
		})
	}
	cmd := exec.CommandContext(ctx, "/bin/sleep", "60")
	cmd.WaitDelay = 2 * time.Second
	wait := startHostedChild(t, cmd, cancel)
	cancel()
	_, killed := errors.AsType[*exec.ExitError](wait())
	must(t, killed && cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == -1, "canceled child reaped")
}

func TestHostedCreateVector(t *testing.T) {
	for _, vector := range []struct {
		id   string
		test func(*testing.T, hostedProvider)
	}{
		{"hc-hosted-transport-pairing", hostedTransportRows}, {"hc-hosted-pairing-restore", hostedRestoreRows},
		{"hc-launch-lost-reply", hostedLostRows}, {"hc-launch-lookup-reopen", hostedLookupRows},
		{"hc-hosted-create-closed-control", hostedClosedRows}, {"hc-hosted-create-open-control", hostedOpenRows},
		{"hc-hosted-origin-mismatch", hostedOriginRows},
	} {
		t.Run(vector.id, func(t *testing.T) {
			if vector.id == "hc-hosted-pairing-restore" || vector.id == "hc-hosted-create-closed-control" {
				requireHostedExecutables(t)
			} else if vector.id != "hc-hosted-transport-pairing" && os.Getenv("AGENT_BUS_4D_CANDIDATE_BIN") == "" {
				t.Skip("managed fixture executable missing")
			}
			for _, p := range hostedProviders {
				if vector.id == "hc-hosted-create-closed-control" && p.driver != "codex" {
					continue
				}
				t.Run(strings.TrimSuffix(p.driver, "_code"), func(t *testing.T) { vector.test(t, p) })
			}
		})
	}
}

func hostedOriginRows(t *testing.T, p hostedProvider) {
	s := newHostedSuite(t, p, t3double.New(nil))
	s.reserveFixture(nil)
	installHostedWorker(s.ctx, s.root, s.base, nil)
	client := cli.NewClient(cli.NewLocal(s.state, s.state), commandClock)
	replay := func(want contract.Code) {
		t.Helper()
		reply, err := client.ReplayAttempt(s.ctx, s.attemptRef)
		must(t, err == nil && reply.Code == want, "origin replay outcome "+string(want))
	}
	replay(contract.CodeOK)
	original := s.double.Counts()
	must(t, original.Launch == 1 && original.Threads == 1 && s.double.CredentialRequests() > 0,
		"matching origin received an authenticated create")

	replacement := t3double.New(nil)
	t.Cleanup(replacement.Close)
	must(t, replacement.EnvironmentID() == s.double.EnvironmentID() && replacement.Origin() != s.double.Origin() &&
		replacement.WriteRuntime(s.base, "userdata") == nil, "publish same environment at another origin")
	replay(contract.CodeStateConflict)
	must(t, replacement.CredentialRequests() == 0 && replacement.Counts().Launch == 0 &&
		len(replacement.TurnTexts()) == 0 && s.double.Counts() == original, "origin refusal sent no credential or write")

	must(t, s.double.WriteRuntime(s.base, "userdata") == nil, "restore the bound origin")
	replay(contract.CodeOK)
	must(t, s.double.Counts().Threads == 1, "matching origin retained the original thread")
}

func hostedTransportRows(t *testing.T, p hostedProvider) {
	for _, row := range []struct {
		name, host, scheme              string
		source, probes                  int
		fault                           t3double.Action
		stale, fallback, refused, proxy bool
	}{
		{name: "explicit", probes: 1}, {name: "worktree", source: 1, probes: 1},
		{name: "environment", source: 2, probes: 1}, {name: "home", source: 3, probes: 1},
		{name: "selected-base-exhaustion", stale: true, refused: true}, {name: "hostname", host: "xx", refused: true},
		{name: "non-loopback", host: net.IPv4bcast.String(), refused: true}, {name: "https", scheme: "https", refused: true},
		{name: "stale", probes: 1, stale: true, fallback: true}, {name: "failed-origin", probes: 2, fallback: true, fault: t3double.Action{Status: 503}},
		{name: "malformed-descriptor", probes: 1, refused: true, fault: t3double.Action{Body: `{"environment":{"environmentId":"nested"}}`}},
		{name: "redirect", probes: 1, refused: true, fault: t3double.Action{Mode: "redirect"}},
		{name: "http-bound", probes: 1, refused: true, fault: t3double.Action{Body: `{"environmentId":"fixture"}` + strings.Repeat(" ", 16<<20)}},
		{name: "proxy", probes: 1, proxy: true},
	} {
		t.Run(row.name, func(t *testing.T) {
			f := hostedDouble("descriptor", func(f *t3double.Fixture) t3double.Action {
				return map[bool]t3double.Action{true: row.fault}[f.Counts().Descriptor == 1]
			})
			cwd, home, base, shadow := t.TempDir(), t.TempDir(), f.Base(t), t3double.New(nil)
			defer shadow.Close()
			sources := []string{base, filepath.Join(cwd, ".t3"), t.TempDir(), filepath.Join(home, ".t3")}
			t.Setenv("HOME", home)
			t.Setenv("T3CODE_HOME", map[bool]string{true: sources[2]}[row.source != 3])
			must(t, row.source > 1 || os.WriteFile(filepath.Join(cwd, ".git"), []byte("gitdir: repo/worktrees/fixture"), 0600) == nil, "worktree marker")
			for i, src := range sources {
				must(t, map[bool]*t3double.Fixture{true: f, false: shadow}[i == row.source].WriteRuntime(src, "userdata") == nil, "runtime setup")
			}
			address, _ := url.Parse(f.Origin())
			if row.host != "" {
				address.Host = net.JoinHostPort(row.host, address.Port())
			}
			address.Scheme = cmp.Or(row.scheme, address.Scheme)
			pid := map[bool]int{false: os.Getpid(), true: 1<<31 - 1}[row.stale]
			must(t, row.source != 0 || os.WriteFile(filepath.Join(base, "userdata", "server-runtime.json"),
				fmt.Appendf(nil, `{"version":1,"pid":%d,"origin":%q}`, pid, address), 0600) == nil, "runtime override")
			base = map[bool]string{true: base}[row.source == 0]
			must(t, !row.fallback || f.WriteRuntime(base, "dev") == nil, "fallback setup")
			// The proxy row points every proxy variable at a loopback listener, then requires that it accepted nothing.
			var proxy *net.TCPListener
			if row.proxy {
				proxy = hostedValue(net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)}))(t)
				defer proxy.Close()
				for _, name := range []string{"HTTP_PROXY", "http_proxy", "HTTPS_PROXY", "https_proxy", "ALL_PROXY", "all_proxy", "NO_PROXY", "no_proxy"} {
					t.Setenv(name, map[bool]string{true: "http://" + proxy.Addr().String()}[!strings.HasPrefix(strings.ToUpper(name), "NO_")])
				}
			}
			env, err := t3.Discover(t.Context(), base, cwd)
			direct := proxy == nil || proxy.SetDeadline(time.Now().Add(200*time.Millisecond)) == nil && func() bool {
				_, accepted := proxy.Accept()
				return errors.Is(accepted, os.ErrDeadlineExceeded)
			}()
			must(t, (!row.refused && err == nil && env.ID() == f.EnvironmentID() || row.refused && errors.Is(err, t3.DiscoveryRefused)) &&
				f.Counts().Descriptor == row.probes && shadow.Counts() == (t3double.Counts{}) && direct, "discovery, probe count or proxy connection")
		})
	}
	t.Run("cli-canary", func(t *testing.T) {
		f := t3double.New(nil)
		defer f.Close()
		for _, out := range []string{`{"code":%q}`, `{"code":"ok","detail":%q}`} {
			got, failure := cliOutcome(f, "start", fmt.Appendf(nil, out, f.Bearer()), nil, nil, contract.CodeOK)
			must(t, got == nil && failure != "" && f.CleanText(failure), "CLI canary fails the outcome without disclosure")
		}
	})
	hostedPairingRows(t, p)
	if os.Getenv("AGENT_BUS_4D_CANDIDATE_BIN") != "" {
		t.Run("stalled-worker", func(t *testing.T) {
			s := newHostedSuite(t, p, hostedDouble("launch-after-commit", func(*t3double.Fixture) t3double.Action { return t3double.Action{Mode: "stall"} }))
			s.reserveFixture(nil)
			s.call(s.worker, contract.CodeOutcomeUnknown, s.workerArgs("", s.startArgs(s.key)...)...)
			s.effects(1, 1, 0, nil)
		})
	}
}

func hostedPairingRows(t *testing.T, p hostedProvider) {
	ctx := t.Context()
	const issued, grants = "urn:ietf:params:oauth:token-type:access_token", t3.ReadGrant + " " + t3.OperateGrant
	wireDriver := map[string]string{"claude_code": "claudeAgent", "codex": "codex"}[p.driver]
	provider := fmt.Sprintf(`{"driver":%q,"instanceId":%q,"enabled":true,"installed":true,"status":"warning","availability":"available","models":[{"slug":%q}],"auth":{"status":"authenticated"}}`, wireDriver, p.instance, p.model)
	for _, row := range []struct {
		name, stage, old, replacement string
		action                        t3double.Action
		want                          error
	}{
		{"config", "", "", "", t3double.Action{}, nil},
		{"expired-code", "exchange", "", "", t3double.Action{Mode: "expired"}, t3.AuthRefused},
		{"bad-token-type", "exchange", "Bearer", "invalid", t3double.Action{}, t3.ResponseInvalid},
		{"bad-issued-type", "exchange", issued, "invalid", t3double.Action{}, t3.ResponseInvalid},
		{"bad-grants", "exchange", grants, t3.ReadGrant, t3double.Action{}, t3.ResponseInvalid},
		{"expired-lifetime", "exchange", `"expires_in":3600`, `"expires_in":0`, t3double.Action{}, t3.ResponseInvalid},
		{"overflow-lifetime", "exchange", `"expires_in":3600`, `"expires_in":9223372036854775807`, t3double.Action{}, t3.ResponseInvalid},
		{"401", "upgrade", "", "", t3double.Action{Status: 401}, t3.AuthRefused},
		{"426", "upgrade", "", "", t3double.Action{Status: 426}, t3.VersionUnsupported},
		{"config-deadline", "config", "", "", t3double.Action{Mode: "stall"}, t3.TimedOut},
		{"ws-bound", "config", "]}", "]}" + strings.Repeat(" ", 16<<20), t3double.Action{}, t3.ResponseInvalid},
		{"different-config-environment", "config", "fixture-environment", "other-environment", t3double.Action{}, t3.EnvironmentChanged},
		{"missing-provider", "config", provider, "", t3double.Action{}, t3.ProviderMissing},
		{"disabled-provider", "config", `"enabled":true`, `"enabled":false`, t3double.Action{}, t3.ProviderDisabled},
		{"uninstalled-provider", "config", `"installed":true`, `"installed":false`, t3double.Action{}, t3.Unavailable},
		{"error-provider", "config", "warning", "error", t3double.Action{}, t3.Unavailable},
		{"unavailable-provider", "config", `"available"`, `"unavailable"`, t3double.Action{}, t3.Unavailable},
		{"ambiguous-provider", "config", provider, provider + "," + strings.Replace(provider, p.instance, p.instance+"-other", 1), t3double.Action{}, t3.ProviderAmbiguous},
		{"signed-out-provider", "config", "authenticated", "unauthenticated", t3double.Action{}, t3.ProviderSignedOut},
		{"unknown-auth", "config", "authenticated", "unknown", t3double.Action{}, t3.Unavailable},
		{"create-only-reply", "launch-after-commit", "", "", t3double.Action{Body: `{"_tag":"Success","value":{"threadId":"fixture-thread","projection":{"thread":{"id":"fixture-thread"},"messages":[],"runs":[]},"resumed":false,"sequence":1}}`}, t3.ResponseInvalid},
		{"stalled-launch", "launch-after-commit", "", "", t3double.Action{Mode: "stall"}, t3.TimedOut},
	} {
		t.Run(row.name, func(t *testing.T) {
			f := hostedDouble(row.stage, func(f *t3double.Fixture) t3double.Action {
				body := fmt.Sprintf(`{"access_token":%q,"issued_token_type":%q,"token_type":"Bearer","expires_in":3600,"scope":%q}`, f.Bearer(), issued, grants)
				if row.stage == "config" {
					body = fmt.Sprintf(`{"_tag":"Success","value":{"environment":{"environmentId":%q},"providers":[%s]}}`, f.EnvironmentID(), provider)
				}
				return map[bool]t3double.Action{true: row.action, false: {Body: strings.Replace(body, row.old, row.replacement, 1)}}[row.old == ""]
			})
			env, err := t3.Discover(ctx, f.Base(t), "")
			must(t, err == nil && env.ID() == f.EnvironmentID(), "exchange discovery")
			before := time.Now()
			credential, err := env.Exchange(ctx, f.Code())
			if row.stage == "exchange" {
				must(t, errors.Is(err, row.want) && f.Counts().Exchange == 1 && f.Counts().Upgrade == 0, "exchange refusal")
				return
			}
			must(t, err == nil && credential.EnvironmentID == env.ID() && credential.Scopes() == [2]string{t3.ReadGrant, t3.OperateGrant} &&
				!credential.ExpiresAt.Before(before.Add(time.Hour)) && !credential.ExpiresAt.After(time.Now().Add(time.Hour)), "exchange binding or expiry")
			descriptors := f.Counts().Descriptor
			id, err := env.SelectProvider(ctx, credential, p.driver, p.model)
			must(t, f.CleanText(fmt.Sprintf("%+v %+v %v", credential, struct{ t3.Credential }{credential}, err)+f.RequestLog()), "credential capture")
			counts := f.Counts()
			if row.stage == "launch-after-commit" {
				must(t, err == nil && id == p.instance, "pre-create config")
				data, err := t3.EncodeCreate(t3.CreateInput{CommandID: "fixture-command", ThreadID: "fixture-thread", ProjectID: "fixture-project",
					Title: "Fixture", ModelSelection: t3.ModelSelection{InstanceID: id, Model: p.model}})
				launch, cancel := context.WithTimeout(ctx, 2*time.Second)
				defer cancel()
				launchErr := env.Launch(launch, credential, "fixture-thread", func(context.Context) ([]byte, error) { return data, nil })
				rpc, ok := errors.AsType[t3.RPCError](launchErr)
				counts = f.Counts()
				must(t, err == nil && ok && rpc.MayHaveWritten && errors.Is(launchErr, row.want) &&
					counts.Launch == 1 && counts.Threads == 1 && counts.Projection == 0 && f.LastLaunchMatches(data), "create reply or uncertainty")
				return
			}
			must(t, errors.Is(err, row.want) && (id == p.instance) == (row.want == nil) && counts.Upgrade == 1 && counts.Protocol2 == 1 &&
				counts.Descriptor == descriptors+1 && counts.Launch == 0, "config result or upgrade count")
			if row.want == nil {
				_, expired := t3.NewCredential(env.ID(), credential.AccessToken(), credential.Scopes(), before)
				credential.EnvironmentID = "other-environment"
				_, unbound := env.SelectProvider(ctx, credential, p.driver, p.model)
				_, reused := env.Exchange(ctx, f.Code())
				must(t, errors.Is(expired, t3.Expired) && errors.Is(unbound, t3.EnvironmentChanged) && errors.Is(reused, t3.AuthRefused) &&
					f.Counts().Exchange == 2 && f.Counts().Upgrade == 1, "binding, expiry or single-use refusal")
			}
		})
	}
}

func must(t *testing.T, ok bool, evidence string) {
	t.Helper()
	if !ok {
		t.Fatal(evidence)
	}
}

// hostedValue(f())(t) fails the test when f returns an error.
func hostedValue[T any](v T, err error) func(*testing.T) T {
	return func(t *testing.T) T {
		t.Helper()
		must(t, err == nil, "fixture operation failed")
		return v
	}
}

func hostedDecode[T any](t *testing.T, data []byte) T {
	var value T
	must(t, json.Unmarshal(data, &value) == nil, "fixture response did not decode")
	return value
}

func hostedDouble(stage string, action func(*t3double.Fixture) t3double.Action) *t3double.Fixture {
	var f *t3double.Fixture
	f = t3double.New(func(at string) t3double.Action {
		if at == stage {
			return action(f)
		}
		return t3double.Action{}
	})
	return f
}

const (
	managedHat, managedSeat, managedProject = "fixture", "fixture-seat", "fixture-project"
	managedRole, managedMachine, managedKey = "worker", "fixture-machine", "fixture-managed-create"
	managedDigest                           = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
)

// hostedSuite is one isolated controller suite with a provisioned hosted seat.
type hostedSuite struct {
	t *testing.T
	hostedProvider
	live                                                                                                                bool
	baseBearer                                                                                                          string
	workspace                                                                                                           string
	dir, root, state, base, candidate, release, worker, childLog, key, origin, bearer, requestLog, launchID, attemptRef string
	controllerLogs                                                                                                      *[]string
	double                                                                                                              *t3double.Fixture
	clock                                                                                                               clockwire.Wire
	now, deadline                                                                                                       time.Time
	client                                                                                                              *http.Client
	env                                                                                                                 []string
	scope                                                                                                               []any
	stop                                                                                                                func()
	running                                                                                                             bool
	environment                                                                                                         t3.Environment
	credential                                                                                                          t3.Credential
	ctx                                                                                                                 context.Context
}

func newHostedSuite(t *testing.T, p hostedProvider, double *t3double.Fixture) *hostedSuite {
	return newHostedSuiteContext(t, t.Context(), p, double)
}

func newHostedSuiteContext(t *testing.T, ctx context.Context, p hostedProvider, double *t3double.Fixture) *hostedSuite {
	dir, err := filepath.EvalSymlinks(t.TempDir())
	must(t, err == nil, "private fixture directory")
	s := newHostedSuiteIn(t, ctx, p, dir, os.Getenv("AGENT_BUS_4D_CANDIDATE_BIN"), os.Getenv("AGENT_BUS_4D_PRODUCT_BIN"))
	s.double, s.base, s.worker = double, double.Base(t), hostedValue(os.Executable())(t)
	double.SetProjects(t3double.Project{ID: managedProject, WorkspaceRoot: s.workspace})
	s.clock = clockwire.Wire(t.TempDir())
	s.env = append(s.env, clockwire.Env+"="+string(s.clock))
	host, _, err := net.SplitHostPort(strings.TrimPrefix(double.Origin(), "http://"))
	return s.provision(host, err)
}

func newHostedSuiteIn(t *testing.T, ctx context.Context, p hostedProvider, dir, candidate, release string) *hostedSuite {
	must(t, os.Chmod(dir, 0700) == nil, "private fixture directory")
	return &hostedSuite{t: t, ctx: ctx, dir: dir, workspace: dir, hostedProvider: p, stop: func() {}, root: filepath.Join(dir, "root"),
		candidate: candidate, release: release, key: filepath.Join(dir, "key"), childLog: filepath.Join(dir, "children"),
		state: filepath.Join(dir, "agent-bus"), clock: clockwire.Wire(dir), now: time.Now().UTC().Truncate(time.Millisecond),
		env: []string{"HOME=" + dir, "XDG_CONFIG_HOME=" + dir, "XDG_STATE_HOME=" + dir, "PATH=" + os.Getenv("PATH")}}
}

func (s *hostedSuite) provision(host string, err error) *hostedSuite {
	t, dir, p := s.t, s.dir, s.hostedProvider
	listen, release, listenErr := fixture.FreeAddr(host)
	must(t, filepath.IsAbs(s.candidate) && filepath.IsAbs(s.release) && s.clock.Mark(clockwire.Time, s.now) == nil && err == nil && listenErr == nil, "executables, logical time or socket")
	must(t, release() == nil, "release fixture socket")
	s.origin = "https://" + listen
	s.attemptRef = fmt.Sprintf("%x", sha256.Sum256([]byte("seat.start\x00"+s.origin+"\x00"+managedSeat+"\x00"+managedKey)))[:16]
	strict := filepath.Join(dir, "target")
	must(t, os.WriteFile(strict, []byte("#!/bin/sh\nprintf 'call\\n' >> \"${0%/*}/children\"\nexit 2\n"), 0700) == nil &&
		os.WriteFile(s.childLog, nil, 0600) == nil && os.WriteFile(s.key, []byte(managedKey+"\n"), 0600) == nil, "fixture target and key")
	s.call(s.candidate, contract.CodeOK, "controller", "configure", "--hat", managedHat, "--origin", s.origin, "--listen", listen)
	s.call(s.candidate, contract.CodeOK, "controller", "configure", "--hosted-backend", "on", "--hosted-program", strict, "--hosted-home", dir)
	trustPath := fixture.TrustRootPath(s.root)
	trust := hostedValue(fixture.ReadTrustRoot(s.root))(t)
	s.bearer = hostedValue(fixture.ReadOperatorBearer(s.root))(t)
	must(t, fixture.InstallOperator(cli.NewLocal(s.state, s.state), s.origin, managedHat, managedMachine, trustPath, strict, s.bearer, trust) == nil, "operator install")
	s.client = hostedValue(fixture.HostedClient(trust))(t)
	t.Cleanup(s.client.CloseIdleConnections)
	// The seat's role has the limit and capacity its export stated before
	// these became admin settings. Built in, a role takes one session, and a
	// new start beside the seat's earlier session would be told to wait.
	settings := adminsettings.Default(managedHat)
	settings.Projects = map[string]adminsettings.Project{managedProject: {
		RoleLimits: map[string]int{managedRole: 4}, RoleCapacity: map[string]int{managedRole: 2}}}
	settingstest.Write(t, s.root, settings)
	must(t, s.hostedSeat().ApplyTimers(s.root) == nil, "hosted test timers")
	s.start(s.candidate)
	must(t, s.hostedSeat().Provision(func(path, key string, body map[string]any) []byte {
		if export, ok := body["export"].(map[string]any); s.live && ok {
			// Hosted attach reports readiness. Plan and publish share this export.
			if roles := export["roles"].([]fixture.ExportRole); !slices.Contains(roles[0].Grants, "observe") {
				roles[0].Grants = append(roles[0].Grants, "observe")
			}
		}
		return s.post(path, key, body)
	}) == nil, "provision hosted seat")
	config := fmt.Appendf(nil, `{"models":{%q:%q}}`, p.driver, p.model)
	must(t, os.WriteFile(filepath.Join(s.state, "hosted.json"), config, 0600) == nil, "fixture hosted model")
	if s.live {
		registration := filepath.Join(dir, "registration")
		s.call(s.candidate, contract.CodeOK, "identity", "issue", "--max-registrations", "1", "--expires-in-seconds", "120", "--secret-out", registration)
		s.call(s.candidate, contract.CodeOK, "identity", "register", "--registration-secret-file", registration, "--provider", p.driver, "--model", p.model)
		// Read only the suite-generated bearer for the live evidence scan.
		bearers := hostedValue(platform.ReadOwnerFile(filepath.Join(s.state, "bearers.json")))(t)
		s.baseBearer = hostedDecode[struct{ Base struct{ Bearer string } }](t, bearers).Base.Bearer
		must(t, s.baseBearer != "", "suite Base credential unavailable for evidence scan")
	}
	s.stop()
	return s
}

func (s *hostedSuite) hostedSeat() fixture.HostedSeat {
	seat := fixture.HostedSeat{Project: managedProject, Seat: managedSeat, Role: managedRole, Machine: managedMachine,
		Driver: s.driver, Workspace: s.workspace, Instructions: "Fixture"}
	if s.live {
		// Production requires an explicit policy value. This window is live test policy.
		seat.LaunchJoinSeconds = 300
	}
	if s.live && s.driver == "codex" {
		// Extend the live test policy for the operator's O3 queue release. Production uses the project's policy value.
		seat.RetirementSeconds = 600
	}
	return seat
}

func (s *hostedSuite) command(ctx context.Context, binary string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, binary, append(args, "--root", s.root, "--json")...)
	cmd.Env, cmd.Dir, cmd.WaitDelay = s.env, s.dir, 2*time.Second
	return cmd
}

func (s *hostedSuite) workerArgs(checkpoint string, args ...string) []string {
	return append([]string{"--hosted-worker", s.root, s.base, checkpoint}, args...)
}

func (s *hostedSuite) startArgs(key string) []string {
	return []string{"start", "--seat", managedSeat, "--new", "--retry-key-file", key}
}

func (s *hostedSuite) read(path string) []byte {
	file := hostedValue(os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0))(s.t)
	defer file.Close()
	return hostedValue(hostedReadCapture(file, hostedCaptureLimit))(s.t)
}

// cliOutcome scans both streams for fixture canaries when supplied, then checks the exit status and code.
// Failure diagnostics use only the case, expected code, and any recognized controller refusal code.
func cliOutcome(f *t3double.Fixture, name string, out, stderr []byte, err error, want contract.Code) (map[string]any, string) {
	var got map[string]any
	exit, failed := errors.AsType[*exec.ExitError](err)
	if (f == nil || f.CleanText(string(out)+string(stderr))) && json.Unmarshal(out, &got) == nil {
		if got["code"] == string(want) && (err == nil && contract.ExitCode(want) == 0 || failed && exit.ExitCode() == contract.ExitCode(want)) {
			return got, ""
		}
		if code, _ := got["code"].(string); name == "controller" && hostedRefusalCode(contract.Code(code)) {
			name += " " + code
		}
	}
	return nil, fmt.Sprintf("CLI %s outcome or capture, want %s", name, want)
}

func hostedRefusalCode(code contract.Code) (refused bool) {
	defer func() {
		if recover() != nil { // Status panics for codes outside the catalogue.
			refused = false
		}
	}()
	return contract.Status(code) == "refused"
}

func TestHostedLiveGuardRefusalSymbol(t *testing.T) {
	for _, row := range [][2]string{{"unsafe_location", "controller unsafe_location"}, {"synthetic-secret", "controller"}, {"ok", "controller"}} {
		out := fmt.Appendf(nil, `{"code":%q,"message":"synthetic-private-stdout"}`, row[0])
		_, failure := cliOutcome(nil, "controller", out, []byte("synthetic-private-stderr"), errors.New("synthetic failure"), contract.CodeOK)
		must(t, failure == "CLI "+row[1]+" outcome or capture, want ok", "controller failure contains only a recognized refusal code")
	}
}

// spawn starts a command and registers its reap. Its checker requires cliOutcome and, for a successful
// hosted worker, the exact success envelope.
func (s *hostedSuite) spawn(binary string, args ...string) func(contract.Code) []byte {
	t := s.t
	ctx, cancel := context.WithTimeout(s.ctx, 30*time.Second)
	t.Cleanup(cancel)
	cmd := s.command(ctx, binary, args...)
	var out, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &stderr
	wait := startHostedChild(t, cmd, cancel)
	return func(want contract.Code) []byte {
		t.Helper()
		err := wait()
		got, failure := cliOutcome(s.double, args[0], out.Bytes(), stderr.Bytes(), err, want)
		must(t, failure == "", failure)
		if want == contract.CodeOK && args[0] == "--hosted-worker" {
			expected := hostedDecode[map[string]any](t, contract.Envelope("seat.start", contract.Result{Code: contract.CodeOK}, s.attemptRef))
			expected["status"], expected["next_step"] = "ok", map[string]any{"text": contract.NextStepText(want), "command": "agent-bus start --attempt " + s.attemptRef}
			must(t, reflect.DeepEqual(got, expected), "exact hosted success envelope")
		}
		return out.Bytes()
	}
}

func startHostedChild(t *testing.T, cmd *exec.Cmd, cancel context.CancelFunc) func() error {
	must(t, cmd.Start() == nil, "start command")
	wait := sync.OnceValue(cmd.Wait)
	t.Cleanup(func() { cancel(); _ = wait() })
	return wait
}

func (s *hostedSuite) call(binary string, want contract.Code, args ...string) []byte {
	return s.spawn(binary, args...)(want)
}

// start runs a controller that only an explicit stop or the test cleanup ends.
func (s *hostedSuite) start(binary string) {
	t, done, stopped := s.t, make(chan struct{}), false
	cmd := s.command(context.Background(), binary, "controller", "run")
	file := hostedValue(os.CreateTemp(s.dir, "controller-log-"))(t)
	cmd.Stderr, s.requestLog = file, file.Name()
	must(t, fixture.StartServer(cmd, done, false) == nil, "controller start")
	if s.controllerLogs != nil {
		*s.controllerLogs = append(*s.controllerLogs, s.requestLog)
	}
	s.running, s.stop = true, func() {
		if !stopped {
			stopped, s.running = true, false
			reaped := make(chan error, 1)
			go func() { reaped <- fixture.StopServer(cmd, done) }()
			select {
			case err := <-reaped:
				closeErr := file.Close()
				must(t, err == nil && cmd.ProcessState.Success() && closeErr == nil, "controller reap")
			case <-time.After(5 * time.Second):
				_ = cmd.Process.Kill()
				_ = file.Close()
				t.Fatal("controller reap timed out")
			}
		}
	}
	t.Cleanup(s.stop)
	must(t, fixture.WaitReady(s.ctx, s.client, s.origin, done) == nil, "controller readiness")
}

func (s *hostedSuite) http(method, path, key, body string, want contract.Code, plant string) []byte {
	reply, err := fixture.SendBearer(s.ctx, s.client, s.origin, method, path, key, s.bearer, []byte(body), plant)
	must(s.t, err == nil && reply.Status == contract.HTTPStatus(want, 200) &&
		(plant != "" || hostedDecode[struct{ Code contract.Code }](s.t, reply.Body).Code == want), "HTTP outcome")
	return reply.Body
}

func (s *hostedSuite) post(path, key string, body map[string]any) []byte {
	body["schema_version"] = 1
	return s.http("POST", path, map[bool]string{true: "fixture-provision-" + key}[key != ""], string(hostedValue(json.Marshal(body))(s.t)), contract.CodeOK, "")
}

func (s *hostedSuite) pair(double *t3double.Fixture, base string) (env t3.Environment, credential t3.Credential) {
	code := install.PublishT3Pairing(s.root, "", "", func() (string, string, time.Time, contract.Code) {
		env = hostedValue(t3.Discover(s.ctx, base, ""))(s.t)
		credential = hostedValue(env.Exchange(s.ctx, double.Code()))(s.t)
		return env.ID(), credential.AccessToken(), credential.ExpiresAt, contract.CodeOK
	}, func() (string, contract.Code) {
		return hostedValue(t3.Discover(s.ctx, base, ""))(s.t).ID(), contract.CodeOK
	})
	must(s.t, code == contract.CodeOK, "pairing publication")
	return env, credential
}

func hostedStartBody(mode string) string {
	return fmt.Sprintf(`{"schema_version":1,"seat":%q,"mode":%q,"launch_proof_sha256":%q}`, managedSeat, mode, managedDigest)
}

type hostedStore struct {
	*storage.Tx
	membership, messaging *storage.Bucket
	seat                  map[string]any
	operator              string
}

// store runs one transaction on the stopped controller's store, with the seat record and operator principal decoded.
func (s *hostedSuite) store(write bool, fn func(hostedStore) error) {
	root, err := fixture.StoreRoot(s.dir, s.root, os.ErrNotExist)
	must(s.t, !s.running && err == nil, "stopped store root")
	st := hostedValue(storage.Open(root, api.Families(), storage.Options{ReadOnly: !write}))(s.t)
	err = map[bool]func(func(*storage.Tx) error) error{false: st.View, true: st.Update}[write](func(tx *storage.Tx) error {
		if write {
			tx.SetNow(s.now)
			tx.Change(storage.Change{By: "command", Name: "seat.start"})
		}
		rows := hostedStore{tx, st.Owner("membership").In(tx), st.Owner("messaging").In(tx), nil, ""}
		raw, found, err := rows.membership.Get("seats", []any{managedSeat})
		rows.operator = hostedValue(identity.New(st.Owner("identity"), nil, identity.Deps{}).OperatorID(tx))(s.t)
		must(s.t, err == nil && found, "read fixture seat")
		rows.seat = hostedDecode[map[string]any](s.t, raw)
		return fn(rows)
	})
	must(s.t, errors.Join(err, st.Close()) == nil, "stopped store fixture transaction")
}

func (s *hostedSuite) receipt(rows hostedStore) *storage.Reservation {
	saved, found, err := rows.Reservation(s.scope, managedKey)
	must(s.t, err == nil && found && saved.State == storage.ReceiptPending, "read fixture pending receipt")
	return saved
}

// reserveFixture pins the vacant seat's epoch through shipped CLI preflight.
// The isolated CLI home has no T3 descriptor, so preflight cannot dispatch.
func (s *hostedSuite) reserveFixture(seedMore func(hostedStore) error) {
	s.environment, s.credential = s.pair(s.double, s.base)
	s.reserveHostedAttempt(seedMore)
}

func (s *hostedSuite) reserveHostedAttempt(seedMore func(hostedStore) error) {
	s.start(s.candidate)
	s.call(s.candidate, contract.CodeCouldNotCheck, s.startArgs(s.key)...)
	epoch := hostedDecode[int](s.t, s.read(filepath.Join(s.state, platform.AttemptLocksDir, s.attemptRef+".base")))
	intent := hostedDecode[struct {
		Intent struct{ Body json.RawMessage }
	}](s.t, s.read(filepath.Join(s.state, "attempts", s.attemptRef+".json")))
	digest, err := contract.IntentSHA256("seat.start", []byte(hostedStartBody("new")))
	actual, actualErr := contract.IntentSHA256("seat.start", intent.Intent.Body)
	must(s.t, epoch == 0 && err == nil && actualErr == nil && digest == actual, "vacant hosted preflight and exact empty-input intent")
	s.stop()
	s.deadline = s.now.Add(time.Minute)
	s.store(s.driver == "codex" || seedMore != nil, func(rows hostedStore) error {
		seat := rows.seat
		s.scope = []any{"operator", rows.operator, managedSeat}
		if s.driver == "claude_code" {
			launch, _ := seat["reservation"].(map[string]any)
			s.launchID, _ = launch["launch_id"].(string)
			deadline, _ := launch["join_deadline"].(string)
			s.deadline = hostedValue(contract.ParseTime(deadline))(s.t)
			must(s.t, seat["state"] == "starting" && seat["backend"] == "hosted" && seat["hold"] == false &&
				contract.ValidLaunchID(s.launchID) && launch["launcher"] == rows.operator && launch["launch_proof_sha256"] == managedDigest &&
				s.receipt(rows).IntentSHA256 == digest, "open Claude preflight retained an owned pending start")
			if seedMore == nil {
				return nil
			}
			return seedMore(rows)
		}
		// Closed Codex only pins the CLI intent. Seed the pending receipt
		// needed to exercise recovery without enabling Codex admission.
		must(s.t, seat["state"] == "vacant" && seat["hold"] == false && seat["backend"] == "hosted", "starting state")
		s.launchID = s.id('l')
		launch := map[string]any{"launch_id": s.launchID, "conversation_ref": contract.NewConversationRef(), "mode": "new",
			"reserved_at": contract.FormatTime(s.now), "join_deadline": contract.FormatTime(s.deadline), "dispatch": "outstanding", "process": "unknown"}
		saved := hostedValue(json.Marshal(map[string]any{"seat": map[string]any{"id": managedSeat, "state": "starting", "reservation": launch}, "launch": launch, "current": nil}))(s.t)
		owned := maps.Clone(launch)
		owned["launcher"], owned["launch_proof_sha256"] = rows.operator, managedDigest
		seat["state"], seat["reservation"] = "starting", owned
		if err := errors.Join(rows.membership.PutRecord("seats", []any{managedSeat}, seat),
			rows.membership.PutIndex("deadlines", []any{uint64(s.deadline.UnixMilli()), core.RuleIntentDeadline, "seat:" + managedSeat}, nil),
			rows.ReservePending(s.scope, managedKey, storage.Reservation{Operation: "seat.start", Owner: "membership", IntentSHA256: digest,
				Result: storage.ReservedResult{Status: "ok", Code: "ok", HTTPStatus: 200, Data: saved}})); err != nil || seedMore == nil {
			return err
		}
		return seedMore(rows)
	})
	s.start(s.candidate)
}

func (s *hostedSuite) id(prefix byte) string {
	return hostedValue(contract.NewID(prefix))(s.t)
}

func (s *hostedSuite) launchIdentity() (command, thread string) {
	journal := hostedDecode[map[string]any](s.t, s.read(filepath.Join(s.state, "launches", s.launchID+".journal")))
	ids, _ := journal["hosted_create"].(map[string]any)
	command, _ = ids["command_id"].(string)
	thread, _ = ids["thread_id"].(string)
	must(s.t, journal["attempt"] == s.attemptRef && command != "" && thread != "", "retained launch identity")
	return command, thread
}

// launchPayload rebuilds the exact create payload from the retained launch journal.
func (s *hostedSuite) launchPayload() (string, []byte) {
	command, thread := s.launchIdentity()
	payload, err := t3.EncodeCreate(t3.CreateInput{CommandID: command, ThreadID: thread, ProjectID: managedProject,
		Title:          launcher.SeatTitle(managedProject, managedRole, managedMachine, managedSeat),
		ModelSelection: t3.ModelSelection{InstanceID: s.instance, Model: s.model}})
	return thread, hostedValue(payload, err)(s.t)
}

func (s *hostedSuite) effects(launches, threads, projections int, payload []byte) {
	n := s.double.Counts()
	must(s.t, n.Launch == launches && n.Threads == threads && n.Projection == projections &&
		(payload == nil || s.double.LastLaunchMatches(payload)), "launch, thread, projection or exact wire payload")
}

func (s *hostedSuite) putAgent(b *storage.Bucket, agent, base string) error {
	return b.PutRecord("agents", []any{agent}, map[string]any{"id": agent, "machine": managedMachine,
		"provider": s.driver, "base": base, "model": "fixture", "capabilities_declared": []string{}})
}

func hostedLostRows(t *testing.T, p hostedProvider) {
	for _, row := range []struct {
		name                     string
		kill, replay, concurrent bool
	}{
		{"valid-reply-attempt", true, true, false}, {"valid-reply-key", true, false, false},
		{"precommit-attempt", false, true, false}, {"precommit-key", false, false, false},
		{"concurrent-reopens", true, true, true},
	} {
		t.Run(row.name, func(t *testing.T) {
			s := newHostedSuite(t, p, hostedDouble("launch-before-commit", func(f *t3double.Fixture) t3double.Action {
				return map[bool]t3double.Action{true: {Mode: "drop"}}[!row.kill && f.Counts().Launch == 1]
			}))
			s.reserveFixture(nil)
			if row.kill {
				const point = "hosted_reply"
				cmd := s.command(t.Context(), s.worker, s.workerArgs(point, s.startArgs(s.key)...)...)
				pipe, err := cmd.StdoutPipe()
				must(t, err == nil && cmd.Start() == nil, "start checkpoint worker")
				t.Cleanup(func() { _, _ = cmd.Process.Kill(), cmd.Wait() })
				file, ok := pipe.(*os.File)
				must(t, ok && file.SetReadDeadline(time.Now().Add(30*time.Second)) == nil, "bounded checkpoint read")
				var marker [len(point)]byte
				_, err = io.ReadFull(pipe, marker[:])
				must(t, err == nil && string(marker[:]) == point && cmd.Process.Kill() == nil && cmd.Wait() != nil, "kill after reply and before lookup")
			} else {
				s.call(s.worker, contract.CodeOutcomeUnknown, s.workerArgs("", s.startArgs(s.key)...)...)
			}
			thread, payload := s.launchPayload()
			s.effects(1, map[bool]int{true: 1}[row.kill], 0, payload)
			reopens := [][]string{s.startArgs(s.key), s.startArgs(s.key)}[:map[bool]int{false: 1, true: 2}[row.concurrent]]
			if row.replay {
				reopens[0] = []string{"replay", s.attemptRef}
			}
			var waits []func(contract.Code) []byte
			for _, args := range reopens {
				waits = append(waits, s.spawn(s.worker, s.workerArgs("", args...)...))
			}
			for _, wait := range waits {
				wait(contract.CodeOK)
			}
			s.effects(1+len(reopens), 1, len(reopens), payload)
			projection, err := s.environment.Lookup(t.Context(), s.credential, thread)
			must(t, err == nil && projection.Thread.ID == thread && len(projection.Messages) == 0 && len(projection.Runs) == 0, "one original thread with zero messages or runs")
		})
	}
}

func hostedLookupRows(t *testing.T, p hostedProvider) {
	for _, row := range []string{"lookup-mismatch", "changed-payload", "changed-executable"} {
		t.Run(row, func(t *testing.T) {
			s := newHostedSuite(t, p, hostedDouble("projection", func(f *t3double.Fixture) t3double.Action {
				return map[bool]t3double.Action{true: {Body: `{"_tag":"Success","value":{"thread":{"id":"other-thread"},"messages":[],"runs":[]}}`}}[f.Counts().Projection == 1]
			}))
			var before []any
			s.reserveFixture(func(rows hostedStore) error {
				if row == "lookup-mismatch" {
					must(t, s.seedDelivery(rows) == nil, "seed pending delivery")
					before = s.pendingEvidence(rows, "starting")
				}
				return nil
			})
			s.call(s.worker, contract.CodeOutcomeUnknown, s.workerArgs("", s.startArgs(s.key)...)...)
			_, payload := s.launchPayload()
			s.effects(1, 1, 1, payload)
			attempt := hostedDecode[map[string]any](t, s.read(filepath.Join(s.state, "attempts", s.attemptRef+".json")))
			dispatch, _ := attempt["dispatch"].(map[string]any)
			must(t, attempt["state"] == "pending_reconciliation" && dispatch["state"] == "dispatching" && dispatch["launch_id"] == s.launchID, "durable uncertain attempt evidence")
			switch row {
			case "lookup-mismatch":
				command, _ := s.launchIdentity()
				before[0].(map[string]any)["hosted_create_claim"] = fmt.Sprintf("%x", sha256.Sum256([]byte(command)))
				ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
				defer cancel()
				must(t, s.clock.Mark(clockwire.Time, s.deadline) == nil && s.clock.Mark(clockwire.Sweep, s.deadline) == nil, "advance logical join deadline")
				_, err := s.clock.Wait(ctx, clockwire.Swept, s.deadline)
				must(t, err == nil, "join deadline swept")
				s.stop()
				s.store(false, func(rows hostedStore) error {
					must(t, reflect.DeepEqual(before, s.pendingEvidence(rows, "uncertain")), "retained reservation, receipt and deliveries")
					return nil
				})
			case "changed-payload":
				s.double.SetProjects(t3double.Project{ID: "different-project", WorkspaceRoot: s.dir})
				s.call(s.worker, contract.CodeRetryKeyReused, s.workerArgs("", "replay", s.attemptRef)...)
				s.effects(1, 1, 1, payload)
			case "changed-executable":
				copied := filepath.Join(t.TempDir(), "copied-worker")
				must(t, os.WriteFile(copied, s.read(s.worker), 0700) == nil, "copy executable")
				s.call(copied, contract.CodeOK, s.workerArgs("", "replay", s.attemptRef)...)
				s.effects(2, 1, 2, payload)
			}
		})
	}
}

func (s *hostedSuite) seedDelivery(rows hostedStore) error {
	b, member := rows.messaging, rows.membership
	agent, session, message, delivery := s.id('a'), s.id('s'), s.id('m'), s.id('d')
	return errors.Join(s.putAgent(member, agent, s.id('c')),
		member.PutRecord("sessions", []any{session}, map[string]any{"id": session, "agent": agent, "conversation_ref": contract.NewConversationRef(),
			"project": managedProject, "role": managedRole, "state": "idle", "presence": "idle", "restriction": "none", "incarnation": 1,
			"seat": nil, "lease_deadline": contract.FormatTime(s.deadline.Add(time.Minute)), "away_since": nil, "away_episode": 0, "retirement": nil, "returned_at": nil, "retire_deadline": nil}),
		b.PutRecord("messages", []any{uint64(1)}, map[string]any{"id": message, "sequence": 1, "conversation": managedProject, "kind": "note",
			"sender": core.MessageSender{Kind: "session", Agent: agent, Session: session, Role: managedRole}, "to": []string{session}, "recipients": []string{session},
			"subject": nil, "body": "Fixture delivery", "reply_to": nil, "outcome": nil, "work_ref": nil, "alert": nil, "intent_sha256": nil}),
		b.PutIndex("message_ids", []any{message}, 1),
		b.PutRecord("deliveries", []any{delivery}, map[string]any{"id": delivery, "message": map[string]any{"id": message, "sequence": 1},
			"recipient": session, "consumption": "pending", "handover": "not_handed", "effect_key": managedDigest, "claim": nil,
			"claim_epoch": 0, "handover_lease": nil, "handover_epoch": 0, "evidence": []any{}, "external_effect": nil}),
		b.PutIndex("inbox", []any{session, uint64(1), delivery}, nil))
}

func (s *hostedSuite) pendingEvidence(rows hostedStore, state string) []any {
	seat, receipt := rows.seat, s.receipt(rows)
	must(s.t, seat["state"] == state && seat["bound_session"] == nil && seat["hold"] == false, "persisted seat state")
	evidence := []any{seat["reservation"], receipt.Owner, receipt.IntentSHA256, receipt.Result}
	err := rows.messaging.Scan("deliveries", nil, func(key []any, raw []byte) error {
		must(s.t, hostedDecode[struct{ Consumption string }](s.t, raw).Consumption == "pending", "delivery remains pending")
		evidence = append(evidence, key[0], string(raw))
		return nil
	})
	must(s.t, err == nil && len(evidence) == 6, "one pending delivery in preservation baseline")
	return evidence
}

func hostedClosedRows(t *testing.T, p hostedProvider) {
	s := newHostedSuite(t, p, t3double.New(nil))
	s.store(true, func(rows hostedStore) error {
		b, seat := rows.membership, rows.seat
		agent, base, session, join, conversation := s.id('a'), s.id('c'), s.id('s'), s.id('j'), contract.NewConversationRef()
		seat["conversation_ref"] = conversation
		return errors.Join(b.PutRecord("seats", []any{managedSeat}, seat), s.putAgent(b, agent, base),
			b.PutRecord("sessions", []any{session}, map[string]any{"id": session, "agent": agent, "conversation_ref": conversation, "project": managedProject,
				"role": managedRole, "state": "gone", "presence": "idle", "restriction": "none", "incarnation": 1, "seat": managedSeat,
				"lease_deadline": contract.FormatTime(s.now.Add(-time.Second)), "away_since": nil, "away_episode": 0, "retirement": nil, "returned_at": nil, "retire_deadline": contract.FormatTime(s.now.Add(5 * time.Minute))}),
			b.PutRecord("join_intents", []any{join}, map[string]any{"id": join, "state": "joined", "principal": map[string]string{"agent": agent, "base": base},
				"conversation_ref": conversation, "hat": managedHat, "origin": s.origin, "scope": core.IntentScope{Project: managedProject, Role: managedRole},
				"presented_digest": nil, "approval": nil, "choices": []any{}, "deadline": contract.FormatTime(s.now), "launch_id": s.id('l'),
				"bearer_sha256": managedDigest, "session": session}))
	})
	noWrites := func(t *testing.T, before t3double.Counts) {
		_, err := os.Stat(filepath.Join(s.state, "launches"))
		must(t, os.IsNotExist(err) && len(s.read(s.childLog)) == 0 && s.double.Counts() == before, "zero local or hosted create side effects")
	}
	for _, controller := range []struct{ name, binary string }{{"clock", s.candidate}, {"release", s.release}} {
		s.start(controller.binary)
		for _, cell := range []string{"cli-new", "cli-resume", "http-new", "http-resume"} {
			t.Run(controller.name+"-"+cell, func(t *testing.T) {
				s.t = t
				client, mode, _ := strings.Cut(cell, "-")
				if client == "cli" {
					s.call(controller.binary, contract.CodeCouldNotCheck, "start", "--seat", managedSeat, "--"+mode)
				} else {
					s.http("POST", "seat/start", "fixture-closed-"+mode, hostedStartBody(mode), contract.CodeCouldNotCheck, "")
				}
				noWrites(t, t3double.Counts{})
			})
		}
		s.t = t
		s.stop()
		s.store(false, func(rows hostedStore) error {
			receipts, err := rows.Receipts("seat.start")
			must(t, err == nil && len(receipts) == 0 && rows.seat["state"] == "vacant" && rows.seat["reservation"] == nil, "closed admission left seat and receipts vacant")
			return nil
		})
	}
	const history, failed = "fixture-history-create", "fixture-failed-create"
	s.reserveFixture(func(rows hostedStore) error {
		saved := *s.receipt(rows)
		failure := saved
		failure.Result.Status, failure.Result.Code, failure.Result.HTTPStatus = "refused", "state_conflict", 409
		return errors.Join(rows.Reserve(s.scope, failed, failure), rows.Reserve(s.scope, history, saved))
	})
	must(t, hostedDecode[struct{ Replayed bool }](t, s.http("POST", "seat/start", history, hostedStartBody("new"), contract.CodeOK, "")).Replayed, "authenticated historical receipt replay")
	before := s.double.Counts()
	pending := hostedDecode[struct {
		Data struct {
			Owned  bool `json:"own_reservation"`
			Launch struct {
				ID string `json:"launch_id"`
			}
		}
	}](t, s.http("POST", "seat/start", managedKey, hostedStartBody("new"), contract.CodeBusy, ""))
	must(t, pending.Data.Owned && pending.Data.Launch.ID == s.launchID, "closed admission preserves ownership of a retained pending receipt")
	for _, row := range []struct {
		name, key string
		want      contract.Code
	}{
		{"unowned", "fixture-unowned-create", contract.CodeBusy}, {"failed", failed, contract.CodeStateConflict},
	} {
		t.Run(row.name, func(t *testing.T) {
			s.t = t
			key := filepath.Join(s.dir, row.name+"-key")
			must(t, os.WriteFile(key, []byte(row.key+"\n"), 0600) == nil, "control key")
			receipt := hostedDecode[map[string]any](t, s.call(s.worker, row.want, s.workerArgs("", s.startArgs(key)...)...))
			data, _ := receipt["data"].(map[string]any)
			must(t, (row.name != "unowned" || data["own_reservation"] == false) && (row.name != "failed" || receipt["replayed"] == true), "unowned or failed receipt evidence")
			noWrites(t, before)
		})
		s.t = t
	}
	t.Run("closed-retry", func(t *testing.T) {
		s.t = t
		// An owned receipt must not let the shipped retry create for closed Codex.
		// Pairing is already installed by reserveFixture. Make native discovery succeed.
		must(t, s.double.WriteRuntime(filepath.Join(s.dir, ".t3"), "userdata") == nil, "release CLI runtime setup")
		s.call(s.release, contract.CodeStateConflict, s.startArgs(s.key)...)
		want := before
		want.Descriptor++
		_, err := os.Stat(filepath.Join(s.state, "launches", s.launchID+".journal"))
		must(t, os.IsNotExist(err) && len(s.read(s.childLog)) == 0 && s.double.Counts() == want,
			"closed retry only discovers T3 and writes no dispatch journal or child log")
	})
	s.t = t
}

// hostedOpenRows guards against a fixture passing solely by seeding the reservation.
func hostedOpenRows(t *testing.T, p hostedProvider) {
	tagged := os.Getenv("AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN")
	must(t, filepath.IsAbs(tagged), "tagged candidate required")
	s := newHostedSuite(t, p, t3double.New(nil))
	s.environment, s.credential = s.pair(s.double, s.base)
	s.start(tagged)
	s.call(s.worker, contract.CodeOK, s.workerArgs("", s.startArgs(s.key)...)...)
	// The create-only worker leaves the reservation unredeemed. W1 requires
	// the controller to project that fact while still refusing direct evidence.
	step := model.HTTPStep{Method: http.MethodGet, Path: "/v1/seat/status", Auth: fmt.Appendf(nil, `{"literal":%q}`, s.bearer)}
	reply, err := fixture.SendHTTP(s.ctx, s.client, s.origin, &step, url.Values{"seat": {managedSeat}}.Encode(), false, nil, "")
	must(t, err == nil && reply.Status == http.StatusOK, "controller seat status")
	status := hostedDecode[struct {
		Code contract.Code
		Data struct {
			Seat struct {
				State       string
				HoldEpoch   uint64 `json:"hold_epoch"`
				Reservation struct {
					Launch   string `json:"launch_id"`
					Redeemed *bool
				}
			}
		}
	}](t, reply.Body)
	s.launchID = status.Data.Seat.Reservation.Launch
	must(t, status.Code == contract.CodeOK && status.Data.Seat.State == "starting" && s.launchID != "", "real start wrote its reservation")
	redeemed := status.Data.Seat.Reservation.Redeemed
	must(t, redeemed != nil && !*redeemed, "starting hosted reservation must project redeemed=false")
	report := hostedValue(json.Marshal(map[string]any{"schema_version": 1, "seat": managedSeat,
		"launch_id": s.launchID, "hold_epoch": status.Data.Seat.HoldEpoch, "process": "alive"}))(t)
	s.http("POST", "seat/report", "fixture-unredeemed-report", string(report), contract.CodeStateConflict, "")
	_, payload := s.launchPayload()
	s.effects(1, 1, 1, payload)
	must(t, len(s.read(s.childLog)) == 0, "hosted create launched no terminal child")
}

func TestHostedUnredeemedUncertainCloseout(t *testing.T) {
	requireHostedExecutables(t)
	// Skip only when a required fixture executable is absent.
	tagged := os.Getenv("AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN")
	if tagged == "" {
		t.Skip("managed fixture executable missing: set AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN")
	}

	// After the join deadline the controller must refuse forced evidence on
	// the unredeemed reservation and still let an operator stop release it.
	s := newHostedSuite(t, hostedProviders[0], t3double.New(nil))
	s.start(tagged)
	started := hostedDecode[struct {
		Data struct {
			Launch struct {
				ID       string `json:"launch_id"`
				Deadline string `json:"join_deadline"`
			}
		}
	}](t, s.http("POST", "seat/start", managedKey, hostedStartBody("new"), contract.CodeOK, ""))
	launch := started.Data.Launch
	deadline := hostedValue(contract.ParseTime(launch.Deadline))(t).Add(time.Millisecond)
	must(t, s.clock.Mark(clockwire.Time, deadline) == nil && s.clock.Mark(clockwire.Sweep, deadline) == nil, "advance logical join deadline")
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, err := s.clock.Wait(ctx, clockwire.Swept, deadline)
	must(t, err == nil, "join deadline swept (tagged controller needs contractclock)")

	step := model.HTTPStep{Method: http.MethodGet, Path: "/v1/seat/status", Auth: fmt.Appendf(nil, `{"literal":%q}`, s.bearer)}
	reply, err := fixture.SendHTTP(s.ctx, s.client, s.origin, &step, url.Values{"seat": {managedSeat}}.Encode(), false, nil, "")
	must(t, err == nil && reply.Status == http.StatusOK, "controller seat status")
	status := hostedDecode[struct {
		Code contract.Code
		Data struct {
			Seat struct {
				State       string
				HoldEpoch   uint64 `json:"hold_epoch"`
				Reservation struct {
					LaunchID string `json:"launch_id"`
					Redeemed *bool
				}
			}
		}
	}](t, reply.Body)
	seat := status.Data.Seat
	must(t, status.Code == contract.CodeOK && seat.State == "uncertain", "join deadline left the seat uncertain")
	reservation := seat.Reservation
	must(t, reservation.LaunchID != "" && reservation.LaunchID == launch.ID && reservation.Redeemed != nil && !*reservation.Redeemed,
		"uncertain seat must retain the reservation and explicitly project redeemed=false")
	report := fmt.Sprintf(`{"schema_version":1,"seat":%q,"launch_id":%q,"hold_epoch":%d,"process":"alive"}`, managedSeat, launch.ID, seat.HoldEpoch)
	s.http("POST", "seat/report", "fixture-uncertain-report", report, contract.CodeStateConflict, "")
	stop := hostedDecode[struct {
		Data struct {
			Seat struct {
				State       string
				Reservation *struct{}
			}
		}
	}](t, s.call(tagged, contract.CodeOK, "session", "stop", "--seat", managedSeat))
	must(t, stop.Data.Seat.State == "vacant" && stop.Data.Seat.Reservation == nil, "session stop releases the unredeemed uncertain seat")
}

func hostedRestoreRows(t *testing.T, p hostedProvider) {
	for _, row := range []struct {
		name       string
		checkpoint int
		rejected   contract.Code
	}{
		{"restore", 0, ""}, {"corrupt-pairing", 0, contract.CodeRecordCorrupt}, {"unsafe-pairing", 0, contract.CodeUnsafeLocation},
		{"pairing-invalidation", install.HostedRestorePairingInvalidated, ""}, {"database-published", install.HostedRestoreDatabasePublished, ""},
	} {
		t.Run(row.name, func(t *testing.T) {
			plants, unsafe, complete := row.name == "restore", row.rejected == contract.CodeUnsafeLocation, row.checkpoint == 0
			var echo atomic.Bool
			var logPlant atomic.Pointer[string]
			f := hostedDouble("config", func(f *t3double.Fixture) t3double.Action {
				if plant := logPlant.Load(); plant != nil {
					log.Print(*plant)
				}
				return map[bool]t3double.Action{true: {Body: fmt.Sprintf(`{"_tag":"Failure","cause":[{"_tag":"Fail","error":{"message":%q}}]}`, f.Bearer())}}[echo.Load()]
			})
			s := newHostedSuite(t, p, f)
			// The process logger is captured privately from before the first pairing through the final provider
			// selection; plants use their own buffers, and the complete clean capture is scanned at the end.
			var t3Log bytes.Buffer
			rowLog := log.Writer()
			log.SetOutput(&t3Log)
			defer log.SetOutput(rowLog)
			env, credential := s.pair(f, s.base)
			quiet := func(fn func()) string {
				var capture bytes.Buffer
				previous := log.Writer()
				log.SetOutput(&capture)
				defer log.SetOutput(previous)
				fn()
				return capture.String()
			}
			selectOld := func() bool {
				id, err := env.SelectProvider(t.Context(), credential, p.driver, p.model)
				return err == nil && id == p.instance
			}
			acceptOld := func() (ok bool) {
				t3Log.WriteString(quiet(func() { ok = selectOld() }))
				return ok
			}
			var refusal error
			echo.Store(true)
			t3Log.WriteString(quiet(func() { _, refusal = env.SelectProvider(t.Context(), credential, p.driver, p.model) }))
			echo.Store(false)
			_, _, wrongEnvironment := install.LoadT3Pairing(s.root, "", "", "other-environment")
			must(t, acceptOld() && refusal != nil && wrongEnvironment == contract.CodeStateConflict, "old bearer, synthetic upstream refusal or wrong-environment pairing")
			s.start(s.candidate)
			name := hostedDecode[struct{ Data struct{ Snapshot string } }](t, s.post("controller/snapshot", "", map[string]any{})).Data.Snapshot
			must(t, name != "" && filepath.Base(name) == name, "snapshot filename")
			s.collectStatus(plants)
			s.stop()
			source, leaf := filepath.Join(s.root, "snapshots", name), filepath.Join(s.root, "t3-pairing.json")
			db, bearer := filepath.Join(s.root, "store.db"), filepath.Join(s.root, "operator.bearer")
			if unsafe {
				must(t, os.Remove(leaf) == nil && os.MkdirAll(filepath.Join(leaf, "kept"), 0700) == nil, "prepare unsafe pairing leaf")
			} else if row.rejected != "" {
				must(t, os.WriteFile(leaf, []byte("{"), 0600) == nil, "prepare corrupt pairing leaf")
			}
			_, _, code := install.LoadT3Pairing(s.root, "", "", env.ID())
			must(t, row.rejected == "" || code == row.rejected, "reject pairing leaf before restore")
			beforeDB, beforeBearer := s.read(db), s.read(bearer)
			// The confirmation binds the snapshot, its settings, the live store and the live settings; nil states absence.
			digest := func(raw []byte) *string { hash := fmt.Sprintf("%x", sha256.Sum256(raw)); return &hash }
			var snapshotSettings, liveSettings *string
			if member := hostedValue(migrate.ReadManifest(filepath.Dir(source), name))(t).AdminSettings.SHA256; member != "" {
				snapshotSettings = &member
			}
			if raw, err := os.ReadFile(filepath.Join(s.root, "admin-settings.json")); err == nil {
				liveSettings = digest(raw)
			}
			hashes := hostedValue(json.Marshal([4]*string{digest(s.read(source)), snapshotSettings, digest(beforeDB), liveSettings}))(t)
			interrupted, hook, stderr := errors.New("fixture restore interruption"), install.HostedRestoreCheckpoint, os.Stderr
			previous := *hook
			*hook = func(step int) error { return map[bool]error{true: interrupted}[step == row.checkpoint] }
			maintenance := hostedValue(os.CreateTemp(s.dir, "restore-log-"))(t)
			os.Stderr = maintenance
			t.Cleanup(func() { *hook, os.Stderr = previous, stderr })
			t.Setenv("XDG_STATE_HOME", s.dir)
			var reset install.ResetResult
			result, err := install.ControllerRestore(api.Families(), func(st *storage.Store, input install.ResetInput) (_ install.ResetResult, err error) {
				reset, err = api.Reset(st, input)
				return reset, err
			})(t.Context(), map[string]string{"root": s.root, "snapshot": name, "confirm": fmt.Sprintf("%x", sha256.Sum256(hashes))}, nil)
			os.Stderr = stderr
			must(t, maintenance.Close() == nil && (complete && err == nil && result.Code == contract.CodeOK || !complete && errors.Is(err, interrupted)) &&
				f.CleanText(fmt.Sprintf("%+v %+v", result, err)), "restore result")
			// The process logger: each plant enters log.Default inside the double's authenticated config
			// handler and is read back only through that capture; the clean read is the success and refusal log.
			s.scan("t3-process-log", plants, func(plant string) string {
				if plant == "" {
					must(t, acceptOld(), "collect T3 process log")
					return t3Log.String()
				}
				logPlant.Store(&plant)
				defer logPlant.Store(nil)
				return quiet(func() { must(t, selectOld(), "plant T3 process log") })
			})
			// The T3 request log renders only integer counters, so no string plant can reach it. Its own check
			// is that the reader observes each authenticated request, then a clean scan of what it rendered.
			for field := range reflect.TypeFor[t3double.Counts]().Fields() {
				must(t, field.Type.Kind() == reflect.Int, "T3 request log carries only counters")
			}
			var requestLog string
			for range 4 {
				observed := fmt.Sprintf("Config:%d ", f.Counts().Config+1)
				must(t, acceptOld(), "collect T3 request log")
				read := f.RequestLog()
				must(t, strings.Contains(read, observed), "T3 request log observed the request")
				requestLog += read
			}
			must(t, f.CleanText(requestLog), "clean collector t3-request-log")
			s.collectRestore(plants, source, maintenance.Name(), credential, refusal)
			published, afterBearer := row.checkpoint != install.HostedRestorePairingInvalidated, s.read(bearer)
			must(t, (!bytes.Equal(beforeDB, s.read(db))) == published && (!bytes.Equal(beforeBearer, afterBearer)) == complete &&
				(!complete || string(afterBearer) == reset.OperatorSecret+"\n"), "durable DB and operator publication boundary")
			_, leafErr := os.Lstat(leaf)
			must(t, unsafe && leafErr == nil || !unsafe && os.IsNotExist(leafErr), "restore pairing invalidation")
			must(t, !unsafe || bytes.Contains(s.read(maintenance.Name()), []byte(`"event":"pairing_invalidation_failed","code":"could_not_check"`)), "fixed pairing invalidation warning")
			if published {
				s.store(false, func(rows hostedStore) error {
					must(t, rows.operator == reset.OperatorID, "published database contains the new operator")
					return nil
				})
			}
			before := f.Counts()
			token, _, code := install.LoadT3Pairing(s.root, "", "", env.ID())
			must(t, token == "" && (code == contract.CodeRePairRequired || unsafe && code == contract.CodeUnsafeLocation) && f.Counts() == before && acceptOld(),
				"restored loader refuses before authenticated T3 I/O while the old bearer stays valid upstream")
			if plants {
				fresh := t3double.New(nil)
				newEnv, newCredential := s.pair(fresh, fresh.Base(t))
				id, err := newEnv.SelectProvider(t.Context(), newCredential, p.driver, p.model)
				must(t, err == nil && id == p.instance && newCredential.AccessToken() != credential.AccessToken(), "fresh pairing after restore")
				must(t, fresh.CleanText(t3Log.String()), "clean T3 process log for the fresh pairing")
			}
			must(t, f.CleanText(t3Log.String()), "clean T3 process log for the restore row")
		})
	}
}

// scan requires every canary form planted through a channel's real reader to be detected, then a clean capture.
func (s *hostedSuite) scan(channel string, plants bool, read func(plant string) string) {
	secrets := []string{s.double.Code(), s.double.Bearer(), s.bearer}
	if plants {
		for i, form := range hostedCanaryForms(secrets...) {
			must(s.t, hostedCaptureFailure(channel, read(form), true, secrets...) == channel+"_canary", fmt.Sprintf("collector %s missed form %d", channel, i))
		}
	}
	failure := hostedCaptureFailure(channel, read(""), true, secrets...)
	must(s.t, failure == "", failure)
}

func hostedCanaryForms(secrets ...string) []string {
	var forms []string
	for _, secret := range secrets {
		forms = append(forms, secret, fmt.Sprintf(`\u%04x%s`, secret[0], secret[1:]), fmt.Sprintf("%%%02X%s", secret[0], secret[1:]), base64.StdEncoding.EncodeToString([]byte(secret)))
	}
	return forms
}

func hostedCaptureFailure(channel, capture string, available bool, secrets ...string) string {
	if !available {
		return channel + "_unavailable"
	}
	if !t3double.CleanText(capture, secrets...) {
		return channel + "_canary"
	}
	return ""
}

func (s *hostedSuite) collectStatus(plants bool) {
	for _, channel := range []string{"cli-status", "stdout", "stderr", "runner-evidence"} {
		s.scan(channel, plants, func(plant string) string {
			script := map[bool]string{true: `cat >&2; exec "$@"`}[channel == "stderr"]
			cmd := s.command(s.t.Context(), "sh", "-c", cmp.Or(script, `cat; exec "$@"`), "fixture-status", s.candidate, "controller", "status")
			var stderr bytes.Buffer
			cmd.Stdin, cmd.Stderr = strings.NewReader(plant), &stderr
			out, err := cmd.Output()
			if channel == "runner-evidence" && err == nil {
				// Convert only a zero-exit producer's output, so a failed status cannot pass through the converter.
				convert := exec.CommandContext(s.t.Context(), "go", "tool", "test2json", "-p", "agent-bus-fixture")
				convert.Stdin = bytes.NewReader(out)
				out, err = convert.Output()
			}
			must(s.t, err == nil && (channel != "runner-evidence" || bytes.Contains(out, []byte(`"Action":"output"`))) &&
				(channel != "cli-status" || plant != "" || hostedDecode[struct{ Code contract.Code }](s.t, out).Code == contract.CodeOK), "status capture "+channel)
			return string(map[bool][]byte{true: stderr.Bytes(), false: out}[channel == "stderr"])
		})
	}
	s.scan("http-status", plants, func(plant string) string {
		return string(s.http("GET", "controller/status", "", "", contract.CodeOK, plant))
	})
}

func (s *hostedSuite) collectRestore(plants bool, snapshot, maintenanceLog string, credential t3.Credential, refusal error) {
	must(s.t, bytes.Contains(s.read(s.requestLog), []byte(`"event":"request"`)), "real controller request log")
	vectors := filepath.Join(s.t.TempDir(), "hosted.json")
	must(s.t, os.WriteFile(vectors, s.read("docs/design/slice-4-contracts/vectors/hosted.json"), 0600) == nil, "disposable frozen vector input")
	for channel, path := range map[string]string{"request-log": s.requestLog, "maintenance-log": maintenanceLog,
		"snapshot-db": snapshot, "snapshot-manifest": snapshot + ".manifest.json", "frozen-vectors": vectors} {
		s.scan(channel, plants, func(plant string) string {
			clean := s.read(path)
			defer func() { must(s.t, os.WriteFile(path, clean, 0600) == nil, "reset collector file") }()
			must(s.t, os.WriteFile(path, append(clean, plant...), 0600) == nil, "plant collector file")
			return string(s.read(path))
		})
	}
	s.scan("upstream-error", plants, func(plant string) string {
		return fmt.Sprintf("%+v", errors.Join(refusal, map[bool]error{true: errors.New(plant)}[plant != ""]))
	})
	s.scan("credential-format", plants, func(plant string) string {
		type embedded struct{ t3.Credential }
		return fmt.Sprintf("%+v %+v", credential, struct {
			Auth  embedded
			Plant string
		}{embedded{credential}, plant})
	})
}
