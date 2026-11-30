package validate

import (
	"fmt"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

const formatAdvisory = "current-format"

func (v *validation) checkFormatLiterals(files []string) []model.Finding {
	if v.formatErr != nil {
		return nil
	}
	var findings []model.Finding
	for _, group := range v.groups {
		if len(files) != 0 && !slices.Contains(files, group.file) {
			continue
		}
		substitutions := make(map[string]string)
		for i, step := range group.steps {
			for pointer, source := range step.Subst {
				substitutions[step.Pointer+pointer] = source
			}
			checkStepFormatLiterals(step, group.steps[i+1:], func(doc any, field, path, role string) {
				pointer := step.Pointer + path
				if coversFormatField(pointer, nil, substitutions) {
					return
				}
				value, err := match.Get(doc, field)
				if equal, _ := match.Equal(value, v.format); err == nil && equal {
					message := fmt.Sprintf("%s hardcodes %s as %s. Use %s.", group.subject(), role, v.format, match.CurrentFormat)
					findings = append(findings, finding(group.file, pointer, formatAdvisory, message))
				}
			})
		}
	}
	return findings
}

func checkStepFormatLiterals(step model.Step, following []model.Step, check func(doc any, field, path, role string)) {
	if expect := step.Expect; expect != nil && (step.HTTP != nil || step.CLI != nil) {
		body := expectedBody(step)
		checkEnvelopeFormatLiterals(body, func(field, role string) {
			if !coversFormatField(field, expect.Ignore, expect.Bind, expect.Vars, expect.Templates, expect.Differs) {
				check(body, field, "/expect/body"+field, role)
			}
		})
	}
	if h := step.Harness; h != nil {
		switch h.Action {
		case "relay":
			args, err := h.DecodeArgs()
			mode := str(args["mode"])
			body := object(object(args["response"])["body"])
			if err == nil && (mode == "respond" || mode == "forward_then_respond") && body["operation"] == "controller.status" {
				for _, field := range statusFormatFields {
					check(body, field, "/harness/args/response/body"+field, "synthetic controller.status store format")
				}
			}
		case "snapshot_inspect":
			args, err := h.DecodeArgs()
			if err == nil {
				check(args["expect_manifest"], "/format_version", "/harness/args/expect_manifest/format_version", "snapshot inspection format")
			}
		}
	}
	if store := step.Store; store != nil && store.Bucket == "storage" && store.Family == "meta" {
		const field = "/format_version"
		for i, record := range store.Records {
			if coversFormatField(field, record.Ignore, record.Bind, record.Vars, record.Templates, record.Differs) {
				continue
			}
			if body, err := match.Decode(record.Body); err == nil {
				check(body, field, fmt.Sprintf("/store/records/%d/body%s", i, field), "storage/meta record format")
			}
		}
	}
	if write := step.StoreWrite; isMetaWrite(write) {
		raw, path := write.Record, "/store_write/record/format_version"
		if write.RawText != nil {
			raw, path = []byte(*write.RawText), "/store_write/raw_text"
		}
		if body, err := match.Decode(raw); err == nil {
			if write.RawText != nil && expectsMigrationRefusal(following, object(body)["format_version"]) {
				return
			}
			check(body, "/format_version", path, "storage/meta write format_version")
		}
	}
}

func isMetaWrite(write *model.StoreWriteStep) bool {
	return write != nil && write.Bucket == "storage" && write.Family == "meta"
}

func expectsMigrationRefusal(steps []model.Step, version any) bool {
	if version == nil {
		return false
	}
	for _, step := range steps {
		if isMetaWrite(step.StoreWrite) {
			return false
		}
		body := expectedBody(step)
		operation := body["operation"]
		if body["code"] == "migration_required" && (operation == "controller.run" || operation == "controller.migrate") {
			if equal, _ := match.Equal(object(body["data"])["from_version"], version); equal {
				return true
			}
		}
	}
	return false
}

var statusFormatFields = [...]string{"/data/store/format", "/data/store/binary_format"}

func checkEnvelopeFormatLiterals(body map[string]any, check func(field, role string)) {
	code := str(body["code"])
	switch str(body["operation"]) {
	case "controller.status":
		if code == "ok" {
			for _, field := range statusFormatFields {
				check(field, "controller.status store format")
			}
		}
	case "controller.snapshot":
		if code == "ok" {
			check("/data/manifest/format_version", "snapshot manifest format")
		}
	case "controller.migrate":
		// Both the command and --plan return unchanged for a current root.
		// A completed historical migration and refusal evidence use other codes.
		if code == "unchanged" {
			check("/data/from_version", "controller.migrate source format")
			check("/data/to_version", "controller.migrate target format")
		}
	}
}

func coversFormatField(field string, ignore []string, rules ...map[string]string) bool {
	covers := func(pointer string) bool {
		return field == pointer || strings.HasPrefix(field, pointer+"/")
	}
	if slices.ContainsFunc(ignore, covers) {
		return true
	}
	for _, rule := range rules {
		for pointer := range rule {
			if covers(pointer) {
				return true
			}
		}
	}
	return false
}
