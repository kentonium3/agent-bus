package membership

import (
	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/core"
)

type statusItem struct {
	core.SessionView
	Readiness *core.ReadinessView `json:"readiness,omitempty"`
}

func (s *Service) statusItems(c *op.Call, views []core.SessionView) ([]any, error) {
	items := make([]any, 0, len(views))
	for _, view := range views {
		if c.Principal.Kind != op.Session || view.ID != c.Principal.SessionID {
			items = append(items, view)
			continue
		}
		var readiness core.ReadinessView
		if s.deps.Readiness != nil {
			var err error
			readiness, err = s.deps.Readiness.Readiness(c.Tx, view.ID, c.Now)
			if err != nil {
				return nil, err
			}
		}
		items = append(items, statusItem{SessionView: view, Readiness: &readiness})
	}
	return items, nil
}
