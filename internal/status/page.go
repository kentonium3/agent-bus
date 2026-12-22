package status

import (
	"html/template"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/storage"
)

type statusTable struct {
	Heading string
	Columns []string
	Rows    [][]any
	Records *StatusRecords
}

var statusPage = template.Must(template.New("status").Parse(`<!doctype html>
<html lang="en">
<head><meta charset="utf-8"><title>Controller status</title></head>
<body><h1>Controller status</h1>
{{range .}}<section>
<h2>{{.Heading}}</h2>
<table>
<thead><tr>{{range .Columns}}<th scope="col">{{.}}</th>{{end}}</tr></thead>
<tbody>{{range .Rows}}<tr>{{range .}}<td>{{template "value" .}}</td>{{end}}</tr>{{end}}</tbody>
</table>
{{with .Records}}<p>Next: {{template "value" .Next}}</p>{{end}}
</section>
{{end}}</body></html>
{{define "value"}}{{if eq . nil}}—{{else}}{{.}}{{end}}{{end}}`))

// RenderPage renders the public fields of the status read as HTML.
func RenderPage(w io.Writer, data StatusData) error {
	server, store, sessions := data.Server, data.Store, data.Sessions
	tables := []statusTable{
		{Heading: "Server", Columns: strings.Fields("Version Started Ready"),
			Rows: [][]any{{server.Version, server.StartedAt, server.Ready}}},
		{Heading: "Store", Columns: []string{"Format", "Binary format", "Generation", "File bytes", "Last reopen (ms)"},
			Rows: [][]any{{store.Format, store.BinaryFormat, store.Generation, store.FileBytes, store.LastReopenMS}}},
		{Heading: "Sessions", Columns: strings.Fields("Idle Working Away Gone Left Retired"),
			Rows: [][]any{{sessions.Idle, sessions.Working, sessions.Away, sessions.Gone, sessions.Left, sessions.Retired}}},
		statusRows("Components", []string{"Component", "At", "Interval (ms)", "State", "Code"}, data.Components, func(v StatusComponent) []any {
			return []any{v.Component, v.At, v.IntervalMS, v.State, v.Code}
		}),
		statusRows("Counters", strings.Fields("Name Count"), slices.Sorted(maps.Keys(data.Counters)), func(name string) []any {
			return []any{name, data.Counters[name]}
		}),
		statusRows("Families", strings.Fields("Name Owner Kind Records Read"), data.Families, func(v StatusFamily) []any {
			return []any{v.Name, v.Owner, v.Kind, v.Records, v.Read}
		}),
		statusRows("Retention", []string{"Rule", "Age (seconds)", "Last run", "Deleted"}, data.Retention, func(v StatusRetention) []any {
			return []any{v.Rule, v.AgeSeconds, v.LastRun, v.Deleted}
		}),
		statusRows("Migrations", []string{"Sequence", "From version", "To version", "Generation before",
			"Generation after", "Started", "Finished", "Result"}, data.Migrations, func(v storage.MigrationView) []any {
			return []any{v.Sequence, v.FromVersion, v.ToVersion,
				v.GenerationBefore, v.GenerationAfter, v.StartedAt, v.FinishedAt, v.Result}
		}),
		statusRows("Stalled pending", strings.Fields("Session Project Role Count Oldest"), data.StalledPending, func(v StatusStalled) []any {
			return []any{v.Session, v.Project, v.Role, v.Count, v.Oldest}
		}),
	}
	if records := data.Records; records != nil {
		table := statusRows("Records", []string{"ID", "Revision", "Generation", "Created", "Updated", "Changed by", "Change name", "Actor"},
			records.Items, func(v StatusRecord) []any {
				return []any{v.ID, v.Revision, v.Generation, v.CreatedAt, v.UpdatedAt, v.LastChange.By, v.LastChange.Name, v.LastChange.Actor}
			})
		table.Records = records
		tables = append(tables, table)
	}
	return statusPage.Execute(w, tables)
}

func statusRows[T any](heading string, columns []string, values []T, row func(T) []any) statusTable {
	table := statusTable{Heading: heading, Columns: columns, Rows: make([][]any, 0, len(values))}
	for _, value := range values {
		table.Rows = append(table.Rows, row(value))
	}
	return table
}
