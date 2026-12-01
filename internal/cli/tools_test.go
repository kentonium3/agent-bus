package cli

import (
	"reflect"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestToolRequest(t *testing.T) {
	args := strings.Fields("message send --conversation example --kind progress --to role:lead --body-file -")
	request, err := ToolRequest(args, strings.NewReader("--inline body\n"))
	if err != nil || request.Operation != "message.send" || request.Conversation != "example" ||
		string(request.Body) != `{"body":"--inline body\n","kind":"progress","schema_version":1,"to":["role:lead"]}` {
		t.Fatalf("ToolRequest returned an unexpected request: %v", err)
	}
	request, err = ToolRequest(strings.Fields("message read --conversation example --wait 5 --limit 2"), nil)
	if err != nil || len(request.Body) != 0 || !reflect.DeepEqual(request.Query, map[string]string{"wait_seconds": "5", "limit": "2"}) {
		t.Fatalf("ToolRequest returned an unexpected read: %v", err)
	}
	cmd, _ := commandFor("work.cancel")
	if _, err := ToolRequest(strings.Fields("work cancel --conversation example"), nil); !reflect.DeepEqual(err, usage(cmd)) {
		t.Fatalf("invalid invocation returned %v, want usage_invalid", err)
	}
}

func TestToolRequestRejectsNonRequests(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"attach", "--conversation", "example"}} {
		_, err := ToolRequest(args, nil)
		refusal, _ := err.(*contract.Refusal)
		if refusal == nil || refusal.Code != contract.CodeUsageInvalid {
			t.Errorf("ToolRequest accepted %v", args)
		}
	}
}
