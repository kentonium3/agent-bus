package api

import (
	"io"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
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
		Events:     strings.Fields("start ready request rule_applied retention_run snapshot beat_failed transport_error request_panic carry_unknown_counters shutdown"),
		Codes: strings.Fields(`ok unchanged usage_invalid request_invalid request_too_large version_unsupported method_not_allowed unsupported confirmation_required
interrupted credential_missing insecure_endpoint unauthenticated session_expired forbidden not_member
root_not_found not_found state_conflict retry_key_reused busy recipient_unknown role_vacant reply_target_invalid approval_stale
prerequisite_missing disabled unsafe_location record_corrupt migration_required choice_required outcome_unknown bus_unreachable response_invalid redirect_refused response_too_large could_not_check lease_not_held operator_stopped channel_not_ready admin_settings_missing admin_settings_invalid admin_setting_in_export role_owner_ambiguous internal_error`),
		Rules: strings.Fields(`session_lease retirement away_hold intent_deadline join_deadline not_begun delivery_stalled handover_uncertain session_lease_floor holder_gone restore superseded_observation replay_receipt settled_reservation
inactive assignee_gone lead_absent commitment_quiet commitment_unresponsive commitment_abandoned wait_expired session_away
signal_settled signal_lead_step signal_expired`),
	})
}

func logOperations(ops []op.Op) []string {
	names := []string{"http.unresolved"}
	for _, group := range [][]op.Op{ops, healthOps()} {
		for _, operation := range group {
			names = append(names, operation.Name)
		}
	}
	return names
}
