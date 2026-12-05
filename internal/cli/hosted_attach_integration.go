//go:build hostedintegration && (linux || darwin)

package cli

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	t3 "github.com/kentonium3/agent-bus/internal/hostedtransport"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func init() { HostedAttachCommand = hostedAttachMain }

var hostedAttachHook func(context.Context, *writeRun, string, string, seatLaunch, launchJournal, t3.Environment, t3.Credential) error

// InstallHostedAttach enables attach turn dispatch for hosted creates in this process.
func InstallHostedAttach() { hostedAttachHook = dispatchHostedAttach }

func dispatchHostedAttach(ctx context.Context, run *writeRun, path, seat string, launch seatLaunch, journal launchJournal, env t3.Environment, credential t3.Credential) error {
	thread := journal.Hosted.Thread
	report, _ := commandFor("seat.report")
	mint := send(ctx, run.dst, request{method: report.method, path: report.route, bearer: run.bearer, retryKey: rand.Text(),
		body: jsonValue(map[string]any{"schema_version": 1, "seat": seat, "launch_id": launch.ID,
			"hold_epoch": journal.Epoch, "thread_id": thread})})
	if err := mint.readError(); err != nil {
		return err
	}
	reply, err := acceptReply(report, mint)
	if err := hostedAttachReply(reply, err); err != nil {
		return err
	}
	var data struct {
		Handle string `json:"attach_handle"`
	}
	if json.Unmarshal(reply.Data, &data) != nil || len(data.Handle) != 43 || !retryKey.Pattern.MatchString(data.Handle) {
		return contract.Refuse(contract.CodeResponseInvalid)
	}
	journal.HostedTurn = &hostedTurn{Command: rand.Text(), Message: rand.Text()}
	if platform.WriteAtomic(path, jsonValue(journal), 0600) != nil {
		return unsafeLocation("attempts")
	}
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
	reply, err := c.executeWriteMode(ctx, writeCommand{Request: req}, firstAttachJoin)
	if err := hostedAttachReply(reply, err); err != nil {
		return fail(err)
	}
	var joined struct {
		membershipView
		Proof  string `json:"launch_proof"`
		Policy struct {
			Digest string
			Policy struct{ Expiry core.Expiry }
		}
	}
	if json.Unmarshal(reply.Data, &joined) != nil || joined.Intent.State != "awaiting_acknowledgement" ||
		!hexDigest.Pattern.MatchString(joined.Policy.Digest) {
		return fail(contract.Refuse(contract.CodeResponseInvalid))
	}
	if !retryKey.Pattern.MatchString(joined.Proof) {
		return fail(contract.Refuse(contract.CodeCredentialMissing).
			WithData(map[string]string{"recovery": "agent-bus seat pause --seat <seat> --release requires slice 4e.2a2 for an unbound hosted reservation."}))
	}
	dir := launchMaterial(local, launch)
	if checkProvisioningPath(filepath.Dir(dir), "config", true) != nil || ensureDirectory(dir, "config") != nil ||
		platform.WriteAtomic(filepath.Join(dir, "proof"), []byte(joined.Proof), 0600) != nil {
		return fail(unsafeLocation("config"))
	}
	reply, err = c.Acknowledge(ctx, conversation, joined.Intent.ID, joined.Policy.Digest, nil)
	if err := hostedAttachReply(reply, err); err != nil {
		return fail(err)
	}
	var ack membershipView
	if json.Unmarshal(reply.Data, &ack) != nil || ack.Session == nil {
		return fail(contract.Refuse(contract.CodeResponseInvalid))
	}
	ctx, err = c.BindSession(ctx, conversation, ack.Session.ID)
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
		"interval_seconds": joined.Policy.Policy.Expiry.ObservationIntervalSeconds})
	query, err := local.LaunchReadinessQuery(launch, ack.Session.ID, challenge, body)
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

func hostedAttachReply(reply Reply, err error) error {
	if err == nil && reply.Code != contract.CodeOK {
		return &contract.Refusal{Code: reply.Code, RetryAfter: reply.RetryAfter}
	}
	return err
}
