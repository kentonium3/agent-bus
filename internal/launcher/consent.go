package launcher

import (
	"context"
	"errors"
	"regexp"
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
	// One detection poll a second, thirty at most, and one deadline for the
	// whole exchange, tmux commands included.
	consentPolls = 30
)

var (
	consentInterval       = time.Second // The driver shortens it.
	errConsentUnconfirmed = errors.New("consent screen did not clear after confirmation")
	errConsentPane        = errors.New("cannot identify the provider pane")
	consentPane           = regexp.MustCompile(`^%[0-9]+$`)
)

// Consent confirms the provider's dev-channels prompt for a detached seat. It
// reads only the visible screen of the pane the launch started, sends the key
// at most once, and reports confirmed only after the prompt has gone. An
// error means no outcome was observed; the launch child journals not_seen.
func (t Terminal) Consent(ctx context.Context, process Process) (Consent, error) {
	return t.consent(ctx, process, consentPolls*consentInterval, consentInterval)
}

func (t Terminal) consent(parent context.Context, process Process, bound, interval time.Duration) (Consent, error) {
	if err := t.checkEndpoint(); err != nil {
		return "", err
	}
	if !contract.ValidLaunchID(process.ID) {
		return "", errors.New("invalid terminal target")
	}
	ctx, cancel := context.WithTimeout(parent, bound)
	defer cancel()
	tmux := func(args ...string) (string, error) {
		out, err := t.command(ctx, append([]string{"-S", t.Socket}, args...)...).Output()
		return string(out), err
	}
	// The session must hold exactly the one pane the launch created. Its ID is
	// stable, so a later split or window switch cannot redirect the key.
	// Without -S or -E, capture-pane omits the scrollback.
	pane, err := tmux("list-panes", "-s", "-t", "=ab-"+process.ID, "-F", "#{pane_id}")
	if pane = strings.TrimSpace(pane); err != nil || !consentPane.MatchString(pane) {
		return "", errors.Join(errConsentPane, parent.Err(), err)
	}
	sent, observed := false, false
	for polls := 1; ; polls++ {
		screen, err := tmux("capture-pane", "-p", "-t", pane)
		observed = observed || err == nil
		if err == nil && sent && !strings.Contains(screen, consentPrompt) {
			return ConsentConfirmed, nil
		}
		if err == nil && !sent && consentSelectedRow(screen) {
			// Verify sooner than detect, so a late match still gets checked.
			sent, interval = true, interval/10
			_, err = tmux("send-keys", "-t", pane, consentKey)
		}
		if err == nil && !sent && polls == consentPolls {
			return ConsentNotSeen, nil
		}
		if err == nil {
			select {
			case <-ctx.Done():
			case <-time.After(interval):
				continue
			}
		}
		switch {
		case parent.Err() != nil:
			return "", parent.Err()
		case ctx.Err() == nil:
			return "", err
		case sent:
			return "", errConsentUnconfirmed
		case !observed:
			// No capture ever succeeded, so there is nothing to report.
			return "", errors.Join(ctx.Err(), err)
		}
		return ConsentNotSeen, nil
	}
}

// The whole row must be the selected first choice: the text quoted inside
// another line, or with another choice selected, is not the prompt.
func consentSelectedRow(screen string) bool {
	for line := range strings.SplitSeq(screen, "\n") {
		if strings.TrimSpace(line) == consentSelected {
			return true
		}
	}
	return false
}
