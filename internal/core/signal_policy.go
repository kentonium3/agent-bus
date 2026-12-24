package core

// Who hears one level of a signal type.
const (
	DeliverLeads          = "leads"
	DeliverAll            = "all"
	DeliverLeadsThenSeats = "leads_then_seats"
)

// SignalPolicy is the admin's delivery policy for one level of a signal type.
// LeadStepSeconds is set only with DeliverLeadsThenSeats.
type SignalPolicy struct {
	Deliver         string
	LeadStepSeconds int
}
