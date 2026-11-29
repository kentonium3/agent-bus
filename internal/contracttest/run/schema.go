package run

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

type schemaCheck func(string, []byte) error

func newSchemaCheck(pkg *model.Package) schemaCheck {
	compiler := load.NewCompiler(pkg)
	var mu sync.Mutex
	return func(id string, raw []byte) error {
		base, _, _ := strings.Cut(id, "#")
		if pkg.Schemas[base] == nil {
			return fmt.Errorf("unknown schema %q", id)
		}
		doc, err := match.Decode(raw)
		if err != nil {
			return fmt.Errorf("invalid JSON for schema %q at the document root", id)
		}
		mu.Lock()
		schema, err := compiler.Compile(id)
		mu.Unlock()
		if err != nil {
			return fmt.Errorf("cannot compile schema %q", id)
		}
		err = schema.Validate(doc)
		if err == nil {
			return nil
		}
		var failure *jsonschema.ValidationError
		pointer := ""
		if errors.As(err, &failure) {
			for len(failure.Causes) > 0 {
				failure = failure.Causes[0]
			}
			for _, part := range failure.InstanceLocation {
				pointer += "/" + strings.NewReplacer("~", "~0", "/", "~1").Replace(part)
			}
		}
		return fmt.Errorf("schema %q failed at instance pointer %q", id, pointer)
	}
}
