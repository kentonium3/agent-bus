package cli

import (
	"encoding/json"
	"net/url"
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
		"controller.start root install-root wait-seconds restart",
		"controller.status family after limit",
		"controller.stop root install-root wait-seconds",
		"install.configure origin hat machine trust-root-file operator-bearer-file connect wake-config provider-program",
		"install.plan source sha256 root install-root",
		"install.apply source sha256 root install-root approve yes",
		"install.status install-root",
		"install.verify install-root",
		"install.rollback install-root approve yes",
		"attach conversation channel-nonce",
		"identity.issue max-registrations expires-in-seconds secret-out",
		"identity.register registration-secret-file provider model capability",
		"identity.revoke agent registration-key",
		"governance.plan export-file",
		"governance.publish export-file digest expected-revision",
		"project.configure project create approve-intent approve-workspace role",
		"session.join conversation project role from-intent choice launch-id workspace-ref",
		"governance.acknowledge conversation intent digest scope channel-nonce",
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
		"project.roster conversation project role machine provider capability",
		"session.offer conversation selection project role",
		"session.cancel intent",
		"governance.inspect conversation project role scope base",
		"governance.status conversation project",
		"program.configure export-file",
		"program.status conversation program",
		"identity.renew conversation",
		"identity.list",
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
	if len(resultShapes) != 38 {
		t.Errorf("got %d result shape rows, want 38", len(resultShapes))
	}
}

func TestRosterSelectors(t *testing.T) {
	for _, tc := range []struct {
		options string
		valid   bool
	}{
		{"--role worker --project target", true},
		{"--role worker --conversation example", true},
		{"--role worker --conversation example --project target", false},
		{"--role worker", false},
		{"--project target", false},
		{"--conversation example", false},
	} {
		if _, refusal := parseArgs(strings.Fields("project roster " + tc.options)); (refusal == nil) != tc.valid {
			t.Errorf("%s: refusal = %v, want valid = %t", tc.options, refusal, tc.valid)
		}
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

	for _, tc := range slice2Cases() {
		t.Run(tc.operation, func(t *testing.T) {
			inv, refusal := parseArgs(tc.arguments(t))
			if refusal != nil {
				t.Fatal(refusal)
			}
			req, err := inv.request(nil)
			if err != nil {
				t.Fatal(err)
			}
			if req.Operation != tc.operation || inv.method != tc.method ||
				inv.route != tc.path || inv.bearer != tc.bearer || inv.keyed != (tc.method == post) {
				t.Fatalf("unexpected command descriptor: %+v", inv.command)
			}
			query := make(url.Values)
			for name, value := range req.Query {
				query.Set(name, value)
			}
			if req.Conversation != tc.conversation || string(req.Body) != tc.body || query.Encode() != tc.query {
				t.Fatalf("unexpected request: conversation %q, body %s, query %v", req.Conversation, req.Body, req.Query)
			}
		})
	}

	for _, tc := range []struct{ args, want string }{
		{"project configure --project p --approve-workspace j", `{"action":"approve_workspace","intent":"j","project":"p","schema_version":1}`},
		{"project configure --project p --approve-intent j --role lead", `{"action":"approve_intent","intent":"j","project":"p","role":"lead","schema_version":1}`},
		{"project configure --project p --approve-intent j", `{"action":"approve_intent","intent":"j","project":"p","schema_version":1}`},
		{"project configure --project p --approve-workspace j --role lead", `{"action":"approve_workspace","intent":"j","project":"p","role":"lead","schema_version":1}`},
		{"project configure --project p --create --role lead", `{"action":"create","project":"p","role":"lead","schema_version":1}`},
		{"project configure --project p --create", `{"action":"create","project":"p","schema_version":1}`},
		{"governance acknowledge --conversation c --intent j --digest d", `{"digest":"d","intent":"j","schema_version":1}`},
		{"governance acknowledge --conversation c --digest d --scope program:p", `{"digest":"d","schema_version":1,"scope":"program:p"}`},
	} {
		inv, refusal := parseArgs(strings.Fields(tc.args))
		if refusal != nil {
			t.Fatal(refusal)
		}
		req, err := inv.request(nil)
		if err != nil || string(req.Body) != tc.want {
			t.Fatalf("%s body = %s, error = %v, want %s", inv.operation, req.Body, err, tc.want)
		}
	}

	inv, refusal = parseArgs([]string{"identity", "renew", "--conversation", "c"})
	if refusal != nil {
		t.Fatal(refusal)
	}
	req, err = inv.request(nil)
	if err != nil || req.Conversation != "c" || string(req.Body) != `{"schema_version":1}` ||
		inv.bearer != baseOrSessionBearer || !inv.keyed {
		t.Fatal("renew did not keep conversation local or select a keyed base-or-session write")
	}
}
