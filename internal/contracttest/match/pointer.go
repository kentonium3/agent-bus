package match

import (
	"strconv"
	"strings"
)

var escapePointer = strings.NewReplacer("~", "~0", "/", "~1")
var unescapePointer = strings.NewReplacer("~0", "~", "~1", "/")

func childPointer(parent, member string) string {
	return parent + "/" + escapePointer.Replace(member)
}

func indexPointer(parent string, index int) string {
	return childPointer(parent, strconv.Itoa(index))
}

// Parse splits an RFC 6901 JSON pointer into unescaped reference tokens.
func Parse(ptr string) ([]string, error) {
	if ptr == "" {
		return nil, nil
	}
	if ptr[0] != '/' {
		return nil, Mismatch{ptr, "invalid JSON pointer"}
	}
	parts := strings.Split(ptr[1:], "/")
	for i, part := range parts {
		for j := 0; j < len(part); j++ {
			if part[j] == '~' {
				j++
				if j == len(part) || (part[j] != '0' && part[j] != '1') {
					return nil, Mismatch{ptr, "invalid JSON pointer escape"}
				}
			}
		}
		parts[i] = unescapePointer.Replace(part)
	}
	return parts, nil
}

func arrayIndex(part, ptr string, length int) (int, error) {
	if part == "" || (len(part) > 1 && part[0] == '0') {
		return 0, Mismatch{ptr, "invalid array index"}
	}
	for i := range len(part) {
		if part[i] < '0' || part[i] > '9' {
			return 0, Mismatch{ptr, "invalid array index"}
		}
	}
	index, err := strconv.Atoi(part)
	if err != nil || index >= length {
		return 0, Mismatch{ptr, "member missing"}
	}
	return index, nil
}

// Get resolves a vector's JSON pointer, requiring the entire path to exist.
func Get(doc any, ptr string) (any, error) {
	parts, err := Parse(ptr)
	if err != nil {
		return nil, err
	}
	return get(doc, parts, ptr)
}

func get(doc any, parts []string, ptr string) (any, error) {
	for _, part := range parts {
		switch node := doc.(type) {
		case map[string]any:
			value, exists := node[part]
			if !exists {
				return nil, Mismatch{ptr, "member missing"}
			}
			doc = value
		case []any:
			index, err := arrayIndex(part, ptr, len(node))
			if err != nil {
				return nil, err
			}
			doc = node[index]
		default:
			return nil, Mismatch{ptr, "member missing"}
		}
	}
	return doc, nil
}

// Set replaces the subtree at a vector's JSON pointer and returns the root.
// It can insert an object member when the parent exists. It mutates containers
// in doc and returns v as the new root for the empty pointer.
func Set(doc any, ptr string, v any) (any, error) {
	parts, err := Parse(ptr)
	if err != nil {
		return nil, err
	}
	if len(parts) == 0 {
		return v, nil
	}
	parentParts, last := parts[:len(parts)-1], parts[len(parts)-1]
	parent, err := get(doc, parentParts, ptr)
	if err != nil {
		return nil, err
	}
	switch node := parent.(type) {
	case map[string]any:
		if node == nil {
			return nil, Mismatch{ptr, "parent object missing"}
		}
		node[last] = v
	case []any:
		index, err := arrayIndex(last, ptr, len(node))
		if err != nil {
			return nil, err
		}
		node[index] = v
	default:
		return nil, Mismatch{ptr, "parent must be an object or array"}
	}
	return doc, nil
}
