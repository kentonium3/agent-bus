package membership

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var (
	wakeConduct        = strEnum("silent", "headlines", "commentary")
	wakeMode           = strEnum("on", "off")
	wakeGroupProgress  = &contract.Shape{Kind: contract.Boolean}
	wakeConfigureShape = func() *contract.Shape {
		shape := versioned(
			contract.Member{Name: "conduct", Shape: wakeConduct},
			contract.Member{Name: "wake", Shape: wakeMode},
			contract.Member{Name: "wake_group_progress", Shape: wakeGroupProgress},
		)
		shape.Check = func(obj *contract.Object) *contract.Refusal {
			if len(obj.Fields) == 1 {
				return contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]string{"pointer": "", "reason": "missing"})
			}
			return nil
		}
		return shape
	}()
)

func (s *Service) wakeConfigureOp() op.Op {
	return op.Op{Name: "wake.configure", Method: "POST", Bearers: op.Session, Owner: "membership", OK: 200,
		Shape: wakeConfigureShape, Handle: s.configureWake,
		Policy: func(json.RawMessage, op.Principal) op.Policy {
			return op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewByHandler}
		},
	}
}

func (r sessionRecord) wakePreferences() core.WakePreferences {
	if r.Wake != nil {
		return *r.Wake
	}
	return core.WakePreferences{Conduct: "headlines", Wake: "on", GroupProgress: true}
}

func (r sessionRecord) wakeConfiguration() core.WakeConfiguration {
	prefs := r.wakePreferences()
	source := "default"
	if r.Wake != nil {
		source = "membership"
	}
	view := core.WakesFor{Wake: prefs.Wake, Source: source}
	if prefs.Wake == "off" {
		view.Direct, view.Group = []string{}, []string{}
		view.Summary = "Wake is off. No message wakes this session."
	} else {
		view.Direct = "every kind"
		view.Group = []string{"blocker", "question", "request"}
		if prefs.GroupProgress {
			view.Group = []string{"blocker", "progress", "question", "request"}
		}
		view.Summary = "Direct messages of every kind wake this session. Group messages wake it for " + strings.Join(view.Group, ", ") + "."
	}
	return core.WakeConfiguration{Session: r.ID, Preferences: prefs, WakesFor: view}
}

func (s *Service) configureWake(c *op.Call) (contract.Result, error) {
	r, err := s.requireLive(c.Tx, c.Principal.SessionID)
	if err != nil {
		return contract.Result{}, err
	}
	previous := r.wakePreferences()
	prefs := previous
	if err := json.Unmarshal(c.Body, &prefs); err != nil {
		return contract.Result{}, err
	}
	code := contract.CodeOK
	if r.Wake != nil && prefs == previous {
		code = contract.CodeUnchanged
	}
	r.Wake = &prefs
	at, err := c.WriteRenewalTime()
	if err != nil {
		return contract.Result{}, err
	}
	lease, _, err := s.expiryFor(c.Tx, r.Project)
	if err != nil {
		return contract.Result{}, err
	}
	old, err := contract.ParseTime(r.LeaseDeadline)
	if err != nil {
		return contract.Result{}, err
	}
	idle, err := s.IdleSince(c.Tx, r.ID)
	if err != nil {
		return contract.Result{}, err
	}
	if err := s.writeLease(c.Tx, &r, old, at.Add(lease).Truncate(time.Millisecond)); err != nil {
		return contract.Result{}, err
	}
	if idle != nil {
		s.recordIdle(c.Tx, r.ID, *idle, true)
	}
	view, err := s.sessionView(c.Tx, &r)
	if err != nil {
		return contract.Result{}, err
	}
	c.Renewed = &view
	return contract.Result{Code: code, Data: r.wakeConfiguration()}, nil
}

func (r sessionRecord) wakeSession() core.WakeSession {
	return core.WakeSession{
		WakeConfiguration: r.wakeConfiguration(),
		Project:           r.Project, Role: r.Role, State: r.State, Presence: r.Presence,
	}
}

func (s *Service) Wake(tx *storage.Tx, id string) (core.WakeSession, bool, error) {
	r, found, err := s.loadSession(tx, id)
	if err != nil || !found {
		return core.WakeSession{}, found, err
	}
	return r.wakeSession(), true, nil
}

func (s *Service) WakeProject(tx *storage.Tx, project string) ([]core.WakeSession, error) {
	records, err := s.sessions(tx, func(r sessionRecord) bool { return r.Project == project })
	if err != nil {
		return nil, err
	}
	views := make([]core.WakeSession, 0, len(records))
	for _, r := range records {
		views = append(views, r.wakeSession())
	}
	return views, nil
}
