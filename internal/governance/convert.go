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
	"github.com/kentonium3/agent-bus/internal/core"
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
	// A version 1 export could state none of these, so a file that does was
	// never valid. Converting it would make its exception publishable.
	if version, _ := export.Get("schema_version"); version == json.Number("1") {
		for _, name := range []string{"exceptions", "programs", "repos"} {
			if export.Has(name) {
				return Conversion{}, invalid(export.Pointer(name), "unknown_member")
			}
		}
	}
	dropped, _ := ObsoleteExportMembers(export)
	result := Conversion{Dropped: dropped, Checked: settings != nil, Differs: []string{}}
	project, _ := export.Get("project")
	name, _ := project.(string)
	// An export of version 1 or 2 required its timers and each role's limit
	// and capacity. Version 3 never did, so one that still carries some of
	// them is only checked for what it carries.
	version, _ := export.Get("schema_version")
	old := version != json.Number("3")
	// differ checks a dropped value and records one the settings file does
	// not state. A value that is no whole number, or is outside the bounds
	// of the named setting, is refused where it is: the old export was never
	// valid, and dropping the value would hide that.
	differ := func(at, setting string, dropped any, effective int) *contract.Refusal {
		number, _ := dropped.(json.Number)
		value, err := strconv.Atoi(string(number))
		if err != nil {
			return invalid(at, "type")
		}
		if min, max, _ := adminsettings.Bounds(setting); value < min || value > max {
			return invalid(at, "format")
		}
		if settings != nil && string(number) != strconv.Itoa(effective) {
			result.Differs = append(result.Differs, at)
		}
		return nil
	}
	if timers, has := export.Get("expiry"); !has && old {
		return Conversion{}, invalid(export.Pointer("expiry"), "missing")
	} else if has {
		object, _ := timers.(*contract.Object)
		if object == nil {
			return Conversion{}, invalid(export.Pointer("expiry"), "type")
		}
		effective := settings.Effective(name, nil).Values
		for _, timer := range object.Fields {
			// A member that is no timer is refused, never dropped with the others.
			at := slices.IndexFunc(effective, func(v adminsettings.Value) bool { return v.Name == timer.Name })
			if at < 0 {
				return Conversion{}, invalid(object.Pointer(timer.Name), "unknown_member")
			}
			if refusal := differ(object.Pointer(timer.Name), timer.Name, timer.Value, effective[at].Value); refusal != nil {
				return Conversion{}, refusal
			}
		}
		// The members core.Expiry always writes are the ones the old schemas required.
		required, _ := json.Marshal(core.Expiry{})
		parsed, _ := contract.Decode(required, &contract.Shape{Kind: contract.Any})
		for _, timer := range parsed.(*contract.Object).Fields {
			if old && !object.Has(timer.Name) {
				return Conversion{}, invalid(object.Pointer(timer.Name), "missing")
			}
		}
	}
	roles, _ := export.Get("roles")
	items, _ := roles.([]any)
	for _, item := range items {
		role, _ := item.(*contract.Object)
		if role == nil {
			continue
		}
		// An unknown member is refused where it is, as among the timers.
		for _, member := range role.Fields {
			known := func(m contract.Member) bool { return m.Name == member.Name }
			if member.Name != "limit" && member.Name != "capacity" && !slices.ContainsFunc(roleShape.Members, known) {
				return Conversion{}, invalid(role.Pointer(member.Name), "unknown_member")
			}
		}
		id, _ := role.Get("role")
		roleName, _ := id.(string)
		for i, effective := range []int{settings.RoleLimit(name, roleName).Value, settings.RoleCapacity(name, roleName).Value} {
			member, setting := []string{"limit", "capacity"}[i], []string{"role_limits", "role_capacity"}[i]
			value, has := role.Get(member)
			if !has && old {
				return Conversion{}, invalid(role.Pointer(member), "missing")
			} else if has {
				if refusal := differ(role.Pointer(member), setting, value, effective); refusal != nil {
					return Conversion{}, refusal
				}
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
