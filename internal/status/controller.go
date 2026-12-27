package status

import (
	"encoding/json"
	"errors"
	"io/fs"
	"regexp"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

const statusRead = "controller.status"

var errStaleCounters = errors.New("status counter flush superseded the read snapshot")

// CounterView restarts a view if its snapshot predates an already consumed flush.
func CounterView(store *storage.Store) func(func(*storage.Tx) error) error {
	return func(read func(*storage.Tx) error) error {
		for range 3 {
			if err := store.View(read); err != errStaleCounters {
				return err
			}
		}
		refusal := contract.Refuse(contract.CodeBusy)
		refusal.RetryAfter = 1
		return refusal
	}
}

var familyReads = map[string]string{
	"governance/approvals":               statusRead,
	"governance/policies":                statusRead,
	"governance/policy_current":          statusRead,
	"governance/programs":                statusRead,
	"governance/projects":                statusRead,
	"governance/roles":                   statusRead,
	"identity/credential_by_hash":        statusRead,
	"identity/credentials":               statusRead,
	"identity/lockouts":                  statusRead,
	"identity/registration_keys":         statusRead,
	"manager/alerts":                     statusRead,
	"manager/waits":                      "wait.list",
	"manager/commitments":                "commitment.read",
	"manager/lead_absence":               statusRead,
	"manager/operator_steps":             statusRead,
	"manager/signals":                    "signal.status",
	"membership/acknowledgements":        statusRead,
	"membership/agents":                  statusRead,
	"membership/deadlines":               statusRead,
	"membership/join_intents":            statusRead,
	"membership/join_seats":              statusRead,
	"membership/seat_numbers":            statusRead,
	"membership/seats":                   statusRead,
	"membership/session_by_conversation": statusRead,
	"membership/sessions":                "session.status",
	"messaging/capacity":                 "capacity.read",
	"messaging/cursors":                  statusRead,
	"messaging/deadlines":                statusRead,
	"messaging/deliveries":               "message.delivery",
	"messaging/inbox":                    statusRead,
	"messaging/message_ids":              statusRead,
	"messaging/messages":                 "message.read",
	"messaging/obligations":              "work.read",
	"status/counters":                    statusRead,
	"status/observations":                statusRead,
	"storage/meta":                       statusRead,
	"storage/migrations":                 statusRead,
	"storage/retry_keys":                 statusRead,
}

// Status projects the supplied read transaction and the in-memory service state.
// Use CounterView to retry if a counter flush overtakes the read snapshot.
// Limit 0 means absent and defaults to 100. The caller must validate the request
// against the controller.status schema before calling Status.
// settingsFormat is the first store format whose status shows the settings
// file: the contract requires the six members from format 7 and the status
// vectors of earlier formats carry none.
const settingsFormat = 7

// storedFormat is the format the open store states. Tests replace it to
// answer as a store of another format would.
var storedFormat = func(meta storage.Meta) int { return meta.FormatVersion }

func (s *Service) Status(tx *storage.Tx, now time.Time, q StatusQuery) (data StatusData, err error) {
	if q.Family != "" {
		data.Records, err = statusRecords(tx, q)
		if err != nil {
			return StatusData{}, err
		}
	} else if q.After != "" || q.Limit != 0 {
		return StatusData{}, contract.Refuse(contract.CodeRequestInvalid)
	}

	server := s.deps.Server
	data.Server = StatusServer{server.Version, contract.FormatTime(server.StartedAt), server.Ready}
	meta, err := tx.Meta()
	if err != nil {
		return StatusData{}, err
	}
	if s.deps.HostedStatus != nil {
		setting, source, health := s.deps.HostedStatus(meta.Hat, meta.BusOrigin)
		if source != "default" {
			data.HostedBackend = &HostedBackend{setting, source, health}
		}
	}
	fileBytes, err := s.deps.FileBytes()
	if err != nil {
		return StatusData{}, err
	}
	format := storedFormat(meta)
	data.Store = StatusStore{format, storage.CurrentFormat, tx.Generation(), fileBytes, s.deps.ReopenTime().Milliseconds()}
	if data.Migrations, err = s.deps.Migrations(tx); err != nil {
		return StatusData{}, err
	}
	if data.Sessions, err = s.deps.Sessions(tx); err != nil {
		return StatusData{}, err
	}
	groups, err := s.deps.Pending(tx, now.Add(-PendingStall))
	if err != nil {
		return StatusData{}, err
	}
	for _, group := range groups {
		data.StalledPending = append(data.StalledPending, StatusStalled{
			group.Session, group.Project, group.Role, group.Count, contract.FormatTime(group.Oldest),
		})
	}
	stats, err := tx.FamilyStats()
	if err != nil {
		return StatusData{}, err
	}
	for _, stat := range stats {
		read, ok := familyReads[stat.Name]
		if !ok {
			return StatusData{}, errors.New("status read missing for registered family")
		}
		kind := "record"
		if stat.Kind == storage.Index {
			kind = "index"
		}
		data.Families = append(data.Families, StatusFamily{stat.Name, stat.Owner, kind, stat.Records, read})
	}
	for i, beat := range s.Beats(now) {
		view := StatusComponent{Component: beat.Component, IntervalMS: beatComponents[i].interval.Milliseconds(), State: beat.State}
		if !beat.At.IsZero() {
			at := contract.FormatTime(beat.At)
			view.At = &at
		}
		if beat.Code != "" {
			view.Code = &beat.Code
		}
		data.Components = append(data.Components, view)
	}
	data.Counters, data.Retention, err = s.statusAccounting(tx)
	if err != nil {
		return StatusData{}, err
	}
	if s.deps.Settings != nil && format >= settingsFormat {
		settings, err := s.deps.Settings(tx)
		if err != nil {
			return StatusData{}, err
		}
		data.Settings = &settings
	}
	return data, nil
}

func (s *Service) statusAccounting(tx *storage.Tx) (map[string]StatusCounter, []StatusRetention, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if tx.Generation() < s.flushGeneration {
		return nil, nil, errStaleCounters
	}

	counts := make(map[string]StatusCounter)
	carryApplied := false
	err := s.owned.In(tx).Scan(countersFamily, nil, func(key []any, raw []byte) error {
		name := key[0].(string)
		if s.carry != nil && name == "carry."+s.carry.ID {
			carryApplied = true
		}
		if !registeredCounter(name) {
			return nil
		}
		var record counterRecord
		if err := json.Unmarshal(raw, &record); err != nil {
			return err
		}
		delta := s.pending[name]
		// The row stamp distinguishes a committed batch awaiting removal
		// from a staged or rolled-back batch.
		if record.Generation == s.flushing.generation {
			delta -= s.flushing.pending[name]
		}
		counts[name] = addCount(record.Value, delta)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	for name, delta := range s.pending {
		if _, stored := counts[name]; !stored {
			counts[name] = delta
		}
	}
	if s.carry != nil && !carryApplied {
		for name, delta := range s.carry.Counts {
			counts[name] = addCount(counts[name], delta)
		}
	}

	retention := make([]StatusRetention, 0, len(RetentionRules))
	for _, rule := range RetentionRules {
		run := s.retention[rule.Name]
		view := StatusRetention{Rule: rule.Name, AgeSeconds: int64(rule.Age / time.Second), Deleted: run.Deleted}
		if run.LastRun != nil {
			at := contract.FormatTime(*run.LastRun)
			view.LastRun = &at
		}
		retention = append(retention, view)
	}
	return counts, retention, nil
}

var (
	statusRecordID = regexp.MustCompile(`^[a-z0-9][a-z0-9_.-]{0,63}(/[a-z0-9][a-z0-9_.-]{0,63}){0,3}$`)
	statusHash     = regexp.MustCompile(`[0-9a-f]{64}`)
	statusActor    = regexp.MustCompile(`^[cs]-[0-9a-z]{26}$`)
)

func publicStatusID(family, id string) bool {
	return statusRecordID.MatchString(id) && !statusHash.MatchString(id) &&
		(family != "status/counters" || !strings.HasPrefix(id, "carry."))
}

func statusRecords(tx *storage.Tx, q StatusQuery) (*StatusRecords, error) {
	if q.Limit == 0 {
		q.Limit = 100
	}
	invalidPage := q.Limit < 0 || q.Limit > 100 || (q.After != "" && !publicStatusID(q.Family, q.After))
	after, limit := "", 1
	result := &StatusRecords{}
	if !invalidPage {
		after, limit = q.After, min(q.Limit+1, 100)
		result.Items = make([]StatusRecord, 0, q.Limit)
	}
	for {
		// Probe from the beginning on invalid pagination so family refusals take precedence.
		page, err := tx.InspectRecords(q.Family, after, limit)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			return nil, contract.Refuse(contract.CodeNotFound)
		case errors.Is(err, storage.ErrNotListable):
			return nil, contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]any{"member": "family"})
		case invalidPage || errors.Is(err, storage.ErrUnknownCursor):
			return nil, contract.Refuse(contract.CodeRequestInvalid)
		case err != nil:
			return nil, err
		}
		for _, row := range page.Items {
			// Internal IDs that cannot be used as public cursors remain count-only.
			if !publicStatusID(q.Family, row.ID) {
				continue
			}
			if len(result.Items) == q.Limit {
				next := result.Items[q.Limit-1].ID
				result.Next = &next
				return result, nil
			}
			if row.LastChange.Actor != nil && !statusActor.MatchString(*row.LastChange.Actor) {
				row.LastChange.Actor = nil
			}
			result.Items = append(result.Items, StatusRecord{
				row.ID, row.Revision, row.Generation, row.CreatedAt, row.UpdatedAt, row.LastChange,
			})
		}
		if page.Next == "" {
			return result, nil
		}
		after = page.Next
	}
}
