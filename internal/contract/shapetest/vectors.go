package shapetest

import (
	"fmt"
	"path/filepath"
)

func object(value any) map[string]any {
	obj, _ := value.(map[string]any)
	return obj
}

func array(value any) []any {
	items, _ := value.([]any)
	return items
}

func visitInstances(dir, schemaID string, visit func(id, location string, value any, query bool)) (int, error) {
	count := 0
	err := walkJSON(filepath.Join(dir, "vectors"), ".json", func(doc any) error {
		root := object(doc)
		vectors := array(root["vectors"])
		if _, fixture := root["fixture"].(string); fixture {
			vectors = []any{root}
		}
		for _, item := range vectors {
			vector := object(item)
			id, _ := vector["id"].(string)
			if fixture, ok := vector["fixture"].(string); ok {
				id = fixture
			}
			walkSteps(vector["steps"], "/steps", schemaID, func(location string, value any, query bool) {
				count++
				visit(id, location, value, query)
			})
		}
		return nil
	})
	return count, err
}

func walkSteps(value any, path, schemaID string, visit func(location string, value any, query bool)) {
	for i, item := range array(value) {
		step := object(item)
		location := fmt.Sprintf("%s/%d", path, i)
		http := object(step["http"])
		if step["request_schema"] == schemaID {
			switch http["method"] {
			case "GET":
				query, exists := http["query"]
				if !exists {
					query = map[string]any{}
				}
				visit(location+"/http/query", query, true)
			case "POST":
				if _, raw := http["body_text"]; !raw {
					if body, exists := http["body"]; exists {
						visit(location+"/http/body", body, false)
					}
				}
			}
		}
		expect := object(step["expect"])
		if body, exists := expect["body"]; exists && expect["schema"] == schemaID {
			visit(location+"/expect/body", body, false)
		}
		for j, item := range array(object(step["store"])["records"]) {
			record := object(item)
			if body, exists := record["body"]; exists && record["schema"] == schemaID {
				visit(fmt.Sprintf("%s/store/records/%d/body", location, j), body, false)
			}
		}
		write := object(step["store_write"])
		if record, exists := write["record"]; exists && write["schema_valid"] != false {
			id := fmt.Sprintf("urn:agent-bus:contract:store.%s.%s:1", write["bucket"], write["family"])
			if id == schemaID {
				visit(location+"/store_write/record", record, false)
			}
		}
		args := object(object(step["harness"])["args"])
		walkSteps(args["steps"], location+"/harness/args/steps", schemaID, visit)
	}
}
