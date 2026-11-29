package match

import (
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// Value holds a variable in its decoded JSON kind and marks secret variables.
type Value struct {
	V      any
	Secret bool
}

// String redacts a secret variable before rendering it.
func (v Value) String() string {
	if v.Secret {
		return "<secret>"
	}
	return fmt.Sprint(v.V)
}

// Format redacts secrets for every fmt verb, including %#v and %+v.
func (v Value) Format(state fmt.State, verb rune) {
	if v.Secret {
		_, _ = io.WriteString(state, "<secret>")
		return
	}
	_, _ = fmt.Fprintf(state, fmt.FormatString(state, verb), v.V)
}

// Env resolves runtime variables. The executor may generate values on first use.
type Env interface {
	Lookup(name string) (Value, error)
}

// MapEnv is a variable table for values supplied or bound by the runner.
type MapEnv map[string]Value

// Lookup returns the named variable or a diagnostic containing only its name.
func (env MapEnv) Lookup(name string) (Value, error) {
	if value, ok := env[name]; ok {
		value.Secret = value.Secret || IsSecretName(name)
		return value, nil
	}
	return Value{}, unknownVariable(name)
}

var secretSuffix = regexp.MustCompile(`(bearer|proof)[0-9]*$`)

// IsSecretName identifies bearer and proof suffixes in the final name segment.
func IsSecretName(name string) bool {
	return secretSuffix.MatchString(name[strings.LastIndexByte(name, '.')+1:])
}

func unknownVariable(name string) Mismatch {
	return Mismatch{Reason: "unknown variable " + strconv.Quote(name)}
}

func lookup(env Env, name string) (Value, error) {
	if env != nil {
		if value, err := env.Lookup(name); err == nil {
			return value, nil
		}
	}
	// A caller's error can contain the value or details of secret generation.
	return Value{}, unknownVariable(name)
}
