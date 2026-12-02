package wake

import (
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

var (
	conversationRef = regexp.MustCompile(`^[A-Za-z0-9._:-]{1,128}$`)
	nonceForm       = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
	policyIntent    = regexp.MustCompile(`^j-[0-9a-z]{26}$`)
	policyDigest    = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

func Main(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	return attach(args, stdin, stdout, stderr, time.Second)
}

// AttachTiming lets acceptance tests control intent deadlines and observe
// continuity poll dispatches. Zero values use normal CLI timing.
type AttachTiming struct {
	Now                 func() time.Time
	ContinuityPollFloor time.Duration
	OnContinuityPoll    func(final bool)
}

func MainWithTiming(args []string, stdin io.Reader, stdout, stderr io.Writer, timing AttachTiming) int {
	return attachWithTiming(args, stdin, stdout, stderr, time.Second, timing)
}

func attach(args []string, stdin io.Reader, stdout, stderr io.Writer, second time.Duration) int {
	return attachWithTiming(args, stdin, stdout, stderr, second, AttachTiming{})
}

func attachWithTiming(args []string, stdin io.Reader, stdout, stderr io.Writer, second time.Duration, timing AttachTiming) int {
	log := diagnostic{out: stderr}
	if (len(args) != 3 && len(args) != 5) || args[0] != "attach" ||
		args[1] != "--conversation" || !conversationRef.MatchString(args[2]) ||
		len(args) == 5 && (args[3] != "--channel-nonce" || !nonceForm.MatchString(args[4])) {
		log.write("usage_invalid")
		return 2
	}
	local, err := cli.DefaultLocal()
	if err != nil {
		log.write(string(codeOf(cli.Reply{}, err)))
		return 2
	}
	if len(args) == 5 {
		if err := local.WriteNonce(args[2], args[4]); err != nil {
			log.write(string(codeOf(cli.Reply{}, err)))
			return 2
		}
		return 0
	}

	log.write("operator hold checks are deferred until seats are available in slice 4.")
	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan int, 1)
	var exitOnce sync.Once
	exit := func(code int) {
		exitOnce.Do(func() {
			cancel()
			result <- code
		})
	}

	client := cli.NewClient(local, nil)
	peer := mcpPeer{out: make(chan outputLine), ready: make(chan struct{}),
		tools: &channelTools{client: client, conversation: args[2]}}
	var workers sync.WaitGroup
	workers.Go(func() { peer.write(ctx, stdout, exit) })
	readerDone := make(chan struct{})
	go func() {
		defer close(readerDone)
		peer.read(ctx, stdin, exit)
	}()
	s := supervisor{
		local: local, client: client, conversation: args[2],
		second: second, now: timing.Now, peer: peer, log: &log, hold: seatless{},
		continuityPollFloor: timing.ContinuityPollFloor, onContinuityPoll: timing.OnContinuityPoll,
		hinted: make(map[string]bool),
	}
	workers.Go(func() {
		select {
		case <-peer.ready:
			if code := s.run(ctx); code != "" {
				exitOnce.Do(func() {
					cancel()
					log.write(string(code))
					result <- 2
				})
			}
		case <-ctx.Done():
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
	return code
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
