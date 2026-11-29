package shapetest

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
)

var escape = strings.NewReplacer("~", "~0", "/", "~1")

func childShape(shape *contract.Shape, key string) *contract.Shape {
	if shape != nil {
		for _, member := range shape.Members {
			if member.Name == key {
				return member.Shape
			}
		}
	}
	return nil
}

func mutate(value any, shape *contract.Shape, path string, query bool, visit func(path, change string, value any)) {
	switch value := value.(type) {
	case map[string]any:
		open := shape != nil && shape.Open
		if !open {
			key := "shapetest_unknown"
			for {
				if _, exists := value[key]; !exists && childShape(shape, key) == nil {
					break
				}
				key += "_"
			}
			changed := maps.Clone(value)
			changed[key] = "example"
			visit(path+"/"+key, "add unknown member", changed)
		}
		for _, key := range slices.Sorted(maps.Keys(value)) {
			item := value[key]
			itemPath := path + "/" + escape.Replace(key)
			// Removing optional members too catches a shape that wrongly requires
			// one, and avoids deriving requiredness from the shape under test.
			changed := maps.Clone(value)
			delete(changed, key)
			visit(itemPath, "drop member", changed)
			if !open {
				folded := strings.ToUpper(key)
				if folded == key {
					folded = strings.ToLower(key)
				}
				if _, exists := value[folded]; folded != key && !exists {
					changed := maps.Clone(value)
					changed[folded] = item
					visit(path+"/"+escape.Replace(folded), "add case-folded member", changed)
				}
			}
			changed = maps.Clone(value)
			if query {
				// A repeat is the only alternate type representable in a query.
				switch item := item.(type) {
				case string:
					changed[key] = []any{item, item}
				case []any:
					changed[key] = ""
					if len(item) > 0 {
						changed[key] = item[0]
					}
				}
			} else {
				changed[key] = otherType(item)
			}
			visit(itemPath, "swap type", changed)
			if !query {
				mutate(item, childShape(shape, key), itemPath, false, func(path, change string, child any) {
					changed := maps.Clone(value)
					changed[key] = child
					visit(path, change, changed)
				})
			}
		}
	case []any:
		var itemShape *contract.Shape
		if shape != nil {
			itemShape = shape.Items
		}
		for i, item := range value {
			itemPath := path + "/" + strconv.Itoa(i)
			// Exercise every array so a missing Unique flag is detectable.
			changed := slices.Insert(slices.Clone(value), i+1, item)
			visit(path+"/"+strconv.Itoa(i+1), "duplicate item", changed)
			mutate(item, itemShape, itemPath, false, func(path, change string, child any) {
				changed := slices.Clone(value)
				changed[i] = child
				visit(path, change, changed)
			})
		}
	}
}

func otherType(value any) any {
	switch value.(type) {
	case string, nil:
		return json.Number("1")
	default:
		return "example"
	}
}
