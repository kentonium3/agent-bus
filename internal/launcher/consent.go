package launcher

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

// Consent is the dispatch journal's consent value (C-15).
type Consent string

const (
	ConsentConfirmed Consent = "confirmed"
	ConsentNotSeen   Consent = "not_seen"

	// The dev-channels prompt with its first choice selected, and the one key
	// that accepts it. The prompt text is in Claude Code 2.1.354 (M3).
	consentPrompt   = "I am using this for local development"
	consentSelected = "❯ 1. " + consentPrompt
	consentKey      = "Enter"
	consentPolls    = 30
	consentInterval = time.Second
)

var errConsentUnconfirmed = errors.New("consent screen did not clear after confirmation")

// Consent confirms the provider's dev-channels prompt for a detached seat. It
// reads only the visible pane of the launch's own session, sends the key at
// most once, and reports confirmed only after the prompt has gone. An error
// means there is no outcome to journal.
func (t Terminal) Consent(ctx context.Context, process Process) (Consent, error) {
	return t.consent(ctx, process, func(ctx context.Context) error {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(consentInterval):
			return nil
		}
	})
}

func (t Terminal) consent(ctx context.Context, process Process, wait func(context.Context) error) (Consent, error) {
	if err := t.checkEndpoint(); err != nil {
		return "", err
	}
	if !contract.ValidLaunchID(process.ID) {
		return "", errors.New("invalid terminal target")
	}
	// The trailing colon makes tmux read the name as an exact session, not a
	// pane pattern. Without -S or -E, capture-pane omits the scrollback.
	pane := func(command ...string) []string {
		return append(append([]string{"-S", t.Socket}, command...), "-t", "=ab-"+process.ID+":")
	}
	sent := false
	for range consentPolls {
		screen, err := t.command(ctx, pane("capture-pane", "-p")...).Output()
		if err != nil {
			return "", err
		}
		seen := strings.Contains(string(screen), consentSelected)
		if sent && !seen {
			return ConsentConfirmed, nil
		}
		if seen && !sent {
			sent = true
			if err := t.command(ctx, append(pane("send-keys"), consentKey)...).Run(); err != nil {
				return "", err
			}
		}
		if err := wait(ctx); err != nil {
			return "", err
		}
	}
	if sent {
		return "", errConsentUnconfirmed
	}
	return ConsentNotSeen, nil
}
