package api

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

// The program-address refusal is raised while the body is decoded, before the
// handler runs. It must still name a complete command for this caller (D111),
// and must never suggest a program send for a related, private message.
func TestProgramAddressRefusalNamesTheCallersCommand(t *testing.T) {
	f := newWiringFixture(t)
	const (
		sender = "example-explain-sender"
		prefix = "agent-bus message send --conversation " + sender + " --program example-program --kind "
	)
	senderID := f.mint(f.join(sender, "example-workspace"), sender)
	refused := func(name, kind string, relation map[string]any) string {
		t.Helper()
		body := map[string]any{
			"session": senderID, "project": wiringProject, "kind": kind,
			"to": []string{"role:worker", "program:example-program"}, "body": "Example message.",
		}
		if relation != nil {
			body["relates_to"] = relation
		}
		var got struct {
			Code     contract.Code
			Data     struct{ Pointer, Reason string }
			NextStep *struct{ Command *string } `json:"next_step"`
		}
		w := f.post("message/send", sender, "explain-"+name, body)
		if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
			t.Fatal(err)
		}
		if w.Code != http.StatusBadRequest || got.Code != contract.CodeRequestInvalid || got.Data.Pointer != "/to/1" || got.Data.Reason != "program_address" {
			t.Fatalf("%s: HTTP %d %s", name, w.Code, w.Body)
		}
		if got.NextStep == nil || got.NextStep.Command == nil {
			return ""
		}
		return *got.NextStep.Command
	}
	for _, tc := range []struct{ name, kind, command string }{
		{"publishable", "question", prefix + "question --body-file -"},
		{"alias", "progress", prefix + "progress --body-file -"},
		{"request", "request", "agent-bus work assign --conversation " + sender + " --assignee '<assignee>' --subject '<subject>' --body-file -"},
		{"reply", "reply", "agent-bus message reply --conversation " + sender + " --reply-to '<message>' --body-file -"},
		{"unpublishable", "alert", ""},
	} {
		if got := refused(tc.name, tc.kind, nil); got != tc.command {
			t.Errorf("%s: command = %q, want %q", tc.name, got, tc.command)
		}
	}
	// A program send would show the related message to the whole program.
	if got := refused("related", "question", map[string]any{"commitment": "cm-example0000000000000000001"}); got != "" {
		t.Errorf("related: command = %q, want none", got)
	}
	// The refusal still comes before the grant check, for a caller without the grant.
	const path = "/v1/message/send"
	send := f.h.routes[path]
	send.Grant = "respond"
	f.h.routes[path] = send
	if got := refused("ungranted", "question", nil); got != prefix+"question --body-file -" {
		t.Errorf("ungranted: command = %q", got)
	}
}
