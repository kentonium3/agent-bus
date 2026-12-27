package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/url"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

var hostedAttachTestBuild bool

func TestShippedHostedAttachAvailability(t *testing.T) {
	// Risk: shipped Claude Code admission lacks its attach entry point.
	if hostedAttachTestBuild {
		t.Skip("untagged build only")
	}
	want := runtime.GOOS == "linux" || runtime.GOOS == "darwin"
	if got := HostedAttachCommand != nil; got != want {
		t.Errorf("shipped hosted attach available = %t, want %t", got, want)
	}
}

func TestCommandTable(t *testing.T) {
	rows := []string{
		"hosted.pair root model",
		"controller.compact root",
		"controller.configure root hat origin listen hosted-backend hosted-program hosted-home",
		"controller.migrate root plan journal",
		"controller.restore root snapshot confirm",
		"controller.run root",
		"controller.settings.check root",
		"controller.settings.init root",
		"controller.snapshot",
		"controller.start root install-root wait-seconds restart",
		"controller.status family after limit",
		"controller.stop root install-root wait-seconds",
		"install.configure origin hat machine trust-root-file operator-bearer-file connect wake-config provider-program terminal-program launch-account account-switch-program agents alias registration-secret-file model",
		"install.plan source sha256 root install-root",
		"install.apply source sha256 root install-root approve yes",
		"install.register root install-root",
		"install.remove root install-root approve yes",
		"install.repair install-root",
		"install.status install-root",
		"install.verify install-root",
		"install.rollback install-root approve yes",
		"attach conversation channel-nonce launch-id provider", // Risk: the Codex form (D134) is missing from the grammar, or gains an option of its own.
		"claude", // Risk: the registry declares an option for claude and so claims one of the provider's own.
		"launch.print wake-config resume workspace",
		"identity.issue max-registrations expires-in-seconds secret-out",
		"identity.register registration-secret-file provider model capability",
		"identity.revoke agent registration-key",
		"signal.issue name type secret-out",
		"signal.revoke producer",
		"signal.emit type level deadline-seconds credential-file", // Risk: the producer's report must stay unkeyed, with its secret named by file only.
		"signal.status",
		"project.limits", // Risk: the operator's read of the seat maximum is missing, or gains an option.
		"governance.convert export-file out root", // Risk: the converter is local; it must not gain a bearer, a route or a retry key.
		"governance.plan export-file",
		"governance.publish export-file digest expected-revision",
		"project.configure project create approve-intent approve-workspace role",
		"session.join conversation project role from-intent choice launch-id workspace-ref",
		"enroll.advance conversation project role digest wait",
		"join.choices", // Risk: the read gains an option, and so a way to name a scope or a conversation (C-006).
		"governance.acknowledge conversation intent digest scope channel-nonce",
		"session.refresh conversation presence",
		"session.leave conversation",
		"session.status project conversation session include-departed",
		"session.remove conversation session dry-run confirm",
		"message.send conversation kind to program relates-to subject body-file",
		"message.reply conversation reply-to body-file",
		"message.read conversation kind limit after wait",
		"message.ack conversation delivery cursor",
		"message.plan conversation intent",
		"message.delivery conversation message",
		"message.reconcile conversation delivery facet outcome evidence effect-key reference note-file",
		"work.assign conversation assignee subject body-file work-ref allow-not-wake-ready",
		"work.begin conversation delivery evidence effect-key reference note-file",
		"work.defer conversation delivery no-external-effect", // Risk: the declaration must be a flag-only boolean.
		"work.finish conversation request outcome body-file evidence effect-key reference note-file",
		"work.cancel conversation request force reason",
		"work.read conversation view",
		"capacity.request conversation role proposed-capacity reason",                   // Risk: the proposed limit must be an integer option.
		"capacity.read conversation",                                                    // Risk: the read is scoped to the caller's project; no project option.
		"commitment.create conversation project owner-role owner-seat tracks statement", // Risk: tracks must repeat into an array; session or operator.
		"commitment.read conversation project commitment",                               // Risk: the operator must reach the read with --project.
		"commitment.keep conversation commitment evidence-ref",                          // Risk: keep without its required evidence reference.
		"commitment.withdraw conversation commitment reason",                            // Risk: the operator withdraws by id alone, without --conversation.
		"commitment.pause commitment reason",                                            // Risk: pause is operator only; no session or project option.
		"commitment.resume commitment",                                                  // Risk: resume is operator only; no session or project option.
		"wait.declare conversation project commitment request on ref reason deadline",   // Risk: the two subject options bind to different members.
		"wait.renew conversation project wait deadline",                                 // Risk: --wait must identify the wait to extend.
		"wait.clear conversation project wait reason decision-ref",                      // Risk: the operator must be able to record a decision.
		"wait.list conversation project state kind",                                     // Risk: a filtered queue must preserve both selectors.
		"event.report conversation ref",                                                 // Risk: reporting must select a session in the reporter's project.
		"project.roster conversation project role machine provider capability",
		"wake.configure conversation conduct wake wake-group-progress",
		"wake.status conversation project session include-departed",
		"status.line",
		"session.offer conversation selection project role",
		"session.cancel intent",
		"governance.inspect conversation project role scope base",
		"governance.status conversation project",
		"program.configure export-file",
		"program.read conversation program after limit wait",
		"program.status conversation program",
		"identity.renew conversation",
		"identity.list",
		"seat.configure seat project role machine backend provider workspace autostart role-approval conversation remove",
		"seat.pause seat release",
		"seat.report seat launch-id hold-epoch dispatch process",
		"seat.status seat conversation",
		"seat.start seat project role new resume launch epoch",
		"session.stop seat launch epoch",
		"seat.questions seat conversation",
		"seat.list all",
		"seat.attach seat",
		"autostart.enable install-root",  // Risk: enable grows a profile or root option and stops following the environment's profile.
		"autostart.disable install-root", // Risk: as for enable.
		"autostart.run",                  // Risk: run grows an option, and the unit's fixed argv no longer selects the whole pass.
		"seat.add project role seat repo workspace",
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
	if len(resultShapes) != 71 {
		t.Errorf("got %d result shape rows, want 71", len(resultShapes))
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

	// Risk: --relates-to reaches the server as a flat "relates_to.request" key
	// that sendShape refuses as unknown_member (agent-bus#217).
	related := "m-" + strings.Repeat("0", 26)
	inv, refusal = parseArgs(strings.Fields("message send --conversation c --kind progress --relates-to " + related + " --body-file -"))
	if refusal != nil {
		t.Fatal(refusal)
	}
	if req, err = inv.request(strings.NewReader("body")); err != nil {
		t.Fatal(err)
	}
	if want := `{"body":"body","kind":"progress","relates_to":{"request":"` + related + `"},"schema_version":1}`; req.Conversation != "c" || string(req.Body) != want {
		t.Fatalf("unexpected related request: conversation %q, body %s", req.Conversation, req.Body)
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

func TestWakeCommandGrammar(t *testing.T) {
	for _, tc := range []struct{ flag, body string }{
		{"true", `{"schema_version":1,"wake_group_progress":true}`},
		{"false", `{"schema_version":1,"wake_group_progress":false}`},
		{"", ""},
		{"yes", ""},
	} {
		args := strings.Fields("wake configure --conversation example --wake-group-progress " + tc.flag)
		inv, refusal := parseArgs(args)
		if tc.body == "" {
			if refusal == nil {
				t.Fatalf("boolean %q was accepted", tc.flag)
			}
			continue
		}
		if refusal != nil {
			t.Fatal(refusal)
		}
		req, err := inv.request(nil)
		if err != nil || string(req.Body) != tc.body || !inv.keyed || inv.bearer != sessionBearer || inv.route != "/v1/wake/configure" {
			t.Fatalf("configure request = %+v, %v", req, err)
		}
	}
	inv, refusal := parseArgs(strings.Fields("wake status --conversation example --project example --session target --include-departed"))
	if refusal != nil {
		t.Fatal(refusal)
	}
	req, err := inv.request(nil)
	if err != nil || inv.keyed || inv.bearer != sessionOrOperatorBearer || inv.route != "/v1/wake/status" || len(req.Body) != 0 ||
		req.Conversation != "example" || len(req.Query) != 3 || req.Query["project"] != "example" ||
		req.Query["session"] != "target" || req.Query["include_departed"] != "true" {
		t.Fatalf("status request = %+v, %v", req, err)
	}
}

func TestWakeCommandResultShapes(t *testing.T) {
	const configure = `{"session":"s-00000000000000000000000001","preferences":{"conduct":"headlines","wake":"off","wake_group_progress":true},"wakes_for":{"wake":"off","direct":[],"group":[],"source":"membership","summary":"Wake is off."}}`
	status := `{"sessions":[` + strings.TrimSuffix(configure, "}") +
		`,"role":"worker","state":"idle","presence":"idle","readiness":null,"last_notified_at":null}]}`
	for operation, raw := range map[string]string{"wake.configure": configure, "wake.status": status} {
		if !validResult(operation, []byte(raw)) ||
			validResult(operation, []byte(strings.Replace(raw, `"direct":[]`, `"direct":null`, 1))) ||
			validResult(operation, []byte(strings.Replace(raw, `"wake_group_progress":true`, `"wake_group_progress":"true"`, 1))) {
			t.Errorf("%s did not distinguish valid data from malformed data", operation)
		}
	}
}

func TestInstallLifecycleGrammar(t *testing.T) {
	for _, tc := range []struct {
		args  string
		valid bool
	}{
		{"register --root suite", true},
		{"register --root suite --install-root install --json", true},
		{"register --json", false},
		{"register --root suite --yes", false},
		{"remove --json", false},
		{"remove --root suite --install-root install --json", true},
		{"remove --approve digest --yes", false},
		{"remove --root suite --approve digest --yes", true},
		{"remove --source release", false},
		{"repair", true},
		{"repair --install-root install --json", true},
		{"repair --root suite", false},
		{"repair --approve digest --yes", false},
		{"status --root suite", false},
	} {
		t.Run(tc.args, func(t *testing.T) {
			inv, refusal := parseArgs(strings.Fields("install " + tc.args))
			if (refusal == nil) != tc.valid {
				t.Fatalf("valid = %t, want %t", refusal == nil, tc.valid)
			}
			if !tc.valid && refusal.Code != contract.CodeUsageInvalid {
				t.Fatalf("refusal code = %s, want usage_invalid", refusal.Code)
			}
			if tc.valid && (inv.method != "" || inv.json != strings.Contains(tc.args, "--json")) {
				t.Fatal("unexpected dispatch or output mode")
			}
		})
	}
}

// classFaults lists what is wrong with the surface classes of cmds: a command
// without a class, or one listed under two classes or under none it exists in.
func classFaults(cmds []command) []string {
	var faults []string
	listed := map[string]int{}
	for class, operations := range classes {
		if !slices.Contains([]string{everyday, operator, admin}, class) {
			faults = append(faults, "unknown class "+class)
		}
		for _, operation := range strings.Fields(operations) {
			listed[operation]++
		}
	}
	for _, c := range cmds {
		if !slices.Contains([]string{everyday, operator, admin}, c.class) {
			faults = append(faults, c.operation+" has no class")
		}
		if listed[c.operation] > 1 {
			faults = append(faults, c.operation+" is in more than one class")
		}
		delete(listed, c.operation)
	}
	for operation := range listed {
		faults = append(faults, operation+" is classed but not registered")
	}
	slices.Sort(faults)
	return faults
}

func TestEveryCommandHasOneSurfaceClass(t *testing.T) {
	// Risk: a command added without a class is listed in the default help and
	// escapes the everyday-surface test, which takes admin commands by class.
	if faults := classFaults(commands); len(faults) != 0 {
		t.Fatalf("surface classes: %s", strings.Join(faults, "; "))
	}
	for operation, want := range map[string]string{
		"controller.status": operator, "controller.start": admin, "install.apply": admin, "identity.list": admin,
		"governance.publish": operator, "seat.start": operator, "message.read": everyday, "capacity.request": everyday,
		"hosted.pair": admin, "seat.status": operator, "launch.print": operator, "claude": operator,
		"signal.issue": admin, "signal.revoke": admin, "signal.emit": admin, "signal.status": admin,
		"project.limits": admin, // The maximum is an admin setting (P18).
	} {
		if c, _ := commandFor(operation); c.class != want {
			t.Errorf("%s is %q, want %q", operation, c.class, want)
		}
	}
	// A planted command with no class must be caught.
	planted := append(slices.Clone(commands), define("example.unclassed", "", noBearer, 0, false, "", ""))
	if faults := classFaults(planted); !slices.Equal(faults, []string{"example.unclassed has no class"}) {
		t.Fatalf("planted unclassed command gave %q", faults)
	}
	surfaced := SurfaceCommands()
	if len(surfaced) != len(commands) {
		t.Fatalf("SurfaceCommands lists %d of %d commands", len(surfaced), len(commands))
	}
	for i, c := range commands {
		// A session can call whatever is neither local, operator-only nor
		// producer-only, so a bearer kind added later counts as session-callable
		// until it is ruled out. A producer credential is a host hook's, never a
		// session's (external signals, research R-08).
		session := c.bearer != noBearer && c.bearer != operatorBearer && c.bearer != producerBearer
		if surfaced[i] != (SurfaceCommand{c.path(), c.operation, c.class, session}) {
			t.Errorf("SurfaceCommands()[%d] = %+v", i, surfaced[i])
		}
		if want, pinned := map[string]bool{"seat.status": true, "message.read": true, "identity.register": true, "session.cancel": true,
			"governance.acknowledge": true, "controller.status": false, "seat.start": false, "attach": false, "claude": false, "controller.run": false,
			"signal.emit": false, "signal.issue": false}[c.operation]; pinned && surfaced[i].Session != want {
			t.Errorf("%s session-callable = %t, want %t", c.operation, surfaced[i].Session, want)
		}
		if session && c.class == admin {
			t.Errorf("%s is admin but a session can call it", c.operation)
		}
	}
}

func TestHostedAttachTextsAreTheShippedOnes(t *testing.T) {
	// Risk: the everyday-surface test scans a copy of the hosted attach texts
	// while the program sends different ones.
	if got := HostedAttachInstruction("example-conversation", "example-launch", "example-handle"); got !=
		"Run agent-bus hosted attach example-conversation example-launch with this handle on stdin:\nexample-handle" {
		t.Errorf("instruction = %q", got)
	}
	if HostedAttachCommand == nil {
		t.Skip("hosted attach is not built on this platform")
	}
	var stdout strings.Builder
	if exit := HostedAttachCommand(nil, nil, &stdout); exit != 2 || !strings.Contains(stdout.String(), HostedAttachUsage) {
		t.Errorf("hosted attach usage: exit %d, output %q, want %q in it", exit, stdout.String(), HostedAttachUsage)
	}
}

// Risk: the CLI mis-decodes the limits read, or sends it with a bearer other
// than the operator's.
func TestProjectLimitsCommand(t *testing.T) {
	envelope := contract.Envelope("project.limits", contract.Result{Code: contract.CodeOK, Data: json.RawMessage(
		`{"projects":[{"project":"example-a","seat_maximum":{"value":4,"source":"projects"},"roles":[{"role":"worker","limit":3,"source":"projects"}]},` +
			`{"project":"example-b","seat_maximum":{"value":null,"source":"built_in"},"roles":[{"role":"lead","limit":1,"source":"built_in"}]}]}`)})
	startTLSFixture(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != get || r.URL.Path != "/v1/project/limits" || r.Header.Get("Authorization") != "Bearer example-operator" {
			t.Error("project limits sent the wrong route or credential")
		}
		_, _ = w.Write(envelope)
	}))
	if exit, stdout, stderr := sigRun(t, nil, "project", "limits", "--json"); exit != 0 || strings.TrimSpace(stdout) != string(bytes.TrimSpace(envelope)) {
		t.Fatalf("exit %d, printed %s%s", exit, stdout, stderr)
	}
}
