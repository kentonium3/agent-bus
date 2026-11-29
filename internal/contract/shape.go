package contract

import (
	"encoding/json"
	"errors"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

func (obj *Object) Get(name string) (any, bool) {
	for _, field := range obj.Fields {
		if field.Name == name {
			return field.Value, true
		}
	}
	return nil, false
}

func (obj *Object) Has(name string) bool {
	_, exists := obj.Get(name)
	return exists
}

func (obj *Object) Pointer(name string) string { return (&jsonPath{obj.path, name}).String() }

func (s *Shape) member(name string) *Shape {
	for _, member := range s.Members {
		if member.Name == name {
			return member.Shape
		}
	}
	return nil
}

// Validation recurses at each member's position after the containing object's
// name and required-member checks have passed.
func (s *Shape) validate(value any, path *jsonPath) *Refusal {
	if s == nil || s.Kind == Any || value == nil && s.Nullable {
		return nil
	}
	switch s.Kind {
	case String:
		if str, ok := value.(string); ok {
			if outside(int64(utf8.RuneCountInString(str)), s.MinLen, s.MaxLen, s.HasMinLen, s.HasMaxLen) ||
				s.Pattern != nil && !s.Pattern.MatchString(str) || s.Enum != nil && !slices.Contains(s.Enum, str) {
				return invalid(path.String(), "format")
			}
			return nil
		}
	case Integer:
		if num, ok := value.(json.Number); ok {
			n, err := strconv.ParseInt(string(num), 10, 64)
			digits := string(num)
			if len(digits) > 0 && (digits[0] == '+' || digits[0] == '-') {
				digits = digits[1:]
			}
			switch {
			case errors.Is(err, strconv.ErrRange) && strings.Trim(digits, "0123456789") == "",
				err == nil && outside(n, s.Min, s.Max, s.HasMin, s.HasMax):
				return invalid(path.String(), "format")
			case err == nil:
				return nil
			}
		}
	case Boolean:
		if _, ok := value.(bool); ok {
			return nil
		}
	case Null:
		if value == nil {
			return nil
		}
	case ObjectKind:
		if obj, ok := value.(*Object); ok {
			return s.validateObject(obj, s.Version)
		}
	case Array:
		if items, ok := value.([]any); ok {
			return s.validateArray(items, path)
		}
	}
	return invalid(path.String(), "type")
}

func outside(n, min, max int64, hasMin, hasMax bool) bool {
	return hasMin && n < min || hasMax && n > max
}

func (s *Shape) validateObject(obj *Object, versioned bool) *Refusal {
	if versioned {
		version, exists := obj.Get("schema_version")
		path := jsonPath{obj.path, "schema_version"}
		if !exists {
			return invalid(path.String(), "missing")
		}
		num, ok := version.(json.Number)
		if !ok || strings.ContainsAny(string(num), ".eE") {
			return invalid(path.String(), "type")
		}
		if num != "1" {
			return Refuse(CodeVersionUnsupported)
		}
	}
	if !s.Open {
		for _, field := range obj.Fields {
			if versioned && field.Name == "schema_version" || s.member(field.Name) != nil {
				continue
			}
			if versioned && strings.EqualFold(field.Name, "schema_version") {
				return invalid(obj.path.String(), "case_folded")
			}
			for _, member := range s.Members {
				if strings.EqualFold(field.Name, member.Name) {
					return invalid(obj.path.String(), "case_folded")
				}
			}
			return invalid(obj.path.String(), "unknown_member")
		}
	}
	for _, member := range s.Members {
		if member.Required && !obj.Has(member.Name) {
			return invalid(obj.Pointer(member.Name), "missing")
		}
	}
	for _, field := range obj.Fields {
		if refusal := s.member(field.Name).validate(field.Value, &jsonPath{obj.path, field.Name}); refusal != nil {
			return refusal
		}
	}
	if s.Check != nil {
		return s.Check(obj)
	}
	return nil
}

func (s *Shape) validateArray(items []any, path *jsonPath) *Refusal {
	if outside(int64(len(items)), s.MinLen, s.MaxLen, s.HasMinLen, s.HasMaxLen) {
		return invalid(path.String(), "format")
	}
	seen := make(map[string]bool)
	for i, item := range items {
		itemPath := &jsonPath{path, strconv.Itoa(i)}
		if refusal := s.Items.validate(item, itemPath); refusal != nil {
			return refusal
		}
		if s.Unique {
			var key strings.Builder
			if err := writeCanonical(&key, item); err != nil {
				return invalid(itemPath.String(), "format")
			}
			if seen[key.String()] {
				return invalid(itemPath.String(), "duplicate_item")
			}
			seen[key.String()] = true
		}
	}
	return nil
}
