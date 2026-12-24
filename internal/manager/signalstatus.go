package manager

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
)

// signal.status is the operator's read of the signals, the producer
// credentials and the types that are on. It shows the record as the messages
// left it and carries no store detail, secret or hash.

// statusSignal is a signal record without its store members.
type statusSignal struct {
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
	Projects     []statusProject `json:"projects"`
}

// statusProject is a project's progress. Each told session carries whether
// its latest delivery is acknowledged, in role then session order.
type statusProject struct {
	Project      string       `json:"project"`
	Stage        string       `json:"stage"`
	LeadStepEnds *string      `json:"lead_step_ends"`
	Lead         *signalTold  `json:"lead"`
	Told         []statusTold `json:"told"`
}

type statusTold struct {
	signalTold
	Acknowledged bool `json:"acknowledged"`
}

func (s *Service) signalStatusOp() op.Op {
	return op.Op{Name: "signal.status", Method: "GET", Bearers: op.Operator, Owner: "manager", Policy: readPolicy, OK: 200,
		Shape: object(), Handle: s.signalStatus}
}

func (s *Service) signalStatus(c *op.Call) (contract.Result, error) {
	signals, types := []statusSignal{}, []map[string]any{}
	err := s.owned.In(c.Tx).Scan(signalsFamily, nil, func(_ []any, raw []byte) error {
		var r signalRecord
		if err := json.Unmarshal(raw, &r); err != nil {
			return err
		}
		view := statusSignal{r.Type, r.Episode, r.Level, r.Reported, r.ObservedAt, r.RaisedAt, r.Deadline, r.SentDeadline, r.ShortWarning,
			r.ExpiresAt, r.Settling, []statusProject{}}
		for _, p := range r.Projects {
			told, roles := []statusTold{}, map[string]string{}
			for _, entry := range p.Told {
				state, err := s.deps.Publisher.DeliveryState(c.Tx, entry.Delivery)
				if err != nil {
					return err
				}
				session, _, err := s.deps.Members.Session(c.Tx, entry.Session)
				if err != nil {
					return err
				}
				roles[entry.Session], told = session.Role, append(told, statusTold{entry, state.Consumption == "acknowledged"})
			}
			slices.SortFunc(told, func(a, b statusTold) int {
				return cmp.Or(strings.Compare(roles[a.Session], roles[b.Session]), strings.Compare(a.Session, b.Session))
			})
			view.Projects = append(view.Projects, statusProject{p.Project, p.Stage, p.LeadStepEnds, p.Lead, told})
		}
		signals = append(signals, view)
		return nil
	})
	if notice, on := s.deps.Policy.SignalPolicy(signalPower, core.SignalNotice); on { // each type that is on, with its effective policy
		urgent, _ := s.deps.Policy.SignalPolicy(signalPower, core.SignalUrgent)
		var step *int // null unless the lead is told first
		if urgent.Deliver == core.DeliverLeadsThenSeats {
			step = &urgent.LeadStepSeconds
		}
		types = append(types, map[string]any{"type": signalPower, "notice": map[string]string{"deliver": notice.Deliver},
			"urgent": map[string]any{"deliver": urgent.Deliver, "lead_step_seconds": step}})
	}
	if err != nil {
		return contract.Result{}, err
	}
	producers, err := s.deps.Producers(c.Tx)
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"signals": signals, "producers": producers, "types": types}}, err
}
