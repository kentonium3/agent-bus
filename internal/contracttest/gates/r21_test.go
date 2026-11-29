package gates

import (
	"bytes"
	"encoding/json"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	sendPath   = "/v1/message/send"
	removePath = "/v1/session/remove"
	digestKey  = "expected_effects_sha256"
)

var nextJSONToken = (*json.Decoder).Token

var textMember = map[string]*regexp.Regexp{
	"session": regexp.MustCompile(`"session"\s*:`),
	"project": regexp.MustCompile(`"project"\s*:`),
}

type requestCheck struct {
	path     string
	source   []byte
	failures *[]string
	special  map[string]bool
}

func checkR21(root string) []string {
	var failures []string
	special := make(map[string]bool)
	walkFiles(root, sliceOne+"/vectors", &failures, func(path string) {
		if !strings.HasSuffix(path, ".json") {
			return
		}
		data, ok := readFile(root, path, &failures)
		if !ok {
			return
		}
		if !json.Valid(data) {
			failures = append(failures, path+": invalid vector JSON")
			return
		}
		check := requestCheck{path, data, &failures, special}
		check.walk(data, 0, "", make(map[string]bool))
	})
	for _, id := range []string{"hc-unknown-kind", "hc-missing-member"} {
		if !special[id] {
			failures = append(failures, sliceOne+"/vectors: missing message.send precedence check "+id)
		}
	}
	return failures
}

func object(raw json.RawMessage) map[string]json.RawMessage {
	var members map[string]json.RawMessage
	_ = json.Unmarshal(raw, &members)
	return members
}

func stringValue(raw json.RawMessage) string {
	var value string
	_ = json.Unmarshal(raw, &value)
	return value
}

func (c requestCheck) report(offset int, message string) {
	line := 1 + bytes.Count(c.source[:offset], []byte("\n"))
	*c.failures = append(*c.failures, violation(c.path, line, message))
}

// Walk all JSON objects, including arbitrary nested harness steps. Bindings
// from asynchronously executed branches do not flow back to sibling steps.
func (c requestCheck) walk(raw json.RawMessage, offset int, id string, bound map[string]bool) {
	trimmed := bytes.TrimLeft(raw, " \t\r\n")
	offset += len(raw) - len(trimmed)
	raw = trimmed
	if len(raw) == 0 {
		return
	}
	switch raw[0] {
	case '{':
		members := object(raw)
		if vectorID := stringValue(members["id"]); members["steps"] != nil && vectorID != "" {
			id = vectorID
			bound = make(map[string]bool)
		}
		expect := object(members["expect"])
		if http := object(members["http"]); http != nil {
			c.checkStep(http, members, expect, offset, id, bound)
		}
		decoder := json.NewDecoder(bytes.NewReader(raw))
		_, _ = nextJSONToken(decoder)
		action := stringValue(members["action"])
		for decoder.More() {
			key, err := nextJSONToken(decoder)
			if err != nil {
				c.report(offset, "invalid JSON")
				return
			}
			var child json.RawMessage
			if err := decoder.Decode(&child); err != nil {
				c.report(offset, "invalid JSON")
				return
			}
			childOffset := offset + int(decoder.InputOffset()) - len(child)
			childBound := bound
			if key == "args" && (action == "background" || action == "schedule") {
				childBound = maps.Clone(bound)
			}
			c.walk(child, childOffset, id, childBound)
		}
		if variable := stringValue(object(expect["bind"])["/data/effects_sha256"]); variable != "" {
			bound[variable] = true
		}
	case '[':
		decoder := json.NewDecoder(bytes.NewReader(raw))
		_, _ = nextJSONToken(decoder)
		for decoder.More() {
			var child json.RawMessage
			if err := decoder.Decode(&child); err != nil {
				c.report(offset, "invalid JSON")
				return
			}
			c.walk(child, offset+int(decoder.InputOffset())-len(child), id, bound)
		}
	}
}

func (c requestCheck) checkStep(http, step, expect map[string]json.RawMessage, offset int, id string, bound map[string]bool) {
	body := object(http["body"])
	text := stringValue(http["body_text"])
	result := object(expect["body"])
	switch stringValue(http["path"]) {
	case sendPath:
		if id == "hc-method" && http["body"] == nil && http["body_text"] == nil {
			return
		}
		if id == "hc-not-json" && http["body_text"] != nil && !json.Valid([]byte(text)) &&
			strings.Contains(strings.ToLower(stringValue(step["note"])), "not a json document") {
			return
		}
		for _, member := range []string{"session", "project"} {
			if body[member] == nil && !textMember[member].MatchString(text) {
				c.report(offset, "message.send missing "+member)
			}
		}
		ids := []string{"hc-unknown-kind", "hc-missing-member"}
		if index := slices.Index(ids, id); index >= 0 {
			c.special[id] = true
			data := object(result["data"])
			pointer := []string{"/kind", "/body"}[index]
			reason := []string{"format", "missing"}[index]
			if stringValue(data["pointer"]) != pointer || stringValue(data["reason"]) != reason {
				c.report(offset, id+" expects "+pointer+" with "+reason)
			}
		}
	case removePath:
		if http["body_text"] != nil {
			body = object(json.RawMessage(text))
		}
		switch string(body["dry_run"]) {
		case "true":
			if body[digestKey] != nil {
				c.report(offset, "dry-run removal carries a digest")
			}
		case "false":
			if body[digestKey] == nil {
				c.report(offset, "non-dry-run removal missing digest")
			}
			if stringValue(result["code"]) == "ok" {
				variable := stringValue(object(step["subst"])["/http/body/"+digestKey])
				if !bound[variable] {
					c.report(offset, "successful removal digest is not bound by an earlier step")
				}
			}
		}
	}
}

func TestR21(t *testing.T) {
	checkRealTree(t, checkR21)
	checkControl(t, checkR21, "r21", "message.send missing project",
		"successful removal digest is not bound by an earlier step")
}
