package cli

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
)

func TestCommandTable(t *testing.T) {
	rows := []string{
		"controller.compact root",
		"controller.configure root hat origin listen",
		"controller.migrate root plan journal",
		"controller.restore root snapshot confirm",
		"controller.run root",
		"controller.snapshot",
		"controller.status family after limit",
		"install.configure origin hat machine trust-root-file operator-bearer-file connect wake-config provider-program",
		"attach conversation channel-nonce",
		"identity.issue max-registrations expires-in-seconds secret-out",
		"identity.register registration-secret-file provider model capability",
		"identity.revoke agent registration-key",
		"governance.plan export-file",
		"governance.publish export-file digest expected-revision",
		"project.configure project create approve-intent",
		"session.join conversation project role from-intent launch-id",
		"governance.acknowledge conversation intent digest channel-nonce",
		"session.refresh conversation presence",
		"session.leave conversation",
		"session.status project conversation session include-departed",
		"session.remove conversation session dry-run confirm",
		"message.send conversation kind to subject body-file",
		"message.reply conversation reply-to body-file",
		"message.read conversation kind limit after wait",
		"message.ack conversation delivery cursor",
		"message.plan conversation intent",
		"message.delivery conversation message",
		"message.reconcile conversation delivery facet outcome evidence effect-key reference note-file",
		"work.assign conversation assignee subject body-file work-ref allow-not-wake-ready",
		"work.begin conversation delivery evidence effect-key reference note-file",
		"work.finish conversation request outcome body-file evidence effect-key reference note-file",
		"work.cancel conversation request force",
		"work.read conversation view",
		"project.roster conversation role machine provider capability",
	}
	if len(rows) != len(commands) {
		t.Fatalf("got %d commands, want %d", len(commands), len(rows))
	}
	for i, row := range rows {
		fields := strings.Fields(row)
		c := commands[i]
		expect := fields[1:]
		if c.method != "" {
			expect = append(expect, "root")
		}
		if c.keyed {
			expect = append(expect, "retry-key-file", "attempt", "discard")
		}
		expect = append(expect, "json", "help")
		var names []string
		for _, opt := range c.options {
			names = append(names, opt.name)
		}
		if fields[0] != c.operation || !slices.Equal(names, expect) {
			t.Errorf("%s options = %v, want %v", c.operation, names, expect)
		}
	}
	if len(resultShapes) != 30 {
		t.Errorf("got %d result shape rows, want 30", len(resultShapes))
	}
}

func TestRequestMembers(t *testing.T) {
	inv, refusal := parseArgs(strings.Fields("message send --to=a --body-file=- --kind question --conversation c --to b --subject="))
	if refusal != nil {
		t.Fatal(refusal)
	}
	req, err := inv.request(strings.NewReader("body"))
	if err != nil {
		t.Fatal(err)
	}
	var body struct {
		Body, Kind, Subject string
		To                  []string
	}
	if err := json.Unmarshal(req.Body, &body); err != nil {
		t.Fatal(err)
	}
	if req.Conversation != "c" || strings.Contains(string(req.Body), "conversation") ||
		body.Body != "body" || body.Kind != "question" || body.Subject != "" || !slices.Equal(body.To, []string{"a", "b"}) {
		t.Fatalf("unexpected mapped request: %s", req.Body)
	}
}
