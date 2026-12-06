//go:build linux || darwin

package cli

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func init() {
	if core.HostedLaunchAllowed(runtime.GOOS, "claude_code") || core.HostedLaunchAllowed(runtime.GOOS, "codex") {
		HostedAttachCommand = hostedAttachMain
	}
}

var hostedAttachHook func(context.Context, *writeRun, string, string, seatLaunch, *launchJournal, t3.Environment, t3.Credential) error

// InstallHostedAttach enables attach turn dispatch for hosted creates in this process.
func InstallHostedAttach() { hostedAttachHook = dispatchHostedAttach }

func hostedReport(ctx context.Context, run *writeRun, seat string, journal *launchJournal, fields map[string]any) (Reply, error) {
	report, _ := commandFor("seat.report")
	fields["schema_version"], fields["seat"], fields["launch_id"], fields["hold_epoch"] = 1, seat, journal.ID, journal.Epoch
	raw := send(ctx, run.dst, request{method: report.method, path: report.route, bearer: run.bearer, retryKey: rand.Text(), body: jsonValue(fields)})
	if err := raw.readError(); err != nil {
		return Reply{}, err
	}
	return acceptReply(report, raw)
}

func hostedClaim(ctx context.Context, run *writeRun, seat string, journal launchJournal) (Reply, error) {
	return hostedReport(ctx, run, seat, &journal, map[string]any{"hosted_step": "claim", "claim": sha256Hex([]byte(journal.Hosted.Command))})
}

func dispatchHostedAttach(ctx context.Context, run *writeRun, path, seat string, launch seatLaunch, journal *launchJournal, env t3.Environment, credential t3.Credential) error {
	thread := journal.Hosted.Thread
	reply, err := hostedReport(ctx, run, seat, journal, map[string]any{"thread_id": thread})
	if err := hostedAttachReply(reply, err); err != nil {
		return err
	}
	var data struct {
		Handle string `json:"attach_handle"`
	}
	if json.Unmarshal(reply.Data, &data) != nil || len(data.Handle) != 43 || !retryKey.Pattern.MatchString(data.Handle) {
		return contract.Refuse(contract.CodeResponseInvalid)
	}
	turn := &hostedTurn{Command: rand.Text(), Message: rand.Text()}
	saved := *journal
	saved.HostedTurn = turn
	if platform.WriteAtomic(path, jsonValue(saved), 0600) != nil {
		return unsafeLocation("attempts")
	}
	journal.HostedTurn = turn
	text := "Run agent-bus hosted attach " + launch.Conversation + " " + launch.ID + " with this handle on stdin:\n" + data.Handle
	_, err = env.Dispatch(ctx, credential, t3.DispatchInput{ThreadID: thread,
		CommandID: journal.HostedTurn.Command, MessageID: journal.HostedTurn.Message, Text: text})
	return err
}

func hostedAttachMain(args []string, stdin io.Reader, stdout io.Writer) int {
	const operation = "hosted.attach"
	asJSON := wantsJSON(args)
	fail := func(err error) int { return render(stdout, operation, Reply{}, err, asJSON) }
	if stdin == nil || len(args) != 2 && (len(args) != 3 || args[2] != "--json") {
		return fail(contract.Refuse(contract.CodeUsageInvalid).
			WithCommand("agent-bus hosted attach CONVERSATION LAUNCH_ID < HANDLE_FILE"))
	}
	conversation, launch, thread := args[0], args[1], os.Getenv("T3CODE_THREAD_ID")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	raw, err := io.ReadAll(io.LimitReader(interruptibleReader{ctx, stdin}, 45))
	handle := strings.TrimSuffix(string(raw), "\n")
	if err != nil || len(handle) != 43 || !retryKey.Pattern.MatchString(handle) ||
		thread == "" || !contract.ValidLaunchID(launch) || !conversationRef.Pattern.MatchString(conversation) {
		return fail(contract.Refuse(contract.CodeRequestInvalid))
	}
	local, err := DefaultLocal()
	if err != nil {
		return fail(err)
	}
	c := NewClient(local, nil)
	req := Request{Operation: "session.join", Conversation: conversation, Body: jsonValue(map[string]any{
		"schema_version": 1, "conversation_ref": conversation, "launch_id": launch, "thread_id": thread, "attach_handle": handle})}
	store, err := local.loadBearers()
	if err != nil {
		return fail(err)
	}
	mode := firstAttachJoin
	if session, ok := store.sessionFor(conversation); ok {
		status, view, err := seatStatus(ctx, c, "", session.Seat)
		if err := hostedAttachReply(status, err); err != nil {
			return fail(err)
		}
		if view.Launch == nil || view.Launch.ID != launch || view.Launch.Mode != "resume" {
			return fail(contract.Refuse(contract.CodeStateConflict))
		}
		joinCtx, cancel := context.WithDeadline(ctx, view.Launch.Deadline.Add(-125*time.Millisecond))
		defer cancel()
		mode = continuityAttachJoin
		ctx = joinCtx
	}
	reply, err := c.executeWriteMode(ctx, writeCommand{Request: req}, mode)
	for mode == continuityAttachJoin && err == nil && reply.Code == contract.CodeBusy {
		select {
		case <-ctx.Done():
			return fail(hostedAttachReply(reply, nil))
		case <-time.After(time.Duration(reply.RetryAfter) * time.Second):
			reply, err = c.executeWriteMode(ctx, writeCommand{Request: req}, mode)
		}
	}
	if err := hostedAttachReply(reply, err); err != nil {
		return fail(err)
	}
	var joined struct {
		membershipView
		Proof  string `json:"launch_proof"`
		Policy struct {
			Digest string
			Policy struct {
				Expiry  core.Expiry
				Project string
				Role    struct{ Role, Instructions string }
			}
		}
	}
	if json.Unmarshal(reply.Data, &joined) != nil {
		return fail(contract.Refuse(contract.CodeResponseInvalid))
	}
	pending := joined.Intent.State == "awaiting_acknowledgement" && hexDigest.Pattern.MatchString(joined.Policy.Digest)
	if !pending && (mode != continuityAttachJoin || joined.Intent.State != "joined") {
		return fail(contract.Refuse(contract.CodeResponseInvalid))
	}
	if !retryKey.Pattern.MatchString(joined.Proof) {
		return fail(contract.Refuse(contract.CodeCredentialMissing).
			WithData(map[string]string{"recovery": "From the launching CLI home, run agent-bus session stop --seat <seat>; it releases once the attach run is shown ended."}))
	}
	dir := launchMaterial(local, launch)
	if checkProvisioningPath(filepath.Dir(dir), "config", true) != nil || ensureDirectory(dir, "config") != nil ||
		platform.WriteAtomic(filepath.Join(dir, "proof"), []byte(joined.Proof), 0600) != nil {
		return fail(unsafeLocation("config"))
	}
	member, expiry := joined.membershipView, joined.Policy.Policy.Expiry
	if pending {
		policy := joined.Policy.Policy
		if err := deliverHostedInstructions(os.Stderr, policy.Role.Role, policy.Project, policy.Role.Instructions); err != nil {
			return fail(contract.Refuse(contract.CodeCouldNotCheck))
		}
		reply, err = c.Acknowledge(ctx, conversation, joined.Intent.ID, joined.Policy.Digest, nil)
		if err := hostedAttachReply(reply, err); err != nil {
			return fail(err)
		}
		err = json.Unmarshal(reply.Data, &member)
	} else {
		expiry, err = local.ReadPolicy(conversation)
	}
	if err != nil || member.Session == nil {
		return fail(contract.Refuse(contract.CodeResponseInvalid))
	}
	ctx, err = c.BindSession(ctx, conversation, member.Session.ID)
	if err != nil {
		return fail(err)
	}
	reply, err = c.LaunchChannelConfirmation(ctx, conversation, launch, rand.Text(), false)
	if err := hostedAttachReply(reply, err); err != nil {
		return fail(err)
	}
	var channel map[string]json.RawMessage
	_ = json.Unmarshal(reply.Data, &channel)
	challenge := fieldString(channel, "readiness_challenge")
	if !retryKey.Pattern.MatchString(challenge) {
		return fail(contract.Refuse(contract.CodeResponseInvalid))
	}
	body := jsonValue(map[string]any{"schema_version": 1, "observation_id": "o-" + strings.ToLower(rand.Text()),
		"subject": "wake_readiness", "value": "ready", "observed_at": contract.FormatTime(c.clock.Now()),
		"interval_seconds": expiry.ObservationIntervalSeconds})
	query, err := local.LaunchReadinessQuery(launch, member.Session.ID, challenge, body)
	if err != nil {
		return fail(err)
	}
	reply, err = c.Call(ctx, Request{Operation: "observation.report", Conversation: conversation, Body: body, Query: query})
	if err := hostedAttachReply(reply, err); err != nil {
		return fail(err)
	}
	var ready struct{ Observation struct{ Applied bool } }
	if json.Unmarshal(reply.Data, &ready) == nil && ready.Observation.Applied {
		return render(stdout, operation, Reply{Code: contract.CodeOK, Data: reply.Data}, nil, asJSON)
	}
	return fail(contract.Refuse(contract.CodeChannelNotReady))
}

func deliverHostedInstructions(out io.Writer, role, project, instructions string) error {
	// D68 quotes every line, including Unicode line breaks and trailing blanks.
	breaks := strings.NewReplacer("\r\n", "\n", "\r", "\n", "\u0085", "\n", "\u2028", "\n", "\u2029", "\n")
	var block strings.Builder
	fmt.Fprintf(&block, "agent-bus: your instructions as %s in %s are quoted below, one \"> \" prefix per line.\n", role, project)
	for line := range strings.SplitSeq(breaks.Replace(instructions), "\n") {
		if line != "" {
			block.WriteString("> " + line + "\n")
		} else {
			block.WriteString(">\n")
		}
	}
	block.WriteString("\n(end of instructions)\n")
	_, err := io.WriteString(out, block.String())
	return err
}

func hostedAttachReply(reply Reply, err error) error {
	if err == nil && reply.Code != contract.CodeOK {
		return &contract.Refusal{Code: reply.Code, RetryAfter: reply.RetryAfter}
	}
	return err
}
