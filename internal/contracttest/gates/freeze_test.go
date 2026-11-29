package gates

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// Copied from the mission spec Freeze Id List, in public table order.
var freezeIDs = strings.Fields(`
	R-01 R-02 R-04 R-05 R-06 R-08 R-10 R-11 R-13 R-15 R-16 R-17 R-19 R-20
	R-21 R-24 R-25 R-26 R-28 R-29 R-30 R-31 R-32 R-33 R-35 R-36 R-38 R-40
	OI-1 OI-5 OI-19 OI-20 OI-22 OI-27 OI-29 OI-31 OI-32 OI-36 OI-37 OI-38 OI-39
	OI-42 OI-43 OI-44 OI-45 OI-46 OI-47 OI-48 OI-50 OI-51 OI-52 OI-53 OI-54
	OI-55 OI-56 OI-57 OI-58 OI-60 OI-61 OI-62 OI-63
`)

func checkFreeze(root string) []string {
	path := sliceOne + "/freeze.md"
	var failures []string
	data, ok := readFile(root, path, &failures)
	if !ok {
		return failures
	}
	lines := markdownLines(data)
	start := slices.Index(lines, "## Freeze table")
	if start < 0 {
		return []string{path + ": missing freeze table"}
	}
	end := start + 1
	for end < len(lines) && !strings.HasPrefix(lines[end], "## ") {
		end++
	}
	const header = "| Id | Status | Disposition | Location |"
	if !slices.Contains(lines[start+1:end], header) {
		failures = append(failures, violation(path, start+1, "missing freeze table header"))
	}
	seen := make(map[string]bool)
	last := -1
	for i := start + 1; i < end; i++ {
		line := lines[i]
		if !strings.HasPrefix(line, "|") || line == header || line == "|---|---|---|---|" {
			continue
		}
		report := func(message string) { failures = append(failures, violation(path, i+1, message)) }
		cells := strings.Split(strings.Trim(line, "|"), "|")
		if len(cells) != 4 {
			report("expected four freeze table cells")
			continue
		}
		for j := range cells {
			cells[j] = strings.TrimSpace(cells[j])
			if strings.Contains(cells[j], "](") || strings.Contains(cells[j], "://") {
				report("link in freeze table")
			}
		}
		id, status, disposition, location := cells[0], cells[1], cells[2], cells[3]
		index := slices.Index(freezeIDs, id)
		switch {
		case index < 0:
			report("extra freeze id")
		case seen[id]:
			report("duplicate freeze id " + id)
		default:
			if index < last {
				report("out-of-order freeze id " + id)
			}
			last = index
		}
		seen[id] = true
		if status != "closed" && status != "retired" {
			report("invalid freeze status")
		}
		if disposition == "" {
			report("empty disposition")
		}
		if status == "closed" && location == "" {
			report("empty closed location")
		}
		if id == "R-16" && (status != "closed" || location != "outside this repository (audit document)" || disposition != "closed externally (private design record)") {
			report("invalid R-16 disposition")
		}
		if id == "OI-57" && status != "retired" {
			report("OI-57 must be retired")
		}
	}
	for _, id := range freezeIDs {
		if !seen[id] {
			failures = append(failures, violation(path, start+1, fmt.Sprintf("missing freeze id %s", id)))
		}
	}
	return failures
}

func TestFreeze(t *testing.T) {
	checkRealTree(t, checkFreeze)
	for control, want := range map[string]string{
		"missing": "missing freeze id R-01", "extra": "extra freeze id",
		"duplicate": "duplicate freeze id R-01", "open": "invalid freeze status",
		"location": "empty closed location",
	} {
		t.Run(control, func(t *testing.T) { checkControl(t, checkFreeze, "freeze/"+control, want) })
	}
}
