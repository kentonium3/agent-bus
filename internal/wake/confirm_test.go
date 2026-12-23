package wake

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/wake/instructions"
)

func confirmation(t *testing.T, msg peerMessage) string {
	t.Helper()
	nonce, ok := msg.Params.Meta["channel_nonce"].(string)
	if !ok || !nonceForm.MatchString(nonce) || len(msg.Params.Meta) != 1 ||
		msg.Method != "notifications/claude/channel" || msg.ID != nil ||
		msg.Params.Content != "Confirm this wake channel by running: agent-bus attach --conversation "+conversation+" --channel-nonce "+nonce {
		t.Fatal("incorrect confirmation notification")
	}
	return nonce
}

// Risk guarded: a backlog of outdated confirmation answers must not make the
// listener issue more prompts or report readiness, and the current answer must
// still confirm after them (agent-bus#192, D93).
func TestWrongNonce(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 4)
	p := f.startPeer(t, 40*time.Millisecond)
	p.handshake()
	first := confirmation(t, p.next())
	window := p.quietWindow()
	for range 5 {
		wrong, err := cli.GenerateSecret()
		must(t, err)
		runCandidate(t, wrong, stale)
		awaitCandidateConsumed(t, f.state, window)
	}
	// Prompts are buffered, so one window after the backlog catches any.
	p.quiet(window)
	if len(f.requestsFor("observation.report", "wake_readiness")) != 0 {
		t.Fatal("an outdated answer produced a readiness report")
	}
	runCandidate(t, first, accepted)
	f.await("observation.report", "wake_readiness", 1)
	assertCandidateAbsent(t, f)
	p.quiet(window)
	p.input.Close()
	p.finish(0, f)
}

// Risk guarded: once confirmed, a late answer (a fresh guess or a replay of
// the consumed handle) must not withdraw readiness or restart prompting (D93).
func TestConfirmedListenerIgnoresLaterAnswers(t *testing.T) {
	f := startBus(t, true)
	f.policy(2, 1)
	p := f.startPeer(t, 40*time.Millisecond)
	p.handshake()
	first := confirmation(t, p.next())
	runCandidate(t, first, accepted)
	f.await("observation.report", "wake_readiness", 1)
	window := p.quietWindow()
	wrong, err := cli.GenerateSecret()
	must(t, err)
	for _, answer := range []string{wrong, first} {
		runCandidate(t, answer, alreadyConfirmed)
		awaitCandidateConsumed(t, f.state, window)
	}
	reported := len(f.requestsFor("observation.report", "wake_readiness"))
	f.await("observation.report", "wake_readiness", reported+1)
	p.quiet(window)
	p.input.Close()
	p.finish(0, f)
}

func TestCandidateCommand(t *testing.T) {
	_, _, state := startLocal(t)
	nonce, err := cli.GenerateSecret()
	must(t, err)
	runCandidate(t, nonce, notConsumed)
	file := filepath.Join(state, "channel", conversation+".nonce")
	must(t, ownerOnly(file, 0600))
	raw, err := platform.ReadFile(file)
	must(t, err)
	if string(raw) != nonce+"\n" {
		t.Fatal("candidate file has incorrect mode or contents")
	}
	// The writer withdraws its submission but leaves the candidate.
	if _, err := os.Stat(filepath.Join(state, "channel", conversation+".submission")); !os.IsNotExist(err) {
		t.Fatal("an unconsumed answer left its submission behind")
	}
	var stdout, stderr bytes.Buffer
	if Main([]string{"attach", "--conversation", conversation, "--channel-nonce", "bad-example-value"}, nil, &stdout, &stderr) != 2 ||
		stdout.Len() != 0 || strings.Contains(stderr.String(), "bad-example-value") || strings.Count(stderr.String(), "\n") != 1 {
		t.Fatal("invalid nonce was accepted or echoed")
	}
}

func TestAcknowledgeNonce(t *testing.T) {
	for _, mode := range []string{"matching", "wrong", "outside"} {
		t.Run(mode, func(t *testing.T) {
			f, _ := joinBus(t)
			client := cli.NewClient(f.local, nil)
			reply, err := client.Join(t.Context(), conversation, &cli.JoinScope{Project: "example", Role: "worker"})
			must(t, err)
			if reply.Code != contract.CodeOK {
				t.Fatalf("fixture join returned %s", reply.Code)
			}
			p := f.startPeer(t, 45*time.Millisecond)
			p.handshake()
			msg := p.next()
			nonce, _ := msg.Params.Meta["channel_nonce"].(string)
			if !nonceForm.MatchString(nonce) || !reflect.DeepEqual(msg.Params.Meta, object{"intent": scopedIntent, "digest": digest, "channel_nonce": nonce}) ||
				msg.Method != "notifications/claude/channel" ||
				msg.Params.Content != fixtureInstructionsPrompt+
					"\nAcknowledge them by running:\nagent-bus governance acknowledge --conversation "+conversation+" --intent "+scopedIntent+" --digest "+digest+" --channel-nonce "+nonce {
				t.Fatal("incorrect instructions notification")
			}
			var candidate *string
			switch mode {
			case "matching":
				candidate = &nonce
			case "wrong":
				wrong := strings.Repeat("b", 43)
				candidate = &wrong
			}
			ctx, cancel := p.outputContext(1, 0)
			defer cancel()
			reply, err = client.Acknowledge(ctx, conversation, scopedIntent, digest, candidate)
			must(t, err)
			if reply.Code != contract.CodeOK {
				t.Fatalf("acknowledge returned %s", reply.Code)
			}
			if mode == "matching" {
				f.await("observation.report", "wake_readiness", 1)
			} else {
				if confirmation(t, p.next()) == nonce {
					t.Fatal("acknowledgement triggered a reused challenge")
				}
				f.await("session.refresh", "", 1)
				if len(f.requestsFor("observation.report", "wake_readiness")) != 0 {
					t.Fatal("uncertified acknowledgement created readiness")
				}
			}
			assertCandidateAbsent(t, f)
			p.input.Close()
			p.finish(0, f)
		})
	}
}

func assertCandidateAbsent(t *testing.T, f *fakeBus) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(f.state, "channel", conversation+".nonce")); !os.IsNotExist(err) {
		t.Fatal("the candidate file remained after comparison")
	}
}

// Risk guarded (FR-012, C-9, quickstart 16; vector entry-attach-pointers): a
// seat attaches without learning where its repos keep their instructions, or
// the pointers enter the quoted text and digest that the seat acknowledges.
// Under a vector gate the case runs against the gate's candidate executable.
func TestAttachRepoPointers(t *testing.T) {
	if bin := os.Getenv("AGENT_BUS_SEAT_CANDIDATE"); bin != "" {
		t.Run("stream", func(t *testing.T) { attachPointersThroughCandidate(t, bin) })
		return
	}
	t.Run("stream", func(t *testing.T) {
		f, policy := joinBus(t)
		policy["policy"].(object)["repos"] = []object{
			{"repo": "example-org/alpha", "agents_md": "docs/AGENTS.md", "charter": ".kittify/charter/charter.md"},
			{"repo": "example-org/zeta", "agents_md": "AGENTS.md"},
		}
		reply, err := cli.NewClient(f.local, nil).Join(t.Context(), conversation, &cli.JoinScope{Project: "example", Role: "worker"})
		must(t, err)
		if reply.Code != contract.CodeOK {
			t.Fatalf("fixture join returned %s", reply.Code)
		}
		p := f.startPeer(t, 45*time.Millisecond)
		p.handshake()
		msg := p.next()
		nonce, _ := msg.Params.Meta["channel_nonce"].(string)
		// The quote, the digest and the acknowledgement command are exactly
		// those of a policy with no repos (TestAcknowledgeNonce).
		want := fixtureInstructionsPrompt +
			"\nAcknowledge them by running:\nagent-bus governance acknowledge --conversation " + conversation + " --intent " + scopedIntent + " --digest " + digest + " --channel-nonce " + nonce +
			"\n\nProject repos (pointers only, not part of the instructions you acknowledge):" +
			"\n- example-org/alpha: instructions in docs/AGENTS.md, charter in .kittify/charter/charter.md" +
			"\n- example-org/zeta: instructions in AGENTS.md"
		if !reflect.DeepEqual(msg.Params.Meta, object{"intent": scopedIntent, "digest": digest, "channel_nonce": nonce}) || msg.Params.Content != want {
			t.Fatalf("instructions notification = %q, want %q", msg.Params.Content, want)
		}
		p.input.Close()
		p.finish(0, f)
	})
}

// attachPointersThroughCandidate publishes one repo through the candidate's
// CLI and reads the instructions notification its own attach writes.
func attachPointersThroughCandidate(t *testing.T, bin string) {
	bus := startCandidateBus(t, bin)
	const text = "Read the policy.\nKeep its formatting."
	export := func(repos ...object) object {
		export := object{"schema_version": 3, "source": object{"name": "written-by-hand", "revision": "1"}, "project": candidateProject,
			"roles": []object{{"role": "worker", "needs_approval": false, "instructions": text, "grants": []string{"observe", "wake"}}}}
		if repos != nil {
			export["repos"] = repos
		}
		return export
	}
	// The digest a seat acknowledges is fixed before any repo is listed.
	bus.publish(export())
	bare := bus.join("example-conversation-1")
	bus.publish(export(object{"repo": "example-org/example", "agents_md": "docs/AGENTS.md", "charter": ".kittify/charter/charter.md"}))
	const conversation = "example-conversation-2"
	joined := bus.join(conversation)

	attach := bus.command(context.Background(), bus.worker, "attach", "--conversation", conversation)
	stdin, err := attach.StdinPipe()
	must(t, err)
	stdout, err := attach.StdoutPipe()
	must(t, err)
	must(t, attach.Start())
	t.Cleanup(func() {
		_ = attach.Process.Kill()
		_ = attach.Wait()
	})
	_, err = stdin.Write([]byte(`{"jsonrpc":"2.0","id":1,"method":"initialize"}` + "\n" + `{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n"))
	must(t, err)
	notice := make(chan peerMessage, 1)
	go func() {
		defer close(notice)
		scanner := bufio.NewScanner(stdout)
		scanner.Buffer(make([]byte, 4096), maxLine)
		for scanner.Scan() {
			var msg peerMessage
			if json.Unmarshal(scanner.Bytes(), &msg) == nil && msg.Method == "notifications/claude/channel" {
				notice <- msg
				return
			}
		}
	}()
	var msg peerMessage
	select {
	case msg = <-notice:
	case <-time.After(30 * time.Second):
		t.Fatal("the candidate's attach sent no instructions notification")
	}
	nonce, _ := msg.Params.Meta["channel_nonce"].(string)
	want := instructions.Quote("worker", candidateProject, text) +
		"\nAcknowledge them by running:\nagent-bus governance acknowledge --conversation " + conversation + " --intent " + joined.Intent.ID + " --digest " + bare.Policy.Digest + " --channel-nonce " + nonce +
		"\n\nProject repos (pointers only, not part of the instructions you acknowledge):" +
		"\n- example-org/example: instructions in docs/AGENTS.md, charter in .kittify/charter/charter.md"
	if msg.Params.Meta["digest"] != bare.Policy.Digest || msg.Params.Content != want {
		t.Fatalf("instructions notification = %q (digest %v), want %q", msg.Params.Content, msg.Params.Meta["digest"], want)
	}
}

// candidateBus is a real bus run from the executable a vector gate supplies
// for a seat entry check (AGENT_BUS_SEAT_CANDIDATE), with an operator and one
// registered agent. Every step goes through that executable's own CLI and
// server, so a candidate without the behaviour fails its own check.
type candidateBus struct {
	t                     *testing.T
	bin, operator, worker string
}

const candidateProject = "example-project"

func startCandidateBus(t *testing.T, bin string) *candidateBus {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	listen := listener.Addr().String()
	listener.Close()
	bus := &candidateBus{t: t, bin: bin, operator: filepath.Join(dir, "operator"), worker: filepath.Join(dir, "worker")}
	const origin, hat = "https://bus.example.test:8443", "example-hat"
	root := filepath.Join(dir, "bus")
	bus.ok(bus.operator, "controller", "configure", "--root", root, "--hat", hat, "--origin", origin, "--listen", listen)
	// The timers and the role's limit and capacity are admin settings (D112).
	settingstest.Write(t, root, adminsettings.File{Hat: hat, Projects: map[string]adminsettings.Project{candidateProject: {
		Timers: adminsettings.Values{"handover_lease_seconds": 4, "heartbeat_seconds": 2, "join_intent_seconds": 120, "launch_join_seconds": 4,
			"observation_interval_seconds": 2, "retirement_seconds": 12, "session_lease_seconds": 6, "stall_not_begun_seconds": 8},
		RoleLimits: map[string]int{"worker": 3}, RoleCapacity: map[string]int{"worker": 1}}}})
	server := bus.command(context.Background(), bus.operator, "controller", "run", "--root", root)
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = server.Process.Kill()
		_ = server.Wait()
	})
	install := []string{"install", "configure", "--origin", origin, "--hat", hat, "--trust-root-file", filepath.Join(root, "trust-root.crt"), "--connect", listen}
	bus.ok(bus.operator, append(install, "--machine", "example-operator", "--operator-bearer-file", filepath.Join(root, "operator.bearer"))...)
	// The first operator call also waits for the server to accept connections.
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if code, _ := bus.run(bus.operator, "project", "configure", "--project", candidateProject, "--create"); code == contract.CodeOK {
			break
		} else if time.Now().After(deadline) {
			t.Fatalf("the candidate bus did not become ready: %s", code)
		}
	}
	registration := filepath.Join(dir, "registration")
	bus.ok(bus.operator, "identity", "issue", "--max-registrations", "1", "--expires-in-seconds", "3600", "--secret-out", registration)
	bus.ok(bus.worker, append(install, "--machine", "example-worker")...)
	bus.ok(bus.worker, "identity", "register", "--registration-secret-file", registration, "--provider", "claude_code", "--model", "example-model")
	return bus
}

func (bus *candidateBus) command(ctx context.Context, home string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, bus.bin, args...)
	cmd.Env = []string{"HOME=" + home, "XDG_CONFIG_HOME=" + filepath.Join(home, "config"), "XDG_STATE_HOME=" + filepath.Join(home, "state"), "PATH=" + os.Getenv("PATH")}
	return cmd
}

// run returns the code and data of one CLI command's JSON envelope.
func (bus *candidateBus) run(home string, args ...string) (contract.Code, json.RawMessage) {
	bus.t.Helper()
	// One call is bounded, so a candidate that hangs fails its check.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := bus.command(ctx, home, append(args, "--json")...)
	out, err := cmd.Output()
	if ctx.Err() != nil || err != nil && cmd.ProcessState == nil {
		bus.t.Fatalf("%s %s: the candidate did not finish: %v", args[0], args[1], err)
	}
	var reply struct {
		Code contract.Code
		Data json.RawMessage
	}
	if json.Unmarshal(out, &reply) != nil {
		bus.t.Fatalf("%s %s: no JSON envelope", args[0], args[1])
	}
	return reply.Code, reply.Data
}

// ok runs a command that must succeed and decodes its data when asked.
func (bus *candidateBus) ok(home string, args ...string) json.RawMessage {
	bus.t.Helper()
	code, data := bus.run(home, args...)
	if code != contract.CodeOK {
		bus.t.Fatalf("%s %s: %s", args[0], args[1], code)
	}
	return data
}

// publish plans and publishes a hand-written export file and returns the plan.
func (bus *candidateBus) publish(export map[string]any) (plan candidatePlan) {
	bus.t.Helper()
	raw, err := json.Marshal(export)
	if err != nil {
		bus.t.Fatal(err)
	}
	file := filepath.Join(bus.t.TempDir(), "export.json")
	if err := os.WriteFile(file, raw, 0600); err != nil {
		bus.t.Fatal(err)
	}
	if err := json.Unmarshal(bus.ok(bus.operator, "governance", "plan", "--export-file", file), &plan); err != nil {
		bus.t.Fatal(err)
	}
	bus.ok(bus.operator, "governance", "publish", "--export-file", file, "--digest", plan.Digest, "--expected-revision", strconv.Itoa(plan.Revision))
	return plan
}

type candidatePlan struct {
	Digest   string `json:"project_digest"`
	Revision int    `json:"expected_revision"`
	Roles    []struct{ Role, Digest string }
}

// candidateJoin is what a scoped worker join presents for acknowledgement.
type candidateJoin struct {
	Intent struct{ ID string }
	Policy struct {
		Digest string
		Policy struct{ Repos json.RawMessage }
	}
}

func (bus *candidateBus) join(conversation string) (joined candidateJoin) {
	bus.t.Helper()
	data := bus.ok(bus.worker, "session", "join", "--project", candidateProject, "--role", "worker", "--conversation", conversation)
	if err := json.Unmarshal(data, &joined); err != nil || joined.Policy.Digest == "" {
		bus.t.Fatalf("join presented no policy: %s", data)
	}
	return joined
}
