package run

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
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
	currentFormat    json.Number // Set once before any vector steps run.
	mu               sync.Mutex
	values           map[string]match.Value
	providerDefaults map[string]bool
	sessions         map[string]sessionScope
	promises         map[string]*promisedBinding
	wait             time.Duration
	done             <-chan struct{}
}

func (v *variables) Lookup(name string) (match.Value, error) {
	if name == match.CurrentFormat && v.currentFormat != "" {
		return match.Value{V: v.currentFormat}, nil
	}
	v.mu.Lock()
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

func (v *variables) freshPromises(prefix string, suffixes []string) map[string]*promisedBinding {
	v.mu.Lock()
	defer v.mu.Unlock()
	bindings := make(map[string]*promisedBinding, len(suffixes))
	for _, suffix := range suffixes {
		name := prefix + suffix
		delete(v.values, name)
		delete(v.providerDefaults, name)
		v.failLocked(name, "binding superseded by a new provider launch")
		future := &promisedBinding{ready: make(chan struct{})}
		v.promises[name], bindings[name] = future, future
	}
	return bindings
}

// An earlier provider can still report events after another launch reuses its prefix.
func (v *variables) resolvePromises(bindings map[string]*promisedBinding, values map[string]match.Value, reason string) {
	v.mu.Lock()
	defer v.mu.Unlock()
	for name, future := range bindings {
		if v.promises[name] != future {
			return
		}
	}
	if reason == "" {
		v.commitLocked(values)
		return
	}
	for name := range bindings {
		v.failLocked(name, reason)
	}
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
	value, _ := v.values[name].V.(string)
	return value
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
		if value.Secret {
			if text, err := valueText(value.V); err == nil && text != "" {
				message = strings.ReplaceAll(message, text, "<secret>")
			}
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
	if _, exists := bound[match.CurrentFormat]; exists {
		return errReservedFormat
	}
	var envelope struct {
		Data struct {
			Session struct {
				ID string
				sessionScope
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
	v.commitLocked(bound)
	return nil
}

func (v *variables) session(id string) sessionScope {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.sessions[id]
}

func randomKey() string {
	var raw [32]byte
	rand.Read(raw[:])
	return base64.RawURLEncoding.EncodeToString(raw[:])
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
	v.promises = make(map[string]*promisedBinding)
	v.wait = promiseWait
	v.commitLocked(values)
}
