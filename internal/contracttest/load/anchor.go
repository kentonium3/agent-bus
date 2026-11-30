package load

import (
	"encoding/json"
	"errors"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

const storeMetaSchema = "urn:agent-bus:contract:store.storage.meta:1"

// CurrentFormat returns the anchor from schemas/store/storage-meta.schema.json.
// Load resolves the base chain before registering the effective schema.
func CurrentFormat(pkg *model.Package) (int64, error) {
	schema := pkg.Schemas[storeMetaSchema]
	if schema == nil {
		return 0, errors.New("schemas/store/storage-meta.schema.json is missing")
	}
	doc, _ := schema.Doc.(map[string]any)
	properties, _ := doc["properties"].(map[string]any)
	format, _ := properties["format_version"].(map[string]any)
	value, _ := format["const"].(json.Number)
	version, err := value.Int64()
	if err != nil {
		return 0, errors.New("store-meta schema requires an integer format_version const")
	}
	return version, nil
}
