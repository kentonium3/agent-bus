package match

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

// CurrentFormat is the reserved name of the contract's store-format anchor.
const CurrentFormat = "current_format"

// Expectation holds the vector schema's body, HTTP, and CLI expectation
// fields. The vector schema is responsible for checking allowed combinations.
type Expectation struct {
	Schema            string            `json:"schema,omitempty"`
	Body              json.RawMessage   `json:"body,omitempty"`
	Ignore            []string          `json:"ignore,omitempty"`
	Bind              map[string]string `json:"bind,omitempty"`
	Vars              map[string]string `json:"vars,omitempty"`
	Templates         map[string]string `json:"templates,omitempty"`
	Differs           map[string]string `json:"differs,omitempty"`
	Status            *int              `json:"status,omitempty"`
	Exit              *int              `json:"exit,omitempty"`
	Headers           map[string]string `json:"headers,omitempty"`
	ElapsedMinSeconds *float64          `json:"elapsed_min_seconds,omitempty"`
	StderrNotContains []string          `json:"stderr_not_contains,omitempty"`
	Killed            *bool             `json:"killed,omitempty"`
	StdoutClosed      *bool             `json:"stdout_closed,omitempty"`
	StdoutEmpty       *bool             `json:"stdout_empty,omitempty"`
	StderrCode        *string           `json:"stderr_code,omitempty"`
}

// Options supplies runner policy for diagnostics, schema validation, and echoed values.
type Options struct {
	// Catalogue identifies the codes and next-step text safe to report.
	Catalogue *model.Catalogue
	// ValidateSchema checks the expected document with the format anchor
	// materialized, then the original actual document.
	ValidateSchema func(schema string, document []byte) error
	// NotMinted exempts named bindings of echoed inputs from OI-44.
	NotMinted func(variable string) bool
	// VarPath supplies an alternate spelling for path variables in vars rules
	// and at the start of a templates rule. It returns native for all other
	// variables.
	VarPath func(variable, native string) string
}

// Result contains the bindings the runner may publish after a successful step.
type Result struct {
	Bound map[string]Value
}

type bodyRule uint8

const (
	bind bodyRule = iota
	ignore
	vars
	templates
	differs
)

// MatchBody applies bind, ignore, vars, templates, and differs before exact
// comparison and schema validation. Differs compares without binding.
func MatchBody(exp Expectation, actual []byte, env Env, opt Options) (Result, error) {
	want, err := decodeSide("expected", exp.Body)
	if err != nil {
		return Result{}, err
	}
	got, err := decodeSide("actual", actual)
	if err != nil {
		return Result{}, err
	}
	return matchBody(exp, actual, want, got, env, opt)
}

func decodeSide(side string, data []byte) (any, error) {
	value, err := Decode(data)
	if err != nil {
		diff := err.(Mismatch)
		diff.Reason = side + ": " + diff.Reason
		return nil, diff
	}
	return value, nil
}

func matchBody(exp Expectation, actual []byte, want, got any, env Env, opt Options) (Result, error) {
	bound := make(MapEnv)
	stepEnv := stepVariables{bound, env}
	apply := func(rule bodyRule, ptr, arg string) error {
		value, err := Get(got, ptr)
		if err != nil {
			return err
		}
		matched := value
		if rule == bind {
			placeholder := "{" + arg + "}"
			if template := exp.Templates[ptr]; strings.Contains(template, placeholder) {
				matched, err = captureTemplateToken(template, placeholder, value, stepEnv)
				if err != nil {
					return atPointer(ptr, err)
				}
			}
		}
		if err := applyRule(rule, ptr, arg, matched, stepEnv, opt); err != nil {
			return err
		}
		want, err = Set(want, ptr, cloneJSON(value))
		return err
	}

	for _, group := range []struct {
		rule     bodyRule
		pointers map[string]string
	}{
		{bind, exp.Bind},
		{ignore, nil},
		{vars, exp.Vars},
		{templates, exp.Templates},
		{differs, exp.Differs},
	} {
		if group.rule == ignore {
			for _, ptr := range slices.Sorted(slices.Values(exp.Ignore)) {
				if err := apply(ignore, ptr, ""); err != nil {
					return Result{}, err
				}
			}
		}
		for _, ptr := range slices.Sorted(maps.Keys(group.pointers)) {
			if err := apply(group.rule, ptr, group.pointers[ptr]); err != nil {
				return Result{}, err
			}
		}
	}

	if ok, diff := Equal(want, got); !ok {
		return Result{}, diff
	}
	if exp.Schema != "" && opt.ValidateSchema != nil {
		expected := bytes.Clone(exp.Body)
		for _, name := range exp.Vars {
			if name != CurrentFormat {
				continue
			}
			value, err := lookup(env, CurrentFormat)
			if err != nil {
				return Result{}, err
			}
			format, ok := value.V.(json.Number)
			if !ok {
				return Result{}, Mismatch{Reason: "current_format must be a JSON number"}
			}
			expected, err = MaterializeCurrentFormat(expected, exp.Vars, format)
			if err != nil {
				return Result{}, err
			}
			break
		}
		// Validators can report instance values in their errors.
		if err := opt.ValidateSchema(exp.Schema, expected); err != nil {
			return Result{}, Mismatch{Reason: "expected body failed schema validation"}
		}
		if err := opt.ValidateSchema(exp.Schema, bytes.Clone(actual)); err != nil {
			return Result{}, Mismatch{Reason: "actual body failed schema validation"}
		}
	}
	return Result{Bound: bound}, nil
}

// MaterializeCurrentFormat replaces vars fields that use the anchor in an
// expected instance. The other match rules leave the schema instance intact.
func MaterializeCurrentFormat(body []byte, vars map[string]string, format json.Number) ([]byte, error) {
	var pointers []string
	for pointer, name := range vars {
		if name == CurrentFormat {
			pointers = append(pointers, pointer)
		}
	}
	if len(pointers) == 0 {
		return body, nil
	}
	doc, err := decodeSide("expected", body)
	if err != nil {
		return nil, err
	}
	slices.Sort(pointers)
	for _, pointer := range pointers {
		doc, err = Set(doc, pointer, format)
		if err != nil {
			return nil, err
		}
	}
	return json.Marshal(doc)
}

type stepVariables struct {
	bound MapEnv
	env   Env
}

func (step stepVariables) Lookup(name string) (Value, error) {
	if value, ok := step.bound[name]; ok {
		return value, nil
	}
	return lookup(step.env, name)
}

func applyRule(rule bodyRule, ptr, arg string, actual any, env stepVariables, opt Options) error {
	switch rule {
	case ignore:
		return nil
	case vars, differs:
		value, err := lookup(env, arg)
		if err != nil {
			return atPointer(ptr, err)
		}
		equal, diff := Equal(value.V, actual)
		if rule == vars {
			if !equal && opt.VarPath != nil {
				native, nativeOK := value.V.(string)
				got, gotOK := actual.(string)
				equal = nativeOK && gotOK && got == opt.VarPath(arg, native)
			}
			if !equal {
				diff.Pointer = ptr + diff.Pointer
				return diff
			}
			return nil
		}
		if equal {
			return Mismatch{ptr, "value equals variable"}
		}
		return nil
	case templates:
		value, err := ExpandTemplate(arg, env)
		if err != nil {
			return atPointer(ptr, err)
		}
		if equal, diff := Equal(value, actual); !equal && !contractPathTemplate(arg, actual, env, opt) {
			diff.Pointer = ptr
			return diff
		}
		return nil
	}
	// Only bind reaches this point.
	if s, ok := actual.(string); ok && strings.Contains(s, "example") &&
		(opt.NotMinted == nil || !opt.NotMinted(arg)) {
		return Mismatch{ptr, `server-minted value contains the reserved infix "example" (OI-44)`}
	}
	env.bound[arg] = Value{V: actual, Secret: IsSecretName(arg)}
	return nil
}

// contractPathTemplate reports whether actual is a template that begins with
// a path variable, with that variable in its alternate spelling: a reply
// states a path below a root as a contract path. A template that begins with
// anything else, such as a command that names the root, has no alternate.
func contractPathTemplate(template string, actual any, env Env, opt Options) bool {
	first := templateVariable.FindStringSubmatchIndex(template)
	got, ok := actual.(string)
	if opt.VarPath == nil || first == nil || first[0] != 0 || !ok {
		return false
	}
	name := template[first[2]:first[3]]
	value, err := lookup(env, name)
	native, ok := value.V.(string)
	if err != nil || !ok {
		return false
	}
	path := opt.VarPath(name, native)
	rest, err := ExpandTemplate(template[first[1]:], env)
	return err == nil && path != native && got == path+rest
}

func atPointer(ptr string, err error) Mismatch {
	diff := err.(Mismatch)
	diff.Pointer = ptr
	return diff
}
