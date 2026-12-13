package gates

import (
	"regexp"
	"sort"
	"strings"
	"testing"
)

const supersededNote = "Superseded by fix forward (program charter \u00a79 item 15, 2026-11-28); removed in phase 6."

var reverseExport = regexp.MustCompile(`(?i)reverse\s+export`)
var rollingBack = regexp.MustCompile(`(?i)rolling_back`)
var importer = regexp.MustCompile(`(?i)\bimporters?\b`)

func checkFR016(root string) []string {
	var failures []string
	for _, path := range []string{"docs/design/data-model.md", "docs/design/slice-plan.md", "docs/design/target-design.md"} {
		data, ok := readFile(root, path, &failures)
		if !ok {
			continue
		}
		lines := markdownLines(data)
		headings, fenced := markdownStructure(lines)
		heading, table := -1, -1
		var hits []int
		for _, pattern := range []*regexp.Regexp{reverseExport, rollingBack, importer} {
			for _, hit := range pattern.FindAllIndex(data, -1) {
				hits = append(hits, strings.Count(string(data[:hit[0]]), "\n"))
			}
		}
		sort.Ints(hits)
		warned := make(map[int]bool)
		for i, line := range lines {
			if _, ok := headings[i]; ok {
				heading = i
			}
			if fenced[i] || !strings.HasPrefix(strings.TrimSpace(line), "|") {
				table = -1
			} else if table == -1 {
				table = i
			}
			if len(hits) == 0 || hits[0] != i {
				continue
			}
			for len(hits) != 0 && hits[0] == i {
				hits = hits[1:]
			}
			if table >= 0 {
				if (table < 2 || lines[table-2] != supersededNote || lines[table-1] != "") && !warned[table] {
					failures = append(failures, violation(path, i+1, "table missing superseded note"))
					warned[table] = true
				}
				continue
			}
			first := heading + 1
			for first < len(lines) && strings.TrimSpace(lines[first]) == "" {
				first++
			}
			if (heading < 0 || first == len(lines) || lines[first] != supersededNote) && !warned[heading] {
				failures = append(failures, violation(path, i+1, "passage missing superseded note"))
				warned[heading] = true
			}
		}
	}
	return failures
}

// TestFR016 guards against importer or reverse-export guidance surviving without
// a superseded note and misleading cutover work (C-001).
func TestFR016(t *testing.T) {
	checkRealTree(t, checkFR016)
	checkControl(t, checkFR016, "fr016/missing",
		"docs/design/data-model.md:3: passage missing superseded note",
		"docs/design/slice-plan.md:5: table missing superseded note",
		"docs/design/target-design.md:3: passage missing superseded note",
		"docs/design/target-design.md:7: table missing superseded note")
	checkControl(t, checkFR016, "fr016/noted")
}
