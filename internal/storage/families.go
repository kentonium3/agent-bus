package storage

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage/keylayout"
)

var ownerNames = [...]string{"storage", "identity", "governance", "membership", "messaging", "manager", "status"}

var (
	textShape      = &contract.Shape{Kind: contract.String}
	intShape       = &contract.Shape{Kind: contract.Integer}
	positive       = &contract.Shape{Kind: contract.Integer, HasMin: true, Min: 1}
	timestamp      = pattern(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3}Z$`)
	nullableTime   = &contract.Shape{Kind: contract.String, Pattern: timestamp.Pattern, Nullable: true}
	changeName     = regexp.MustCompile(`^[a-z][a-z0-9_.]{0,63}$`)
	metaShape      = formatMetaShape(0)
	migrationShape = RecordShape(nil,
		member("from_version", intShape), member("to_version", intShape), member("snapshot", textShape),
		member("generation_before", intShape), member("generation_after", intShape),
		member("started_at", timestamp), member("finished_at", nullableTime), member("result", enum("applied", "failed")),
	)
	retryShape = RecordShape(nil,
		member("operation", textShape), member("intent_sha256", pattern(`^[0-9a-f]{64}$`)),
		member("owner", enum("identity", "governance", "membership", "messaging", "status")),
		member("state", enum("committed", "in_progress")), member("committed_at", timestamp),
		member("replays", &contract.Shape{Kind: contract.Integer, HasMin: true}),
		member("result", &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
			member("status", enum("ok", "refused", "uncertain")), member("code", textShape), member("http_status", intShape),
			member("data", &contract.Shape{Kind: contract.ObjectKind, Open: true, Nullable: true}),
		}}),
	)
)

const MaxIdentityEpoch = 1<<53 - 1

func formatMetaShape(format int) *contract.Shape {
	version := positive
	if format != 0 {
		version = &contract.Shape{Kind: contract.Integer, HasMin: true, Min: int64(format), HasMax: true, Max: int64(format)}
	}
	fields := []contract.Member{member("format_version", version),
		member("hat", pattern(`^[a-z][a-z0-9-]{0,47}$`)),
		member("bus_origin", pattern(`^https://[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?(:[0-9]{1,5})?$`))}
	if format != 1 {
		fields = append(fields, contract.Member{Name: "last_restore_generation", Shape: positive})
	}
	if format == 3 || format == 0 && CurrentFormat >= 3 {
		fields = append(fields, member("identity_epoch", &contract.Shape{
			Kind: contract.Integer, HasMin: true, Min: 1, HasMax: true, Max: MaxIdentityEpoch,
		}))
	}
	return RecordShape(nil, fields...)
}

func pattern(expr string) *contract.Shape {
	return &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(expr)}
}

func enum(values ...string) *contract.Shape {
	return &contract.Shape{Kind: contract.String, Enum: values}
}

func member(name string, shape *contract.Shape) contract.Member {
	return contract.Member{Name: name, Shape: shape, Required: true}
}

// RecordShape builds a versioned record envelope. A nil id accepts strings of length 1–300.
func RecordShape(id *contract.Shape, fields ...contract.Member) *contract.Shape {
	if id == nil {
		id = &contract.Shape{Kind: contract.String, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 300}
	}
	revision, generation := *positive, *positive
	createdAt, updatedAt := *timestamp, *timestamp
	common := []contract.Member{
		member("id", id),
		member("revision", &revision), member("generation", &generation),
		member("created_at", &createdAt), member("updated_at", &updatedAt),
		member("last_change", &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
			member("by", enum("command", "rule")),
			member("name", &contract.Shape{Kind: contract.String, Pattern: changeName}),
			member("actor", &contract.Shape{Kind: contract.String, Nullable: true, HasMaxLen: true, MaxLen: 64}),
		}}),
	}
	return &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: append(common, fields...)}
}

func recordShape(fields ...contract.Member) *contract.Shape { return RecordShape(nil, fields...) }

// MigrationRecordShape supplies the common version-1 envelope shared by frozen records.
func MigrationRecordShape(fields ...contract.Member) *contract.Shape { return recordShape(fields...) }

func newStore(families []Family) (*Store, []Family, error) {
	return newStoreWithMeta(families, metaShape)
}

func newStoreWithMeta(families []Family, shape *contract.Shape) (*Store, []Family, error) {
	s := &Store{families: make(map[string]Family), owners: make(map[string]*Owned)}
	for _, owner := range ownerNames {
		s.owners[owner] = nil
	}
	ordered := append([]Family{
		{"storage/meta", Record, shape}, {"storage/migrations", Record, migrationShape}, {"storage/retry_keys", Record, retryShape},
	}, families...)
	for _, family := range ordered {
		owner, name, _ := strings.Cut(family.Name, "/")
		if _, known := s.owners[owner]; !known {
			return nil, nil, fmt.Errorf("unknown storage owner %q", owner)
		}
		if _, err := keylayout.Layout(owner, name); err != nil {
			return nil, nil, err
		}
		if _, exists := s.families[family.Name]; exists {
			return nil, nil, fmt.Errorf("duplicate storage family %s", family.Name)
		}
		if family.Shape == nil || family.Kind != Record && family.Kind != Index {
			return nil, nil, fmt.Errorf("invalid registration for storage family %s", family.Name)
		}
		s.families[family.Name] = family
	}
	return s, ordered, nil
}

func encodeStored(value any, shape *contract.Shape) ([]byte, error) {
	raw, err := contract.Canonical(value)
	if err != nil {
		return nil, err
	}
	if _, refusal := contract.Decode(raw, shape); refusal != nil {
		return nil, fmt.Errorf("invalid %T for storage shape: %w", value, refusal)
	}
	return raw, nil
}
