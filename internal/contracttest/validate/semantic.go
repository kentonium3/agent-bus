package validate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func (v *validation) checkInvalidRecords() []model.Finding {
	var findings []model.Finding
	for _, group := range v.groups {
		for _, step := range group.steps {
			write := step.StoreWrite
			if write == nil || write.SchemaValid == nil || *write.SchemaValid {
				continue
			}
			raw, field := write.Record, "record"
			if raw == nil && write.RawText != nil {
				raw, field = json.RawMessage(*write.RawText), "raw_text"
			}
			if raw != nil {
				findings = append(findings, v.checkInstance(group.file, step.Pointer+"/store_write/"+field, "5", storeSchema(write), raw)...)
			}
		}
	}
	return findings
}

func expectedBody(step model.Step) map[string]any {
	var body map[string]any
	if step.Expect != nil {
		decoder := json.NewDecoder(bytes.NewReader(step.Expect.Body))
		decoder.UseNumber()
		_ = decoder.Decode(&body)
	}
	return body
}

func (v *validation) checkCatalogue() []model.Finding {
	catalogue := v.pkg.Catalogue
	if catalogue == nil {
		return nil
	}
	warnings := make(map[string]string, len(catalogue.Warnings))
	for _, warning := range catalogue.Warnings {
		warnings[warning.Code] = warning.Message
	}

	// Transport status checks run alongside the catalogue checks.
	transport, findings := loadTransport(v.pkg.Root)
	for _, group := range v.groups {
		for _, step := range group.steps {
			expect := step.Expect
			problem := func(pointer, message string) {
				findings = append(findings, finding(group.file, step.Pointer+"/expect"+pointer, "6", message))
			}
			if expect != nil && expect.StderrCode != "" {
				// A stderr refusal code counts toward coverage, so it must be a
				// literal catalogue code (D92).
				if coversPointer("/expect/stderr_code", nil, step.Subst) {
					problem("/stderr_code", "stderr_code must be a literal, not substituted")
				} else if _, ok := catalogue.Code(expect.StderrCode); !ok {
					problem("/stderr_code", fmt.Sprintf("code %q is absent from the catalogue", expect.StderrCode))
				}
			}
			body := expectedBody(step)
			code, hasCode := body["code"].(string)
			if !hasCode {
				continue
			}
			if !placeholder(expect, "/code") {
				if entry, ok := catalogue.Code(code); ok {
					checkEnvelope(step, body, entry, problem)
					// The catalogue already reports missing or disallowed statuses.
					if code == "ok" && step.HTTP != nil && expect.Status != nil && slices.Contains(entry.HTTP, *expect.Status) {
						row, exists := transport[step.HTTP.Method+" "+step.HTTP.Path]
						if exists && *expect.Status != row.okStatus {
							problem("/status", fmt.Sprintf("operation %q: ok HTTP status %d != Transport table %d", row.operation, *expect.Status, row.okStatus))
						}
					}
				} else {
					problem("/body/code", fmt.Sprintf("code %q is absent from the catalogue", code))
				}
			}

			for i, item := range list(body["warnings"]) {
				warning := object(item)
				code, ok := warning["code"].(string)
				path := fmt.Sprintf("/warnings/%d", i)
				if !ok || placeholder(expect, path+"/code") {
					continue
				}
				message, exists := warnings[code]
				if !exists {
					problem("/body"+path+"/code", fmt.Sprintf("warning code %q is absent from the catalogue", code))
				} else if warning["message"] != message && !placeholder(expect, path+"/message") {
					problem("/body"+path+"/message", fmt.Sprintf("warning code %q: message differs from catalogue", code))
				}
			}
		}
	}
	return findings
}

func checkEnvelope(step model.Step, body map[string]any, entry model.CodeEntry, problem func(string, string)) {
	expect := step.Expect
	if body["status"] != entry.Status && !placeholder(expect, "/status") {
		// Use only known status literals in the diagnostic.
		status := "<invalid status>"
		switch body["status"] {
		case "ok", "refused", "error", "uncertain":
			status = str(body["status"])
		}
		problem("/body/status", fmt.Sprintf("code %q: status %q != catalogue %q", entry.Code, status, entry.Status))
	}
	if body["message"] != entry.Message && !placeholder(expect, "/message") {
		problem("/body/message", fmt.Sprintf("code %q: message differs from catalogue", entry.Code))
	}
	if entry.NextStep == nil {
		if next, exists := body["next_step"]; (!exists || next != nil) && !placeholder(expect, "/next_step") {
			problem("/body/next_step", fmt.Sprintf("code %q: next_step must be null", entry.Code))
		}
	} else if object(body["next_step"])["text"] != *entry.NextStep && !placeholder(expect, "/next_step/text") {
		problem("/body/next_step/text", fmt.Sprintf("code %q: next_step text differs from catalogue", entry.Code))
	}
	if step.HTTP != nil && (expect.Status == nil || !slices.Contains(entry.HTTP, *expect.Status)) {
		problem("/status", fmt.Sprintf("code %q: HTTP status is not allowed by catalogue", entry.Code))
	}
	if step.CLI != nil && (expect.Exit == nil || *expect.Exit != entry.Exit) {
		problem("/exit", fmt.Sprintf("code %q: CLI exit differs from catalogue", entry.Code))
	}
}

func placeholder(expect *model.Expect, pointer string) bool {
	for {
		if slices.Contains(expect.Ignore, pointer) {
			return true
		}
		if _, ok := expect.Vars[pointer]; ok {
			return true
		}
		if _, ok := expect.Templates[pointer]; ok {
			return true
		}
		i := strings.LastIndexByte(pointer, '/')
		if i < 0 {
			return false
		}
		pointer = pointer[:i]
	}
}
