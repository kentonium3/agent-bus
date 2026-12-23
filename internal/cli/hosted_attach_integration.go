//go:build linux || darwin

package cli

import (
	"context"
	"crypto/rand"
	"encoding/json"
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
	"github.com/kentonium3/agent-bus/internal/wake/instructions"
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
	text := HostedAttachInstruction(launch.Conversation, launch.ID, data.Handle)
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
			WithCommand(HostedAttachUsage))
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
	var joined hostedJoin
	if json.Unmarshal(reply.Data, &joined) != nil {
		return fail(contract.Refuse(contract.CodeResponseInvalid))
	}
	pending := joined.pending()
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
		// The instructions can change between the join and its
		// acknowledgement (FR-020). The handle is spent, so the saved proof
		// reads the same pending intent again, once. Whatever is acknowledged
		// has been shown first.
		for read := 0; ; read++ {
			policy := joined.Policy.Policy
			if _, err := io.WriteString(os.Stderr, instructions.Quote(policy.Role.Role, policy.Project, policy.Role.Instructions)+"\n"); err != nil {
				return fail(contract.Refuse(contract.CodeCouldNotCheck))
			}
			reply, err = c.Acknowledge(ctx, conversation, joined.Intent.ID, joined.Policy.Digest, nil)
			if err != nil || reply.Code != contract.CodeStateConflict && reply.Code != contract.CodeChoiceRequired {
				break
			}
			changed := hostedChanged(reply)
			if read == 1 {
				return fail(changed)
			}
			reply, err = c.join(WithLaunch(ctx, launch), conversation, nil, joined.Intent.ID, mode)
			if err == nil && reply.Code != contract.CodeOK {
				return fail(hostedChanged(reply))
			}
			if err != nil {
				return fail(err)
			}
			var again hostedJoin
			if json.Unmarshal(reply.Data, &again) != nil || !again.pending() || again.Intent.ID != joined.Intent.ID ||
				again.Policy.Digest == joined.Policy.Digest {
				return fail(changed)
			}
			joined.Policy = again.Policy
		}
		if err := hostedAttachReply(reply, err); err != nil {
			return fail(err)
		}
		expiry = joined.Policy.Policy.Expiry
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
	// The confirmation carries the timers that are current now; the ones read
	// at the join can be older (AD-5).
	var current core.Expiry
	if json.Unmarshal(channel["expiry"], &current) == nil && current.ObservationIntervalSeconds > 0 {
		expiry = current
	}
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

// hostedJoin is the part of a join reply that hosted attach reads.
type hostedJoin struct {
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

// hostedFull is what a full-role refusal says, and all of a refusal's data
// that hosted attach prints.
type hostedFull struct {
	Reason    *string `json:"reason,omitempty"`
	Seat      *string `json:"seat,omitempty"`
	Limit     *int    `json:"limit,omitempty"`
	Occupancy *int    `json:"occupancy,omitempty"`
	Source    *string `json:"source,omitempty"`
}

// hostedChanged keeps a refusal's code, of its data only the members of a
// full-role refusal and, of its next step, only the seat's status command.
// Everything else a reply carries is dropped: it can hold a launch proof.
func hostedChanged(reply Reply) *contract.Refusal {
	refusal := &contract.Refusal{Code: reply.Code, RetryAfter: reply.RetryAfter}
	if strings.HasPrefix(reply.Command, "agent-bus seat status --seat ") {
		refusal.Command = reply.Command
	}
	var full hostedFull
	if json.Unmarshal(reply.Data, &full) == nil && full != (hostedFull{}) {
		refusal.Data = full
	}
	return refusal
}

func (j hostedJoin) pending() bool {
	return j.Intent.State == "awaiting_acknowledgement" && hexDigest.Pattern.MatchString(j.Policy.Digest)
}

func hostedAttachReply(reply Reply, err error) error {
	if err == nil && reply.Code != contract.CodeOK {
		return hostedChanged(reply)
	}
	return err
}
