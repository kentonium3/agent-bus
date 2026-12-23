package status

import (
	jsonv2 "encoding/json/v2"
	"time"

	"github.com/kentonium3/agent-bus/internal/storage"
)

type SessionCounts struct {
	Idle    int `json:"idle"`
	Working int `json:"working"`
	Away    int `json:"away"`
	Gone    int `json:"gone"`
	Left    int `json:"left"`
	Retired int `json:"retired"`
}
type PendingGroup struct {
	Session, Project, Role string
	Count                  int
	Oldest                 time.Time
}
type ServerInfo struct {
	Version   string
	StartedAt time.Time
	Ready     bool
}
type Beat struct {
	Component string
	At        time.Time
	Interval  time.Duration
	OK        bool
	Code      string
}
type BeatView struct {
	Beat
	State string
}
type RetentionRule struct {
	Name string
	Age  time.Duration
}
type RetentionView struct {
	RetentionRule
	LastRun *time.Time
	Deleted uint64
}
type StatusQuery struct {
	Family, After string
	Limit         int
}
type carryBatch struct {
	ID     string
	Counts map[string]uint64
}

const (
	BeatFresh   = "fresh"
	BeatFailing = "failing"
	BeatStale   = "stale"
	BeatUnknown = "unknown"

	ComponentAPI         = "api"
	ComponentSweeper     = "sweeper"
	ComponentMaintenance = "maintenance"
	APIInterval          = 30 * time.Second
	SweeperInterval      = 250 * time.Millisecond // Matches manager.SweepInterval.
	MaintenanceInterval  = 30 * time.Second
	PendingStall         = 300 * time.Second
)

var RetentionRules = []RetentionRule{
	{"superseded_observation", 7 * 24 * time.Hour},
	{"replay_receipt", 24 * time.Hour},
	{"settled_reservation", 7 * 24 * time.Hour},
}

func BeatState(b *Beat, interval time.Duration, now time.Time) string {
	switch {
	case b == nil:
		return BeatUnknown
	case now.Sub(b.At) > 3*interval:
		return BeatStale
	case !b.OK:
		return BeatFailing
	default:
		return BeatFresh
	}
}

// StatusData is the controller.status response data. Producers format time
// strings with contract.FormatTime before assembling the response.
type StatusData struct {
	HostedBackend  *HostedBackend           `json:"hosted_backend,omitempty"`
	Server         StatusServer             `json:"server"`
	Store          StatusStore              `json:"store"`
	Components     []StatusComponent        `json:"components"`
	Counters       map[string]StatusCounter `json:"counters"`
	Families       []StatusFamily           `json:"families"`
	Retention      []StatusRetention        `json:"retention"`
	Migrations     []storage.MigrationView  `json:"migrations"`
	Sessions       SessionCounts            `json:"sessions"`
	StalledPending []StatusStalled          `json:"stalled_pending"`
	Records        *StatusRecords           `json:"records,omitempty"`
	*Settings
}

// Settings is what status shows of the settings file the controller loaded at
// start: the file itself, and what comparing it with the store finds. Every
// list is present, empty or not.
type Settings struct {
	File         SettingsFile          `json:"admin_settings"`
	Unmatched    []SettingsUnmatched   `json:"admin_settings_unmatched"`
	Constrained  []SettingsConstrained `json:"admin_settings_constrained"`
	Combinations []SettingsWarning     `json:"combination_warnings"`
	ShortLease   []SettingsWarning     `json:"short_lease"`
	DefaultLimit []SettingsRole        `json:"default_limit_roles"`
}

type SettingsFile struct {
	Path          string `json:"path"`
	SHA256        string `json:"sha256"`
	SchemaVersion int    `json:"schema_version"`
}

// SettingsUnmatched is an entry naming a project, program or role the store
// does not have.
type SettingsUnmatched struct {
	Pointer string `json:"pointer"`
	Kind    string `json:"kind"`
}

// SettingsConstrained is a role held at one holder by the active commitments
// it owns.
type SettingsConstrained struct {
	Project     string   `json:"project"`
	Role        string   `json:"role"`
	Commitments []string `json:"commitments"`
}

// SettingsWarning is a combination warning, with Pointers, or a short lease,
// with Seconds. Project is empty for the bus-wide defaults.
type SettingsWarning struct {
	Project  string   `json:"project,omitzero"`
	Reason   string   `json:"reason"`
	Seconds  int      `json:"seconds,omitzero"`
	Pointers []string `json:"pointers,omitempty"`
}

type SettingsRole struct {
	Project string `json:"project"`
	Role    string `json:"role"`
}

// MarshalJSON preserves empty collections when encoded by the v1 envelope.
func (d StatusData) MarshalJSON() ([]byte, error) {
	type wireData StatusData
	return jsonv2.Marshal(wireData(d))
}

type HostedBackend struct {
	Setting string `json:"setting"`
	Source  string `json:"source"`
	Health  string `json:"health"`
}

type StatusServer struct {
	Version   string `json:"version"`
	StartedAt string `json:"started_at"`
	Ready     bool   `json:"ready"`
}
type StatusStore struct {
	Format       int    `json:"format"`
	BinaryFormat int    `json:"binary_format"`
	Generation   uint64 `json:"generation"`
	FileBytes    int64  `json:"file_bytes"`
	LastReopenMS int64  `json:"last_reopen_ms"`
}
type StatusComponent struct {
	Component  string  `json:"component"`
	At         *string `json:"at"`
	IntervalMS int64   `json:"interval_ms"`
	State      string  `json:"state"`
	Code       *string `json:"code"`
}
type StatusCounter = uint64

type StatusFamily struct {
	Name    string `json:"name"`
	Owner   string `json:"owner"`
	Kind    string `json:"kind"`
	Records int    `json:"records"`
	Read    string `json:"read"`
}
type StatusRetention struct {
	Rule       string  `json:"rule"`
	AgeSeconds int64   `json:"age_seconds"`
	LastRun    *string `json:"last_run"`
	Deleted    uint64  `json:"deleted"`
}
type StatusStalled struct {
	Session string `json:"session"`
	Project string `json:"project"`
	Role    string `json:"role"`
	Count   int    `json:"count"`
	Oldest  string `json:"oldest"`
}
type StatusRecords struct {
	Items []StatusRecord `json:"items"`
	Next  *string        `json:"next"`
}
type StatusRecord struct {
	ID         string         `json:"id"`
	Revision   uint64         `json:"revision"`
	Generation uint64         `json:"generation"`
	CreatedAt  string         `json:"created_at"`
	UpdatedAt  string         `json:"updated_at"`
	LastChange storage.Change `json:"last_change"`
}
