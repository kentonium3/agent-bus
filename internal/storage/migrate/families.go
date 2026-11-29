package migrate

import (
	"slices"

	"github.com/kentonium3/agent-bus/internal/governance"
	"github.com/kentonium3/agent-bus/internal/identity"
	"github.com/kentonium3/agent-bus/internal/manager"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/messaging"
	"github.com/kentonium3/agent-bus/internal/roster"
	"github.com/kentonium3/agent-bus/internal/status"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Families supplies the complete product registration set to store opening
// and controller provisioning, before any owner handles are allocated.
func Families() []storage.Family {
	return slices.Concat(identity.Families(), governance.Families(), membership.Families(),
		messaging.Families(), roster.Families(), manager.Families(), status.Families())
}
