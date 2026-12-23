package manager

import (
	"cmp"
	"encoding/json"
	"errors"
	"regexp"
	"slices"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// Commitments record that a scope keeps moving toward a statement. The ladder
// alerts and records only: nothing here assigns, reassigns or changes work.
const (
	commitmentsFamily = "commitments"
	operatorActor     = "operator"
)

func text(min, max int64) *contract.Shape {
	return &contract.Shape{Kind: contract.String, HasMinLen: true, MinLen: min, HasMaxLen: true, MaxLen: max}
}

func nullable(shape *contract.Shape) *contract.Shape {
	copy := *shape
	copy.Nullable = true
	return &copy
}

func object(fields ...contract.Member) *contract.Shape {
	return &contract.Shape{Kind: contract.ObjectKind, Members: fields}
}

func enum(values ...string) *contract.Shape {
	return &contract.Shape{Kind: contract.String, Enum: values}
}

func optional(name string, shape *contract.Shape) contract.Member {
	return contract.Member{Name: name, Shape: shape}
}

func refuseMember(pointer, reason string) *contract.Refusal {
	return contract.Refuse(contract.CodeRequestInvalid).WithData(map[string]any{"pointer": pointer, "reason": reason})
}

var (
	slug         = contract.PatternedString(`^[a-z][a-z0-9-]{0,47}$`)
	commitmentID = contract.PatternedString(`^cm-[0-9a-z]{26}$`)
	stepID       = contract.PatternedString(`^os-[0-9a-z]{26}$`)
	messageID    = contract.PatternedString(`^m-[0-9a-z]{26}$`)
	byShape      = contract.PatternedString(`^(?:s-[0-9a-z]{26}|operator)$`)
	statement    = text(1, 2000)
	tracksShape  = &contract.Shape{Kind: contract.Array, Items: text(1, 200), Unique: true, HasMaxLen: true, MaxLen: 32}
	zeroOrMore   = &contract.Shape{Kind: contract.Integer, HasMin: true}
	ownerShape   = &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{optional("role", slug), optional("seat", slug)},
		Check: contract.ExactlyOne("role", "seat")}
	endShape = &contract.Shape{Kind: contract.ObjectKind, Nullable: true, Check: contract.ExactlyOne("evidence_ref", "reason"), Members: []contract.Member{
		contract.RequiredMember("by", byShape), contract.RequiredMember("at", alertTime),
		optional("evidence_ref", text(1, 200)), optional("reason", statement)}}
	ladderShape = object(
		contract.RequiredMember("stage", enum("none", "quiet", "unresponsive", "abandoned")),
		contract.RequiredMember("episode", zeroOrMore),
		contract.RequiredMember("clock_start", alertTime),
		contract.RequiredMember("due_at", nullable(alertTime)),
		contract.RequiredMember("entered_at", nullable(alertTime)),
		contract.RequiredMember("owner_prompt", nullable(messageID)),
		contract.RequiredMember("owner_unreachable", &contract.Shape{Kind: contract.Boolean}),
		contract.RequiredMember("lead_alert", nullable(object(
			contract.RequiredMember("rule", enum("commitment_quiet", "commitment_abandoned")),
			contract.RequiredMember("message", nullable(messageID)), optional("cause", enum("no_progress", "away_limit"))))),
		contract.RequiredMember("step", nullable(stepID)),
	)
	commitmentShape = storage.RecordShape(commitmentID,
		contract.RequiredMember("project", slug),
		contract.RequiredMember("owner", ownerShape),
		contract.RequiredMember("statement", statement),
		contract.RequiredMember("tracks", tracksShape),
		contract.RequiredMember("created_by", byShape),
		contract.RequiredMember("state", enum("active", "kept", "withdrawn")),
		contract.RequiredMember("pause", nullable(object(contract.RequiredMember("source", enum(operatorActor, "away")),
			contract.RequiredMember("reason", statement), contract.RequiredMember("since", alertTime)))),
		contract.RequiredMember("last_progress_at", nullable(alertTime)),
		contract.RequiredMember("ladder", ladderShape),
		contract.RequiredMember("end", endShape),
	)
	// The step and absence shapes are final here; later work packages only write them.
	operatorStepShape = storage.RecordShape(stepID,
		contract.RequiredMember("project", slug),
		contract.RequiredMember("cause", enum("commitment_unresponsive", "lead_absent")),
		contract.RequiredMember("subject", &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(`^(?:cm-[0-9a-z]{26}|[a-z][a-z0-9-]{0,47})$`)}),
		contract.RequiredMember("episode", positive),
		contract.RequiredMember("lead_message", nullable(messageID)),
	)
	leadAbsenceShape = storage.RecordShape(slug,
		contract.RequiredMember("project", slug),
		contract.RequiredMember("episode", positive),
		contract.RequiredMember("since", alertTime),
		contract.RequiredMember("outcome", &contract.Shape{Kind: contract.String, Nullable: true, Enum: []string{"raised", "ended"}}),
		contract.RequiredMember("step", nullable(stepID)),
	)
	createShape = &contract.Shape{Kind: contract.ObjectKind, Version: true, Check: contract.ExactlyOne("owner_role", "owner_seat"), Members: []contract.Member{
		optional("owner_role", slug), optional("owner_seat", slug),
		contract.RequiredMember("statement", statement), optional("tracks", tracksShape), optional("project", slug)}}
	readShape = object(optional("commitment", commitmentID), optional("project", slug))
)

func commitmentFamilies() []storage.Family {
	return []storage.Family{
		{Name: "manager/" + commitmentsFamily, Kind: storage.Record, Shape: commitmentShape, Additive: true},
		{Name: "manager/operator_steps", Kind: storage.Record, Shape: operatorStepShape, Additive: true},
		{Name: "manager/lead_absence", Kind: storage.Record, Shape: leadAbsenceShape, Additive: true},
	}
}

type commitmentOwner struct {
	Role string `json:"role,omitempty"`
	Seat string `json:"seat,omitempty"`
}

type commitmentPause struct {
	Source string `json:"source"`
	Reason string `json:"reason"`
	Since  string `json:"since"`
}

// Cause is kept for the abandoned alert, so a lead who arrives later is told why.
type leadAlert struct {
	Rule    string  `json:"rule"`
	Message *string `json:"message"`
	Cause   string  `json:"cause,omitempty"`
}

type commitmentLadder struct {
	Stage            string     `json:"stage"`
	Episode          uint64     `json:"episode"`
	ClockStart       string     `json:"clock_start"`
	DueAt            *string    `json:"due_at"`
	EnteredAt        *string    `json:"entered_at"`
	OwnerPrompt      *string    `json:"owner_prompt"`
	OwnerUnreachable bool       `json:"owner_unreachable"`
	LeadAlert        *leadAlert `json:"lead_alert"`
	Step             *string    `json:"step"`
}

type commitmentEnd struct {
	By          string `json:"by"`
	At          string `json:"at"`
	EvidenceRef string `json:"evidence_ref,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

// commitmentFields are the record members a view shares; the id lives in RecordMeta.
type commitmentFields struct {
	Project        string           `json:"project"`
	Owner          commitmentOwner  `json:"owner"`
	Statement      string           `json:"statement"`
	Tracks         []string         `json:"tracks"`
	CreatedBy      string           `json:"created_by"`
	State          string           `json:"state"`
	Pause          *commitmentPause `json:"pause"`
	LastProgressAt *string          `json:"last_progress_at"`
	Ladder         commitmentLadder `json:"ladder"`
	End            *commitmentEnd   `json:"end"`
}

type commitmentRecord struct {
	storage.RecordMeta
	commitmentFields
}

// commitmentView is the stored record without schema_version, plus owner_session.
type commitmentView struct {
	ID         string         `json:"id"`
	Revision   uint64         `json:"revision"`
	Generation uint64         `json:"generation"`
	CreatedAt  string         `json:"created_at"`
	UpdatedAt  string         `json:"updated_at"`
	LastChange storage.Change `json:"last_change"`
	commitmentFields
	OwnerSession *string `json:"owner_session"`
	// Omitted when empty, so receipts saved before these members still validate.
	Waits     []string           `json:"waits,omitempty"`       // Open waits holding the commitment.
	NextStage string             `json:"next_stage,omitempty"`  // From nextStage, never a second computation.
	NextDueAt string             `json:"next_due_at,omitempty"` // That stage's deadline.
	Actions   []commitmentAction `json:"actions,omitempty"`     // commitment.read only.
}

type createRequest struct {
	OwnerRole string   `json:"owner_role"`
	OwnerSeat string   `json:"owner_seat"`
	Statement string   `json:"statement"`
	Tracks    []string `json:"tracks"`
	Project   string   `json:"project"`
}

func writePolicy(json.RawMessage, op.Principal) op.Policy {
	return op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewOnSuccess}
}

func readPolicy(json.RawMessage, op.Principal) op.Policy {
	return op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewNever}
}

func (s *Service) commitmentOps() []op.Op {
	return []op.Op{
		{Name: "commitment.create", Method: "POST", Bearers: op.Session | op.Operator, Owner: "manager", Policy: writePolicy, OK: 201,
			Shape: createShape, Handle: s.createCommitment, Replay: s.replayCreate, Project: s.staleWarning},
		{Name: "commitment.read", Method: "GET", Bearers: op.Session | op.Operator, Owner: "manager", Policy: readPolicy, OK: 200,
			Shape: readShape, Handle: s.readCommitments},
	}
}

// member resolves a session caller's project; the pipeline has already refused
// a departed session. A stale acknowledgement never refuses (D97): the op's
// Project hook, or the pipeline for a read, adds the D99 warning.
func (s *Service) member(c *op.Call) (project, role string, seat *string, err error) {
	caller, found, err := s.deps.Members.Session(c.Tx, c.Principal.SessionID)
	if err == nil && !found {
		err = errors.New("authorized manager session missing")
	}
	return caller.Project, caller.Role, caller.Seat, err
}

// operatorProject resolves the project an operator names (request_invalid when
// absent, not_found when unknown).
func (s *Service) operatorProject(c *op.Call, project string) (string, error) {
	if project == "" {
		return "", refuseMember("/project", "missing")
	}
	exists, err := s.deps.Policy.Project(c.Tx, project)
	if err == nil && !exists {
		err = contract.Refuse(contract.CodeNotFound)
	}
	return project, err
}

// authorizeCreate runs membership and authority for both Handle and Replay
// (research F-04), and returns the project and the creator.
func (s *Service) authorizeCreate(c *op.Call, request createRequest) (project, createdBy string, err error) {
	if c.Principal.Kind == op.Operator {
		project, err = s.operatorProject(c, request.Project)
		return project, operatorActor, err
	}
	project, role, seat, err := s.member(c)
	if err != nil {
		return "", "", err
	}
	lead, err := s.deps.Members.CurrentLead(c.Tx, c.Principal.SessionID, project, c.Now)
	own := request.OwnerRole != "" && request.OwnerRole == role || request.OwnerSeat != "" && seat != nil && *seat == request.OwnerSeat
	if err == nil && !lead && !own {
		err = contract.Refuse(contract.CodeForbidden).WithData(map[string]string{"capability": "lead"})
	}
	return project, c.Principal.SessionID, err
}

func (s *Service) checkOwner(c *op.Call, project string, request createRequest) error {
	if c.Principal.Kind != op.Operator && request.Project != "" {
		return refuseMember("/project", "not_allowed")
	}
	if request.OwnerSeat != "" {
		_, _, known, err := s.deps.Members.OwnerSession(c.Tx, project, "", request.OwnerSeat, c.Now)
		if err == nil && !known {
			err = refuseMember("/owner_seat", "unknown")
		}
		return err
	}
	entry, found, err := s.deps.Policy.Role(c.Tx, project, request.OwnerRole)
	if err != nil {
		return err
	}
	if !found {
		return refuseMember("/owner_role", "unknown")
	}
	return s.oneOwner(c, project, request.OwnerRole, entry.Limit)
}

// oneOwner refuses a role-owned commitment whose owner would be ambiguous: the
// role must allow one holder, by its limit before any hold for commitments it
// already owns, and have at most one, counting holders and not reservations.
// The refusal names each failed condition and never where a limit is set. Its
// command is the seat form for a holder with a seat, the caller's own first.
// It runs once the statement is filled in: an operator's names the project
// and a session's its own conversation, which the caller has even when it is
// no holder. A session whose conversation is not known gets no command.
func (s *Service) oneOwner(c *op.Call, project, role string, limit int) error {
	holders, err := s.deps.Members.RoleHolders(c.Tx, project, role, c.Now)
	if err != nil {
		return err
	}
	data := map[string]any{}
	if limit > 1 {
		data["limit_not_one"] = map[string]int{"limit": limit}
	}
	if len(holders) > 1 {
		ids := make([]string, len(holders))
		for i, holder := range holders {
			ids[i] = holder.ID
		}
		data["occupancy_above_one"] = map[string][]string{"holders": ids}
	}
	if len(data) == 0 {
		return nil
	}
	refusal := contract.Refuse(contract.CodeRoleOwnerAmbiguous).WithData(data)
	seat := ""
	for _, holder := range holders {
		if holder.Seat != nil && (seat == "" || holder.ID == c.Principal.SessionID) {
			seat = *holder.Seat
		}
	}
	scope := " --project " + project
	if c.Principal.Kind != op.Operator {
		caller, _, err := s.deps.Members.Session(c.Tx, c.Principal.SessionID)
		if err != nil {
			return err
		}
		if scope = " --conversation " + caller.ConversationRef; caller.ConversationRef == "" {
			seat = ""
		}
	}
	if seat != "" {
		// Ids and references need no shell quoting; the placeholder does (D111).
		refusal = refusal.WithCommand("agent-bus commitment create" + scope + " --owner-seat " + seat + " --statement '<statement>'")
	}
	return refusal
}

// RoleOwnsCommitments reports whether the role owns an active commitment of
// the project, a paused one included. Admission holds such a role at one
// holder whatever its limit (FR-016).
func (s *Service) RoleOwnsCommitments(tx *storage.Tx, project, role string) (bool, error) {
	owned, err := activeCommitments(s.owned.In(tx), project, func(r commitmentRecord) bool { return r.Owner.Role == role })
	return len(owned) != 0, err
}

func (s *Service) createCommitment(c *op.Call) (contract.Result, error) {
	var request createRequest
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return contract.Result{}, err
	}
	project, createdBy, err := s.authorizeCreate(c, request)
	if err == nil {
		err = s.checkOwner(c, project, request)
	}
	away := false
	if err == nil {
		away, err = s.deps.Members.OwnerAway(c.Tx, project, request.OwnerRole, request.OwnerSeat, c.Now)
	}
	if err != nil {
		return contract.Result{}, err
	}
	id, err := contract.NewID('m')
	if err != nil {
		return contract.Result{}, err
	}
	r := commitmentRecord{commitmentFields: commitmentFields{
		Project: project, Owner: commitmentOwner{Role: request.OwnerRole, Seat: request.OwnerSeat}, Statement: request.Statement,
		Tracks: append([]string{}, request.Tracks...), CreatedBy: createdBy, State: "active",
		Ladder: commitmentLadder{Stage: "none", ClockStart: contract.FormatTime(c.Now)},
	}}
	r.ID = "cm-" + id[2:]
	if away { // the owner's holder is away: the hook's state, from now (D109)
		r.Pause = &commitmentPause{Source: awaySource, Reason: awayReason, Since: contract.FormatTime(c.Now)}
	}
	if err := s.openAbsence(c.Tx, project, c.Now, false); err != nil {
		return contract.Result{}, err
	}
	return s.save(c, r)
}

// A saved create still requires current membership and authority.
func (s *Service) replayCreate(c *op.Call, saved contract.Result) (contract.Result, error) {
	var request createRequest
	if err := json.Unmarshal(c.Body, &request); err != nil {
		return contract.Result{}, err
	}
	_, _, err := s.authorizeCreate(c, request)
	return saved, err
}

// asOperator stamps last_change.actor "operator" for an operator bearer, never
// the credential id (NFR-003, post-plan fold 3), and restores the change after.
func (s *Service) asOperator(c *op.Call, write func() error) error {
	if c.Principal.Kind != op.Operator {
		return write()
	}
	previous := c.Tx.CurrentChange()
	defer c.Tx.Change(previous)
	change, actor := previous, operatorActor
	change.Actor = &actor
	c.Tx.Change(change)
	return write()
}

func (s *Service) commitmentView(c *op.Call, r commitmentRecord) (commitmentView, error) {
	view := commitmentView{ID: r.ID, Revision: r.Revision, Generation: r.Generation, CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt, LastChange: r.LastChange, commitmentFields: r.commitmentFields}
	session, live, _, err := s.deps.Members.OwnerSession(c.Tx, r.Project, r.Owner.Role, r.Owner.Seat, c.Now)
	if live {
		view.OwnerSession = &session
	}
	var open []waitRecord
	if err == nil && r.State == "active" { // An ended commitment's waits end in the same transaction.
		open, err = s.holds(c.Tx, r.Project, r.ID)
	}
	for _, w := range open {
		view.Waits = append(view.Waits, w.ID)
	}
	var th thresholds
	if err == nil {
		th, err = s.thresholds(c.Tx, r.Project)
	}
	if err != nil {
		return view, err
	}
	rule, deadline, ok, err := nextStage(r, th, open)
	if ok {
		view.NextStage, view.NextDueAt = ladderSteps[rule], contract.FormatTime(deadline)
	}
	return view, err
}

func (s *Service) readCommitments(c *op.Call) (contract.Result, error) {
	project, named := c.Query["project"], c.Query["commitment"]
	scope := &contract.Scope{}
	var err error
	if c.Principal.Kind == op.Operator {
		project, err = s.operatorProject(c, project)
	} else if project != "" {
		err = refuseMember("/project", "not_allowed")
	} else {
		project, _, _, err = s.member(c)
		scope.Session = c.Principal.SessionID
	}
	if err != nil {
		return contract.Result{}, err
	}
	scope.Project = project
	var records []commitmentRecord
	if bucket := s.owned.In(c.Tx); named != "" {
		var r commitmentRecord
		r, err = loadCommitment(bucket, project, named)
		records = []commitmentRecord{r}
	} else {
		records, err = scanCommitments(bucket, []any{project}, func(commitmentRecord) bool { return true })
	}
	if err != nil {
		return contract.Result{}, err
	}
	slices.SortFunc(records, func(a, b commitmentRecord) int {
		return cmp.Or(cmp.Compare(a.CreatedAt, b.CreatedAt), cmp.Compare(a.ID, b.ID))
	})
	views := make([]commitmentView, 0, len(records))
	for _, r := range records {
		view, err := s.commitmentView(c, r)
		if err == nil {
			view.Actions, err = s.actions(c, r)
		}
		if err != nil {
			return contract.Result{}, err
		}
		views = append(views, view)
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"commitments": views}, Scope: scope}, nil
}
