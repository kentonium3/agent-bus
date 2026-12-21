package messaging

import "github.com/kentonium3/agent-bus/internal/api/op"

// requireStanding no longer refuses: project acknowledgement is advisory and
// gates no write (AD-4). Grants are still checked from current policy by the
// pipeline. Delete it together with its last caller.
func (s *Service) requireStanding(*op.Call) error { return nil }
