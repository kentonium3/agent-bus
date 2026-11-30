package platform

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/santhosh-tekuri/jsonschema/v6"
)

type fixedLogClock struct{}

func (fixedLogClock) Now() time.Time {
	return time.Date(2026, 1, 2, 4, 4, 5, 6_789_000, time.FixedZone("example", 3600))
}

func compileLogSchema(t *testing.T) *jsonschema.Schema {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
	compiler := jsonschema.NewCompiler()
	const logSchemaID = "urn:agent-bus:contract:local.log-line:1"
	for name, id := range map[string]string{
		"slice-1-contracts/schemas/common.schema.json":         "urn:agent-bus:contract:common:1",
		"slice-5-contracts/schemas/local/log-line.schema.json": logSchemaID,
	} {
		raw, err := os.ReadFile(filepath.Join(dir, "docs/design", name))
		if err != nil {
			t.Fatal(err)
		}
		document, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		if err := compiler.AddResource(id, document); err != nil {
			t.Fatal(err)
		}
	}
	schema, err := compiler.Compile(logSchemaID)
	if err != nil {
		t.Fatal(err)
	}
	return schema
}

func validateLogLine(t *testing.T, schema *jsonschema.Schema, line string) string {
	t.Helper()
	body, terminated := strings.CutSuffix(line, "\n")
	if !terminated || strings.ContainsRune(body, '\n') || !json.Valid([]byte(body)) {
		t.Fatal("expected one newline-terminated JSON line")
	}
	value, err := jsonschema.UnmarshalJSON(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.Validate(value); err != nil {
		t.Fatal(err)
	}
	return body
}

func TestLogSchema(t *testing.T) {
	schema := compileLogSchema(t)
	reg := Registry{
		Events: []string{
			"start", "ready", "request", "rule_applied", "retention_run", "snapshot",
			"beat_failed", "transport_error", "request_panic", "shutdown",
		},
		Components: []string{"api"},
		Operations: []string{"message.send"},
		Codes:      []string{"ok"},
		Rules:      []string{"session_lease"},
	}
	var buf bytes.Buffer
	logger := NewLogger(&buf, fixedLogClock{}, reg)
	for _, event := range reg.Events {
		logger.Log("info", "api", event, Fields{})
		want := `{"schema_version":1,"at":"2026-01-02T03:04:05.006Z","level":"info","component":"api","event":"` + event + `"}`
		if got := validateLogLine(t, schema, buf.String()); got != want {
			t.Errorf("log line = %s, want %s", got, want)
		}
		buf.Reset()
	}

	for _, values := range [][]string{reg.Events, reg.Components, reg.Operations, reg.Codes, reg.Rules} {
		clear(values)
	}
	logger.Log("warn", "api", "start", Fields{
		Operation: "message.send", Status: "ok", Code: "ok", Rule: "session_lease",
		DurationMS: -5, Count: math.MaxInt64, Generation: math.MaxInt64 - 1,
	})
	want := `{"schema_version":1,"at":"2026-01-02T03:04:05.006Z","level":"warn","component":"api","event":"start","operation":"message.send","status":"ok","code":"ok","rule":"session_lease","duration_ms":0,"count":9223372036854775807,"generation":9223372036854775806}`
	if got := validateLogLine(t, schema, buf.String()); got != want {
		t.Errorf("log line = %s, want %s", got, want)
	}
}

func TestLogReplacement(t *testing.T) {
	schema := compileLogSchema(t)
	var buf bytes.Buffer
	logger := NewLogger(&buf, fixedLogClock{}, Registry{
		Events: []string{"request"}, Components: []string{"api"}, Operations: []string{"message.send"},
	})
	logger.Log("info", "nope", "request", Fields{Operation: "abk_SECRETMARKER", Code: "/example/path/store.db"})
	want := `{"schema_version":1,"at":"2026-01-02T03:04:05.006Z","level":"info","component":"unregistered","event":"request","operation":"unregistered","code":"unregistered"}`
	got := validateLogLine(t, schema, buf.String())
	if strings.Contains(got, "SECRETMARKER") || strings.Contains(got, "/example/path") || got != want {
		t.Fatal("component, operation or code replacement was incorrect")
	}

	cases := []struct{ name, input string }{
		{"bearer", "Bearer example-placeholder"},
		{"retry key", "retry-placeholder"},
		{"JSON fragment", `{"example":"placeholder"}`},
		{"newline", "example\nplaceholder"},
		{"Windows path", `C:\example\x`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			buf.Reset()
			logger.Log(tc.input, tc.input, tc.input, Fields{
				Operation: tc.input, Status: tc.input, Code: tc.input, Rule: tc.input,
			})
			want := `{"schema_version":1,"at":"2026-01-02T03:04:05.006Z","level":"error","component":"unregistered","event":"unregistered","operation":"unregistered","status":"unregistered","code":"unregistered","rule":"unregistered"}`
			got := validateLogLine(t, schema, buf.String())
			if strings.Contains(got, tc.input) || got != want {
				t.Fatal("unexpected level or unregistered field")
			}
		})
	}
}

func TestLogConcurrent(t *testing.T) {
	var buf bytes.Buffer
	logger := NewLogger(&buf, nil, Registry{Events: []string{"ready"}, Components: []string{"api"}})
	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() {
			for range 100 {
				logger.Log("info", "api", "ready", Fields{})
			}
		})
	}
	wg.Wait()
	lines := bytes.Split(buf.Bytes(), []byte{'\n'})
	if len(lines) != 3201 || len(lines[3200]) != 0 {
		t.Fatalf("expected 3200 newline-terminated lines, got %d separators", len(lines)-1)
	}
	for i, line := range lines[:3200] {
		if !json.Valid(line) {
			t.Fatalf("line %d is invalid JSON", i)
		}
	}
}

type failingLogWriter struct {
	writes int
}

func (w *failingLogWriter) Write([]byte) (int, error) {
	w.writes++
	return 0, errors.New("example write failure")
}

func TestLogWriteFailure(t *testing.T) {
	var writer failingLogWriter
	NewLogger(&writer, fixedLogClock{}, Registry{}).Log("info", "api", "ready", Fields{})
	if writer.writes != 1 {
		t.Errorf("Write called %d times, want 1", writer.writes)
	}
}

func TestLogNil(t *testing.T) {
	var logger *Logger
	logger.Log("info", "api", "ready", Fields{})
}
