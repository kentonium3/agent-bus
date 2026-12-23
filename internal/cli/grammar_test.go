package cli

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestGrammar(t *testing.T) {
	for _, tc := range []struct {
		name, args, operation string
		code                  contract.Code
	}{
		{"option first", "--json message read", "", contract.CodeUsageInvalid},
		{"unknown command", "seat assign --json", "", contract.CodeUsageInvalid},
		{"unknown option", "message read --conversation c --wat", "message.read", contract.CodeUsageInvalid},
		{"missing value", "message read --conversation --json", "message.read", contract.CodeUsageInvalid},
		{"duplicate option", "work read --conversation c --view x --json --json", "work.read", contract.CodeUsageInvalid},
		{"missing required", "controller run --json", "controller.run", contract.CodeUsageInvalid},
		{"migrate requires root", "controller migrate --json", "controller.migrate", contract.CodeUsageInvalid},
		{"migrate plan", "controller migrate --root example --plan --json", "controller.migrate", ""},
		{"migrate journal", "controller migrate --root example --journal --json", "controller.migrate", ""},
		{"restore requires root and snapshot", "controller restore --json", "controller.restore", contract.CodeUsageInvalid},
		{"status range goes to server", "controller status --limit 101", "controller.status", ""},
		{"one-of missing", "identity revoke", "identity.revoke", contract.CodeUsageInvalid},
		{"one-of duplicate", "identity revoke --agent a --registration-key r", "identity.revoke", contract.CodeUsageInvalid},
		{"one-of present", "project configure --project p --create", "project.configure", ""},
		{"approve intent only", "project configure --project p --approve-intent j", "project.configure", ""},
		{"approve intent with role", "project configure --project p --approve-intent j --role lead", "project.configure", ""},
		{"approve workspace only", "project configure --project p --approve-workspace j", "project.configure", ""},
		{"no project action", "project configure --project p", "project.configure", contract.CodeUsageInvalid},
		{"create with intent approval", "project configure --project p --create --approve-intent j", "project.configure", contract.CodeUsageInvalid},
		{"create with workspace approval", "project configure --project p --create --approve-workspace j", "project.configure", contract.CodeUsageInvalid},
		{"both approval actions", "project configure --project p --approve-intent j --approve-workspace j", "project.configure", contract.CodeUsageInvalid},
		{"accept offer", "session join --conversation c --from-intent j --choice accept_offer", "session.join", ""},
		{"decline offer", "session join --conversation c --from-intent j --choice decline_offer", "session.join", ""},
		{"scoped offer answer", "session join --conversation c --project p --role r --from-intent j --choice accept_offer", "session.join", ""},
		{"full role holders", "session status --project p", "session.status", ""},
		{"bad offer choice", "session join --conversation c --from-intent j --choice wait", "session.join", contract.CodeUsageInvalid},
		{"acknowledge project without intent", "governance acknowledge --conversation c --digest d", "governance.acknowledge", ""},
		{"acknowledge program without intent", "governance acknowledge --conversation c --digest d --scope program:p", "governance.acknowledge", ""},
		{"confirmation missing", "session remove --session s", "session.remove", contract.CodeConfirmationRequired},
		{"operand", "message read --conversation c x", "message.read", contract.CodeUsageInvalid},
		{"operand after separator", "message read --conversation c -- --json", "message.read", contract.CodeUsageInvalid},
		{"empty separator", "message read --conversation c --", "message.read", ""},
		{"flag value", "session status --project p --include-departed=false", "session.status", contract.CodeUsageInvalid},
		{"bad integer", "message read --conversation c --after 1.2", "message.read", contract.CodeUsageInvalid},
		{"range goes to server", "message read --conversation c --wait -7", "message.read", ""},
		{"enum goes to server", "work read --conversation c --view unknown", "work.read", ""},
		{"empty value", "message read --conversation=", "message.read", ""},
		{"two stdin readers", "message send --body-file - --to a --kind raw --conversation c --retry-key-file -", "message.send", contract.CodeUsageInvalid},
		{"repeatable", "message send --json --to a --body-file=- --conversation c --kind raw --to=b", "message.send", ""},
		{"program send without recipients", "message send --conversation c --kind note --program p --body-file -", "message.send", ""},
		{"attempt without required options", "message send --attempt ref --discard --json", "message.send", ""},
		{"attempt with other options", "message send --attempt ref --conversation c", "message.send", contract.CodeUsageInvalid},
		{"attempt with retry key file", "message send --attempt ref --retry-key-file -", "message.send", contract.CodeUsageInvalid},
		{"unknown keyed option on read", "message read --attempt ref", "message.read", contract.CodeUsageInvalid},
		{"standalone discard", "session refresh --conversation c --discard", "session.refresh", contract.CodeUsageInvalid},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inv, refusal := parseArgs(strings.Fields(tc.args))
			code := contract.Code("")
			if refusal != nil {
				code = refusal.Code
			}
			if code != tc.code || inv.operation != tc.operation {
				t.Fatalf("operation = %q, code = %q", inv.operation, code)
			}
		})
	}
}

func TestUnknownTokenNeverEchoed(t *testing.T) {
	const marker = "example-secret-marker-7q4z"
	for _, tc := range []struct {
		args     []string
		op, help string
	}{
		{[]string{marker, "--json"}, "cli.unresolved", "agent-bus --help"},
		{[]string{"message", "read", "--" + marker, "--json"}, "message.read", "agent-bus message read --help"},
		{[]string{"message", "read", "--no-such-option", marker, "--json"}, "message.read", "agent-bus message read --help"},
		{[]string{"message", "read", "--limit", marker, "--json"}, "message.read", "agent-bus message read --help"},
	} {
		var stdout, stderr bytes.Buffer
		if got := Main(tc.args, nil, &stdout, &stderr); got != 2 || strings.Contains(stdout.String()+stderr.String(), marker) {
			t.Fatal("unknown token was echoed or accepted")
		}
		want := contract.RefusalEnvelope(tc.op, contract.Refuse(contract.CodeUsageInvalid).WithCommand(tc.help))
		var actualObject, expectedObject any
		if err := json.Unmarshal(stdout.Bytes(), &actualObject); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(want, &expectedObject); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(actualObject, expectedObject) || stdout.Bytes()[stdout.Len()-1] != '\n' {
			t.Fatal("usage envelope differs from the contract")
		}
	}
}

func TestControllerConfigureForms(t *testing.T) {
	for _, tc := range []struct {
		flags string
		valid bool
	}{
		{"--root r --hat h --origin https://bus.example --listen localhost:8443", true},
		{"--root r --hosted-backend on --hosted-program /program --hosted-home /home", true},
		{"--root r --hosted-backend on", true},
		{"--root r --hosted-backend off", true},
		{"--root r --hosted-backend unknown", false},
		{"--root r --hosted-backend on --hat=h", false},
		{"--root r --hosted-backend on --listen=", false},
		{"--root r --hosted-backend on --hosted-program=/program", false},
		{"--root r --hosted-backend off --hosted-program /program --hosted-home /home", false},
		{"--root r --hosted-home /home", false},
		{"--root r --hat h", false},
		{"--hosted-backend on", false},
	} {
		_, refusal := parseArgs(strings.Fields("controller configure " + tc.flags))
		if (refusal == nil) != tc.valid || refusal != nil && refusal.Code != contract.CodeUsageInvalid {
			t.Errorf("%s returned %v", tc.flags, refusal)
		}
	}
}

func TestHostedProjectionShapes(t *testing.T) {
	for _, raw := range []string{
		`{"hosted_backend":{"setting":"on","source":"feature_record","health":"ok"}}`,
		`{"hosted_backend":{"setting":"off","source":"default","health":"ok"}}`,
		`{"hosted_backend":{"setting":"unknown","source":"feature_record","health":"corrupt"}}`,
		`{"root":"/example/root","hat":"example","origin":"https://bus.example","listen":"localhost:8443","trust_root_file":"/example/trust","operator_bearer_file":"/example/bearer","endpoint_file":"/example/endpoint","operator_id":"o-example"}`,
	} {
		if !validResult("controller.configure", []byte(raw)) {
			t.Fatal("controller configure refused a D70 result alternative")
		}
	}
	for _, raw := range []string{
		`{"hosted_backend":null}`,
		`{"hosted_backend":{"setting":"invalid","source":"feature_record","health":"ok"}}`,
		`{"hosted_backend":{"setting":"on","source":"feature_record","health":"ok","program":"/example/private"}}`,
		`{"hosted_backend":{"setting":"on","source":"feature_record","health":"ok","credential":"example"}}`,
		`{"hosted_backend":{"setting":"on","source":"feature_record","health":"ok","capability":true}}`,
	} {
		if validResult("controller.configure", []byte(raw)) {
			t.Fatal("controller configure accepted an unapproved hosted projection")
		}
	}
}

func TestHelpAdminGrammar(t *testing.T) {
	// Risk: the admin list is reachable by a looser form than the one
	// documented, or the documented form stops parsing.
	inv, refusal := parseArgs([]string{"--help", "admin"})
	if refusal != nil || !inv.help || inv.operation != "" || inv.class != admin {
		t.Fatalf("--help admin parsed as %+v, %v", inv.command, refusal)
	}
	if inv, refusal = parseArgs([]string{"--help"}); refusal != nil || !inv.help || inv.class != "" {
		t.Fatalf("--help parsed as %+v, %v", inv.command, refusal)
	}
	for _, args := range []string{"--help operator", "--help admin extra", "admin --help", "--help everyday"} {
		if inv, refusal := parseArgs(strings.Fields(args)); refusal == nil || refusal.Code != contract.CodeUsageInvalid || inv.help {
			t.Errorf("%s returned %v", args, refusal)
		}
	}
}
