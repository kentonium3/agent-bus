package match

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode"
)

var templateVariable = regexp.MustCompile(`\{([A-Za-z0-9_.-]+)\}`)

// ExpandTemplate replaces each {name} with the variable's string or JSON
// number text. Expansion does not interpret placeholders inside values.
func ExpandTemplate(text string, env Env) (string, error) {
	var expanded strings.Builder
	pos := 0
	for _, match := range templateVariable.FindAllStringSubmatchIndex(text, -1) {
		expanded.WriteString(text[pos:match[0]])
		value, err := lookup(env, text[match[2]:match[3]])
		if err != nil {
			return "", err
		}
		switch v := value.V.(type) {
		case string:
			expanded.WriteString(v)
		case json.Number:
			expanded.WriteString(string(v))
		default:
			return "", Mismatch{Reason: "template requires a string or number"}
		}
		pos = match[1]
	}
	expanded.WriteString(text[pos:])
	return expanded.String(), nil
}

// captureTemplateToken extracts the one new binding from an otherwise known template.
func captureTemplateToken(template, placeholder string, actual any, env Env) (string, error) {
	before, after, _ := strings.Cut(template, placeholder)
	if strings.Contains(after, placeholder) {
		return "", Mismatch{Reason: "template must contain the binding once"}
	}
	prefix, err := ExpandTemplate(before, env)
	if err != nil {
		return "", err
	}
	suffix, err := ExpandTemplate(after, env)
	if err != nil {
		return "", err
	}
	text, _ := actual.(string)
	rest, hasPrefix := strings.CutPrefix(text, prefix)
	token, hasSuffix := strings.CutSuffix(rest, suffix)
	if !hasPrefix || !hasSuffix || token == "" || strings.ContainsFunc(token, unicode.IsSpace) {
		return "", Mismatch{Reason: "template did not match a single token"}
	}
	return token, nil
}

type argvExpansion struct {
	ptr, parent string
	index       int
	tokens      []string
}

// Substitute replaces existing step placeholders with typed variables and
// returns a copy. The argv: form expands one element into displayed command tokens,
// preserving other elements. The executor replaces the leading agent-bus
// with the configured binary and invokes it directly.
func Substitute(step any, subst map[string]string, env Env) (any, error) {
	working := cloneJSON(step)
	var expansions []argvExpansion
	for _, ptr := range slices.Sorted(maps.Keys(subst)) {
		if _, err := Get(step, ptr); err != nil {
			return nil, err
		}
		source := subst[ptr]
		if name, ok := strings.CutPrefix(source, "argv:"); ok {
			expansion, err := prepareArgv(step, ptr, name, env)
			if err != nil {
				return nil, err
			}
			expansions = append(expansions, expansion)
			continue
		}
		value, err := substituteValue(source, env)
		if err != nil {
			return nil, atPointer(ptr, err)
		}
		working, err = Set(working, ptr, cloneJSON(value))
		if err != nil {
			return nil, err
		}
	}

	slices.SortFunc(expansions, func(a, b argvExpansion) int {
		if order := cmp.Compare(a.parent, b.parent); order != 0 {
			return order
		}
		return cmp.Compare(b.index, a.index)
	})
	for _, expansion := range expansions {
		array, err := getStringArray(working, expansion.parent, expansion.ptr)
		if err != nil {
			return nil, err
		}
		if expansion.index >= len(array) {
			return nil, Mismatch{expansion.ptr, "member missing"}
		}
		tokens := make([]any, len(expansion.tokens))
		for i, token := range expansion.tokens {
			tokens[i] = token
		}
		array = slices.Replace(array, expansion.index, expansion.index+1, tokens...)
		working, err = Set(working, expansion.parent, array)
		if err != nil {
			return nil, err
		}
	}
	return working, nil
}

func substituteValue(source string, env Env) (any, error) {
	if template, ok := strings.CutPrefix(source, "template:"); ok {
		return ExpandTemplate(template, env)
	}
	mode, name, typed := strings.Cut(source, ":")
	if !typed {
		value, err := lookup(env, source)
		return value.V, err
	}
	value, err := lookup(env, name)
	if err != nil {
		return nil, err
	}
	switch mode {
	case "sha256":
		text, ok := value.V.(string)
		if !ok {
			return nil, Mismatch{Reason: "sha256 requires a string"}
		}
		digest := sha256.Sum256([]byte(text))
		return hex.EncodeToString(digest[:]), nil
	case "unix_ms":
		return unixMilliseconds(value.V)
	default:
		return nil, Mismatch{Reason: "unknown substitution form"}
	}
}

var rfc3339Timestamp = regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}(?:\.([0-9]+))?(?:Z|[+-](?:[01][0-9]|2[0-3]):[0-5][0-9])$`)

func unixMilliseconds(value any) (json.Number, error) {
	text, _ := value.(string)
	parts := rfc3339Timestamp.FindStringSubmatch(text)
	ts, err := time.Parse(time.RFC3339Nano, text)
	if parts == nil || err != nil {
		return "", Mismatch{Reason: "unix_ms requires an RFC 3339 timestamp"}
	}
	fraction := parts[1]
	if len(fraction) > 3 && strings.Trim(fraction[3:], "0") != "" {
		return "", Mismatch{Reason: "unix_ms rejects sub-millisecond precision"}
	}
	return json.Number(strconv.FormatInt(ts.UnixMilli(), 10)), nil
}

func prepareArgv(step any, ptr, name string, env Env) (argvExpansion, error) {
	parent, last, ok := cutPointer(ptr)
	if !ok {
		return argvExpansion{}, Mismatch{ptr, "argv target must be an array element"}
	}
	array, err := getStringArray(step, parent, ptr)
	if err != nil {
		return argvExpansion{}, err
	}
	index, err := arrayIndex(last, ptr, len(array))
	if err != nil {
		return argvExpansion{}, err
	}
	value, err := lookup(env, name)
	if err != nil {
		return argvExpansion{}, atPointer(ptr, err)
	}
	text, ok := value.V.(string)
	if !ok {
		return argvExpansion{}, Mismatch{ptr, "argv requires a string"}
	}
	tokens, err := displayedCommandTokens(text)
	if err != nil {
		return argvExpansion{}, atPointer(ptr, err)
	}
	return argvExpansion{ptr, parent, index, tokens}, nil
}

func cutPointer(ptr string) (parent, last string, ok bool) {
	i := strings.LastIndexByte(ptr, '/')
	if i < 0 {
		return "", "", false
	}
	return ptr[:i], ptr[i+1:], true
}

func getStringArray(step any, parent, ptr string) ([]any, error) {
	value, err := Get(step, parent)
	if err != nil {
		return nil, atPointer(ptr, err)
	}
	array, ok := value.([]any)
	if !ok {
		return nil, Mismatch{ptr, "argv target must be an array element"}
	}
	for _, item := range array {
		if _, ok := item.(string); !ok {
			return nil, Mismatch{ptr, "argv target must be in an array of strings"}
		}
	}
	return array, nil
}

func displayedCommandTokens(command string) ([]string, error) {
	tokens := strings.Split(command, " ")
	badToken := func(i int) Mismatch {
		return Mismatch{Reason: "invalid displayed command at token position " + strconv.Itoa(i)}
	}
	if len(tokens) < 3 || tokens[0] != "agent-bus" {
		return nil, badToken(0)
	}
	var flags []string
	switch {
	case tokens[1] == "session" && tokens[2] == "join":
		flags = []string{"--conversation", "--project", "--role", "--from-intent", "--choice"}
	case tokens[1] == "project" && tokens[2] == "configure":
		flags = []string{"--project", "--approve-workspace"}
		if len(tokens) != 3+2*len(flags) {
			return nil, badToken(3)
		}
	default:
		return nil, badToken(1)
	}
	seen := make(map[string]bool)
	for i := 3; i < len(tokens); i += 2 {
		flag := tokens[i]
		if !slices.Contains(flags, flag) || seen[flag] {
			return nil, badToken(i)
		}
		seen[flag] = true
		if i+1 == len(tokens) {
			return nil, badToken(i + 1)
		}
		value := tokens[i+1]
		if value == "" || strings.HasPrefix(value, "--") || strings.ContainsRune(value, 0) ||
			strings.ContainsFunc(value, unicode.IsSpace) {
			return nil, badToken(i + 1)
		}
		if flag == "--choice" && value != "accept_offer" && value != "decline_offer" {
			return nil, badToken(i + 1)
		}
	}
	return tokens, nil
}
