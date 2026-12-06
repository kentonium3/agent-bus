//go:build hostedintegration && (linux || darwin)

package cli_test

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/fixture"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/core"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/hostedtransport/t3double"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/install"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestHostedShippedRefusesAfterBootstrap(t *testing.T) {
	tagged, shipped := os.Getenv("AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN"), os.Getenv("AGENT_BUS_4D_PRODUCT_BIN")
	if tagged == "" || shipped == "" {
		t.Skip("AGENT_BUS_4E2A_TAGGED_CANDIDATE_BIN and AGENT_BUS_4D_PRODUCT_BIN are required for same-store refusal")
	}
	if !filepath.IsAbs(tagged) || !filepath.IsAbs(shipped) {
		t.Fatal("both agent-bus binary paths must be absolute")
	}
	for _, provider := range []struct{ driver, model string }{{"claude_code", "claude-model"}, {"codex", "codex-model"}} {
		t.Run(provider.driver, func(t *testing.T) {
			f, launch, conversation, handle := bootstrapHostedSeat(t, tagged, provider.driver, provider.model)
			thread := f.thread(launch)
			proof := string(f.readLocal("launches", launch, "proof"))
			var bearers struct {
				Base     struct{ Bearer string }
				Sessions []struct{ Session, Bearer string }
			}
			shippedMust(t, json.Unmarshal(f.readLocal("bearers.json"), &bearers))
			if len(proof) != 43 || bearers.Base.Bearer == "" || len(bearers.Sessions) != 1 ||
				bearers.Sessions[0].Bearer == "" || bearers.Sessions[0].Session == "" {
				t.Fatal("tagged attach did not write the private proof and bound session")
			}
			session := bearers.Sessions[0]
			confirm := map[string]any{"conversation_ref": conversation, "launch_id": launch,
				"launch_proof": proof, "channel_confirmation": "fresh"}
			var channel struct {
				ReadinessChallenge string `json:"readiness_challenge"`
			}
			shippedMust(t, json.Unmarshal(f.post("session/join", "fixture-tagged-confirm", session.Bearer, confirm, contract.CodeOK), &channel))
			if channel.ReadinessChallenge == "" {
				t.Fatal("tagged channel confirmation returned no challenge")
			}
			state := f.request(http.MethodGet, "seat/status?seat=fixture-seat", "", f.operator, nil, contract.CodeOK)
			var status struct {
				Seat struct {
					State     string
					Bound     string `json:"bound_session"`
					Readiness *core.ReadinessView
				}
			}
			shippedMust(t, json.Unmarshal(state, &status))
			if status.Seat.State != "ready" || status.Seat.Bound != session.Session {
				t.Fatal("tagged bootstrap did not leave the hosted seat ready and bound")
			}
			if status.Seat.Readiness != nil {
				t.Fatal("fresh confirmation did not clear the prior observation for the refusal control")
			}
			f.stop()
			f.withStore(false, func(_ *storage.Store, _ *storage.Tx, _ *storage.Bucket, seat map[string]any) error {
				reservation, _ := seat["reservation"].(map[string]any)
				if reservation["launch_id"] != launch || reservation["launch_proof_sha256"] != shippedHash(proof) {
					return errors.New("ready store did not contain the redeemed proof digest")
				}
				return nil
			})
			control := f.copyForTaggedControl()

			f.start(shipped)
			before := f.double.Counts()
			f.rejectAttachBody("session/join", "fixture-shipped-redeem", bearers.Base.Bearer, map[string]any{
				"conversation_ref": conversation, "launch_id": launch, "thread_id": thread, "attach_handle": handle,
				"bearer_sha256": shippedHash(strings.Repeat("S", 43))})
			f.rejectAttachBody("seat/report", "fixture-shipped-mint", f.operator, map[string]any{"seat": "fixture-seat",
				"launch_id": launch, "hold_epoch": 0, "thread_id": thread})
			const confirmKey = "fixture-shipped-confirm"
			// The closed launch binding returns a bare state_conflict.
			shippedConfirm := f.post("session/join", confirmKey, session.Bearer, confirm, contract.CodeStateConflict)
			if string(shippedConfirm) != "null" {
				t.Error("shipped confirmation should refuse without a reason payload")
			}

			id, err := contract.NewID('o')
			shippedMust(t, err)
			body := map[string]any{"schema_version": 1, "observation_id": id, "subject": "wake_readiness",
				"value": "ready", "observed_at": contract.FormatTime(time.Now()), "interval_seconds": 10}
			raw, err := json.Marshal(body)
			shippedMust(t, err)
			mac, err := core.LaunchReadinessConfirmation(shippedHash(proof), launch, session.Session, channel.ReadinessChallenge, raw)
			shippedMust(t, err)
			query := url.Values{"launch_id": {launch}, "launch_confirmation": {mac}, "launch_nonce": {channel.ReadinessChallenge}}
			readinessPath := "observation/report?" + query.Encode()
			_, applied := f.reportReadiness(readinessPath, session.Bearer, body)
			if applied {
				t.Fatal("shipped controller applied hosted readiness")
			}
			var start map[string]string
			shippedMust(t, json.Unmarshal(f.post("seat/start", "fixture-shipped-start", f.operator, map[string]any{
				"seat": "fixture-seat", "mode": "new", "launch_proof_sha256": shippedHash(""),
			}, contract.CodeCouldNotCheck), &start))
			if len(start) != 1 || start["seat"] != "fixture-seat" {
				t.Error("shipped start should refuse with only the occupied seat identifier")
			}
			f.call(shipped, nil, contract.CodeStateConflict, "session", "stop", "--seat", "fixture-seat")
			f.call(shipped, nil, contract.CodeCouldNotCheck, "start", "--seat", "fixture-seat", "--resume")
			f.rejectAttachBody("seat/report", "fixture-shipped-step", f.operator, map[string]any{"seat": "fixture-seat",
				"launch_id": launch, "hold_epoch": 0, "hosted_step": "arm"})
			if after := f.request(http.MethodGet, "seat/status?seat=fixture-seat", "", f.operator, nil, contract.CodeOK); string(after) != string(state) {
				t.Fatal("shipped lifecycle commands changed the ready seat")
			}

			if f.double.Counts() != before || len(f.double.TurnTexts()) != 1 {
				t.Fatal("shipped refusals caused T3 calls")
			}
			children, err := os.ReadFile(filepath.Join(f.home, "children"))
			shippedMust(t, err)
			if len(children) != 0 {
				t.Fatal("hosted commands invoked the fixture provider program")
			}
			f.stop()
			f.withStore(true, func(_ *storage.Store, tx *storage.Tx, membership *storage.Bucket, seat map[string]any) error {
				tx.SetNow(time.Now().UTC().Truncate(time.Millisecond))
				tx.Change(storage.Change{By: "command", Name: "session.stop"})
				seat["state"] = "uncertain"
				return membership.PutRecord("seats", []any{"fixture-seat"}, seat)
			})
			f.start(shipped)
			// Reconcile would normally run on an uncertain seat. A shipped status
			// returns it as-is and the shipped controller refuses the evidence.
			before = f.double.Counts()
			var projection struct {
				Data struct{ Seat struct{ State string } }
			}
			shippedMust(t, json.Unmarshal(f.call(shipped, nil, contract.CodeOK, "seat", "status", "--seat", "fixture-seat"), &projection))
			if projection.Data.Seat.State != "uncertain" || f.double.Counts() != before {
				t.Fatal("shipped status reconciled the uncertain hosted seat")
			}
			f.post("seat/report", "fixture-shipped-evidence", f.operator, map[string]any{"seat": "fixture-seat", "launch_id": launch,
				"hold_epoch": 0, "dispatch": "completed", "process": "absent"}, contract.CodeStateConflict)
			f.stop()

			control.start(tagged)
			// F1 resolved a1 known limit 14 on 2026-12-05: the redeemed proof
			// survives restart. Guard against both builds refusing on the same store.
			_, taggedApplied := control.reportReadiness(readinessPath, session.Bearer, body)
			if !taggedApplied {
				t.Error("tagged controller did not apply hosted readiness after restart")
			}
			control.post("session/join", confirmKey, session.Bearer, confirm, contract.CodeOK)
			control.stop()
		})
	}
}

// Bootstrap a real tagged controller with the explicitly installed attach hook.
func bootstrapHostedSeat(t *testing.T, tagged, driver, model string) (*shippedRefusalFixture, string, string, string) {
	f := newShippedRefusalFixture(t, tagged, driver)
	f.start(tagged)
	f.call(tagged, nil, contract.CodeOK, "identity", "issue", "--max-registrations", "1",
		"--expires-in-seconds", "120", "--secret-out", filepath.Join(f.home, "registration"))
	f.call(tagged, nil, contract.CodeOK, "identity", "register", "--registration-secret-file",
		filepath.Join(f.home, "registration"), "--provider", driver, "--model", model)
	f.stop()
	f.pair()
	f.start(tagged)

	worker := f.hostedCommandWorker(driver, model, "start", "--seat", "fixture-seat", "--new", "--retry-key-file", f.keyFile)
	if err := worker.Run(); err != nil {
		t.Fatalf("tagged start worker failed: %v", err)
	}
	var status struct {
		Seat struct {
			Reservation struct {
				Launch       string `json:"launch_id"`
				Conversation string `json:"conversation_ref"`
			}
		}
	}
	shippedMust(t, json.Unmarshal(f.request(http.MethodGet, "seat/status?seat=fixture-seat", "", f.operator, nil, contract.CodeOK), &status))
	launch, conversation := status.Seat.Reservation.Launch, status.Seat.Reservation.Conversation
	if launch == "" || conversation == "" {
		t.Fatal("tagged start did not reserve the hosted seat")
	}
	turns := f.double.TurnTexts()
	if f.double.Counts().Launch != 1 || len(turns) != 1 {
		t.Fatal("expected exactly one tagged create and one attach turn")
	}
	instruction, handle, ok := strings.Cut(turns[0], "\n")
	if !ok || len(handle) != 43 || !strings.Contains(instruction, "agent-bus hosted attach "+conversation+" "+launch) {
		t.Fatal("attach turn did not identify the reserved launch")
	}
	thread := f.thread(launch)
	controllerEnv := f.childEnv
	f.childEnv = append(f.childEnv, "T3CODE_THREAD_ID="+thread)
	f.call(tagged, strings.NewReader(handle+"\n"), contract.CodeOK, "hosted", "attach", conversation, launch)
	f.childEnv = controllerEnv
	return f, launch, conversation, handle
}

type shippedRefusalFixture struct {
	t                                           *testing.T
	ctx                                         context.Context
	home, root, origin, base, operator, keyFile string
	childEnv                                    []string
	client                                      *http.Client
	double                                      *t3double.Fixture
	stop                                        func()
}

const shippedStartKey = "fixture-hosted-start"

func (f *shippedRefusalFixture) copyForTaggedControl() shippedRefusalFixture {
	f.t.Helper()
	root, err := fixture.StoreRoot(f.home, f.root, os.ErrNotExist)
	shippedMust(f.t, err)
	dir, err := filepath.EvalSymlinks(f.t.TempDir())
	shippedMust(f.t, err)
	shippedMust(f.t, os.Chmod(dir, 0700))
	copyRoot := filepath.Join(dir, "root")
	shippedMust(f.t, os.CopyFS(copyRoot, os.DirFS(root)))
	shippedMust(f.t, fs.WalkDir(os.DirFS(root), ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		return os.Chmod(filepath.Join(copyRoot, path), info.Mode().Perm())
	}))
	// Keep the TLS identity and origin, with credential paths inside the copy.
	endpointFile := filepath.Join(copyRoot, "endpoint.json")
	raw, err := os.ReadFile(endpointFile)
	shippedMust(f.t, err)
	var endpoint contract.EndpointFile
	shippedMust(f.t, json.Unmarshal(raw, &endpoint))
	for _, path := range []*string{&endpoint.TrustRoot, &endpoint.Certificate, &endpoint.PrivateKey} {
		*path = platform.ToContractPath(filepath.Join(copyRoot, filepath.Base(*path)))
	}
	raw, err = json.Marshal(endpoint)
	shippedMust(f.t, err)
	shippedMust(f.t, os.WriteFile(endpointFile, append(raw, '\n'), 0600))

	control := *f
	control.root = copyRoot
	return control
}

func (f *shippedRefusalFixture) reportReadiness(path, bearer string, body map[string]any) (json.RawMessage, bool) {
	f.t.Helper()
	var data struct {
		Observation struct {
			Applied *bool
			Reason  json.RawMessage
		}
		Reason json.RawMessage
	}
	raw := f.post(path, "", bearer, body, contract.CodeOK)
	shippedMust(f.t, json.Unmarshal(raw, &data))
	if data.Observation.Applied == nil || len(data.Reason) != 0 || len(data.Observation.Reason) != 0 {
		f.t.Fatal("readiness reply should carry applied and no reason")
	}
	return raw, *data.Observation.Applied
}

func newShippedRefusalFixture(t *testing.T, bin, driver string) *shippedRefusalFixture {
	ctx, cancel := context.WithTimeout(t.Context(), time.Minute)
	t.Cleanup(cancel)
	home, err := filepath.EvalSymlinks(t.TempDir())
	shippedMust(t, err)
	shippedMust(t, os.Chmod(home, 0700))
	f := &shippedRefusalFixture{t: t, ctx: ctx, home: home, root: filepath.Join(home, "root"), keyFile: filepath.Join(home, "key")}
	f.double = t3double.New(nil)
	f.base = f.double.Base(t)
	host, _, err := net.SplitHostPort(strings.TrimPrefix(f.double.Origin(), "http://"))
	shippedMust(t, err)
	listen, release, err := fixture.FreeAddr(host)
	shippedMust(t, err)
	shippedMust(t, release())
	f.origin = "https://" + listen
	state := filepath.Join(home, "agent-bus")
	f.childEnv = []string{"HOME=" + home, "XDG_CONFIG_HOME=" + home, "XDG_STATE_HOME=" + home, "PATH=" + os.Getenv("PATH")}
	target := filepath.Join(home, "target")
	shippedMust(t, os.WriteFile(target, []byte("#!/bin/sh\nprintf 'call\\n' >> \"${0%/*}/children\"\nexit 2\n"), 0700))
	shippedMust(t, os.WriteFile(filepath.Join(home, "children"), nil, 0600))
	shippedMust(t, os.WriteFile(f.keyFile, []byte(shippedStartKey+"\n"), 0600))
	f.call(bin, nil, contract.CodeOK, "controller", "configure", "--hat", "fixture", "--origin", f.origin, "--listen", listen)
	f.call(bin, nil, contract.CodeOK, "controller", "configure", "--hosted-backend", "on", "--hosted-program", target, "--hosted-home", home)
	trust, err := fixture.ReadTrustRoot(f.root)
	shippedMust(t, err)
	f.operator, err = fixture.ReadOperatorBearer(f.root)
	shippedMust(t, err)
	shippedMust(t, fixture.InstallOperator(cli.NewLocal(state, state), f.origin, "fixture", "fixture-machine", fixture.TrustRootPath(f.root), target, f.operator, trust))
	f.client, err = fixture.HostedClient(trust)
	shippedMust(t, err)
	t.Cleanup(f.client.CloseIdleConnections)
	f.start(bin)
	setup := fixture.HostedSeat{Project: "fixture-project", Seat: "fixture-seat", Role: "worker", Machine: "fixture-machine",
		Driver: driver, Workspace: home, Instructions: "Fixture"}
	shippedMust(t, setup.Provision(func(path, key string, body map[string]any) []byte {
		// The end-to-end attach also reports wake readiness, which requires observe.
		if export, ok := body["export"].(map[string]any); ok {
			// Provision sends the same export to plan and publish; add the grant once.
			if roles := export["roles"].([]core.RoleEntry); !slices.Contains(roles[0].Grants, "observe") {
				roles[0].Grants = append(roles[0].Grants, "observe")
			}
		}
		if key != "" {
			key = "fixture-provision-" + key
		}
		body["schema_version"] = 1
		raw, err := json.Marshal(body)
		shippedMust(t, err)
		reply, err := fixture.SendBearer(f.ctx, f.client, f.origin, http.MethodPost, path, key, f.operator, raw, "")
		shippedMust(t, err)
		var envelope struct{ Code contract.Code }
		if json.Unmarshal(reply.Body, &envelope) != nil || reply.Status != http.StatusOK || envelope.Code != contract.CodeOK {
			t.Fatalf("%s returned HTTP %d and code %s, want 200 and ok", path, reply.Status, envelope.Code)
		}
		return reply.Body
	}))
	f.stop()
	return f
}

func (f *shippedRefusalFixture) pair() {
	f.t.Helper()
	code := install.PublishT3Pairing(f.root, "", "", func() (string, string, time.Time, contract.Code) {
		environment, err := t3.Discover(f.ctx, f.base, "")
		shippedMust(f.t, err)
		pairing, err := environment.Exchange(f.ctx, f.double.Code())
		shippedMust(f.t, err)
		return environment.ID(), pairing.AccessToken(), pairing.ExpiresAt, contract.CodeOK
	}, func() (string, contract.Code) {
		environment, err := t3.Discover(f.ctx, f.base, "")
		shippedMust(f.t, err)
		return environment.ID(), contract.CodeOK
	})
	if code != contract.CodeOK {
		f.t.Fatalf("fixture pairing publication returned %s", code)
	}
}

func (f *shippedRefusalFixture) replayWorker(ref, provider, model string) *exec.Cmd {
	f.t.Helper()
	binary, err := os.Executable()
	shippedMust(f.t, err)
	// Keep the tagged CLI hooks inside the worker process.
	cmd := f.command(f.ctx, binary, "-test.run=^TestHostedShippedReplayWorker$")
	cmd.Env = append(cmd.Env, "AGENT_BUS_TEST_HOSTED_REPLAY="+ref, "AGENT_BUS_TEST_HOSTED_ROOT="+f.root,
		"AGENT_BUS_TEST_HOSTED_BASE="+f.base, "AGENT_BUS_TEST_HOSTED_PROVIDER="+provider, "AGENT_BUS_TEST_HOSTED_MODEL="+model)
	return cmd
}

func (f *shippedRefusalFixture) hostedCommandWorker(provider, model string, args ...string) *exec.Cmd {
	f.t.Helper()
	raw, err := json.Marshal(append(args, "--root", f.root, "--json"))
	shippedMust(f.t, err)
	cmd := f.replayWorker("", provider, model)
	cmd.Env = append(cmd.Env, "AGENT_BUS_TEST_HOSTED_COMMAND="+string(raw))
	return cmd
}

func TestHostedShippedReplayWorker(t *testing.T) {
	ref := os.Getenv("AGENT_BUS_TEST_HOSTED_REPLAY")
	command := os.Getenv("AGENT_BUS_TEST_HOSTED_COMMAND")
	if ref == "" && command == "" {
		t.Skip("requires the shipped refusal fixture")
	}
	local, err := cli.DefaultLocal()
	shippedMust(t, err)
	cli.InstallHostedCreate(os.Getenv("AGENT_BUS_TEST_HOSTED_ROOT"), os.Getenv("AGENT_BUS_TEST_HOSTED_BASE"), "",
		os.Getenv("AGENT_BUS_TEST_HOSTED_PROVIDER"), os.Getenv("AGENT_BUS_TEST_HOSTED_MODEL"), "fixture-project", nil,
		func(root, hat, origin string) (func() error, contract.Code) {
			_, _, release, err := install.AcquireHostedFeature(root, hat, origin)
			if refusal, ok := errors.AsType[*contract.Refusal](err); ok {
				return nil, refusal.Code
			}
			if err != nil {
				return nil, contract.CodeCouldNotCheck
			}
			return release, contract.CodeOK
		}, install.LoadT3Pairing)
	cli.InstallHostedAttach()
	if command != "" {
		var args []string
		shippedMust(t, json.Unmarshal([]byte(command), &args))
		os.Exit(cli.Main(args, nil, os.Stdout, os.Stderr))
	}
	reply, err := cli.NewClient(local, nil).ReplayAttempt(t.Context(), ref)
	shippedMust(t, err)
	if reply.Code != contract.CodeOK {
		t.Fatalf("tagged create and attach dispatch returned %s", reply.Code)
	}
}

func (f *shippedRefusalFixture) command(ctx context.Context, bin string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env, cmd.Dir, cmd.WaitDelay = f.childEnv, f.home, 2*time.Second
	return cmd
}

func (f *shippedRefusalFixture) call(bin string, input io.Reader, want contract.Code, args ...string) []byte {
	f.t.Helper()
	if args[0] != "hosted" {
		args = append(args, "--root", f.root)
	}
	cmd := f.command(f.ctx, bin, append(args, "--json")...)
	cmd.Stdin = input
	out, err := cmd.Output()
	var response struct{ Code contract.Code }
	exit := 0
	if failed, ok := errors.AsType[*exec.ExitError](err); ok {
		exit = failed.ExitCode()
	} else {
		shippedMust(f.t, err)
	}
	if json.Unmarshal(out, &response) != nil || response.Code != want || exit != contract.ExitCode(want) {
		f.t.Fatalf("%s %s returned exit %d and code %s, want %s", args[0], args[1], exit, response.Code, want)
	}
	return out
}

func (f *shippedRefusalFixture) start(bin string) {
	f.t.Helper()
	cmd := f.command(context.Background(), bin, "controller", "run", "--root", f.root, "--json")
	done := make(chan struct{})
	shippedMust(f.t, fixture.StartServer(cmd, done, false))
	stopped := false
	f.stop = func() {
		if !stopped {
			stopped = true
			shippedMust(f.t, fixture.StopServer(cmd, done))
			if !cmd.ProcessState.Success() {
				f.t.Error("controller did not exit cleanly")
			}
		}
	}
	f.t.Cleanup(f.stop)
	shippedMust(f.t, fixture.WaitReady(f.ctx, f.client, f.origin, done))
}

func (f *shippedRefusalFixture) post(path, key, bearer string, body map[string]any, want contract.Code) json.RawMessage {
	f.t.Helper()
	body["schema_version"] = 1
	return f.request(http.MethodPost, path, key, bearer, body, want)
}

func (f *shippedRefusalFixture) rejectAttachBody(path, key, bearer string, body map[string]any) {
	f.t.Helper()
	var data struct{ Reason string }
	shippedMust(f.t, json.Unmarshal(f.post(path, key, bearer, body, contract.CodeRequestInvalid), &data))
	if data.Reason != "unknown_member" {
		f.t.Fatalf("%s did not reject the tagged-only request fields", path)
	}
}

func (f *shippedRefusalFixture) request(method, path, key, bearer string, body map[string]any, want contract.Code) json.RawMessage {
	f.t.Helper()
	raw, err := json.Marshal(body)
	shippedMust(f.t, err)
	auth, err := json.Marshal(struct{ Literal string }{bearer})
	shippedMust(f.t, err)
	path, query, _ := strings.Cut(path, "?")
	step := model.HTTPStep{Method: method, Path: "/v1/" + path, Auth: auth}
	if body != nil {
		step.Body = raw
	}
	if key != "" {
		step.IdempotencyKey = &key
	}
	reply, err := fixture.SendHTTP(f.ctx, f.client, f.origin, &step, query, false, nil, "")
	shippedMust(f.t, err)
	var response struct {
		Code contract.Code
		Data json.RawMessage
	}
	if json.Unmarshal(reply.Body, &response) != nil || response.Code != want ||
		reply.Status != contract.HTTPStatus(want, http.StatusOK) {
		f.t.Fatalf("%s returned HTTP %d and code %s, want %s", path, reply.Status, response.Code, want)
	}
	return response.Data
}

func (f *shippedRefusalFixture) seedReservation(key, mode, predecessor string) (string, string, string) {
	f.t.Helper()
	ref := shippedHash("seat.start\x00" + f.origin + "\x00fixture-seat\x00" + key)[:16]
	var epoch *int
	shippedMust(f.t, json.Unmarshal(f.readLocal(platform.AttemptLocksDir, ref+".base"), &epoch))
	var attempt struct {
		Intent struct{ Body json.RawMessage }
	}
	shippedMust(f.t, json.Unmarshal(f.readLocal("attempts", ref+".json"), &attempt))
	launch, err := contract.NewID('l')
	shippedMust(f.t, err)
	conversation := contract.NewConversationRef()
	now := time.Now().UTC().Truncate(time.Millisecond)
	deadline := now.Add(30 * time.Second)
	intent := map[string]any{"schema_version": 1, "seat": "fixture-seat", "mode": mode, "launch_proof_sha256": shippedHash("")}
	raw, err := json.Marshal(intent)
	shippedMust(f.t, err)
	digest, err := contract.IntentSHA256("seat.start", raw)
	shippedMust(f.t, err)
	actualDigest, err := contract.IntentSHA256("seat.start", attempt.Intent.Body)
	shippedMust(f.t, err)
	if epoch == nil || *epoch != 0 || actualDigest != digest {
		f.t.Fatal("hosted preflight did not pin the vacant epoch and empty-proof intent")
	}
	f.withStore(true, func(st *storage.Store, tx *storage.Tx, membership *storage.Bucket, seat map[string]any) error {
		tx.SetNow(now)
		tx.Change(storage.Change{By: "command", Name: "seat.start"})
		operator, err := identity.New(st.Owner("identity"), nil, identity.Deps{}).OperatorID(tx)
		if err != nil {
			return err
		}
		if seat["state"] != "vacant" || seat["hold"] != false || seat["backend"] != "hosted" {
			return errors.New("expected a vacant, unheld hosted seat before fixture reservation")
		}
		if predecessor != "" {
			var ok bool
			conversation, ok = seat["conversation_ref"].(string)
			if !ok || conversation == "" {
				return errors.New("released seat lost its conversation")
			}
		}
		view := map[string]any{"launch_id": launch, "conversation_ref": conversation, "mode": mode, "reserved_at": contract.FormatTime(now),
			"join_deadline": contract.FormatTime(deadline), "dispatch": "outstanding", "process": "unknown"}
		if predecessor != "" {
			view["predecessor_launch_id"] = predecessor
		}
		data, err := json.Marshal(map[string]any{"launch": view, "current": nil,
			"seat": map[string]any{"id": "fixture-seat", "state": "starting", "hold_epoch": *epoch, "reservation": view}})
		if err != nil {
			return err
		}
		view["launcher"], view["launch_proof_sha256"] = operator, shippedHash("")
		seat["state"], seat["reservation"] = "starting", view
		return errors.Join(membership.PutRecord("seats", []any{"fixture-seat"}, seat),
			membership.PutIndex("deadlines", []any{uint64(deadline.UnixMilli()), core.RuleIntentDeadline, "seat:fixture-seat"}, nil),
			tx.ReservePending([]any{"operator", operator, "fixture-seat"}, key, storage.Reservation{
				Operation: "seat.start", Owner: "membership", IntentSHA256: digest,
				Result: storage.ReservedResult{Status: "ok", Code: "ok", HTTPStatus: 200, Data: data}}))
	})
	return launch, conversation, ref
}

func (f *shippedRefusalFixture) withStore(write bool, use func(*storage.Store, *storage.Tx, *storage.Bucket, map[string]any) error) {
	f.t.Helper()
	root, err := fixture.StoreRoot(f.home, f.root, os.ErrNotExist)
	shippedMust(f.t, err)
	st, err := storage.Open(root, api.Families(), storage.Options{ReadOnly: !write})
	shippedMust(f.t, err)
	run := st.View
	if write {
		run = st.Update
	}
	err = run(func(tx *storage.Tx) error {
		// The store lends each owner handle once. Reuse this bucket for any writes.
		membership := st.Owner("membership").In(tx)
		raw, found, err := membership.Get("seats", []any{"fixture-seat"})
		if err != nil || !found {
			return errors.New("fixture seat unavailable")
		}
		var seat map[string]any
		if err := json.Unmarshal(raw, &seat); err != nil {
			return err
		}
		return use(st, tx, membership, seat)
	})
	shippedMust(f.t, errors.Join(err, st.Close()))
}

func (f *shippedRefusalFixture) readLocal(parts ...string) []byte {
	f.t.Helper()
	raw, err := os.ReadFile(filepath.Join(f.home, "agent-bus", filepath.Join(parts...)))
	shippedMust(f.t, err)
	return raw
}

func (f *shippedRefusalFixture) thread(launch string) string {
	f.t.Helper()
	var journal struct {
		Hosted struct {
			Thread string `json:"thread_id"`
		} `json:"hosted_create"`
	}
	shippedMust(f.t, json.Unmarshal(f.readLocal("launches", launch+".journal"), &journal))
	if journal.Hosted.Thread == "" {
		f.t.Fatal("missing journal thread")
	}
	return journal.Hosted.Thread
}

func shippedHash(value string) string { return fmt.Sprintf("%x", sha256.Sum256([]byte(value))) }

func shippedMust(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
