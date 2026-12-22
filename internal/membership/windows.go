package membership

import "time"

// The two windows of the away state (D109, NFR-001). Each is a constant,
// which agent-bus#296 makes an admin setting: no flag, policy member, skill
// text or MCP tool names or reads them today. AwayHold equals the default of
// the commitment away limit (commitment_away_limit_seconds), which is a
// separate, configurable setting.
const (
	// AwayHold runs from the lapse (away_since) to held_until, when an away
	// session becomes gone.
	AwayHold = 72 * time.Hour
	// ResumeWindow runs from retirement.at, inclusive; within it a
	// rule-retired session can resume.
	ResumeWindow = 7 * 24 * time.Hour
)
