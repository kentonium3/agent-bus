package fakeprovider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

const ProgramName = "provider"

type State struct {
	Version   string `json:"version"`
	LoggedOut bool   `json:"logged_out"`
}

func StatePath(program string) string {
	return filepath.Join(filepath.Dir(program), "provider-state.json")
}

type WakeConfig struct {
	Servers struct {
		Bus struct {
			Command string
			Args    []string
		} `json:"agent-bus"`
	} `json:"mcpServers"`
}

type Control struct {
	Op     string   `json:"op"`
	CLI    string   `json:"cli"`
	Mode   string   `json:"mode"`
	Args   []string `json:"args"`
	DownMS int64    `json:"down_ms,omitempty"`
}

type Event struct {
	Kind   string          `json:"event"`
	Args   []string        `json:"args,omitempty"`
	Params json.RawMessage `json:"params,omitempty"`
}

func Main(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	program, err := filepath.Abs(os.Args[0])
	if err != nil {
		fmt.Fprintln(stderr, "cannot resolve provider program")
		return 1
	}
	state := State{Version: "1.0.0"}
	raw, err := os.ReadFile(StatePath(program))
	if err == nil && json.Unmarshal(raw, &state) != nil || err != nil && !os.IsNotExist(err) {
		fmt.Fprintln(stderr, "cannot read provider state")
		return 1
	}
	if len(args) > 0 {
		switch args[0] {
		case "--version":
			fmt.Fprintln(stdout, state.Version)
			return 0
		case "--mcp-config":
			if len(args) != 2 {
				fmt.Fprintln(stderr, "wake configuration required")
				return 1
			}
			root, err := os.OpenRoot(filepath.Dir(program))
			if err != nil {
				fmt.Fprintln(stderr, "cannot open provider workspace")
				return 1
			}
			defer root.Close()
			path, err := filepath.Rel(filepath.Dir(program), args[1])
			if err != nil || !filepath.IsLocal(path) {
				fmt.Fprintln(stderr, "wake configuration outside provider workspace")
				return 1
			}
			return serve(func() ([]byte, error) { return root.ReadFile(path) }, state.Version, stdin, stdout, startAttach)
		}
	}
	if state.LoggedOut {
		fmt.Fprintln(stdout, "signed out")
		return 1
	}
	fmt.Fprintln(stdout, "signed in")
	return 0
}

func serve(readConfig func() ([]byte, error), version string, stdin io.Reader, stdout io.Writer, launch func(Control, []string, string, func(Event)) *attachProcess) int {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	controls, invalid := readControls(ctx, cancel, stdin)
	output := json.NewEncoder(stdout)
	var mu sync.Mutex
	emit := func(event Event) {
		mu.Lock()
		defer mu.Unlock()
		_ = output.Encode(event)
	}
	var attach *attachProcess
	defer func() { attach.stop(2*time.Second, nil) }()
	for control := range controls {
		switch control.Op {
		case "restart":
			attach.stop(5*time.Second, ctx.Done())
			attach = nil
			timer := time.NewTimer(time.Duration(control.DownMS) * time.Millisecond)
			select {
			case <-ctx.Done():
				timer.Stop()
				return 0
			case <-timer.C:
			}
		case "start":
			if attach != nil {
				return 1
			}
		default:
			return 1
		}
		var config WakeConfig
		raw, err := readConfig()
		if err != nil || json.Unmarshal(raw, &config) != nil || len(control.Args) != 3 ||
			!slices.Equal(config.Servers.Bus.Args, control.Args) {
			emit(Event{Kind: "handshake_failed"})
			continue
		}
		emit(Event{Kind: "config_read", Args: config.Servers.Bus.Args})
		if control.Mode != "consent_pending" {
			attach = launch(control, config.Servers.Bus.Args, version, emit)
		}
	}
	return <-invalid
}

func readControls(ctx context.Context, cancel context.CancelFunc, stdin io.Reader) (<-chan Control, <-chan int) {
	controls := make(chan Control)
	status := make(chan int, 1)
	go func() {
		defer close(controls)
		defer cancel()
		input := json.NewDecoder(stdin)
		for {
			var control Control
			if err := input.Decode(&control); err != nil {
				if err == io.EOF {
					status <- 0
				} else {
					status <- 1
				}
				return
			}
			select {
			case <-ctx.Done():
				return
			case controls <- control:
			}
		}
	}()
	return controls, status
}
