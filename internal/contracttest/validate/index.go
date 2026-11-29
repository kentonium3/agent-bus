package validate

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

type vectorID struct {
	id, file, pointer string
}

func (v *validation) vectorIDs() []vectorID {
	var ids []vectorID
	for file, doc := range v.pkg.VectorDocs {
		for i, vector := range list(object(doc)["vectors"]) {
			if id := str(object(vector)["id"]); id != "" {
				ids = append(ids, vectorID{id, file, fmt.Sprintf("/vectors/%d/id", i)})
			}
		}
	}
	return ids
}

func (v *validation) duplicateVectors() []model.Finding {
	counts := make(map[string]int)
	ids := v.vectorIDs()
	for _, vector := range ids {
		counts[vector.id]++
	}
	var findings []model.Finding
	for _, vector := range ids {
		if counts[vector.id] > 1 {
			findings = append(findings, finding(vector.file, vector.pointer, "3", fmt.Sprintf("duplicate vector id %q", vector.id)))
		}
	}
	return findings
}

func (v *validation) checkIndex() []model.Finding {
	var findings []model.Finding
	known := make(map[string]bool)
	for _, vector := range v.vectorIDs() {
		known[vector.id] = true
		if len(v.pkg.Index[vector.id]) == 0 {
			findings = append(findings, finding(vector.file, vector.pointer, "index",
				fmt.Sprintf("vector %q has no row in contract-tests.md", vector.id)))
		}
	}
	for id, rows := range v.pkg.Index {
		if !known[id] {
			for _, row := range rows {
				findings = append(findings, finding(row.File, fmt.Sprintf("line %d", row.Line), "index",
					fmt.Sprintf("contract-tests.md row names unknown vector %q", id)))
			}
		} else if len(rows) > 1 {
			lines := make([]int, 0, len(rows))
			for _, row := range rows {
				lines = append(lines, row.Line)
			}
			sort.Ints(lines)
			labels := make([]string, len(lines))
			for i, line := range lines {
				labels[i] = strconv.Itoa(line)
			}
			findings = append(findings, finding(rows[0].File, fmt.Sprintf("line %d", lines[0]), "index",
				fmt.Sprintf("vector %q has %d rows in contract-tests.md (lines %s)", id, len(rows), strings.Join(labels, ", "))))
		}
	}
	return findings
}
