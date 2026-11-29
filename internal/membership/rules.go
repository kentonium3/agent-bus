package membership

import (
	"fmt"
	"regexp"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func (s *Service) Due(tx *storage.Tx, upTo time.Time) ([]core.Due, error) {
	due := []core.Due{}
	if upTo.UnixMilli() < 0 {
		return due, nil
	}
	err := s.owned.In(tx).ScanTo("deadlines", []any{uint64(upTo.UnixMilli())}, func(key []any, _ []byte) error {
		due = append(due, core.Due{Deadline: time.UnixMilli(int64(key[0].(uint64))).UTC(),
			Rule: key[1].(string), Subject: key[2].(string), Owner: "membership"})
		return nil
	})
	slices.SortFunc(due, core.CompareDue)
	return due, err
}

func (s *Service) Apply(tx *storage.Tx, d core.Due) error {
	bucket := s.owned.In(tx)
	key := deadlineKey(d.Deadline, d.Rule, d.Subject)
	_, exists, err := bucket.Get("deadlines", key)
	if err != nil || !exists {
		return err
	}
	switch d.Rule {
	case core.RuleIntentDeadline:
		return s.applyIntentDeadline(tx, d)
	case core.RuleSessionLease, core.RuleRetirement:
		r, ok, err := s.loadSession(tx, d.Subject)
		if err != nil {
			return err
		}
		captured := contract.FormatTime(d.Deadline)
		if ok && d.Rule == core.RuleSessionLease && r.live() && r.LeaseDeadline == captured {
			_, err := s.expireLease(tx, &r, d.Deadline.Truncate(time.Millisecond))
			return err
		}
		if ok && d.Rule == core.RuleRetirement && r.State == "gone" && r.RetireDeadline != nil && *r.RetireDeadline == captured {
			return s.retire(tx, &r, d.Deadline)
		}
		return bucket.Delete("deadlines", key)
	default:
		return fmt.Errorf("unknown membership rule %q", d.Rule)
	}
}

var (
	slugShape      = pattern(`^[a-z][a-z0-9-]{0,47}$`)
	sessionIDShape = pattern(`^s-[0-9a-z]{26}$`)
	shaShape       = pattern(`^[0-9a-f]{64}$`)
	boolShape      = &contract.Shape{Kind: contract.Boolean}
)

func pattern(expr string) *contract.Shape {
	return &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(expr)}
}

func strEnum(values ...string) *contract.Shape {
	return &contract.Shape{Kind: contract.String, Enum: values}
}

func required(name string, shape *contract.Shape) contract.Member {
	return contract.Member{Name: name, Shape: shape, Required: true}
}

func nullable(shape *contract.Shape) *contract.Shape {
	copy := *shape
	copy.Nullable = true
	return &copy
}

func object(fields ...contract.Member) *contract.Shape {
	return &contract.Shape{Kind: contract.ObjectKind, Members: fields}
}

func versioned(fields ...contract.Member) *contract.Shape {
	return &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: fields}
}

func membershipFamilies() []storage.Family {
	text := &contract.Shape{Kind: contract.String}
	ts := pattern(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3}Z$`)
	positive := &contract.Shape{Kind: contract.Integer, HasMin: true, Min: 1}
	conv := pattern(`^[A-Za-z0-9._:-]{1,128}$`)
	agent := pattern(`^a-[0-9a-z]{26}$`)
	bearer := pattern(`^c-[0-9a-z]{26}$`)
	launch := pattern(`^l-[0-9a-z]{26}$`)
	provider := strEnum("claude_code", "codex")
	record := func(fields ...contract.Member) *contract.Shape {
		return versioned(append([]contract.Member{
			required("id", &contract.Shape{Kind: contract.String, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 300}),
			required("revision", positive), required("generation", positive), required("created_at", ts), required("updated_at", ts),
			required("last_change", object(required("by", strEnum("command", "rule")),
				required("name", pattern(`^[a-z][a-z0-9_.]{0,63}$`)),
				required("actor", &contract.Shape{Kind: contract.String, Nullable: true, HasMaxLen: true, MaxLen: 64}))),
		}, fields...)...)
	}
	choice := object(required("number", positive),
		required("label", &contract.Shape{Kind: contract.String, HasMaxLen: true, MaxLen: 200}),
		required("command", &contract.Shape{Kind: contract.String, Nullable: true, HasMaxLen: true, MaxLen: 400}),
		required("approver", strEnum("agent", "operator")))
	reservation := object(required("launch_id", launch), required("conversation_ref", conv), required("launcher", bearer),
		required("launch_proof_sha256", shaShape), required("mode", strEnum("new", "resume")), required("reserved_at", ts),
		required("join_deadline", ts), required("dispatch", strEnum("outstanding", "completed", "abandoned", "unknown")),
		required("process", strEnum("alive", "absent", "unknown")))
	return []storage.Family{
		{Name: "membership/agents", Kind: storage.Record, Shape: record(
			required("machine", slugShape), required("provider", provider), required("model", text),
			required("capabilities_declared", &contract.Shape{Kind: contract.Array, Items: slugShape}), required("base", bearer))},
		{Name: "membership/join_intents", Kind: storage.Record, Shape: record(
			required("state", strEnum("available", "awaiting_approval", "awaiting_acknowledgement", "joined", "cancelled", "expired", "superseded")),
			required("principal", object(required("agent", agent), required("base", bearer))), required("conversation_ref", conv),
			required("hat", slugShape), required("origin", pattern(`^https://[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?(:[0-9]{1,5})?$`)),
			required("scope", nullable(object(required("project", slugShape), required("role", slugShape)))),
			required("presented_digest", nullable(shaShape)), required("approval", nullable(pattern(`^p-[0-9a-z]{26}$`))),
			required("choices", &contract.Shape{Kind: contract.Array, Items: choice}), required("deadline", ts),
			required("launch_id", nullable(launch)), required("bearer_sha256", shaShape), required("session", nullable(sessionIDShape)))},
		{Name: "membership/acknowledgements", Kind: storage.Record, Shape: record(
			required("session", sessionIDShape), required("scope", strEnum("project")), required("digest", shaShape),
			required("state", strEnum("current", "stale")), required("acknowledged_at", ts))},
		{Name: "membership/seats", Kind: storage.Record, Shape: record(
			required("project", slugShape), required("role", slugShape), required("machine", slugShape),
			required("backend", strEnum("terminal", "hosted")), required("provider", provider),
			required("workspace", &contract.Shape{Kind: contract.String, Nullable: true, HasMaxLen: true, MaxLen: 4096,
				Pattern: regexp.MustCompile(`^/[^\r\n\x{2028}\x{2029}]*$`)}),
			required("state", strEnum("vacant", "starting", "ready", "paused", "uncertain", "retired")), required("hold", boolShape),
			required("hold_epoch", &contract.Shape{Kind: contract.Integer, HasMin: true}), required("reservation", nullable(reservation)),
			required("bound_session", nullable(sessionIDShape)), required("conversation_ref", nullable(conv)))},
		{Name: "membership/sessions", Kind: storage.Record, Shape: record(
			required("agent", agent), required("conversation_ref", conv), required("project", slugShape), required("role", slugShape),
			required("state", strEnum("idle", "working", "gone", "left", "retired")), required("presence", presenceShape),
			required("restriction", strEnum("none")), required("lease_deadline", ts), required("retire_deadline", nullable(ts)),
			required("incarnation", positive), required("seat", nullable(slugShape)))},
		{Name: "membership/session_by_conversation", Kind: storage.Index, Shape: versioned(required("target", sessionIDShape))},
		{Name: "membership/deadlines", Kind: storage.Index, Shape: versioned()},
	}
}
