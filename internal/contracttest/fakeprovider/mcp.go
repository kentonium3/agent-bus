package fakeprovider

import (
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/clockwire"
)

type rpcMessage struct {
	JSONRPC string
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Result  json.RawMessage `json:"result"`
	Error   json.RawMessage `json:"error"`
	Params  json.RawMessage `json:"params"`
}

const protocolVersion = "2025-06-18"

func acceptsInitializeResult(raw json.RawMessage) bool {
	// Map lookups require exact field names. Struct decoding folds case.
	var result, capabilities, experimental, serverInfo map[string]json.RawMessage
	var protocol, name, version string
	var channel *struct{}
	return json.Unmarshal(raw, &result) == nil &&
		json.Unmarshal(result["protocolVersion"], &protocol) == nil && protocol == protocolVersion &&
		json.Unmarshal(result["capabilities"], &capabilities) == nil &&
		json.Unmarshal(capabilities["experimental"], &experimental) == nil &&
		json.Unmarshal(experimental["claude/channel"], &channel) == nil && channel != nil &&
		json.Unmarshal(result["serverInfo"], &serverInfo) == nil &&
		json.Unmarshal(serverInfo["name"], &name) == nil && name == "agent-bus" &&
		json.Unmarshal(serverInfo["version"], &version) == nil && strings.TrimSpace(version) != ""
}

func handshake(input *json.Decoder, output io.Writer, version string) error {
	wire := json.NewEncoder(output)
	request := map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "initialize",
		"params": map[string]any{
			"protocolVersion": protocolVersion, "capabilities": map[string]any{},
			"clientInfo": map[string]string{"name": "fake-provider", "version": version},
		},
	}
	if err := wire.Encode(request); err != nil {
		return err
	}
	for {
		var response rpcMessage
		if err := input.Decode(&response); err != nil {
			return err
		}
		if string(response.ID) == "1" && response.Method == "" {
			if response.JSONRPC != "2.0" || response.Error != nil || !acceptsInitializeResult(response.Result) {
				return errors.New("MCP initialization rejected")
			}
			return wire.Encode(map[string]string{"jsonrpc": "2.0", "method": "notifications/initialized"})
		}
	}
}

type attachProcess struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
	done   chan struct{}
}

func startAttach(control Control, args []string, version string, emit func(Event)) *attachProcess {
	cmd := exec.Command(control.CLI, args...)
	if control.Clock != "" {
		cmd.Env = append(cmd.Environ(), clockwire.Env+"="+string(control.Clock), clockwire.RefreshEnv+"="+control.Refresh)
	}
	cmd.WaitDelay = 2 * time.Second
	stdin, err := cmd.StdinPipe()
	if err != nil {
		emit(Event{Kind: "handshake_failed"})
		return nil
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		stdin.Close()
		emit(Event{Kind: "handshake_failed"})
		return nil
	}
	if cmd.Start() != nil {
		stdin.Close()
		stdout.Close()
		emit(Event{Kind: "handshake_failed"})
		return nil
	}
	process := &attachProcess{cmd: cmd, stdin: stdin, stdout: stdout, done: make(chan struct{})}
	go func() {
		defer close(process.done)
		ok := exchangeMCP(stdout, stdin, version, control.Mode, control.LegacyChannelMeta, emit)
		stdin.Close()
		if !ok {
			cmd.Process.Kill()
		}
		_ = cmd.Wait()
		emit(Event{Kind: "attach_exited"})
	}()
	return process
}

var metaIdentifier = regexp.MustCompile(`^[A-Za-z0-9_]+$`)

func notificationRejection(raw json.RawMessage, legacyChannelMeta bool) string {
	var params map[string]any
	if json.Unmarshal(raw, &params) != nil {
		return "params must be an object"
	}
	if _, ok := params["content"].(string); !ok {
		return "content must be a string"
	}
	if value, present := params["meta"]; present {
		meta, ok := value.(map[string]any)
		if !ok {
			return "meta must be an object"
		}
		for key, value := range meta {
			// Stricter than Claude, which drops only the non-identifier key.
			if !metaIdentifier.MatchString(key) {
				return "meta keys must be identifiers"
			}
			if _, ok := value.(string); !ok && !legacyChannelMeta {
				return "meta values must be strings"
			}
		}
	}
	return ""
}

func exchangeMCP(input io.Reader, output io.Writer, version, mode string, legacyChannelMeta bool, emit func(Event)) bool {
	wire := json.NewDecoder(input)
	if handshake(wire, output, version) != nil {
		emit(Event{Kind: "handshake_failed"})
		return false
	}
	emit(Event{Kind: "handshake_done"})
	for {
		var event rpcMessage
		if wire.Decode(&event) != nil {
			return true
		}
		if event.Method == "notifications/claude/channel" {
			if reason := notificationRejection(event.Params, legacyChannelMeta); reason != "" {
				emit(Event{Kind: "notification_rejected", Reason: reason})
			} else if mode != "declined" {
				emit(Event{Kind: "notification", Params: event.Params})
			}
		}
	}
}

func (p *attachProcess) stop(limit time.Duration, canceled <-chan struct{}) {
	if p == nil {
		return
	}
	p.stdin.Close()
	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case <-p.done:
		return
	case <-timer.C:
	case <-canceled:
	}
	p.cmd.Process.Kill()
	p.stdout.Close()
	<-p.done
}
