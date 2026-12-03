package run

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/core"
)

const promiseWait = 10 * time.Second

var errReservedFormat = errors.New("harness error: current_format is a reserved variable")

type bindingError string

func (err bindingError) Error() string { return string(err) }

type promisedBinding struct {
	ready chan struct{}
	value match.Value
	err   error
}

type variables struct {
	now              func() time.Time
	currentFormat    json.Number // Set once before any vector steps run.
	mu               sync.Mutex
	values           map[string]match.Value
	providerDefaults map[string]bool
	sessions         map[string]sessionScope
	scopedJoins      map[instructionScope]scopedJoin
	instructions     map[string]*instructionCapture
	promises         map[string]*promisedBinding
	wait             time.Duration
	done             <-chan struct{}
}

func (v *variables) Lookup(name string) (match.Value, error) {
	if name == match.CurrentFormat && v.currentFormat != "" {
		return match.Value{V: v.currentFormat}, nil
	}
	v.mu.Lock()
	if capture := v.instructions[name]; capture != nil {
		join, wait, done := capture.join, v.wait, v.done
		v.mu.Unlock()
		return capture.lookup(name, join, wait, done)
	}
	if value, ok := v.values[name]; ok {
		v.mu.Unlock()
		return value, nil
	}
	if future := v.promises[name]; future != nil {
		wait, done := v.wait, v.done
		v.mu.Unlock()
		timer := time.NewTimer(wait)
		defer timer.Stop()
		select {
		case <-future.ready:
			return future.value, future.err
		case <-timer.C:
			return match.Value{}, bindingError("variable not bound in time")
		case <-done:
			return match.Value{}, bindingError("execution canceled")
		}
	}
	defer v.mu.Unlock()
	var value match.Value
	switch {
	case match.IsSecretName(name), strings.HasPrefix(name, "launch.") && strings.HasSuffix(name, ".proof"):
		value = match.Value{V: randomKey(), Secret: true}
	case strings.HasPrefix(name, "o."):
		value = match.Value{V: observationID()}
	default:
		return value, errors.New("undefined variable")
	}
	v.values[name] = value
	return value, nil
}

func (v *variables) promise(name string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if _, bound := v.values[name]; !bound && v.promises[name] == nil {
		v.promises[name] = &promisedBinding{ready: make(chan struct{})}
	}
}

func (v *variables) captureInstructions(into string, scope instructionScope, reconnect bool) *instructionCapture {
	v.mu.Lock()
	defer v.mu.Unlock()
	now := v.now
	if now == nil {
		now = time.Now
	}
	capture := &instructionCapture{now: now, into: into, scope: scope, ready: make(chan struct{}), reconnect: reconnect}
	if !capture.reconnect {
		capture.join = v.scopedJoins[scope]
	}
	for _, suffix := range []string{".intent", ".digest", ".nonce"} {
		name := into + suffix
		delete(v.values, name)
		delete(v.providerDefaults, name)
		v.failLocked(name, "binding superseded by a new provider launch")
		delete(v.promises, name)
		if previous := v.instructions[name]; previous != nil {
			previous.finish(nil, "", "binding superseded by a new provider launch")
		}
		v.instructions[name] = capture
	}
	return capture
}

// reason must be a value-free diagnostic.
func (v *variables) fail(name, reason string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.failLocked(name, reason)
}

func (v *variables) failLocked(name, reason string) {
	if future := v.promises[name]; future != nil && future.err == nil {
		future.err = bindingError(reason)
		close(future.ready)
	}
}

func (v *variables) bindProviderDefault(name string, value match.Value) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if _, bound := v.values[name]; !bound || v.providerDefaults[name] {
		v.commitLocked(map[string]match.Value{name: value})
		v.providerDefaults[name] = true
	}
}

func (v *variables) bindSecret(name string, value any) error {
	return v.commit(map[string]match.Value{name: {V: value, Secret: true}})
}

func (v *variables) storedString(name string) string {
	v.mu.Lock()
	defer v.mu.Unlock()
	value := v.values[name]
	if capture := v.instructions[name]; capture != nil {
		select {
		case <-capture.ready:
			value, _ = capture.result(name, capture.join)
		default:
			return ""
		}
	}
	text, _ := value.V.(string)
	return text
}

func (v *variables) commit(bound map[string]match.Value) error {
	if _, exists := bound[match.CurrentFormat]; exists {
		return errReservedFormat
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.commitLocked(bound)
	return nil
}

func (v *variables) commitLocked(bound map[string]match.Value) {
	for name, value := range bound {
		if v.instructions[name] != nil {
			continue
		}
		value.Secret = value.Secret || match.IsSecretName(name) || v.values[name].Secret
		v.values[name] = value
		delete(v.providerDefaults, name)
		if future := v.promises[name]; future != nil {
			if future.err == nil {
				future.value = value
				close(future.ready)
			}
			delete(v.promises, name)
		}
	}
}

func (v *variables) redact(message string) string {
	v.mu.Lock()
	defer v.mu.Unlock()
	for _, value := range v.values {
		message = redactValue(message, value)
	}
	for name, capture := range v.instructions {
		message = redactValue(message, capture.values[name])
	}
	return message
}

func redactValue(message string, value match.Value) string {
	if value.Secret {
		if text, err := valueText(value.V); err == nil && text != "" {
			return strings.ReplaceAll(message, text, "<secret>")
		}
	}
	return message
}

func valueText(value any) (string, error) {
	if value, ok := value.(string); ok {
		return value, nil
	}
	data, err := json.Marshal(value)
	return string(data), err
}

func (v *variables) texts(names []string) ([]string, error) {
	values := make([]string, 0, len(names))
	for _, name := range names {
		item, err := v.Lookup(name)
		if err != nil {
			return nil, err
		}
		value, err := valueText(item.V)
		if err != nil {
			return nil, fmt.Errorf("variable %q cannot be encoded", name)
		}
		values = append(values, value)
	}
	return values, nil
}

type sessionScope struct {
	Project, Role, Seat string
}

func (v *variables) commitSession(bound map[string]match.Value, response []byte) error {
	return v.commitResponse(bound, response, instructionScope{})
}

func (v *variables) commitResponse(bound map[string]match.Value, response []byte, scope instructionScope) error {
	if _, exists := bound[match.CurrentFormat]; exists {
		return errReservedFormat
	}
	var envelope struct {
		Operation, Status string
		Data              struct {
			Session struct {
				ID string
				sessionScope
			}
			Intent struct {
				ID, State, Deadline string
				Scope               sessionScope
			}
		}
	}
	_ = json.Unmarshal(response, &envelope)
	session := envelope.Data.Session
	v.mu.Lock()
	defer v.mu.Unlock()
	if session.ID != "" && session.Project != "" && session.Role != "" {
		v.sessions[session.ID] = session.sessionScope
	}
	intent := envelope.Data.Intent
	if scope.conversation != "" && envelope.Operation == "session.join" && envelope.Status == "ok" &&
		intent.State == "awaiting_acknowledgement" && channelIntent.MatchString(intent.ID) &&
		intent.Scope.Project != "" && intent.Scope.Role != "" {
		deadline, _ := time.Parse(time.RFC3339Nano, intent.Deadline)
		join := scopedJoin{id: intent.ID, deadline: deadline}
		v.scopedJoins[scope] = join
		for _, capture := range v.instructions {
			if !capture.reconnect && capture.scope == scope && capture.join.id == "" {
				capture.join = join
			}
		}
	}
	v.commitLocked(bound)
	return nil
}

func (v *variables) session(id string) sessionScope {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.sessions[id]
}

func randomKey() string {
	key, err := core.GenerateSecret()
	if err != nil {
		panic("random source unavailable")
	}
	return key
}

func observationID() string {
	const alphabet = "0123456789abcdefghijklmnopqrstuvwxyz"
	var id [26]byte
	for i := range id {
		n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			panic("random source unavailable")
		}
		id[i] = alphabet[n.Int64()]
	}
	return "o-" + string(id[:])
}

func (v *variables) seed(values map[string]match.Value) {
	v.values = make(map[string]match.Value, len(values))
	v.providerDefaults = make(map[string]bool)
	v.sessions = make(map[string]sessionScope)
	v.scopedJoins = make(map[instructionScope]scopedJoin)
	v.instructions = make(map[string]*instructionCapture)
	v.promises = make(map[string]*promisedBinding)
	v.wait = promiseWait
	v.commitLocked(values)
}
