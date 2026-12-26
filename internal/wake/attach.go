package wake

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

// The contract fixes the provider handshake bound; it is not a setting.
const handshakeBoundSeconds = 60

var (
	conversationRef = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)
	nonceForm       = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
	policyIntent    = regexp.MustCompile(`^j-[0-9a-z]{26}$`)
	policyDigest    = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

func Main(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return MainWithTiming(args, stdin, stdout, stderr, AttachTiming{})
}

// holdConversation is a seam for tests that must observe an attach waiting
// for the conversation lock.
var holdConversation = (*cli.Local).HoldConversation

// AttachTiming lets acceptance tests control intent deadlines and observe
// continuity poll dispatches. Zero values use normal CLI timing.
type AttachTiming struct {
	Now func() time.Time
	// Unit is the length of one attach second. Zero means one second.
	Unit                time.Duration
	ContinuityPollFloor time.Duration
	OnContinuityPoll    func(final bool)
	OnRefresh           func(time.Time)
	Dispatch            ProviderDispatch
}

func MainWithTiming(args []string, stdin io.Reader, stdout, stderr io.Writer, timing AttachTiming) int {
	return attachWithTiming(args, stdin, stdout, stderr, cmp.Or(timing.Unit, time.Second), timing)
}

func attachWithTiming(args []string, stdin io.Reader, stdout, stderr io.Writer, second time.Duration, timing AttachTiming) int {
	answerDeadline := time.Now().Add(2 * second)
	log := diagnostic{out: stderr}
	if codexArgs(args) {
		return attachCodex(stdin, stdout, &log, second)
	}
	conversation, launch, candidate, waitForJoin, ok := attachArgs(args)
	if !ok {
		log.write("usage_invalid")
		return 2
	}
	local, err := cli.DefaultLocal()
	if err != nil {
		log.write(string(codeOf(cli.Reply{}, err)))
		return 2
	}
	if candidate != "" {
		return reportAnswer(local, conversation, candidate, answerDeadline, second, &log)
	}
	// One listener per conversation (D92): hold the lock before any MCP or bus
	// traffic, and keep it until attach returns.
	release, err := holdConversation(local, conversation, cli.AttachHoldWait/time.Second*second)
	if err != nil {
		code := string(codeOf(cli.Reply{}, err))
		if code == string(contract.CodeConversationHeld) {
			code += ": conversation " + conversation + " is already held by another live session on this machine; close the duplicate session, or restart the seat"
		}
		log.write(code)
		return 2
	}
	defer func() { _ = release() }()
	handshakeTimer := time.NewTimer(handshakeBoundSeconds * second)
	defer handshakeTimer.Stop()

	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan int, 1)
	var exitOnce sync.Once
	finish := func(code int) {
		cancel()
		result <- code
	}
	exit := func(code int) {
		exitOnce.Do(func() { finish(code) })
	}

	client := cli.NewClient(local, nil)
	peer := mcpPeer{out: make(chan outputLine), ready: make(chan struct{}), calls: new(toolCalls),
		tools: &channelTools{client: client, conversation: conversation}}
	// The join tools send the operator's form through this peer (D134).
	peer.tools.join = &joinTools{client: client, state: local.ReadConversation, conversation: conversation, request: peer.request, formCapable: peer.formCapable}
	var workers sync.WaitGroup
	writerDone := make(chan struct{})
	go func() {
		defer close(writerDone)
		peer.write(ctx, stdout, exit)
	}()
	readerDone := make(chan struct{})
	go func() {
		defer close(readerDone)
		peer.read(ctx, stdin, exit)
	}()
	s := supervisor{
		local: local, client: client, conversation: conversation,
		second: second, now: timing.Now, peer: peer, log: &log, launch: launch, waitForJoin: waitForJoin,
		continuityPollFloor: timing.ContinuityPollFloor, onContinuityPoll: timing.OnContinuityPoll, onRefresh: timing.OnRefresh,
		hinted: make(map[string]bool), dispatch: timing.Dispatch,
	}
	// The wait file is reset beside the handshake, never ahead of it: the
	// handshake bound counts from the lock (D106, D113).
	reset := make(chan struct{})
	go func() {
		defer close(reset)
		s.settleAckWait(ctx)
	}()
	workers.Go(func() {
		select {
		case <-peer.ready:
		case <-handshakeTimer.C:
			if peer.handshakeExpired(&exitOnce, &log, finish) {
				return
			}
		case <-ctx.Done():
			return
		}
		select {
		case <-reset:
		case <-ctx.Done():
			return
		}
		if end := s.run(ctx); end.code != "" {
			exitOnce.Do(func() {
				step := s.terminalStep
				if waitForJoin {
					end.command, step = "", operatorJoinStep(end.code)
				}
				reportTerminal(ctx, peer, &log, end, step, second)
				finish(2)
			})
		}
	})

	code := <-result
	// On a bus refusal the reader can still be in Read. Close a stream that
	// supports cancellation. Arbitrary io.Reader implementations cannot be
	// interrupted, but no reader can issue work after the context is cancelled.
	select {
	case <-readerDone:
	default:
		if closer, ok := stdin.(io.Closer); ok {
			_ = closer.Close()
		}
	}
	workers.Wait()
	// A writer blocked in a stdout write the provider never reads cannot be
	// interrupted; after a short grace attach exits anyway, so the
	// conversation lock (D92) is released (WP08 review r1). The same grace
	// covers the wait file reset, which writes nothing once attach is ending,
	// and the tool calls: a cancelled call still updates its attempt record. A
	// call that is stuck for longer, say on a file lock, can outlive attach.
	callsDone := make(chan struct{})
	go func() {
		defer close(callsDone)
		peer.calls.wait()
	}()
	grace, stop := context.WithTimeout(context.Background(), second)
	defer stop()
	for _, done := range []<-chan struct{}{writerDone, reset, callsDone} {
		select {
		case <-done:
		case <-grace.Done():
		}
	}
	return code
}

// handshakeExpired handles the timer arm when ready may also have fired.
func (p mcpPeer) handshakeExpired(exitOnce *sync.Once, log *diagnostic, finish func(int)) bool {
	select {
	case <-p.ready:
		return false
	default:
	}
	exitOnce.Do(func() {
		log.write(terminalText(contract.CodeHandshakeTimeout))
		finish(2)
	})
	return true
}

// attachArgs reads the four attach forms. --wait-for-join is the launcher's
// (`agent-bus claude`): that attach never starts a join (agent-bus#428).
func attachArgs(args []string) (conversation, launch, nonce string, waitForJoin, valid bool) {
	if len(args) < 3 || len(args) > 5 || args[0] != "attach" {
		return
	}
	if len(args) == 5 && args[1] == "--launch-id" {
		return args[4], args[2], "", false, args[3] == "--conversation" &&
			contract.ValidLaunchID(args[2]) && conversationRef.MatchString(args[4])
	}
	if args[1] != "--conversation" || !conversationRef.MatchString(args[2]) {
		return
	}
	switch len(args) {
	case 4:
		if args[3] != "--wait-for-join" {
			return
		}
		waitForJoin = true
	case 5:
		if args[3] != "--channel-nonce" || !nonceForm.MatchString(args[4]) {
			return
		}
		nonce = args[4]
	}
	return args[2], "", nonce, waitForJoin, true
}

// terminalNoticeSeconds bounds the final notification write, so a provider
// that stopped reading stdout cannot hold attach open.
const terminalNoticeSeconds = 10

// terminal is why attach stops: the code and, when a bus refusal named one,
// its next-step command, which wake carries unchanged and never builds (K-11).
type terminal struct {
	code    contract.Code
	command string
}

// stopped is the terminal value of one call's outcome. The CLI's own attempt
// replay command is not the bus's command and is left out.
func stopped(reply cli.Reply, err error) terminal {
	if reply.AttemptCommand() {
		reply.Command = ""
	}
	return terminal{codeOf(reply, err), reply.Command}
}

// operatorJoinStep is the terminal next step of a launcher session: never a
// command from the bus, which can be a runnable join or enrol command; a lost
// session goes back to the operator (agent-bus#428). "" is the catalogue text.
func operatorJoinStep(code contract.Code) string {
	if code == contract.CodeNotMember || code == contract.CodeSessionExpired {
		return "Ask the operator to restart the session and run /agent-bus."
	}
	return ""
}

// reportTerminal sends the D100 terminal report: one final channel
// notification with the catalogue code, message and next step, then the same
// text on stderr. The next step is the bus's command when the refusal carried
// one, else the replay command of an expired acknowledgement wait (D113), else
// the catalogue text. The supervisor runs only after the MCP handshake, so the
// channel is ready here. A failed notification leaves the stderr line.
func reportTerminal(ctx context.Context, peer mcpPeer, log *diagnostic, end terminal, step string, second time.Duration) {
	code := end.code
	step = cmp.Or(end.command, step, contract.NextStepText(code))
	text := string(code) + ": " + contract.Message(code) + " Next: " + step
	ctx, cancel := context.WithTimeout(ctx, terminalNoticeSeconds*second)
	defer cancel()
	peer.notify(ctx, "agent-bus: "+text, map[string]string{"code": string(code), "message": contract.Message(code), "next_step": step})
	log.write(text)
}

func terminalText(code contract.Code) string {
	return string(code) + ": " + contract.Message(code) + " Next: " + contract.NextStepText(code)
}

type diagnostic struct {
	mu  sync.Mutex
	out io.Writer
}

func (d *diagnostic) write(message string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	fmt.Fprintln(d.out, "agent-bus: "+message)
}

func codeOf(reply cli.Reply, err error) contract.Code {
	if err == nil {
		return reply.Code
	}
	var refusal *contract.Refusal
	if errors.As(err, &refusal) {
		return refusal.Code
	}
	return contract.CodeInternalError
}

func wait(ctx context.Context, delay time.Duration) bool {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-timer.C:
		return ctx.Err() == nil
	case <-ctx.Done():
		return false
	}
}
