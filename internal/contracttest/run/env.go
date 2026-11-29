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

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
)

type variables struct {
	mu       sync.Mutex
	values   map[string]match.Value
	sessions map[string]sessionScope
}

func (v *variables) Lookup(name string) (match.Value, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if value, ok := v.values[name]; ok {
		return value, nil
	}
	var value match.Value
	switch {
	case match.IsSecretName(name):
		value = match.Value{V: randomKey(), Secret: true}
	case strings.HasPrefix(name, "o."):
		value = match.Value{V: observationID()}
	default:
		return value, errors.New("undefined variable")
	}
	v.values[name] = value
	return value, nil
}

func (v *variables) storedString(name string) string {
	v.mu.Lock()
	defer v.mu.Unlock()
	value, _ := v.values[name].V.(string)
	return value
}

func (v *variables) commit(bound map[string]match.Value) {
	v.mu.Lock()
	defer v.mu.Unlock()
	v.commitLocked(bound)
}

func (v *variables) commitLocked(bound map[string]match.Value) {
	for name, value := range bound {
		value.Secret = value.Secret || match.IsSecretName(name)
		v.values[name] = value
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
	Project, Role string
}

func (v *variables) commitSession(bound map[string]match.Value, response []byte) {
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
	v.sessions = make(map[string]sessionScope)
	v.commitLocked(values)
}
