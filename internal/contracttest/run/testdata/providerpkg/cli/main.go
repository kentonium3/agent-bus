// Command agent-bus is the synthetic CLI for fake provider runner tests.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/contracttest/run/testdata/formatstore"
)

const (
	nonce     = "SENTINELnonce0123456789AAAAAAAAAAAAAAAAAAAA"
	intent    = "j-fixture0000000000000000000"
	digest    = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	attemptID = "fixture000001"
)

type behavior struct {
	Instructions           string
	Menu                   string
	Initialize             string
	Deliveries             []string
	Candidate              string
	AttemptNonce           string `json:"attempt_nonce"`
	Log                    string
	ExitAfterNotifications bool `json:"exit_after_notifications"`
}

func main() {
	os.Exit(run(os.Args[1:]))
}

func run(args []string) int {
	if len(args) == 0 {
		return 2
	}
	conversation := option(args, "--conversation")
	switch args[0] {
	case "controller":
		if len(args) < 2 || args[1] != "configure" {
			return 2
		}
		check(formatstore.Write(option(args, "--root")))
	case "install":
		if len(args) < 2 || args[1] != "configure" {
			return 2
		}
		configure(option(args, "--wake-config"), conversation, option(args, "--command"))
	case "attach":
		attach(conversation, readBehavior())
	case "governance":
		if len(args) < 2 || args[1] != "acknowledge" {
			return 2
		}
		return acknowledge(conversation, option(args, "--channel-nonce"), option(args, "--attempt"), readBehavior())
	case "version":
		if len(args) != 2 {
			return 2
		}
		return probe(args[1], "--version")
	case "login":
		var client struct {
			Provider string `json:"provider_program"`
		}
		readJSON(filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "agent-bus", "client.json"), &client)
		return probe(client.Provider, "login")
	case "check":
		if option(args, "--intent") != intent || option(args, "--digest") != digest ||
			option(args, "--channel-nonce") != nonce {
			reply("wrong bindings")
			return 1
		}
		if expected := option(args, "--expect-conversation"); expected != "" && conversation != expected {
			reply("wrong conversation")
			return 1
		}
		reply("ok")
	case "conversation":
		reply(conversation)
	default:
		return 2
	}
	return 0
}

func readBehavior() behavior {
	var b behavior
	raw, err := os.ReadFile(filepath.Join(os.Getenv("HOME"), "behavior"))
	if !os.IsNotExist(err) {
		check(err)
		check(json.Unmarshal(raw, &b))
	}
	return b
}

func option(args []string, option string) string {
	if i := slices.Index(args, option); i >= 0 && i+1 < len(args) {
		return args[i+1]
	}
	return ""
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "synthetic CLI failed")
		os.Exit(99)
	}
}

func reply(value any) { check(json.NewEncoder(os.Stdout).Encode(value)) }

func readJSON(path string, value any) {
	raw, err := os.ReadFile(path)
	check(err)
	check(json.Unmarshal(raw, value))
}

func write(path string, data []byte, mode os.FileMode) {
	check(os.MkdirAll(filepath.Dir(path), 0700))
	check(os.WriteFile(path, data, mode))
	check(os.Chmod(path, mode))
}

func writeJSON(path string, value any) {
	raw, err := json.Marshal(value)
	check(err)
	write(path, raw, 0600)
}

func probe(program, arg string) int {
	name := "provider"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	if !filepath.IsAbs(program) || filepath.Base(program) != name {
		reply("provider path invalid")
		return 1
	}
	output, err := exec.Command(program, arg).Output()
	reply(strings.TrimSuffix(string(output), "\n"))
	if exit, ok := err.(*exec.ExitError); ok {
		return exit.ExitCode()
	}
	check(err)
	return 0
}

func configure(path, conversation, command string) {
	if command == "" {
		var err error
		command, err = os.Executable()
		check(err)
	}
	writeJSON(path, map[string]any{
		"mcpServers": map[string]any{
			"agent-bus": map[string]any{
				"command": command, "args": []string{"attach", "--conversation", conversation}, "env": map[string]any{},
			},
		},
	})
	reply("ok")
}

func attach(conversation string, b behavior) {
	pid, parent := os.Getpid(), os.Getppid()
	log := func(event string) {
		if b.Log == "" {
			return
		}
		file, err := os.OpenFile(b.Log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		check(err)
		_, err = fmt.Fprintf(file, "%s %d %d %s\n", event, parent, pid, conversation)
		check(err)
		check(file.Close())
	}
	log("start")
	defer log("exit")
	reader := json.NewDecoder(os.Stdin)
	var initialize struct {
		ID      int
		Method  string
		JSONRPC string
		Params  struct {
			ProtocolVersion string
		}
	}
	if reader.Decode(&initialize) != nil || initialize.JSONRPC != "2.0" ||
		initialize.ID != 1 || initialize.Method != "initialize" || initialize.Params.ProtocolVersion != "2025-06-18" {
		return
	}
	result := map[string]any{
		"protocolVersion": "2025-06-18",
		"capabilities":    map[string]any{"experimental": map[string]any{"claude/channel": map[string]any{}}},
		"serverInfo":      map[string]string{"name": "agent-bus", "version": "1.0.0"},
	}
	if b.Initialize == "empty" {
		result = map[string]any{}
	}
	reply(map[string]any{"jsonrpc": "2.0", "id": initialize.ID, "result": result})
	var initialized struct{ Method string }
	if reader.Decode(&initialized) != nil || initialized.Method != "notifications/initialized" {
		return
	}
	if b.Instructions == "silent" {
		return
	}
	var menuIntent any = intent
	switch b.Menu {
	case "null":
		menuIntent = nil
	case "unrelated":
		menuIntent = "j-unrelated00000000000000000"
	}
	notify("Choose a role:\nagent-bus session join --conversation "+conversation+
		" --project fixture --role worker --from-intent "+intent, map[string]any{"intent": menuIntent})
	if b.Instructions != "none" {
		intent, digest, nonce := intent, digest, nonce
		switch b.Instructions {
		case "bad-intent":
			intent = "wrong-intent"
		case "bad-digest":
			digest = "invalid-digest"
		case "example-intent":
			intent = "j-example0000000000000000000"
		case "example-nonce":
			nonce = "example" + nonce[7:]
		case "short-nonce":
			nonce = nonce[:22]
		case "padded-nonce":
			nonce += "="
		case "noncanonical-nonce":
			nonce = nonce[:len(nonce)-1] + "B"
		}
		meta := map[string]any{"intent": intent, "digest": digest, "channel_nonce": nonce}
		content := "Acknowledge the instructions:\nagent-bus governance acknowledge --conversation " +
			conversation + " --intent " + intent + " --digest " + digest + " --channel-nonce " + nonce
		switch b.Instructions {
		case "malformed":
			content += " extra"
		case "missing-digest":
			delete(meta, "digest")
		}
		notify(content, meta)
	}
	if len(b.Deliveries) > 0 {
		notify("A delivery arrived.", map[string]any{"deliveries": strings.Join(b.Deliveries, ",")})
	}
	if !b.ExitAfterNotifications {
		_, _ = io.Copy(io.Discard, os.Stdin)
	}
}

func notify(content string, meta map[string]any) {
	reply(map[string]any{
		"jsonrpc": "2.0", "method": "notifications/claude/channel",
		"params": map[string]any{"content": content, "meta": meta},
	})
}

func acknowledge(conversation, receivedNonce, attempt string, b behavior) int {
	state := filepath.Join(os.Getenv("XDG_STATE_HOME"), "agent-bus")
	attemptPath := filepath.Join(state, "attempts", attemptID+".json")
	if attempt == "" {
		const timestamp = "2000-01-01T00:00:00.000Z"
		var retainedNonce any = receivedNonce
		switch b.AttemptNonce {
		case "dropped":
			retainedNonce = nil
		case "changed":
			retainedNonce = "wrong-synthetic-nonce"
		}
		writeJSON(attemptPath, map[string]any{
			"schema_version": 1, "attempt": attemptID, "operation": "governance.acknowledge", "state": "unknown",
			"retry_key": "sample-retry-key-001",
			"scope": map[string]any{
				"origin": "https://bus.example.test", "conversation_ref": conversation, "project": nil, "session": nil,
			},
			"intent": map[string]any{
				"method": "POST", "path": "/v1/governance/acknowledge", "body": map[string]any{},
			},
			"intent_sha256": strings.Repeat("0", 64),
			"local": map[string]any{
				"channel_nonce": retainedNonce, "secret_out": nil, "registration_secret_file": nil,
				"registration_secret_sha256": nil,
			},
			"created_at": timestamp, "updated_at": timestamp,
		})
		if b.Candidate == "early" {
			writeCandidate(state, conversation, receivedNonce, 0600)
		}
		reply("unknown")
		return 3
	}
	if attempt != attemptID {
		reply("wrong attempt")
		return 1
	}
	var record struct {
		Scope struct {
			Conversation string `json:"conversation_ref"`
		}
		Local struct {
			Nonce string `json:"channel_nonce"`
		}
	}
	readJSON(attemptPath, &record)
	mode := os.FileMode(0600)
	switch b.Candidate {
	case "loose":
		mode = 0644
	case "wrong":
		record.Local.Nonce = "wrong-synthetic-nonce"
	}
	if b.Candidate != "early" && b.Candidate != "missing" {
		writeCandidate(state, record.Scope.Conversation, record.Local.Nonce, mode)
	}
	reply("ok")
	return 0
}

func writeCandidate(state, conversation, nonce string, mode os.FileMode) {
	write(filepath.Join(state, "channel", conversation+".nonce"), []byte(nonce+"\n"), mode)
}
