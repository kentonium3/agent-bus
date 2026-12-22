package wake

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

const defaultSeconds = 30

type expiry struct {
	Heartbeat   int `json:"heartbeat_seconds"`
	Observation int `json:"observation_interval_seconds"`
}

type intervals struct {
	heartbeat, observation time.Duration
	observationSeconds     int
}

func validSeconds(seconds int) bool { return seconds >= 1 && seconds <= 3600 }

func (s *supervisor) cachedHeartbeat() time.Duration {
	cached, err := s.local.ReadPolicy(s.conversation)
	if err == nil && validSeconds(cached.HeartbeatSeconds) {
		return time.Duration(cached.HeartbeatSeconds) * s.second
	}
	return defaultSeconds * s.second
}

func (s *supervisor) domainNow() time.Time {
	if s.now != nil {
		return s.now()
	}
	return time.Now()
}

func (s *supervisor) intentRemaining(deadline time.Time) time.Duration {
	remaining := deadline.Sub(s.domainNow())
	if s.second == time.Second {
		return remaining
	}
	return time.Duration(float64(remaining) * (float64(s.second) / float64(time.Second)))
}

func (s *supervisor) boundIntent(ctx context.Context, deadline time.Time) (context.Context, context.CancelFunc) {
	if deadline.IsZero() {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, s.intentRemaining(deadline))
}

// finalPoll records whether the last poll before the deadline has been reserved.
func intentPollDelay(remaining, floor, heartbeat time.Duration, finalPoll bool) (delay time.Duration, final bool) {
	switch {
	case remaining <= 0:
		return 0, finalPoll
	case finalPoll:
		return remaining, true
	case remaining <= 2*floor:
		return remaining / 2, true
	default:
		return min(heartbeat, max(floor, remaining/4)), false
	}
}

func (s *supervisor) intervals(policy *expiry) intervals {
	if policy != nil && validSeconds(policy.Heartbeat) && validSeconds(policy.Observation) {
		return s.makeIntervals(*policy)
	}
	cached, err := s.local.ReadPolicy(s.conversation)
	if err == nil {
		return s.makeIntervals(expiry{cached.HeartbeatSeconds, cached.ObservationIntervalSeconds})
	}
	reason := "unreadable"
	switch {
	case errors.Is(err, os.ErrNotExist):
		reason = "missing"
	case codeOf(cli.Reply{}, err) == contract.CodeRecordCorrupt:
		reason = "invalid"
	}
	if !s.fallbackLogged {
		s.log.write("no cached role policy for this conversation (" + reason + "). Using the slice-1 default timers (heartbeat 30 s, readiness 30 s).")
		s.fallbackLogged = true
	}
	return s.makeIntervals(expiry{defaultSeconds, defaultSeconds})
}

func (s *supervisor) makeIntervals(policy expiry) intervals {
	return intervals{time.Duration(policy.Heartbeat) * s.second, time.Duration(policy.Observation) * s.second, policy.Observation}
}

func (s *supervisor) refreshWrite() call {
	return replayable(s.client, func(ctx context.Context) (cli.Reply, error) {
		return s.client.Call(ctx, cli.Request{
			Operation: "session.refresh", Conversation: s.conversation, Body: json.RawMessage(`{"schema_version":1}`),
		})
	})
}

// currentTimers returns the live binding's timers, which a timer change
// updates without replacing the poller (AD-10), or fallback outside live.
func (s *supervisor) currentTimers(fallback intervals) intervals {
	if current := s.timers.Load(); current != nil {
		return *current
	}
	return fallback
}

// replyExpiry returns the current timers an ok session.refresh or continuity
// session.join carries (D103), or nil.
func replyExpiry(reply cli.Reply) *expiry {
	var data struct{ Expiry *expiry }
	if reply.Code != contract.CodeOK || json.Unmarshal(reply.Data, &data) != nil || data.Expiry == nil ||
		!validSeconds(data.Expiry.Heartbeat) || !validSeconds(data.Expiry.Observation) {
		return nil
	}
	return data.Expiry
}

// heartbeat refreshes the session. When a refresh carries timers that differ
// from the ones it runs on, it hands them to live and stops, so live can
// replace every timed worker (AD-10).
func (s *supervisor) heartbeat(ctx context.Context, timing intervals, failures chan<- terminal, changes chan<- expiry) {
	refresh := s.refreshWrite()
	var episode bool
	for wait(ctx, timing.heartbeat) {
		var started time.Time
		if s.onRefresh != nil {
			started = s.domainNow()
		}
		reply, err := refresh(ctx)
		code := codeOf(reply, err)
		if sessionFailure(code) {
			reportFailure(ctx, failures, stopped(reply, err))
			return
		}
		if code != contract.CodeOK && ctx.Err() == nil {
			s.logTransport(ctx, &episode, code)
		} else {
			episode = false
			if code == contract.CodeOK && s.onRefresh != nil {
				s.onRefresh(started)
			}
			if next := replyExpiry(reply); next != nil && s.makeIntervals(*next) != timing {
				select {
				case changes <- *next:
				case <-ctx.Done():
				}
				return
			}
		}
	}
}

func (s *supervisor) readiness(ctx context.Context, session sessionView, timing intervals, nonce string) {
	ticker := time.NewTicker(timing.observation)
	defer ticker.Stop()
	for ctx.Err() == nil {
		s.observe(ctx, timing, "wake_readiness", "ready", session, nonce)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

type observation struct {
	Version    int    `json:"schema_version"`
	ID         string `json:"observation_id"`
	Subject    string `json:"subject"`
	Value      string `json:"value"`
	ObservedAt string `json:"observed_at"`
	Interval   int    `json:"interval_seconds"`
}

var observationSpace = new(big.Int).Exp(big.NewInt(36), big.NewInt(26), nil)

func (s *supervisor) observe(ctx context.Context, timing intervals, subject, value string, session sessionView, nonce string) {
	if ctx.Err() != nil {
		return
	}
	number, err := rand.Int(rand.Reader, observationSpace)
	if err != nil {
		s.log.write("could not generate an observation id.")
		return
	}
	digits := number.Text(36)
	id := "o-" + strings.Repeat("0", 26-len(digits)) + digits
	body, _ := json.Marshal(observation{1, id, subject, value, contract.FormatTime(s.domainNow()), timing.observationSeconds})
	req := cli.Request{Operation: "observation.report", Conversation: s.conversation, Body: body}
	if nonce != "" && session.launch != "" {
		req.Query, err = s.local.LaunchReadinessQuery(session.launch, session.ID, nonce, body)
		if err != nil {
			s.log.write("could not authenticate readiness (" + string(codeOf(cli.Reply{}, err)) + ").")
			return
		}
	}
	reply, err := s.client.Call(ctx, req)
	if code := codeOf(reply, err); code != contract.CodeOK && ctx.Err() == nil {
		s.log.write("could not report " + subject + " (" + string(code) + ").")
	}
}
