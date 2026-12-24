package core

const (
	RuleSessionLease      = "session_lease"
	RuleRetirement        = "retirement"
	RuleAwayHold          = "away_hold"
	RuleIntentDeadline    = "intent_deadline"
	RuleInactive          = "inactive"
	RuleAssigneeGone      = "assignee_gone"
	RuleNotBegun          = "not_begun"
	RuleHandoverUncertain = "handover_uncertain"
	RuleDeliveryStalled   = "delivery_stalled"
	RuleSessionLeaseFloor = "session_lease_floor"
	RuleHolderGone        = "holder_gone"
	// Commitment ladder and lead absence rules, owned by manager.
	RuleCommitmentQuiet        = "commitment_quiet"
	RuleCommitmentUnresponsive = "commitment_unresponsive"
	RuleCommitmentAbandoned    = "commitment_abandoned"
	RuleLeadAbsent             = "lead_absent"
	// Manager's internal sweep key for an open wait's deadline; never stored as an alert (R-05).
	RuleWaitExpired = "wait_expired"
	// The alert rule of a signal message, and manager's three timed signal rules.
	RuleExternalSignal = "external_signal"
	RuleSignalSettled  = "signal_settled"
	RuleSignalLeadStep = "signal_lead_step"
	RuleSignalExpired  = "signal_expired"
)

func CompareDue(a, b Due) int {
	if order := a.Deadline.Compare(b.Deadline); order != 0 {
		return order
	}
	if order := ruleOrder(a.Rule) - ruleOrder(b.Rule); order != 0 {
		return order
	}
	if a.Subject < b.Subject {
		return -1
	}
	if a.Subject > b.Subject {
		return 1
	}
	return 0
}

func ruleOrder(rule string) int {
	switch rule {
	case RuleSessionLease:
		return 0
	case RuleRetirement:
		return 1
	case RuleAwayHold:
		// Ahead of every work and commitment rule: at a tie the session is
		// gone before commitment_abandoned judges its owner (D109).
		return 2
	case RuleNotBegun:
		return 3
	case RuleDeliveryStalled:
		return 4
	case RuleHandoverUncertain:
		return 5
	case RuleIntentDeadline:
		return 6
	case RuleInactive:
		return 7
	case RuleAssigneeGone:
		return 8
	case RuleWaitExpired: // After the commitment rules: abandonment wins a tie (R-03).
		return 10
	// The signal rules run last and in this order: a level that settles ends
	// the lead step, and a level about to be sent is not replaced by unknown.
	case RuleSignalSettled:
		return 11
	case RuleSignalLeadStep:
		return 12
	case RuleSignalExpired:
		return 13
	default:
		return 9
	}
}
