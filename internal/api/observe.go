package api

import (
	"io"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (h *handler) observe(name string, code contract.Code, started time.Time) {
	status := contract.Status(code)
	if h.app.Status != nil {
		h.app.Status.Count("requests."+status, 1)
		h.app.Status.Count("codes."+string(code), 1)
	}
	h.app.Logger.Log("info", "api", "request", platform.Fields{
		Operation: name, Status: status, Code: string(code), DurationMS: time.Since(started).Milliseconds(),
	})
}

func (app *components) beforeWrite(tx *storage.Tx) error {
	tx.OnCommitted(func() {
		logRules(app.Logger, "api", tx.Rules())
		if tx.Wrote() && app.Notifier != nil {
			app.Notifier.Broadcast()
		}
	})
	if app.Status != nil {
		return app.Status.FlushCounters(tx)
	}
	return nil
}

func logRules(logger *platform.Logger, component string, rules []string) {
	for _, rule := range rules {
		logger.Log("info", component, "rule_applied", platform.Fields{Rule: rule})
	}
}

func serverLogger(w io.Writer, clock platform.Clock) *platform.Logger {
	// Keep the allowlists aligned with local.log-line:1.
	return platform.NewLogger(w, clock, platform.Registry{
		Components: strings.Fields("api sweeper maintenance storage status"),
		Events:     strings.Fields("start ready request rule_applied retention_run snapshot beat_failed transport_error request_panic shutdown"),
		Operations: strings.Fields(`controller.snapshot controller.status governance.acknowledge governance.plan governance.publish health.live health.ready http.unresolved
identity.issue identity.register identity.revoke message.ack message.delivery message.plan message.read message.reconcile message.reply message.send
observation.report project.configure project.roster session.join session.leave session.refresh session.remove session.status work.assign work.begin work.cancel work.finish work.read`),
		Codes: strings.Fields(`ok unchanged usage_invalid request_invalid request_too_large version_unsupported method_not_allowed unsupported confirmation_required
interrupted credential_missing insecure_endpoint unauthenticated session_expired forbidden not_member
root_not_found not_found state_conflict retry_key_reused busy recipient_unknown role_vacant reply_target_invalid approval_stale
prerequisite_missing unsafe_location record_corrupt migration_required choice_required outcome_unknown bus_unreachable response_invalid redirect_refused response_too_large could_not_check internal_error`),
		Rules: strings.Fields(`session_lease retirement intent_deadline not_begun delivery_stalled session_lease_floor holder_gone restore superseded_observation replay_receipt settled_reservation`),
	})
}
