package governance

import (
	"encoding/json"
	"slices"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Governance is the one source of timers, floors, limits and capacities. They
// come from Deps.Settings, the value the controller loaded at start. It never
// changes while the controller runs; a nil value gives the built-ins. Every
// lookup resolves afresh, so a project or program membership created after
// start needs no restart.

// Expiry returns every timer set for project, from the settings value alone:
// it reads nothing from the store. It is always found: a project the file
// does not name gets the defaults.
func (s *Service) Expiry(_ *storage.Tx, project string) (core.Expiry, bool, error) {
	return s.deps.Settings.Effective(project, nil).Expiry, true, nil
}

// FlooredExpiry is Expiry with the floors of the programs that contain project
// applied. Only the commitment thresholds have floors, so only their reader
// pays for the program scan.
func (s *Service) FlooredExpiry(tx *storage.Tx, project string) (core.Expiry, error) {
	var programs []string
	err := s.owned.In(tx).Scan("programs", nil, func(_ []any, raw []byte) error {
		var view ProgramView
		if err := json.Unmarshal(raw, &view); err != nil {
			return err
		}
		if slices.Contains(view.Projects, project) {
			programs = append(programs, view.ID)
		}
		return nil
	})
	return s.deps.Settings.Effective(project, programs).Expiry, err
}

// SignalPolicy returns who hears level of signalType, and whether the admin
// turned the type on. It reads the settings value alone. The policy is zero
// when the type is off, and for a level that has none, as clear.
func (s *Service) SignalPolicy(signalType, level string) (core.SignalPolicy, bool) {
	policy, on := s.deps.Settings.SignalPolicy(signalType, level)
	out := core.SignalPolicy{Deliver: policy.Deliver.Value}
	if policy.LeadStepSeconds != nil {
		out.LeadStepSeconds = policy.LeadStepSeconds.Value
	}
	return out, on
}

// SeatMaximum returns the most seats project may hold, and whether the admin
// set one; unset is no limit. It satisfies membership's optional ProjectLimits
// interface. The maximum is never applied to core.RoleEntry: it is not part
// of the presented policy or its digest.
func (s *Service) SeatMaximum(_ *storage.Tx, project string) (int, bool, error) {
	maximum, set := s.deps.Settings.SeatMaximum(project)
	return maximum.Value, set, nil
}

// requiredTimers are the members core.Expiry always encodes.
var requiredTimers = func() (required map[string]int) {
	raw, _ := json.Marshal(core.Expiry{})
	_ = json.Unmarshal(raw, &required)
	return required
}()

// presented returns the timers shown to sessions, in today's shape: the
// required members always, an optional one only when the file sets it.
// Floors bound the controller's own evaluation and are not presented.
func (s *Service) presented(project string) (expiry core.Expiry) {
	shown := map[string]int{}
	for _, value := range s.deps.Settings.Effective(project, nil).Values {
		if _, required := requiredTimers[value.Name]; required || value.Source != adminsettings.SourceBuiltIn {
			shown[value.Name] = value.Value
		}
	}
	raw, _ := json.Marshal(shown)
	_ = json.Unmarshal(raw, &expiry)
	return expiry
}

// withAdminValues sets the role's limit and capacity. Callers apply it after
// any digest is computed, so an admin edit stales no acknowledgement.
func (s *Service) withAdminValues(project string, role core.RoleEntry) core.RoleEntry {
	role.Limit = s.deps.Settings.RoleLimit(project, role.Role).Value
	role.Capacity = s.deps.Settings.RoleCapacity(project, role.Role).Value
	return role
}
