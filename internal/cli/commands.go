package cli

import (
	"github.com/kentonium3/agent-bus/internal/contract"
	"io"
	"net/http"
	"slices"
	"strings"
)

// HostedAttachCommand is populated only in hosted integration builds.
var HostedAttachCommand func([]string, io.Reader, io.Writer) int

type HostedPairHandler func(string, []string, io.Reader) contract.Code

func HostedPairMain(args []string, stdin io.Reader, stdout io.Writer, pair HostedPairHandler) int {
	inv, refusal := parseArgs(args)
	if inv.help {
		return printHelp(stdout, inv.command)
	}
	if refusal == nil && len(inv.values["root"]) == 0 && len(inv.values["model"]) == 0 {
		refusal = contract.Refuse(contract.CodeUsageInvalid).WithCommand("agent-bus hosted pair --help")
	}
	if refusal == nil {
		code := contract.CodeUnsupported
		if pair != nil {
			root := inv.values["root"]
			code = pair(strings.Join(root, ""), inv.values["model"], stdin)
		}
		return render(stdout, inv.operation, Reply{Code: code}, nil, inv.json)
	}
	return render(stdout, inv.operation, Reply{}, refusal, inv.json)
}

type bearerKind uint8

const (
	noBearer bearerKind = iota
	operatorBearer
	sessionBearer
	sessionOrOperatorBearer
	baseBearer
	registrationBearer
	joinBearer
	baseOrSessionBearer
	acknowledgeBearer
	producerBearer // A host hook's credential, read from its own file and never stored.
)

type command struct {
	operation, method, route, class string
	bearer                          bearerKind
	okStatus                        int
	keyed                           bool
	options                         []option
	oneOf                           []string
}

type option struct {
	name, member, kind string
	required, repeat   bool
}

// Option specs follow help order. Brackets mark optional options, ... marks
// repetition, and : separates the name from its value placeholder.
func define(operation, method string, bearer bearerKind, status int, keyed bool, specs, oneOf string) command {
	c := command{operation: operation, method: method, class: classOf(operation), bearer: bearer, okStatus: status, keyed: keyed}
	if method != "" {
		c.route = "/v1/" + strings.NewReplacer(".", "/", "_", "-").Replace(operation)
		specs += " [root:P]"
	}
	if keyed {
		specs += " [retry-key-file:F|-] [attempt:A] [discard]"
	}
	c.oneOf = strings.Fields(oneOf)
	for _, spec := range strings.Fields(specs + " [json] [help]") {
		spec, repeat := strings.CutSuffix(spec, "...")
		name, kind, _ := strings.Cut(strings.Trim(spec, "[]"), ":")
		o := option{name, strings.ReplaceAll(name, "-", "_"), kind, !strings.HasPrefix(spec, "["), repeat}
		switch name {
		case "root", "json", "help", "channel-nonce", "retry-key-file", "attempt",
			"discard", "secret-out", "registration-secret-file", "confirm", "credential-file":
			o.member = ""
		case "type":
			if repeat { // signal issue names every type the credential may report.
				o.member = "types"
			}
		case "conversation":
			o.member = ""
			if operation == "session.join" || operation == "seat.configure" {
				o.member = "conversation_ref"
			}
		case "launch": // The optional launch pins (C-4).
			o.member = "launch_id"
		case "epoch":
			o.member = "hold_epoch"
		case "capability":
			if operation == "identity.register" {
				o.member = "capabilities_declared"
			}
		case "digest":
			if operation == "governance.publish" {
				o.member = "approved_digest"
			}
		case "create":
			o.member = ""
		case "approve-intent", "approve-workspace":
			o.member = "intent"
		case "role":
			if operation == "project.configure" {
				o.kind += " (required with --approve-intent)"
			}
		case "provider": // #186 F9: help names the frozen contract's provider values
			if operation != "attach" { // attach has one provider form, --provider codex (D134).
				o.kind = strings.Join(resultDefs["provider"].Enum, "|")
			}
		case "delivery":
			if repeat {
				o.member = "deliveries"
			}
		case "relates-to":
			o.member = "relates_to.request"
		case "commitment", "request":
			if operation == "wait.declare" {
				o.member = "subject." + name
			}
		case "ref":
			if operation == "wait.declare" {
				o.member = "awaited.ref"
			}
		case "on":
			o.member = "awaited.kind"
		case "body-file":
			o.member = "body"
		case "export-file":
			o.member = "export"
		case "wait":
			o.member = "wait_seconds"
			if operation == "wait.renew" || operation == "wait.clear" {
				o.member = "id"
			}
		case "effect-key", "reference", "evidence":
			o.member = "evidence." + o.member
			if name == "evidence" {
				o.member = "evidence.kind"
			}
		case "note-file":
			o.member = "evidence.note"
		}
		c.options = append(c.options, o)
	}
	return c
}

// Surface classes: admin commands install, configure and maintain the suite,
// operator commands run agents and decide, and everyday commands are what a
// session runs. Every registered command is listed under exactly one.
const everyday, operator, admin = "everyday", "operator", "admin"

var classes = map[string]string{
	admin: "hosted.pair controller.compact controller.configure controller.migrate controller.restore controller.run controller.settings.check controller.settings.init controller.snapshot controller.start controller.stop " +
		"install.configure install.plan install.apply install.register install.remove install.repair install.status install.verify install.rollback " +
		"identity.issue identity.revoke identity.list signal.issue signal.revoke signal.emit signal.status project.limits",
	operator: "claude controller.status launch.print governance.plan governance.publish governance.convert project.configure program.configure " +
		"seat.add seat.configure seat.pause seat.report seat.status seat.questions seat.list seat.attach seat.start session.stop commitment.pause commitment.resume",
	everyday: "attach status.line enroll.advance join.choices identity.register identity.renew governance.acknowledge governance.inspect governance.status " +
		"session.join session.refresh session.leave session.status session.remove session.offer session.cancel " +
		"message.send message.reply message.read message.ack message.plan message.delivery message.reconcile " +
		"work.assign work.begin work.defer work.finish work.cancel work.read capacity.request capacity.read " +
		"commitment.create commitment.read commitment.keep commitment.withdraw project.roster wake.configure wake.status program.read program.status " +
		"wait.declare wait.renew wait.clear wait.list event.report",
}

func classOf(operation string) string {
	for class, operations := range classes {
		if slices.Contains(strings.Fields(operations), operation) {
			return class
		}
	}
	return ""
}

// SurfaceCommand is one registered command as the everyday-surface test sees
// it. Session says a session can call it: it is neither local, operator-only
// nor a host hook's producer command.
type SurfaceCommand struct {
	Path, Operation, Class string
	Session                bool
}

func SurfaceCommands() (list []SurfaceCommand) {
	for _, c := range commands {
		list = append(list, SurfaceCommand{c.path(), c.operation, c.class,
			c.bearer != noBearer && c.bearer != operatorBearer && c.bearer != producerBearer})
	}
	return list
}

// Hosted attach is dispatched outside the registry, so its two agent-facing
// texts are named here for the everyday-surface test to read.
const HostedAttachUsage = "agent-bus hosted attach CONVERSATION LAUNCH_ID < HANDLE_FILE"

func HostedAttachInstruction(conversation, launch, handle string) string {
	return "Run agent-bus hosted attach " + conversation + " " + launch + " with this handle on stdin:\n" + handle
}

const get, post = http.MethodGet, http.MethodPost
const installRootOption = " [install-root:P]"
const installSourceOptions = "source:SOURCE [sha256:DIGEST] [root:P]" + installRootOption
const installApprovalOptions = " [approve:DIGEST] [yes]"
const evidence = " [evidence:K] [effect-key:E] [reference:R] [note-file:F]"

var commands = slices.Concat([]command{
	define("hosted.pair", "", noBearer, 0, false, "[root:P] [model:PROVIDER=MODEL]...", ""),
	define("controller.compact", "", noBearer, 0, false, "root:P", ""),
	define("controller.configure", "", noBearer, 0, false, "root:P [hat:H] [origin:URL] [listen:HOST:PORT] [hosted-backend:on|off] [hosted-program:P] [hosted-home:P]", ""),
	define("controller.migrate", "", noBearer, 0, false, "root:P [plan] [journal]", ""),
	define("controller.restore", "", noBearer, 0, false, "root:P snapshot:NAME [confirm:DIGEST]", ""),
	define("controller.run", "", noBearer, 0, false, "root:P", ""),
	define("controller.settings.check", "", noBearer, 0, false, "root:P", ""),
	define("controller.settings.init", "", noBearer, 0, false, "root:P", ""),
	define("controller.snapshot", post, operatorBearer, 200, false, "", ""),
	define("controller.start", "", noBearer, 0, false, "root:P"+installRootOption+" [wait-seconds:N] [restart]", ""),
	define("controller.status", get, operatorBearer, 200, false, "[family:F] [after:ID] [limit:N]", ""),
	define("controller.stop", "", noBearer, 0, false, "root:P"+installRootOption+" [wait-seconds:N]", ""),
	define(
		"install.configure",
		"",
		noBearer,
		0,
		false,
		"origin:URL hat:H machine:M trust-root-file:F [operator-bearer-file:F] [connect:HOST:PORT|none] [wake-config:F] [provider-program:F] [terminal-program:P] [launch-account:A] [account-switch-program:P] [agents:LIST] [alias] [registration-secret-file:F] [model:M]",
		"",
	),
	define("install.plan", "", noBearer, 0, false, installSourceOptions, ""),
	define("install.apply", "", noBearer, 0, false, installSourceOptions+installApprovalOptions, ""),
	define("install.register", "", noBearer, 0, false, "root:P"+installRootOption, ""),
	define("install.remove", "", noBearer, 0, false, "root:P"+installRootOption+installApprovalOptions, ""),
	define("install.repair", "", noBearer, 0, false, installRootOption, ""),
	define("install.status", "", noBearer, 0, false, installRootOption, ""),
	define("install.verify", "", noBearer, 0, false, installRootOption, ""),
	define("install.rollback", "", noBearer, 0, false, installRootOption+installApprovalOptions, ""),
	// --provider codex is the Codex form: it takes no conversation, nonce or launch id (D134).
	define("attach", "", noBearer, 0, false, "[conversation:C] [channel-nonce:NONCE] [launch-id:L] [provider:codex]", "conversation provider"),
	// Pre-dispatched: everything after `claude` is the provider's, so no option is declared.
	define("claude", "", noBearer, 0, false, "", ""),
	define("launch.print", "", noBearer, 0, false, "wake-config:F [resume] [workspace:P]", ""),
	define("identity.issue", post, operatorBearer, 201, true, "max-registrations:N expires-in-seconds:S secret-out:F", ""),
	define(
		"identity.register",
		post,
		registrationBearer,
		201,
		true,
		"registration-secret-file:F provider:P model:M [capability:C]...",
		"",
	),
	define("identity.revoke", post, operatorBearer, 200, true, "[agent:A] [registration-key:K]", "agent registration-key"),
	define("signal.issue", post, operatorBearer, 201, true, "name:NAME type:T... secret-out:F", ""),
	define("signal.revoke", post, operatorBearer, 200, true, "producer:ID", ""),
	define("signal.emit", post, producerBearer, 200, false, "type:T level:notice|urgent|clear [deadline-seconds:N] credential-file:F", ""),
	define("signal.status", get, operatorBearer, 200, false, "", ""),
	define("project.limits", get, operatorBearer, 200, false, "", ""),
	define("governance.convert", "", noBearer, 0, false, "export-file:F out:G [root:P]", ""),
	define("governance.plan", post, operatorBearer, 200, false, "export-file:F", ""),
	define("governance.publish", post, operatorBearer, 200, true, "export-file:F digest:D expected-revision:N", ""),
	define(
		"project.configure",
		post,
		operatorBearer,
		200,
		true,
		"project:P [create] [approve-intent:J] [approve-workspace:J] [role:R]",
		"create approve-intent approve-workspace",
	),
	define(
		"session.join",
		post,
		joinBearer,
		200,
		true,
		"conversation:C [project:P] [role:R] [from-intent:J] [choice:accept_offer|decline_offer] [launch-id:L] [workspace-ref:REF]",
		"",
	),
	define("enroll.advance", "", noBearer, 0, false, "conversation:C [project:P] [role:R] [digest:D] [wait:S]", ""),
	// Read-only, called by attach for the join form; it takes no option (D134).
	define("join.choices", get, joinBearer, 200, false, "", ""),
	define(
		"governance.acknowledge",
		post,
		acknowledgeBearer,
		200,
		true,
		"conversation:C [intent:J] digest:D [scope:SCOPE] [channel-nonce:NONCE]",
		"",
	),
	define("session.refresh", post, sessionBearer, 200, true, "conversation:C [presence:idle|working]", ""),
	define("session.leave", post, sessionBearer, 200, true, "conversation:C", ""),
	define(
		"session.status",
		get,
		sessionOrOperatorBearer,
		200,
		false,
		"project:P [conversation:C] [session:ID] [include-departed]",
		"",
	),
	define(
		"session.remove",
		post,
		sessionOrOperatorBearer,
		200,
		true,
		"[conversation:C] session:ID [dry-run] [confirm]",
		"dry-run confirm",
	),
	define("message.send", post, sessionBearer, 201, true, "conversation:C kind:K [to:A]... [program:P] [relates-to:M] [subject:T] body-file:F|-", ""),
	define("message.reply", post, sessionBearer, 201, true, "conversation:C reply-to:M body-file:F|-", ""),
	define("message.read", get, sessionBearer, 200, false, "conversation:C [kind:K] [limit:N] [after:SEQ] [wait:S]", ""),
	define("message.ack", post, sessionBearer, 200, true, "conversation:C [delivery:D]... [cursor:N]", ""),
	define("message.plan", get, sessionBearer, 200, false, "conversation:C intent:I", ""),
	define("message.delivery", get, sessionOrOperatorBearer, 200, false, "[conversation:C] message:M", ""),
	define(
		"message.reconcile",
		post,
		sessionBearer,
		200,
		true,
		"conversation:C delivery:D facet:consumption|handover outcome:O evidence:K [effect-key:E] [reference:R] [note-file:F]",
		"",
	),
	define(
		"work.assign",
		post,
		sessionBearer,
		201,
		true,
		"conversation:C assignee:ID subject:T body-file:F|- [work-ref:R] [allow-not-wake-ready]",
		"",
	),
	define("work.begin", post, sessionBearer, 200, true, "conversation:C delivery:D"+evidence, ""),
	define("work.defer", post, sessionBearer, 200, true, "conversation:C delivery:D no-external-effect", ""),
	define("work.finish", post, sessionBearer, 201, true, "conversation:C request:M outcome:completed|failed|cancelled body-file:F|-"+evidence, ""),
	define("work.cancel", post, sessionBearer, 200, true, "conversation:C request:M [force] [reason:R]", ""),
	define("work.read", get, sessionBearer, 200, false, "conversation:C view:requested|assigned", ""),
	define("capacity.request", post, sessionBearer, 200, true, "conversation:C role:R proposed-capacity:N reason:T", ""),
	define("capacity.read", get, sessionBearer, 200, false, "conversation:C", ""),
	define("commitment.create", post, sessionOrOperatorBearer, 201, true,
		"[conversation:C] [project:P] [owner-role:R] [owner-seat:SEAT] [tracks:REF]... statement:T", "conversation project"),
	define("commitment.read", get, sessionOrOperatorBearer, 200, false, "[conversation:C] [project:P] [commitment:ID]", "conversation project"),
	define("commitment.keep", post, sessionBearer, 200, true, "conversation:C commitment:ID evidence-ref:REF", ""),
	define("commitment.withdraw", post, sessionOrOperatorBearer, 200, true, "[conversation:C] commitment:ID reason:T", ""),
	define("commitment.pause", post, operatorBearer, 200, true, "commitment:ID reason:T", ""),
	define("commitment.resume", post, operatorBearer, 200, true, "commitment:ID", ""),
	define("wait.declare", post, sessionOrOperatorBearer, 201, true, "[conversation:C] [project:P] [commitment:ID] [request:M] on:operator|commitment|obligation|external ref:R reason:T deadline:RFC3339|+DURATION", "commitment request"),
	define("wait.renew", post, sessionOrOperatorBearer, 200, true, "[conversation:C] [project:P] wait:ID deadline:RFC3339|+DURATION", "conversation project"),
	define("wait.clear", post, sessionOrOperatorBearer, 200, true, "[conversation:C] [project:P] wait:ID [reason:T] [decision-ref:D]", "conversation project"),
	define("wait.list", get, sessionOrOperatorBearer, 200, false, "[conversation:C] [project:P] [state:open|all] [kind:operator|commitment|obligation|external]", ""),
	define("event.report", post, sessionBearer, 200, true, "conversation:C ref:R", ""),
	define(
		"project.roster",
		get,
		sessionOrOperatorBearer,
		200,
		false,
		"[conversation:C] [project:P] role:R [machine:M] [provider:P] [capability:C]",
		"conversation project",
	),
	define("wake.configure", post, sessionBearer, 200, true, "conversation:C [conduct:CONDUCT] [wake:MODE] [wake-group-progress:BOOL]", ""),
	define("wake.status", get, sessionOrOperatorBearer, 200, false, "[conversation:C] [project:P] [session:ID] [include-departed]", ""),
	define("status.line", "", noBearer, 0, false, "", ""),
}, append(slice2Commands, seatCommands...))

var commandDescriptions = map[string]string{
	"claude":           "Start Claude Code with the bus channel. Every other use of `claude` passes through unchanged.",
	"launch.print":     "Print the attended provider command for a new or resumed conversation.",
	"enroll.advance":   "Advance one conversation to its next enrollment boundary.",
	"message.read":     "Read your pending inbox. To page within one sweep, pass --after the last item's sequence while more is true. The top-level cursor is your stored acknowledgement cursor (0 until message ack --cursor raises it), not a paging token for --after. Only program read returns a cursor to save and resume from.",
	"controller.start": "Start the bus controller as a supervised service for --root (the bus service; to start an agent, use agent-bus start).",
	"controller.stop":  "Stop the bus controller service for --root and wait until its store is free.",

	// External signals: a hook on the bus host reports, and the admin sets it up.
	"signal.issue":   "Issue a producer credential for a host hook. The secret is written to --secret-out and nowhere else; the bus keeps only its hash.",
	"signal.revoke":  "End a producer credential by its id, as signal status lists it.",
	"signal.emit":    "Report a signal level from the bus host with the secret in --credential-file. It needs the account's client configuration and no stored credential. --deadline-seconds is required with urgent and refused otherwise. If the bus can't be reached it retries every 2 seconds for up to 60 seconds.",
	"signal.status":  "Show each producer credential and whether it is valid, each signal type that is on, and each signal with every project's stage and who has not acknowledged.",
	"project.limits": "Show each project's seat maximum and role limits, with where each value comes from (admin settings or built-in). Read only.",

	// The admin settings commands.
	"controller.settings.check": "Validate the bus settings file of --root and print each project's effective values with their sources. Checks that need the store are reported as unchecked while the controller runs.",
	"controller.settings.init":  "Create the bus settings file of --root with the built-in defaults. It never replaces a file.",
}

func (c command) path() string {
	if c.operation == "seat.start" {
		return "start"
	}
	if c.operation == "status.line" {
		return "statusline"
	}
	return strings.ReplaceAll(c.operation, ".", " ")
}

func usage(c command) *contract.Refusal {
	help := "agent-bus --help"
	if c.operation != "" {
		help = "agent-bus " + c.path() + " --help"
	}
	return contract.Refuse(contract.CodeUsageInvalid).WithCommand(help)
}

func commandFor(operation string) (command, bool) {
	for _, c := range commands {
		if c.operation == operation {
			return c, true
		}
	}
	switch operation {
	case "health.live", "health.ready":
		return define(operation, get, noBearer, 200, false, "", ""), true
	case "observation.report":
		return define(operation, post, sessionBearer, 200, false, "", ""), true
	case "wake.handover_claim", "wake.handover_confirm":
		return define(operation, post, sessionBearer, 200, true, "", ""), true
	case "wake.self": // The status line's private, non-renewing self read.
		return define(operation, get, sessionBearer, 200, false, "", ""), true
	default:
		return command{}, false
	}
}

// The 4a result shapes follow the same required-member checks as slice 1.
func init() {
	preferences := open(contract.RequiredMember("conduct", str), contract.RequiredMember("wake", str), contract.RequiredMember("wake_group_progress", boolean))
	wakesFor := open(contract.RequiredMember("wake", str), contract.RequiredMember("direct", nil), contract.RequiredMember("group", array(str)),
		contract.RequiredMember("source", str), contract.RequiredMember("summary", str))
	wakesFor.Check = func(obj *contract.Object) *contract.Refusal {
		direct, _ := obj.Get("direct")
		switch value := direct.(type) {
		case string:
			if value == "every kind" {
				return nil
			}
		case []any:
			if len(value) == 0 {
				return nil
			}
		}
		return contract.Refuse(contract.CodeResponseInvalid)
	}
	configure := open(contract.RequiredMember("session", str), contract.RequiredMember("preferences", preferences), contract.RequiredMember("wakes_for", wakesFor))
	statusItem := open(append(slices.Clone(configure.Members),
		contract.RequiredMember("role", str), contract.RequiredMember("state", str), contract.RequiredMember("presence", str),
		contract.RequiredMember("readiness", nullable(resultDefs.shape(resultDefs["readiness_view"]))),
		contract.RequiredMember("last_notified_at", nullable(str)))...)
	resultShapes["wake.configure"] = []*contract.Shape{configure}
	resultShapes["wake.status"] = []*contract.Shape{open(contract.RequiredMember("sessions", array(statusItem)))}
	resultShapes["wake.self"] = []*contract.Shape{open(contract.RequiredMember("presence", str),
		contract.RequiredMember("readiness", nullable(resultDefs.shape(resultDefs["readiness_view"]))))}
}
