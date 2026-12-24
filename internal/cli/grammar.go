package cli

import (
	"encoding/json"
	"io"
	"math/big"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type invocation struct {
	command
	values     map[string][]string
	help, json bool
}

func parseArgs(args []string) (invocation, *contract.Refusal) {
	inv := invocation{json: wantsJSON(args), values: make(map[string][]string)}
	// "--help admin" selects the admin list: an empty command of that class.
	if slices.Equal(args, []string{"--help", admin}) {
		inv.class, args = admin, args[:1]
	}
	if slices.Equal(args, []string{"--help"}) {
		inv.help = true
		return inv, nil
	}
	for _, c := range commands {
		path := strings.Fields(c.path())
		if len(args) >= len(path) && slices.Equal(path, args[:len(path)]) {
			inv.command, args = c, args[len(path):]
			break
		}
	}
	if inv.operation == "" {
		return inv, usage(inv.command)
	}
	for _, token := range args {
		if token == "--" {
			break
		}
		if token == "--help" {
			inv.help = true
			return inv, nil
		}
	}
	stdin := false
	for len(args) > 0 {
		token := args[0]
		args = args[1:]
		if token == "--" && len(args) == 0 {
			break
		}
		name, value, hasValue := strings.Cut(strings.TrimPrefix(token, "--"), "=")
		index := slices.IndexFunc(inv.options, func(o option) bool { return o.name == name })
		if !strings.HasPrefix(token, "--") || index < 0 {
			return inv, usage(inv.command)
		}
		o := inv.options[index]
		if !o.repeat && inv.values[name] != nil {
			return inv, usage(inv.command)
		}
		if o.kind == "" {
			if hasValue {
				return inv, usage(inv.command)
			}
			value = "true"
		} else if !hasValue {
			if len(args) == 0 || strings.HasPrefix(args[0], "--") {
				return inv, usage(inv.command)
			}
			value, args = args[0], args[1:]
		}
		if o.integer() {
			if _, ok := new(big.Int).SetString(value, 10); !ok {
				return inv, usage(inv.command)
			}
		}
		if o.boolean() && value != "true" && value != "false" {
			return inv, usage(inv.command)
		}
		if (name == "choice" || name == "facet" || name == "level") && !slices.Contains(strings.Split(o.kind, "|"), value) {
			return inv, usage(inv.command)
		}
		if o.kind == "F|-" && value == "-" {
			if stdin {
				return inv, usage(inv.command)
			}
			stdin = true
		}
		inv.values[name] = append(inv.values[name], value)
	}
	if inv.values["attempt"] != nil {
		for name := range inv.values {
			if name != "attempt" && name != "json" && name != "discard" {
				return inv, usage(inv.command)
			}
		}
		return inv, nil
	}
	if inv.values["discard"] != nil || inv.operation == "controller.configure" && !inv.configureForm() {
		return inv, usage(inv.command)
	}
	hasConversation, hasProject := inv.values["conversation"] != nil, inv.values["project"] != nil
	if inv.operation == "wait.declare" && hasConversation == hasProject ||
		inv.operation == "wait.list" && hasConversation && hasProject ||
		// A deadline goes with urgent and with no other level.
		inv.operation == "signal.emit" && (inv.values["deadline-seconds"] != nil) != slices.Equal(inv.values["level"], []string{"urgent"}) {
		return inv, usage(inv.command)
	}
	for _, o := range inv.options {
		if o.required && inv.values[o.name] == nil {
			return inv, usage(inv.command)
		}
	}
	choices := 0
	for _, name := range inv.oneOf {
		if inv.values[name] != nil {
			choices++
		}
	}
	// A start with no mode decides it; both pins come together or not at all.
	if (inv.values["launch"] == nil) != (inv.values["epoch"] == nil) {
		return inv, usage(inv.command)
	}
	if len(inv.oneOf) > 0 && choices != 1 && !(inv.operation == "seat.start" && choices == 0) {
		if inv.operation == "session.remove" && choices == 0 {
			return inv, contract.Refuse(contract.CodeConfirmationRequired)
		}
		return inv, usage(inv.command)
	}
	return inv, nil
}

func (inv invocation) configureForm() bool {
	v := inv.values
	bootstrap := v["hat"] != nil || v["origin"] != nil || v["listen"] != nil
	program, home := v["hosted-program"] != nil, v["hosted-home"] != nil
	if v["hosted-backend"] == nil {
		return !program && !home && v["hat"] != nil && v["origin"] != nil && v["listen"] != nil
	}
	switch v["hosted-backend"][0] {
	case "on":
		return !bootstrap && program == home && (!program || v["hosted-program"][0] != "" && v["hosted-home"][0] != "")
	case "off":
		return !bootstrap && !program && !home
	}
	return false
}

func wantsJSON(args []string) bool {
	for _, token := range args {
		if token == "--" {
			break
		}
		if token == "--json" || strings.HasPrefix(token, "--json=") {
			return true
		}
	}
	return false
}

func (o option) boolean() bool { return o.kind == "BOOL" }

func (o option) integer() bool { return o.kind == "N" || o.kind == "S" || o.kind == "SEQ" }

func (inv invocation) request(stdin io.Reader) (Request, error) {
	req := Request{Operation: inv.operation, Query: map[string]string{}}
	if inv.values["attempt"] != nil {
		return req, nil
	}
	body, evidence := map[string]any{"schema_version": 1}, map[string]any{}
	switch inv.operation {
	case "message.ack":
		body["deliveries"] = []string{}
	case "identity.register":
		body["capabilities_declared"] = []string{}
	case "session.remove":
		body["dry_run"] = inv.values["dry-run"] != nil
	case "project.configure":
		body["action"] = "approve_intent"
		if inv.values["create"] != nil {
			body["action"] = "create"
		} else if inv.values["approve-workspace"] != nil {
			body["action"] = "approve_workspace"
		}
	case "seat.pause":
		body["release"] = inv.values["release"] != nil
	case "seat.configure":
		// Only a terminal seat autostarts. Refused here, before any request.
		if backend := inv.values["backend"]; inv.values["autostart"] != nil && (len(backend) == 0 || backend[0] != "terminal") {
			return Request{}, usage(inv.command)
		}
	case "seat.start":
		if inv.values["seat"] != nil && (inv.values["project"] != nil || inv.values["role"] != nil) {
			return Request{}, usage(inv.command)
		}
	case "session.join":
		// A saved session's join omits the workspace unless the caller names one.
		if inv.values["workspace-ref"] == nil && !savedSession(inv.values["conversation"]) {
			ref, err := workspaceReference()
			if err != nil {
				return Request{}, err
			}
			body["workspace_ref"] = ref
		}
	}
	for _, o := range inv.options {
		values := inv.values[o.name]
		if len(values) == 0 {
			continue
		}
		value := values[0]
		switch o.name {
		case "conversation":
			if inv.operation != "seat.configure" { // There it is the seat's recorded conversation, not a credential scope.
				req.Conversation = value
			}
		case "root":
			req.Root = value
		}
		if o.member == "" {
			continue
		}
		if inv.method == get {
			req.Query[o.member] = value
			continue
		}
		switch {
		case o.kind == "":
			body[o.member] = true
		case o.boolean():
			body[o.member] = value == "true"
		case o.repeat:
			body[o.member] = values
		case o.integer():
			n, _ := new(big.Int).SetString(value, 10)
			body[o.member] = json.Number(n.String())
		case o.kind == "F" || o.kind == "F|-":
			var data []byte
			var err error
			if o.kind == "F|-" && value == "-" {
				data, err = io.ReadAll(stdin)
			} else {
				data, err = platform.ReadFile(value)
			}
			if err != nil {
				return Request{}, usage(inv.command)
			}
			switch o.member {
			case "export":
				if !json.Valid(data) {
					return Request{}, usage(inv.command)
				}
				if inv.operation == "program.configure" {
					req.Body = data
				} else {
					body[o.member] = json.RawMessage(data)
				}
			case "evidence.note":
				evidence["note"] = string(data)
			default:
				body[o.member] = string(data)
			}
		default:
			if key, ok := strings.CutPrefix(o.member, "evidence."); ok {
				evidence[key] = value
			} else if parent, key, nested := strings.Cut(o.member, "."); nested {
				if parent == "relates_to" && strings.HasPrefix(value, "cm-") { // A commitment id relates to the commitment (F-08).
					key = "commitment"
				}
				members, ok := body[parent].(map[string]string)
				if !ok {
					members = map[string]string{}
					body[parent] = members
				}
				members[key] = value
			} else {
				body[o.member] = value
			}
		}
	}
	if len(evidence) > 0 {
		body["evidence"] = evidence
	}
	if inv.method == post && req.Body == nil {
		var err error
		req.Body, err = json.Marshal(body)
		if err != nil {
			return Request{}, err
		}
	}
	return req, nil
}
