package membership

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (r sessionRecord) live() bool     { return r.State == "idle" || r.State == "working" }
func (r sessionRecord) departed() bool { return r.State == "left" || r.State == "retired" }

// LiveInProject lists candidates by session state. The caller checks lease expiry.
func (s *Service) LiveInProject(tx *storage.Tx, project string) ([]string, error) {
	records, err := s.sessions(tx, func(r sessionRecord) bool { return r.Project == project && r.live() })
	if err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(records))
	for _, r := range records {
		ids = append(ids, r.ID)
	}
	return ids, nil
}

func (s *Service) loadSession(tx *storage.Tx, id string) (sessionRecord, bool, error) {
	return loadMembershipRecord[sessionRecord](s, tx, "sessions", id)
}

func loadMembershipRecord[T any](s *Service, tx *storage.Tx, family string, key ...any) (T, bool, error) {
	var record T
	raw, ok, err := s.owned.In(tx).Get(family, key)
	if err == nil && ok {
		err = json.Unmarshal(raw, &record)
	}
	return record, ok, err
}

func (s *Service) saveSession(tx *storage.Tx, record *sessionRecord) error {
	if err := s.owned.In(tx).PutRecord("sessions", []any{record.ID}, record); err != nil {
		return err
	}
	project, id, live := record.Project, record.ID, record.live()
	update, _ := tx.Scratch()[s].(*liveSessionUpdate)
	if update != nil && update.rebuilt != nil {
		indexLiveSession(update.rebuilt, project, id, live)
	} else if s.liveByProject != nil {
		_, indexed := s.liveByProject[project][id]
		if indexed != live || update != nil {
			update = s.stageLiveSessions(tx)
			if update.changes[project] == nil {
				update.changes[project] = make(map[string]bool)
			}
			update.changes[project][id] = live
		}
	}
	return nil
}

type liveSessionUpdate struct {
	rebuilt map[string]map[string]struct{}
	changes map[string]map[string]bool
}

func (s *Service) stageLiveSessions(tx *storage.Tx) *liveSessionUpdate {
	scratch := tx.Scratch()
	if update, ok := scratch[s].(*liveSessionUpdate); ok {
		return update
	}
	update := &liveSessionUpdate{changes: make(map[string]map[string]bool)}
	scratch[s] = update
	tx.OnCommitted(func() {
		if update.rebuilt != nil {
			s.liveByProject = update.rebuilt
			return
		}
		for project, changes := range update.changes {
			for id, live := range changes {
				indexLiveSession(s.liveByProject, project, id, live)
			}
		}
	})
	return update
}

func (s *Service) indexLiveSessions(tx *storage.Tx, records []sessionRecord) map[string]map[string]struct{} {
	index := make(map[string]map[string]struct{})
	for _, r := range records {
		indexLiveSession(index, r.Project, r.ID, true)
	}
	// The scan already includes any earlier session writes in this transaction.
	update := s.stageLiveSessions(tx)
	update.rebuilt, update.changes = index, nil
	return index
}

func (s *Service) liveSessionsInProject(tx *storage.Tx, project string) (map[string]struct{}, error) {
	update, _ := tx.Scratch()[s].(*liveSessionUpdate)
	if update != nil && update.rebuilt != nil {
		return update.rebuilt[project], nil
	}
	if s.liveByProject == nil {
		// Direct callers may publish before the controller runs the restart floor.
		records, err := s.sessions(tx, sessionRecord.live)
		if err != nil {
			return nil, err
		}
		return s.indexLiveSessions(tx, records)[project], nil
	}
	ids := s.liveByProject[project]
	if update == nil || len(update.changes[project]) == 0 {
		return ids, nil
	}
	staged := make(map[string]struct{}, len(ids))
	maps.Copy(staged, ids)
	for id, live := range update.changes[project] {
		if live {
			staged[id] = struct{}{}
		} else {
			delete(staged, id)
		}
	}
	return staged, nil
}

func indexLiveSession(index map[string]map[string]struct{}, project, id string, live bool) {
	if !live {
		delete(index[project], id)
		return
	}
	if index[project] == nil {
		index[project] = make(map[string]struct{})
	}
	index[project][id] = struct{}{}
}

func (s *Service) putSessionByConversation(tx *storage.Tx, agent, conversation, sessionID string) error {
	record, ok, err := s.loadSession(tx, sessionID)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("conversation index target %q missing", sessionID)
	}
	return s.owned.In(tx).PutIndex("session_by_conversation", []any{agent, conversation, record.Project, record.Role}, sessionID)
}

func (s *Service) sessionView(tx *storage.Tx, r *sessionRecord) (core.SessionView, error) {
	notified, err := s.deps.Notifications.LastNotified(tx, r.ID)
	if err != nil {
		return core.SessionView{}, err
	}
	view := core.SessionView{
		ID: r.ID, Agent: r.Agent, ConversationRef: r.ConversationRef, Project: r.Project, Role: r.Role,
		State: r.State, Presence: r.Presence, LeaseDeadline: r.LeaseDeadline, RetireDeadline: r.RetireDeadline,
		Incarnation: r.Incarnation, Seat: r.Seat, Retirement: r.Retirement,
	}
	if notified != nil {
		formatted := contract.FormatTime(*notified)
		view.LastNotifiedAt = &formatted
	}
	return view, nil
}

// expiryFor returns the project's effective lease and retirement from the
// admin settings. A project with no published policy has them too.
func (s *Service) expiryFor(tx *storage.Tx, project string) (lease, retirement time.Duration, err error) {
	expiry, _, err := s.deps.Policies.Expiry(tx, project)
	return time.Duration(expiry.SessionLeaseSeconds) * time.Second,
		time.Duration(expiry.RetirementSeconds) * time.Second, err
}

func (s *Service) State(tx *storage.Tx, sessionID string) (string, bool, error) {
	r, ok, err := s.loadSession(tx, sessionID)
	return r.State, ok, err
}

func (s *Service) Authorize(tx *storage.Tx, sessionID string, now time.Time) (core.SessionView, error) {
	var empty core.SessionView
	r, ok, err := s.loadSession(tx, sessionID)
	if err != nil {
		return empty, err
	}
	if !ok {
		return empty, contract.Refuse(contract.CodeNotMember)
	}
	if r.live() {
		deadline, err := contract.ParseTime(r.LeaseDeadline)
		if err != nil {
			return empty, err
		}
		if deadline.After(now) {
			return s.sessionView(tx, &r)
		}
		if !tx.Writable() {
			return empty, expiredSession()
		}
		if _, err := s.endLease(tx, &r, deadline, false); err != nil {
			return empty, err
		}
	}
	if r.State == "gone" {
		deadline, err := retirementDeadline(&r)
		if err != nil {
			return empty, err
		}
		if deadline.After(now) {
			return empty, expiredSession().Committing()
		}
		if tx.Writable() {
			if err := s.retire(tx, &r, deadline); err != nil {
				return empty, err
			}
		}
	}
	return empty, contract.Refuse(contract.CodeNotMember).Committing()
}

func expiredSession() *contract.Refusal {
	refusal := contract.Refuse(contract.CodeSessionExpired).WithCommand("agent-bus session join")
	refusal.Header.Set("WWW-Authenticate", "Bearer")
	return refusal
}

func (s *Service) Renew(tx *storage.Tx, sessionID string, now time.Time) (core.SessionView, error) {
	return s.Activity(tx, sessionID, nil, now)
}

func (s *Service) Grants(tx *storage.Tx, sessionID string) ([]string, error) {
	policy, ok, err := s.sessionPolicy(tx, sessionID)
	if err != nil || !ok {
		return []string{}, err
	}
	return append([]string{}, policy.Role.Grants...), nil
}

var (
	presenceShape = strEnum("idle", "working")
	refreshShape  = versioned(contract.Member{Name: "presence", Shape: presenceShape})
	leaveShape    = versioned()
	statusShape   = object(contract.RequiredMember("project", slugShape), contract.Member{Name: "session", Shape: sessionIDShape},
		contract.Member{Name: "include_departed", Shape: strEnum("true", "false")})
)

func (s *Service) sessionOps() []op.Op {
	return []op.Op{
		{Name: "session.refresh", Method: "POST", Bearers: op.Session, Owner: "membership", OK: 200, Shape: refreshShape,
			Policy: func(json.RawMessage, op.Principal) op.Policy {
				return op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewByHandler}
			}, Handle: s.refresh, Replay: s.replayCurrentExpiry},
		{Name: "session.leave", Method: "POST", Bearers: op.Session, Owner: "membership", OK: 200, Shape: leaveShape,
			Policy: func(json.RawMessage, op.Principal) op.Policy {
				return op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewIfStillLive}
			}, Handle: s.leave},
		{Name: "session.status", Method: "GET", Bearers: op.Session | op.Operator, Owner: "membership", OK: 200, Shape: statusShape,
			Policy: sessionReadPolicy, Handle: s.status},
		{Name: "session.remove", Method: "POST", Bearers: op.Session | op.Operator, Owner: "membership", OK: 200,
			Grant: "remove", Shape: removeShape, Policy: removalPolicy, Handle: s.remove},
	}
}

func sessionReadPolicy(_ json.RawMessage, p op.Principal) op.Policy {
	policy := op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewNever}
	if p.Kind == op.Session {
		policy.Renew = op.RenewOnSuccess
	}
	return policy
}

func (s *Service) refresh(c *op.Call) (contract.Result, error) {
	var body struct{ Presence *string }
	if err := json.Unmarshal(c.Body, &body); err != nil {
		return contract.Result{}, err
	}
	at, err := c.WriteRenewalTime()
	if err != nil {
		return contract.Result{}, err
	}
	view, err := s.Activity(c.Tx, c.Principal.SessionID, body.Presence, at)
	if err != nil {
		return contract.Result{}, err
	}
	c.Renewed = &view
	expiry, err := s.currentExpiry(c.Tx, view.Project)
	if err != nil || expiry == nil {
		return contract.Result{Code: contract.CodeOK, Data: map[string]any{"session": view}}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"session": view, "expiry": expiry}}, nil
}

// replayCurrentExpiry answers a replayed result that carries a session. When
// that session is still the caller's live binding at the receipt's
// incarnation, the replay renews it as the first answer did and puts the
// actual deadline into the saved session (AD-4). Any other replay renews
// nothing and keeps the saved session as it is. Either way the
// project's current expiry replaces the saved one, so a retry never restores
// old timers or a receipt saved before expiry was served (D103).
func (s *Service) replayCurrentExpiry(c *op.Call, saved contract.Result) (contract.Result, error) {
	raw, ok := saved.Data.(json.RawMessage)
	var data map[string]json.RawMessage
	if !ok || json.Unmarshal(raw, &data) != nil {
		return saved, nil
	}
	var session struct {
		ID, Project string
		Incarnation uint64
	}
	if json.Unmarshal(data["session"], &session) != nil || session.Project == "" {
		return saved, nil
	}
	deadline, err := s.renewReplayed(c, session.ID, session.Incarnation)
	if err != nil {
		return saved, err
	}
	expiry, err := s.currentExpiry(c.Tx, session.Project)
	if err != nil || deadline == "" && expiry == nil {
		return saved, err
	}
	if deadline != "" {
		// The reply stays the original one: later presence or notices are not shown.
		var members map[string]json.RawMessage
		if err = json.Unmarshal(data["session"], &members); err != nil {
			return saved, err
		}
		members["lease_deadline"], _ = json.Marshal(deadline)
		if data["session"], err = json.Marshal(members); err != nil {
			return saved, err
		}
	}
	if expiry != nil {
		if data["expiry"], err = json.Marshal(expiry); err != nil {
			return saved, err
		}
	}
	encoded, err := json.Marshal(data)
	if err != nil {
		return saved, err
	}
	saved.Data = json.RawMessage(encoded)
	return saved, nil
}

// renewReplayed renews the session of a replayed receipt and returns its
// actual deadline. It returns "" and writes nothing unless the session is the
// caller's own: live, at the receipt's incarnation, the caller's agent, and
// either the calling session itself or, for a join replayed with the agent's
// base credential, the session of the conversation the join names, whose
// active credential is still the bearer that join presented. A launch-channel
// confirmation never renews, as its first answer did not.
func (s *Service) renewReplayed(c *op.Call, id string, incarnation uint64) (string, error) {
	r, ok, err := s.loadSession(c.Tx, id)
	if err != nil || !ok || !r.live() || r.Incarnation != incarnation || r.Agent != c.Principal.AgentID || IsLaunchChannelConfirmation(c.Body) {
		return "", err
	}
	own := c.Principal.SessionID == id
	if c.Principal.Kind != op.Session {
		var body joinBody
		bearers, wired := s.deps.Credentials.(interface {
			SessionBearer(tx *storage.Tx, hash, agent, session string) (bool, error)
		})
		if own = wired && json.Unmarshal(c.Body, &body) == nil && body.ConversationRef == r.ConversationRef; own {
			own, err = bearers.SessionBearer(c.Tx, body.BearerSHA256, r.Agent, id)
		}
	}
	if err != nil || !own {
		return "", err
	}
	// A session's write has the pipeline's clock check. A base credential's has
	// none, so sample the clock here, just before the write.
	at, err := c.WriteRenewalTime()
	if err != nil {
		return "", err
	}
	if c.RenewalTime == nil && s.clock != nil && s.clock.Now().After(at) {
		at = s.clock.Now()
		c.Tx.SetNow(at)
	}
	deadline, err := contract.ParseTime(r.LeaseDeadline)
	if err != nil || !deadline.After(at) {
		return "", err
	}
	view, err := s.Activity(c.Tx, id, nil, at)
	if err != nil {
		return "", err
	}
	c.Renewed = &view
	return view.LeaseDeadline, nil
}

// currentExpiry reads the project's current published expiry: the operational
// timer path, which needs no acknowledgement (D103).
func (s *Service) currentExpiry(tx *storage.Tx, project string) (*core.Expiry, error) {
	policy, ok, err := s.deps.Policies.Current(tx, project)
	if err != nil || !ok {
		return nil, err
	}
	return &policy.Expiry, nil
}

func (s *Service) leave(c *op.Call) (contract.Result, error) {
	r, err := s.requireLive(c.Tx, c.Principal.SessionID)
	if err != nil {
		return contract.Result{}, err
	}
	effects, err := s.depart(c.Tx, &r, "left", c.Now)
	if err != nil {
		return contract.Result{}, err
	}
	return s.departureResult(c.Tx, &r, contract.CodeOK, effects)
}

func (s *Service) status(c *op.Call) (contract.Result, error) {
	project := c.Query["project"]
	exists, err := s.deps.Policies.Project(c.Tx, project)
	if err != nil {
		return contract.Result{}, err
	}
	if !exists {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	if c.Principal.Kind == op.Session {
		r, ok, err := s.loadSession(c.Tx, c.Principal.SessionID)
		if err != nil {
			return contract.Result{}, err
		}
		if !ok || r.Project != project {
			return contract.Result{}, contract.Refuse(contract.CodeNotMember)
		}
	}
	id, include := c.Query["session"], c.Query["include_departed"] == "true"
	views, err := s.sessionViews(c.Tx, func(r sessionRecord) bool {
		return r.Project == project && (id == "" || r.ID == id) && (include || !r.departed())
	})
	if err != nil {
		return contract.Result{}, err
	}
	slices.SortStableFunc(views, func(a, b core.SessionView) int { return strings.Compare(a.Role, b.Role) })
	items, err := s.statusItems(c, views)
	if err != nil {
		return contract.Result{}, err
	}
	data := map[string]any{"sessions": items}
	if c.Principal.Kind == op.Session {
		stale, err := s.StaleAcknowledgements(c.Tx, c.Principal.SessionID)
		if err != nil {
			return contract.Result{}, err
		}
		if len(stale) > 0 {
			data["stale_acknowledgements"] = stale
		}
	}
	return contract.Result{Code: contract.CodeOK, Data: data, Scope: &contract.Scope{Project: project}}, nil
}
