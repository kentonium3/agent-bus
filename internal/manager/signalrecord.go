package manager

import (
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// The signal record: one per signal type, keyed by the type, so each change
// to a signal is one atomic write. A type with no record has never been
// reported. This file holds the stored shape only.
const (
	signalsFamily = "signals"
	signalPower   = "power"

	// A project's progress within an episode.
	stageWaitingLead   = "waiting_lead"
	stageLeadTold      = "lead_told"
	stageLeadDirecting = "lead_directing"
	stageSeatsTold     = "seats_told"
)

var (
	sessionID  = contract.PatternedString(`^s-[0-9a-z]{26}$`)
	deliveryID = contract.PatternedString(`^d-[0-9a-z]{26}$`)
	toldShape  = object(contract.RequiredMember("session", sessionID), contract.RequiredMember("delivery", deliveryID))
	signalType = enum(signalPower)
	// The id is the type, as the key is.
	signalShape = storage.RecordShape(signalType,
		contract.RequiredMember("type", signalType),
		contract.RequiredMember("episode", positive),
		contract.RequiredMember("level", enum(core.SignalNotice, core.SignalUrgent, core.SignalClear, core.SignalUnknown)),
		contract.RequiredMember("reported", enum(core.SignalNotice, core.SignalUrgent, core.SignalClear)),
		contract.RequiredMember("observed_at", alertTime),
		contract.RequiredMember("raised_at", alertTime),
		contract.RequiredMember("deadline", nullable(alertTime)),
		contract.RequiredMember("sent_deadline", nullable(alertTime)),
		contract.RequiredMember("short_warning", &contract.Shape{Kind: contract.Boolean}),
		contract.RequiredMember("expires_at", nullable(alertTime)),
		contract.RequiredMember("settling", nullable(object(
			contract.RequiredMember("level", enum(core.SignalNotice, core.SignalClear)), contract.RequiredMember("due_at", alertTime)))),
		contract.RequiredMember("projects", &contract.Shape{Kind: contract.Array, Items: object(
			contract.RequiredMember("project", slug),
			contract.RequiredMember("stage", enum(stageWaitingLead, stageLeadTold, stageLeadDirecting, stageSeatsTold)),
			contract.RequiredMember("lead_step_ends", nullable(alertTime)),
			contract.RequiredMember("lead", nullable(toldShape)),
			contract.RequiredMember("told", &contract.Shape{Kind: contract.Array, Items: toldShape}))}),
	)
)

// The family is additive: a store holds it from the first signal on.
func signalFamilies() []storage.Family {
	return []storage.Family{{Name: "manager/" + signalsFamily, Kind: storage.Record, Additive: true, Shape: signalShape}}
}

// signalRecord is the state of one signal type. Level is the last level sent
// and Reported the newest level reported; Reported is below Level only while
// settling. Deadline and SentDeadline are set only at urgent, and ExpiresAt
// is null at clear and unknown.
type signalRecord struct {
	storage.RecordMeta
	Type         string          `json:"type"`
	Episode      uint64          `json:"episode"`
	Level        string          `json:"level"`
	Reported     string          `json:"reported"`
	ObservedAt   string          `json:"observed_at"`
	RaisedAt     string          `json:"raised_at"`
	Deadline     *string         `json:"deadline"`
	SentDeadline *string         `json:"sent_deadline"`
	ShortWarning bool            `json:"short_warning"`
	ExpiresAt    *string         `json:"expires_at"`
	Settling     *signalSettling `json:"settling"`
	// Projects is ordered by project, and emptied when clear is sent.
	Projects []signalProject `json:"projects"`
}

// signalSettling is the highest level reported since the drop began, and when to send it.
type signalSettling struct {
	Level string `json:"level"`
	DueAt string `json:"due_at"`
}

// signalProject is one project's progress. LeadStepEnds is set only while the
// lead step runs, and Lead is the session and delivery last sent to the lead.
type signalProject struct {
	Project      string       `json:"project"`
	Stage        string       `json:"stage"`
	LeadStepEnds *string      `json:"lead_step_ends"`
	Lead         *signalTold  `json:"lead"`
	Told         []signalTold `json:"told"`
}

// signalTold is a session told in this episode, with its latest delivery.
type signalTold struct {
	Session  string `json:"session"`
	Delivery string `json:"delivery"`
}
