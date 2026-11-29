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
	var fenceMarker byte
	var fenceLength int
	for i, raw := range lines {
		line, indented := markdownLine(raw)
		if fenceLength != 0 {
			markers := len(line) - len(strings.TrimLeft(line, string(fenceMarker)))
			if !indented && markers >= fenceLength && strings.TrimSpace(line[markers:]) == "" {
				fenceLength = 0
			}
			continue
		}
		if indented {
			vectors = false
			continue
		}
		if len(line) > 0 && (line[0] == '`' || line[0] == '~') {
			markers := len(line) - len(strings.TrimLeft(line, string(line[0])))
			if markers >= 3 && (line[0] == '~' || !strings.ContainsRune(line[markers:], '`')) {
				fenceMarker, fenceLength = line[0], markers
				vectors = false
				continue
			}
		}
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
		if i+1 < len(lines) {
			next, indented := markdownLine(lines[i+1])
			if !indented && isSeparator(tableCells(next)) {
				vectors = strings.TrimSpace(cells[0]) == "Vector"
				continue
			}
		}
		if vectors {
			id := strings.TrimSpace(strings.Trim(strings.TrimSpace(cells[0]), "`"))
			index[id] = append(index[id], model.IndexRow{File: file, Line: i + 1, Section: section, VectorID: id})
		}
	}
	return index
}

func markdownLine(raw string) (line string, indented bool) {
	left := strings.TrimLeft(raw, " ")
	return strings.TrimSpace(left), len(raw)-len(left) >= 4 || strings.HasPrefix(left, "\t")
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
