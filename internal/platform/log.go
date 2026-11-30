package platform

import (
	"encoding/json"
	"io"
	"sync"
)

type Registry struct{ Events, Components, Operations, Rules, Codes []string }

type Fields struct {
	Operation, Status, Code, Rule string
	DurationMS, Count, Generation int64
}

type Logger struct {
	mu                                           sync.Mutex
	w                                            io.Writer
	clock                                        Clock
	events, components, operations, rules, codes map[string]bool
}

func NewLogger(w io.Writer, clock Clock, reg Registry) *Logger {
	if clock == nil {
		clock = SystemClock{}
	}
	return &Logger{
		w: w, clock: clock,
		events: logValueSet(reg.Events), components: logValueSet(reg.Components),
		operations: logValueSet(reg.Operations), rules: logValueSet(reg.Rules), codes: logValueSet(reg.Codes),
	}
}

// SetOperations installs the operation names once server wiring has built its routes.
func (l *Logger) SetOperations(names []string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.operations = logValueSet(names)
}

func logValueSet(values []string) map[string]bool {
	set := make(map[string]bool, len(values))
	for _, value := range values {
		set[value] = true
	}
	return set
}

func logValue(set map[string]bool, value string) string {
	if set[value] {
		return value
	}
	return "unregistered"
}

func optionalLogValue(set map[string]bool, value string) string {
	if value == "" {
		return ""
	}
	return logValue(set, value)
}

func logNumber(value int64) *int64 {
	if value == 0 {
		return nil
	}
	clamped := max(value, 0)
	return &clamped
}

func (l *Logger) Log(level, component, event string, f Fields) {
	if l == nil {
		return
	}
	switch level {
	case "info", "warn", "error":
	default:
		// The schema's level enum excludes "unregistered", so invalid levels become "error".
		level = "error"
	}
	switch f.Status {
	case "", "ok", "refused", "uncertain":
	default:
		f.Status = "unregistered"
	}

	l.mu.Lock()
	defer l.mu.Unlock()
	// Encode buffers the whole object and trailing newline before writing once.
	_ = json.NewEncoder(l.w).Encode(struct {
		SchemaVersion int    `json:"schema_version"`
		At            string `json:"at"`
		Level         string `json:"level"`
		Component     string `json:"component"`
		Event         string `json:"event"`
		Operation     string `json:"operation,omitempty"`
		Status        string `json:"status,omitempty"`
		Code          string `json:"code,omitempty"`
		Rule          string `json:"rule,omitempty"`
		DurationMS    *int64 `json:"duration_ms,omitempty"`
		Count         *int64 `json:"count,omitempty"`
		Generation    *int64 `json:"generation,omitempty"`
	}{
		SchemaVersion: 1,
		At:            l.clock.Now().UTC().Format("2006-01-02T15:04:05.000Z"),
		Level:         level, Component: logValue(l.components, component), Event: logValue(l.events, event),
		Operation: optionalLogValue(l.operations, f.Operation), Status: f.Status,
		Code: optionalLogValue(l.codes, f.Code), Rule: optionalLogValue(l.rules, f.Rule),
		DurationMS: logNumber(f.DurationMS), Count: logNumber(f.Count), Generation: logNumber(f.Generation),
	})
}
