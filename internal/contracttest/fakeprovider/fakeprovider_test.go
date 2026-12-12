package fakeprovider

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

func useProviderPath(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), ProgramName)
	original := os.Args[0]
	os.Args[0] = path
	t.Cleanup(func() { os.Args[0] = original })
	return path
}

func checkMain(t *testing.T, arg string, wantExit int, wantOutput string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	exit := Main([]string{arg}, strings.NewReader(""), &stdout, &stderr)
	if exit != wantExit || stdout.String() != wantOutput || stderr.Len() != 0 {
		t.Fatalf("provider result: exit=%d stdout=%q stderr=%q", exit, stdout.String(), stderr.String())
	}
}

func TestVersionFromState(t *testing.T) {
	path := useProviderPath(t)
	checkMain(t, "--version", 0, "1.0.0\n")
	if err := os.WriteFile(StatePath(path), []byte(`{"version":"0.9.0","logged_out":false}`), 0600); err != nil {
		t.Fatal(err)
	}
	checkMain(t, "--version", 0, "0.9.0\n")
}

func TestLoginProbe(t *testing.T) {
	path := useProviderPath(t)
	checkMain(t, "login-status", 0, "signed in\n")
	if err := os.WriteFile(StatePath(path), []byte(`{"version":"1.0.0","logged_out":true}`), 0600); err != nil {
		t.Fatal(err)
	}
	checkMain(t, "login-status", 1, "signed out\n")
}

const channelParams = `{"content":"example notification","meta":{"intent":"example intent"}}`

func runScriptedExchange(t *testing.T, mode, params string, legacyChannelMeta bool, emit func(Event)) {
	t.Helper()
	input, toProvider := io.Pipe()
	fromProvider, output := io.Pipe()
	defer input.Close()
	defer toProvider.Close()
	defer fromProvider.Close()
	defer output.Close()

	script := make(chan error, 1)
	go func() {
		defer toProvider.Close()
		defer fromProvider.Close()
		script <- scriptedServer(fromProvider, toProvider, params)
	}()
	exchanged := make(chan bool, 1)
	go func() {
		defer output.Close()
		defer input.Close()
		exchanged <- exchangeMCP(input, output, "0.9.0", mode, legacyChannelMeta, emit)
	}()

	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	select {
	case err := <-script:
		if err != nil {
			t.Fatal(err)
		}
	case <-timer.C:
		t.Fatal("scripted server did not observe the complete handshake")
	}
	select {
	case ok := <-exchanged:
		if !ok {
			t.Fatal("provider did not complete the handshake")
		}
	case <-timer.C:
		t.Fatal("provider did not finish processing MCP")
	}
}

func scriptedServer(input io.Reader, output io.Writer, params string) error {
	wire := json.NewDecoder(input)
	var initialize struct {
		JSONRPC string
		ID      int
		Method  string
		Params  struct {
			ProtocolVersion string
			Capabilities    map[string]any
			ClientInfo      map[string]string
		}
	}
	if wire.Decode(&initialize) != nil || initialize.JSONRPC != "2.0" ||
		initialize.Method != "initialize" || initialize.ID != 1 ||
		initialize.Params.ProtocolVersion != "2025-06-18" ||
		initialize.Params.Capabilities == nil || len(initialize.Params.Capabilities) != 0 ||
		initialize.Params.ClientInfo["name"] != "fake-provider" ||
		initialize.Params.ClientInfo["version"] != "0.9.0" {
		return errors.New("expected initialize request with the MCP protocol and provider version")
	}
	// Requests from the child are ignored even when they use a string ID.
	if _, err := io.WriteString(output, `{"jsonrpc":"2.0","id":"request","method":"ping"}`+"\n"+
		`{"jsonrpc":"2.0","id":1,"result":`+validInitializeResult+`}`+"\n"); err != nil {
		return err
	}
	var initialized struct {
		JSONRPC string
		Method  string
		ID      json.RawMessage
	}
	if wire.Decode(&initialized) != nil || initialized.JSONRPC != "2.0" ||
		initialized.Method != "notifications/initialized" || initialized.ID != nil {
		return errors.New("expected initialized notification after the initialize result")
	}
	_, err := io.WriteString(output, `{"jsonrpc":"2.0","method":"notifications/claude/channel","params":`+params+"}\n")
	return err
}

func TestHandshakeWithScriptedServer(t *testing.T) {
	var events []Event
	runScriptedExchange(t, "consented", channelParams, false, func(event Event) { events = append(events, event) })
	want := []Event{{Kind: "handshake_done"}, {Kind: "notification", Params: json.RawMessage(channelParams)}}
	if !reflect.DeepEqual(events, want) {
		t.Fatalf("events = %#v, want handshake followed by the original notification", events)
	}
}

const validInitializeResult = `{"protocolVersion":"2025-06-18","capabilities":{"experimental":{"claude/channel":{}}},"serverInfo":{"name":"agent-bus","version":"1.0.0"}}`

func TestHandshakeRejectsInvalidResult(t *testing.T) {
	response := func(result string) string { return `{"jsonrpc":"2.0","id":1,"result":` + result + "}" }
	for _, tc := range []struct {
		name, response string
	}{
		{"exit", ""},
		{"malformed", "{invalid-json}\n"},
		{"rejected", `{"jsonrpc":"2.0","id":1,"error":{"code":-32600}}`},
		{"null result", `{"jsonrpc":"2.0","id":1,"result":null}`},
		{"empty result", response("{}")},
		{"wrong id", `{"jsonrpc":"2.0","id":2,"result":` + validInitializeResult + "}"},
		{"wrong protocol", response(strings.Replace(validInitializeResult, "2025-06-18", "2024-11-05", 1))},
		{"mis-cased protocol version", response(strings.Replace(validInitializeResult, "protocolVersion", "ProtocolVersion", 1))},
		{"mis-cased capabilities", response(strings.Replace(validInitializeResult, "capabilities", "Capabilities", 1))},
		{"mis-cased experimental", response(strings.Replace(validInitializeResult, "experimental", "Experimental", 1))},
		{"mis-cased channel", response(strings.Replace(validInitializeResult, "claude/channel", "Claude/Channel", 1))},
		{"mis-cased server info", response(strings.Replace(validInitializeResult, "serverInfo", "ServerInfo", 1))},
		{"mis-cased server name", response(strings.Replace(validInitializeResult, "name", "Name", 1))},
		{"mis-cased server version", response(strings.Replace(validInitializeResult, "version", "Version", 1))},
		{"missing channel", response(strings.Replace(validInitializeResult, `{"claude/channel":{}}`, "{}", 1))},
		{"null channel", response(strings.Replace(validInitializeResult, `"claude/channel":{}`, `"claude/channel":null`, 1))},
		{"wrong server name", response(strings.Replace(validInitializeResult, "agent-bus", "other", 1))},
		{"missing server version", response(strings.Replace(validInitializeResult, `,"version":"1.0.0"`, "", 1))},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			var events []Event
			if exchangeMCP(strings.NewReader(tc.response), &output, "0.9.0", "consented", false,
				func(event Event) { events = append(events, event) }) {
				t.Fatal("accepted an invalid handshake")
			}
			if !reflect.DeepEqual(events, []Event{{Kind: "handshake_failed"}}) {
				t.Fatalf("events = %#v, want handshake_failed alone", events)
			}
			if strings.Contains(output.String(), "notifications/initialized") {
				t.Fatal("sent initialized without a matching result")
			}
		})
	}
}

func TestModesOverPipes(t *testing.T) {
	config := filepath.Join(t.TempDir(), "wake.json")
	args := []string{"attach", "--conversation", "example-conv"}
	if err := os.WriteFile(config, []byte(`{"mcpServers":{"agent-bus":{"args":["attach","--conversation","example-conv"]}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name              string
		mode              string
		params            string
		args              []string
		launch            bool
		events            []Event
		legacyChannelMeta bool
	}{
		{"consented", "consented", channelParams, args, true, []Event{{Kind: "config_read", Args: args}, {Kind: "handshake_done"}, {Kind: "notification", Params: json.RawMessage(channelParams)}}, false},
		{"array meta silently drops wake hint", "consented", `{"content":"hint","meta":{"deliveries":["d-example"]}}`, args, true,
			[]Event{{Kind: "config_read", Args: args}, {Kind: "handshake_done"}, {Kind: "notification_rejected", Reason: "meta values must be strings"}}, false},
		{"legacy mode preserves array wake hint", "consented", `{"content":"hint","meta":{"deliveries":["d-example"]}}`, args, true,
			[]Event{{Kind: "config_read", Args: args}, {Kind: "handshake_done"}, {Kind: "notification", Params: json.RawMessage(`{"content":"hint","meta":{"deliveries":["d-example"]}}`)}}, true},
		{"declined", "declined", channelParams, args, true, []Event{{Kind: "config_read", Args: args}, {Kind: "handshake_done"}}, false},
		{"consent_pending", "consent_pending", channelParams, args, false, []Event{{Kind: "config_read", Args: args}}, false},
		{"wake args changed", "consented", channelParams, []string{"attach", "--conversation", "example-other-conv"}, false, []Event{{Kind: "handshake_failed"}}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cli := filepath.Join(t.TempDir(), "cli")
			control := Control{Op: "start", CLI: cli, Mode: tc.mode, Args: tc.args, LegacyChannelMeta: tc.legacyChannelMeta}
			raw, err := json.Marshal(control)
			if err != nil {
				t.Fatal(err)
			}
			var launched bool
			launch := func(got Control, attachArgs []string, version string, emit func(Event)) *attachProcess {
				launched = true
				if !tc.launch {
					t.Fatal("unexpected attach launch")
				}
				if !reflect.DeepEqual(got, control) || !reflect.DeepEqual(attachArgs, args) || version != "0.9.0" {
					t.Fatal("launch did not forward the control, wake arguments, and version")
				}
				runScriptedExchange(t, got.Mode, tc.params, got.LegacyChannelMeta, emit)
				return nil
			}
			var output bytes.Buffer
			readConfig := func() ([]byte, error) { return os.ReadFile(config) }
			if exit := serve(readConfig, "0.9.0", bytes.NewReader(raw), &output, launch); exit != 0 {
				t.Fatalf("serve exit = %d", exit)
			}
			var events []Event
			wire := json.NewDecoder(&output)
			for {
				var event Event
				err := wire.Decode(&event)
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatal("invalid provider event")
				}
				events = append(events, event)
			}
			if launched != tc.launch || !reflect.DeepEqual(events, tc.events) {
				t.Fatalf("launched = %t, events = %#v, want launched = %t, events = %#v", launched, events, tc.launch, tc.events)
			}
		})
	}
}
