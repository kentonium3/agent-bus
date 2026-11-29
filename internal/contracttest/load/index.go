package load

import (
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func parseIndex(file, text string) map[string][]model.IndexRow {
	index := make(map[string][]model.IndexRow)
	lines := strings.Split(text, "\n")
	var section string
	var vectors bool
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if heading, ok := strings.CutPrefix(line, "## "); ok {
			section = heading
		}
		cells := tableCells(line)
		if len(cells) == 0 {
			vectors = false
			continue
		}
		if isSeparator(cells) {
			continue
		}
		if i+1 < len(lines) && isSeparator(tableCells(strings.TrimSpace(lines[i+1]))) {
			vectors = strings.TrimSpace(cells[0]) == "Vector"
			continue
		}
		if vectors {
			id := strings.TrimSpace(strings.Trim(strings.TrimSpace(cells[0]), "`"))
			index[id] = append(index[id], model.IndexRow{File: file, Line: i + 1, Section: section, VectorID: id})
		}
	}
	return index
}

func tableCells(line string) []string {
	if !strings.Contains(line, "|") {
		return nil
	}
	line = strings.TrimPrefix(line, "|")
	line = strings.TrimSuffix(line, "|")
	return strings.Split(line, "|")
}

func isSeparator(cells []string) bool {
	if len(cells) == 0 {
		return false
	}
	for _, cell := range cells {
		cell = strings.Trim(strings.TrimSpace(cell), ":")
		if len(cell) < 3 || strings.Trim(cell, "-") != "" {
			return false
		}
	}
	return true
}
