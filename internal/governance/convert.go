package governance

import (
	"bytes"
	"encoding/json"
	"encoding/json/jsontext"
	"errors"
	"io"
	"slices"
	"strconv"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/contract"
)

// Conversion is an export converted to version 3.
type Conversion struct {
	// Export is the version 3 export, with its members in their input order.
	Export []byte
	// Dropped is the pointer of each member removed, as plan and publish list them.
	Dropped []string
	// Checked says the dropped values were compared with a settings file.
	Checked bool
	// Differs is the pointer of each dropped value the settings file does not
	// state. It is empty when nothing was compared.
	Differs []string
}

// ConvertExport turns a governance export of version 1, 2 or 3 into version 3:
// it removes the timers and each role's limit and capacity, which are admin
// settings (D112), and keeps every team rule as it is. It is the only reader
// of an old export outside the migration. The result is checked as plan would
// check it, so a converted export that still cannot be published is refused
// here, with the pointer of the member at fault. Given settings, each dropped
// value is compared with the effective value for the export's project. The
// conversion never changes a settings file.
func ConvertExport(raw []byte, settings *adminsettings.Settings) (Conversion, error) {
	// The export is read as the request member it becomes, so its pointers
	// match those in a plan or publish refusal.
	parsed, refusal := contract.Decode(slices.Concat([]byte(`{"export":`), raw, []byte(`}`)), &contract.Shape{Kind: contract.Any})
	if refusal != nil {
		return Conversion{}, refusal
	}
	value, _ := parsed.(*contract.Object).Get("export")
	export, isObject := value.(*contract.Object)
	if !isObject {
		return Conversion{}, invalid("/export", "type")
	}
	if version, _ := export.Get("schema_version"); !slices.Contains([]any{json.Number("1"), json.Number("2"), json.Number("3")}, version) {
		return Conversion{}, invalid(export.Pointer("schema_version"), "format")
	}
	dropped, _ := ObsoleteExportMembers(export)
	result := Conversion{Dropped: dropped, Checked: settings != nil, Differs: []string{}}
	project, _ := export.Get("project")
	name, _ := project.(string)
	// differ records a dropped value that the settings file does not state.
	differ := func(at string, dropped any, effective int) {
		if number, _ := dropped.(json.Number); settings != nil && string(number) != strconv.Itoa(effective) {
			result.Differs = append(result.Differs, at)
		}
	}
	if timers, _ := export.Get("expiry"); timers != nil {
		object, _ := timers.(*contract.Object)
		if object == nil {
			differ(export.Pointer("expiry"), nil, 0)
		} else {
			effective := settings.Effective(name, nil).Values
			for _, timer := range object.Fields {
				// A member that is no timer equals no setting.
				at := slices.IndexFunc(effective, func(v adminsettings.Value) bool { return v.Name == timer.Name })
				if at < 0 {
					differ(object.Pointer(timer.Name), nil, 0)
					continue
				}
				differ(object.Pointer(timer.Name), timer.Value, effective[at].Value)
			}
		}
	}
	if roles, _ := export.Get("roles"); roles != nil {
		items, _ := roles.([]any)
		for _, item := range items {
			role, _ := item.(*contract.Object)
			if role == nil {
				continue
			}
			id, _ := role.Get("role")
			roleName, _ := id.(string)
			if limit, has := role.Get("limit"); has {
				differ(role.Pointer("limit"), limit, settings.RoleLimit(name, roleName).Value)
			}
			if capacity, has := role.Get("capacity"); has {
				differ(role.Pointer("capacity"), capacity, settings.RoleCapacity(name, roleName).Value)
			}
		}
	}
	// The output is the input's own tokens, less the dropped members and with
	// the version replaced, so the file keeps its member order and its text.
	var out bytes.Buffer
	in, to := jsontext.NewDecoder(bytes.NewReader(raw)), jsontext.NewEncoder(&out, jsontext.WithIndent("  "))
	for {
		token, err := in.ReadToken()
		if err == io.EOF {
			break
		} else if err != nil {
			return Conversion{}, err
		}
		at := "/export" + string(in.StackPointer())
		kind, length := in.StackIndex(in.StackDepth())
		switch name := kind == '{' && length%2 == 1; {
		case name && slices.Contains(dropped, at):
			err = in.SkipValue()
		case name && at == "/export/schema_version":
			if err = errors.Join(to.WriteToken(token), in.SkipValue()); err == nil {
				err = to.WriteToken(jsontext.Int(exportVersion))
			}
		default:
			err = to.WriteToken(token)
		}
		if err != nil {
			return Conversion{}, err
		}
	}
	result.Export = out.Bytes()
	if _, err := (SpecKittyExport{}).Compile(result.Export); err != nil {
		return Conversion{}, err
	}
	return result, nil
}
