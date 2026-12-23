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
	timestamp      = contract.PatternedString(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}\.[0-9]{3}Z$`)
	nullableTime   = &contract.Shape{Kind: contract.String, Pattern: timestamp.Pattern, Nullable: true}
	changeName     = regexp.MustCompile(`^[a-z][a-z0-9_.]{0,63}$`)
	metaShape      = formatMetaShape(0)
	migrationShape = RecordShape(nil,
		contract.RequiredMember("from_version", intShape), contract.RequiredMember("to_version", intShape), contract.RequiredMember("snapshot", textShape),
		contract.RequiredMember("generation_before", intShape), contract.RequiredMember("generation_after", intShape),
		contract.RequiredMember("started_at", timestamp), contract.RequiredMember("finished_at", nullableTime), contract.RequiredMember("result", enum("applied", "failed")),
		// The settings file a step published before it committed (D112).
		contract.Member{Name: "admin_settings_sha256", Shape: contract.PatternedString(`^[0-9a-f]{64}$`)},
	)
	retryShape = RecordShape(nil,
		contract.RequiredMember("operation", textShape), contract.RequiredMember("intent_sha256", contract.PatternedString(`^[0-9a-f]{64}$`)),
		contract.RequiredMember("owner", enum("identity", "governance", "membership", "messaging", "status", "manager")),
		contract.RequiredMember("state", enum("committed", "in_progress")), contract.RequiredMember("committed_at", timestamp),
		contract.RequiredMember("replays", &contract.Shape{Kind: contract.Integer, HasMin: true}),
		contract.RequiredMember("result", &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
			contract.RequiredMember("status", enum("ok", "refused", "uncertain")), contract.RequiredMember("code", textShape), contract.RequiredMember("http_status", intShape),
			contract.RequiredMember("data", &contract.Shape{Kind: contract.ObjectKind, Open: true, Nullable: true}),
		}}),
	)
)

const MaxIdentityEpoch = 1<<53 - 1

func formatMetaShape(format int) *contract.Shape {
	version := positive
	if format != 0 {
		version = &contract.Shape{Kind: contract.Integer, HasMin: true, Min: int64(format), HasMax: true, Max: int64(format)}
	}
	fields := []contract.Member{contract.RequiredMember("format_version", version),
		contract.RequiredMember("hat", contract.PatternedString(`^[a-z][a-z0-9-]{0,47}$`)),
		contract.RequiredMember("bus_origin", contract.PatternedString(`^https://[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?(:[0-9]{1,5})?$`))}
	if format != 1 {
		fields = append(fields, contract.Member{Name: "last_restore_generation", Shape: positive})
	}
	if format >= 3 || format == 0 && CurrentFormat >= 3 {
		fields = append(fields, contract.RequiredMember("identity_epoch", &contract.Shape{
			Kind: contract.Integer, HasMin: true, Min: 1, HasMax: true, Max: MaxIdentityEpoch,
		}))
	}
	return RecordShape(nil, fields...)
}

func enum(values ...string) *contract.Shape {
	return &contract.Shape{Kind: contract.String, Enum: values}
}

// RecordShape builds a versioned record envelope. A nil id accepts strings of length 1–300.
func RecordShape(id *contract.Shape, fields ...contract.Member) *contract.Shape {
	if id == nil {
		id = &contract.Shape{Kind: contract.String, HasMinLen: true, MinLen: 1, HasMaxLen: true, MaxLen: 300}
	}
	revision, generation := *positive, *positive
	createdAt, updatedAt := *timestamp, *timestamp
	common := []contract.Member{
		contract.RequiredMember("id", id),
		contract.RequiredMember("revision", &revision), contract.RequiredMember("generation", &generation),
		contract.RequiredMember("created_at", &createdAt), contract.RequiredMember("updated_at", &updatedAt),
		contract.RequiredMember("last_change", &contract.Shape{Kind: contract.ObjectKind, Members: []contract.Member{
			contract.RequiredMember("by", enum("command", "rule")),
			contract.RequiredMember("name", &contract.Shape{Kind: contract.String, Pattern: changeName}),
			contract.RequiredMember("actor", &contract.Shape{Kind: contract.String, Nullable: true, HasMaxLen: true, MaxLen: 64}),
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
		{"storage/meta", Record, shape, false}, {"storage/migrations", Record, migrationShape, false}, {"storage/retry_keys", Record, retryShape, false},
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
