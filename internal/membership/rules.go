package membership

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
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
		if strings.HasPrefix(d.Subject, "seat:") {
			return s.applySeatDeadline(tx, d)
		}
		return s.applyIntentDeadline(tx, d)
	case core.RuleSessionLease, core.RuleRetirement:
		r, ok, err := s.loadSession(tx, d.Subject)
		if err != nil {
			return err
		}
		captured := contract.FormatTime(d.Deadline)
		if ok && d.Rule == core.RuleSessionLease && r.live() && r.LeaseDeadline == captured {
			_, err := s.endLease(tx, &r, d.Deadline, false)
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
