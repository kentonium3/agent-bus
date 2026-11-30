package status

import (
	"time"

	"github.com/kentonium3/agent-bus/internal/platform"
)

var beatComponents = [...]struct {
	name     string
	interval time.Duration
}{
	{ComponentAPI, APIInterval},
	{ComponentSweeper, SweeperInterval},
	{ComponentMaintenance, MaintenanceInterval},
}

func (s *Service) Beat(b Beat) {
	for _, component := range beatComponents {
		if b.Component != component.name {
			continue
		}
		s.mu.Lock()
		s.beats[b.Component] = b
		s.mu.Unlock()
		if !b.OK {
			s.Count("beats."+b.Component+".failures", 1)
			s.deps.Logger.Log("error", b.Component, "beat_failed", platform.Fields{Code: b.Code})
		}
		return
	}
}

func (s *Service) Beats(now time.Time) []BeatView {
	s.mu.Lock()
	defer s.mu.Unlock()
	views := make([]BeatView, 0, len(beatComponents))
	for _, component := range beatComponents {
		beat, seen := s.beats[component.name]
		if !seen {
			views = append(views, BeatView{Beat: Beat{Component: component.name}, State: BeatState(nil, component.interval, now)})
			continue
		}
		interval := beat.Interval
		if interval <= 0 {
			interval = component.interval
		}
		views = append(views, BeatView{Beat: beat, State: BeatState(&beat, interval, now)})
	}
	return views
}
