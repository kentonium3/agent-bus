package storage

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage/keylayout"
)

func (b *Bucket) family(name string) (Family, error) {
	family, ok := b.tx.store.families[b.owner.name+"/"+name]
	if !ok {
		return Family{}, fmt.Errorf("unknown storage family %s/%s", b.owner.name, name)
	}
	return family, nil
}

func (b *Bucket) key(family string, parts []any) ([]byte, error) {
	if _, err := b.family(family); err != nil {
		return nil, err
	}
	return keylayout.Encode(b.owner.name, family, parts)
}

func (b *Bucket) Get(family string, key []any) ([]byte, bool, error) {
	encoded, err := b.key(family, key)
	if err != nil {
		return nil, false, err
	}
	raw, err := b.tx.engine.Get(b.owner.name, family, encoded)
	return raw, raw != nil, err
}

func (b *Bucket) Put(family string, key []any, raw []byte) error {
	encoded, err := b.key(family, key)
	if err != nil {
		return err
	}
	if err := b.tx.write(func() error { return b.tx.engine.Put(b.owner.name, family, encoded, raw) }); err != nil {
		return err
	}
	b.tx.noteRule()
	return nil
}

func (b *Bucket) Delete(family string, key []any) error {
	if !b.tx.writable {
		return errReadOnly
	}
	encoded, err := b.key(family, key)
	if err != nil {
		return err
	}
	raw, err := b.tx.engine.Get(b.owner.name, family, encoded)
	if err != nil || raw == nil {
		return err
	}
	if err := b.tx.write(func() error { return b.tx.engine.Delete(b.owner.name, family, encoded) }); err != nil {
		return err
	}
	b.tx.noteRule()
	return nil
}

func (tx *Tx) stamp(meta RecordMeta, generation uint64) RecordMeta {
	meta.SchemaVersion, meta.Generation = 1, generation
	meta.UpdatedAt = contract.FormatTime(tx.now)
	if meta.Revision == 0 {
		meta.CreatedAt = meta.UpdatedAt
	}
	meta.Revision++
	meta.LastChange = tx.change
	return meta
}

// PutRecord overlays the common record fields on the owner's record.
func (b *Bucket) PutRecord(family string, key []any, rec any) error {
	return b.putRecord(family, key, rec, false)
}

// PutRecordKeepingLastChange keeps the stored record's last_change while stamping
// revision, generation and updated_at. Only the record's owner may call it, for
// bookkeeping writes such as renewing a session lease on a read.
func (b *Bucket) PutRecordKeepingLastChange(family string, key []any, rec any) error {
	return b.putRecord(family, key, rec, true)
}

func (b *Bucket) putRecord(family string, key []any, rec any, keepLastChange bool) error {
	if err := b.tx.checkStamp(); err != nil {
		return err
	}
	registered, err := b.family(family)
	if err != nil {
		return err
	}
	if registered.Kind != Record {
		return errors.New("PutRecord requires a record family")
	}
	encoded, err := keylayout.Encode(b.owner.name, family, key)
	if err != nil {
		return err
	}
	previous, err := b.tx.engine.Get(b.owner.name, family, encoded)
	if err != nil {
		return err
	}
	var meta RecordMeta
	if previous != nil {
		if !b.tx.migration {
			if _, refusal := contract.Decode(previous, registered.Shape); refusal != nil {
				return corrupt(b.owner.name, family)
			}
		}
		if err := json.Unmarshal(previous, &meta); err != nil || meta.Revision == 0 || meta.CreatedAt == "" {
			return corrupt(b.owner.name, family)
		}
	}
	data, err := contract.Canonical(rec)
	if err != nil {
		return err
	}
	tree, _ := contract.Decode(data, nil)
	obj, ok := tree.(*contract.Object)
	if !ok {
		return errors.New("storage record must be an object")
	}
	generation := b.tx.generation
	if !b.tx.wrote {
		generation++
	}
	priorChange := meta.LastChange
	meta = b.tx.stamp(meta, generation)
	if keepLastChange && previous != nil {
		meta.LastChange = priorChange
	}
	fields := []contract.Field{
		{Name: "schema_version", Value: meta.SchemaVersion}, {Name: "revision", Value: meta.Revision},
		{Name: "generation", Value: meta.Generation}, {Name: "created_at", Value: meta.CreatedAt},
		{Name: "updated_at", Value: meta.UpdatedAt}, {Name: "last_change", Value: meta.LastChange},
	}
	for _, field := range obj.Fields {
		switch field.Name {
		case "schema_version", "revision", "generation", "created_at", "updated_at", "last_change":
		default:
			fields = append(fields, field)
		}
	}
	shape := registered.Shape
	if b.tx.migration {
		shape = nil
	}
	raw, err := encodeStored(&contract.Object{Fields: fields}, shape)
	if err != nil {
		return err
	}
	if err := b.tx.write(func() error { return b.tx.engine.Put(b.owner.name, family, encoded, raw) }); err != nil {
		return err
	}
	b.tx.noteRule()
	return nil
}

// PutIndex writes a versioned marker or an index with a string or integer target.
func (b *Bucket) PutIndex(family string, key []any, target any) error {
	registered, err := b.family(family)
	if err != nil {
		return err
	}
	if registered.Kind != Index {
		return errors.New("PutIndex requires an index family")
	}
	value := &contract.Object{Fields: []contract.Field{{Name: "schema_version", Value: 1}}}
	if target != nil {
		switch kind := reflect.ValueOf(target); kind.Kind() {
		case reflect.String:
			target = kind.String()
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			target = kind.Uint()
		case reflect.Int:
			if kind.Int() >= 0 {
				target = kind.Int()
				break
			}
			fallthrough
		default:
			return errors.New("storage index target must be a string or unsigned integer")
		}
		value.Fields = append(value.Fields, contract.Field{Name: "target", Value: target})
	}
	raw, err := contract.Canonical(value)
	if err != nil {
		return err
	}
	return b.Put(family, key, raw)
}

func (tx *Tx) noteRule() {
	if tx.change.By == "rule" && !slices.Contains(tx.rules, tx.change.Name) {
		tx.rules = append(tx.rules, tx.change.Name)
	}
}

// Rules returns the distinct names of rules that wrote, in first-applied order.
func (tx *Tx) Rules() []string { return slices.Clone(tx.rules) }
