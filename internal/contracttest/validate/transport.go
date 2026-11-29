package validate

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

type transportRow struct {
	operation, method, path string
	okStatus                int
	line                    int
}

type transportTable map[string]transportRow

// loadTransport reads the package's own surfaces.md. An absent file or a route
// omitted from the table leaves that route unchecked. The deferred package lists
// only its moved routes, and a test pins the complete slice-1 table.
func loadTransport(root string) (transportTable, []model.Finding) {
	const file = "surfaces.md"
	data, err := os.ReadFile(filepath.Join(root, file))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, []model.Finding{finding(file, "", "6", "cannot read Transport table")}
	}

	var table transportTable
	var findings []model.Finding
	operation, route, status := -1, -1, -1
	for i, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "|") {
			operation = -1
			continue
		}
		cells := strings.Split(strings.TrimSuffix(strings.TrimSpace(line[1:]), "|"), "|")
		for j, cell := range cells {
			cells[j] = strings.TrimSpace(strings.ReplaceAll(cell, "`", ""))
		}
		if op, r, s := transportColumns(cells); op >= 0 && r >= 0 && s >= 0 {
			operation, route, status = op, r, s
			if table == nil {
				table = make(transportTable)
			}
			continue
		}
		if operation < 0 || (cells[0] != "" && strings.Trim(cells[0], "-:") == "") {
			continue
		}

		row, problem := readTransportRow(cells, operation, route, status, i+1)
		if problem == "" {
			key := row.method + " " + row.path
			if _, exists := table[key]; !exists {
				table[key] = row
				continue
			}
			problem = "duplicate route"
		}
		findings = append(findings, finding(file, "line "+strconv.Itoa(i+1), "6", "Transport row: "+problem))
	}
	return table, findings
}

func transportColumns(cells []string) (operation, route, status int) {
	operation, route, status = -1, -1, -1
	for i, cell := range cells {
		switch cell {
		case "Operation":
			operation = i
		case "Route":
			route = i
		case "ok status":
			status = i
		}
	}
	return operation, route, status
}

func readTransportRow(cells []string, operation, route, status, line int) (transportRow, string) {
	if route >= len(cells) {
		return transportRow{}, "route is not METHOD /path"
	}
	parts := strings.Fields(cells[route])
	if len(parts) != 2 || (parts[0] != "GET" && parts[0] != "POST") || !strings.HasPrefix(parts[1], "/") {
		return transportRow{}, "route is not METHOD /path"
	}

	if status >= len(cells) {
		return transportRow{}, "ok status is not an integer"
	}
	cell := cells[status]
	okStatus, err := strconv.Atoi(cell)
	if err != nil || len(cell) != 3 || cell[0] < '0' || cell[0] > '9' {
		return transportRow{}, "ok status is not an integer"
	}

	if operation >= len(cells) {
		return transportRow{}, "operation is missing"
	}
	return transportRow{cells[operation], parts[0], parts[1], okStatus, line}, ""
}
