package cli

import (
	"bytes"
	"context"
	"io"
	"maps"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

// Risk: the one command that adds a seat never reaches its local handler, takes
// an admin setting as an option (C-001), or loses the operator's inputs.
func TestSeatAddCommandGrammar(t *testing.T) {
	var got map[string]string
	handlers := Handlers{"seat.add": func(_ context.Context, opts map[string]string, _ io.Reader) (contract.Result, error) {
		got = maps.Clone(opts)
		return contract.Result{Code: contract.CodeOK, Data: map[string]string{}}, nil
	}}
	var out bytes.Buffer
	// The handler, not the grammar, refuses the combinations (--repo with --conversation, D122).
	args := []string{"seat", "add", "--project", "sample", "--role", "worker", "--seat", "desk", "--repo", "owner/name",
		"--conversation", "c-1", "--provider-exited", "--json"}
	if exit := MainWithHandlers(args, nil, &out, io.Discard, handlers); exit != 0 {
		t.Fatalf("exit %d: %s", exit, &out)
	}
	want := map[string]string{"project": "sample", "role": "worker", "seat": "desk", "repo": "owner/name", "conversation": "c-1", "provider-exited": "true", "json": "true"}
	if !maps.Equal(got, want) {
		t.Errorf("options %v, want %v", got, want)
	}
	for _, bad := range [][]string{
		{"seat", "add", "--role", "worker"},                                        // the project is required
		{"seat", "add", "--project", "sample", "--role", "worker", "--attended"},   // slice 1 adds terminal seats only
		{"seat", "add", "--project", "sample"},                                     // the role is required
		{"seat", "add", "--project", "sample", "--role", "worker", "--root", "/x"}, // a local command: no endpoint option
		{"seat", "add", "--project", "sample", "--role", "worker", "--seats-root", "/x"},
		{"seat", "add", "--project", "sample", "--role", "worker", "--no-autostart"},        // deferred with autostart (slice 1)
		{"seat", "add", "--project", "sample", "--role", "worker", "--conversation"},        // the conversation to adopt is named
		{"seat", "add", "--project", "sample", "--role", "worker", "--provider-exited=yes"}, // a declaration, not a value
	} {
		out.Reset()
		if exit := MainWithHandlers(append(bad, "--json"), nil, &out, io.Discard, handlers); exit != 2 || !strings.Contains(out.String(), `"usage_invalid"`) ||
			!strings.Contains(out.String(), "agent-bus seat add --help") {
			t.Errorf("%v: exit %d: %s", bad, exit, &out)
		}
	}
	out.Reset()
	if exit := MainWithHandlers([]string{"seat", "add", "--help"}, nil, &out, io.Discard, handlers); exit != 0 ||
		!strings.Contains(out.String(), "Usage: agent-bus seat add") || !strings.Contains(out.String(), "launch line") {
		t.Errorf("help: exit %d: %s", exit, &out)
	}
}
