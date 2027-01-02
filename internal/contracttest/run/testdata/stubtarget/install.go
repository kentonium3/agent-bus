package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
)

const installOp = "install.configure"

// connectShape is the product's shape of a --connect address.
var connectShape = regexp.MustCompile(`^[A-Za-z0-9.-]+:[0-9]{1,5}$`)

var errTupleConflict = errors.New("provisioning tuple differs")

type bearerStore struct {
	SchemaVersion   int               `json:"schema_version"`
	Origin          string            `json:"origin"`
	Hat             string            `json:"hat"`
	TrustRootSHA256 string            `json:"trust_root_sha256"`
	Operator        *operatorBearer   `json:"operator"`
	Base            *baseBearer       `json:"base"`
	Sessions        []sessionBearer   `json:"sessions"`
	Pending         []json.RawMessage `json:"pending"`
}

type operatorBearer struct {
	ID     *string `json:"id"`
	Bearer string  `json:"bearer"`
}

type baseBearer struct {
	ID     string `json:"id"`
	Agent  string `json:"agent"`
	Bearer string `json:"bearer"`
}

type sessionBearer struct {
	ConversationRef string `json:"conversation_ref"`
	Session         string `json:"session"`
	Project         string `json:"project"`
	Role            string `json:"role"`
	Bearer          string `json:"bearer"`
}

func init() {
	registerCommand("install configure", installConfigure)
	registerMode("ignore-tuple")
}

func configDir() string { return filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "agent-bus") }

func installConfigure(inv *invocation) int {
	// The per-conversation form is reserved for a stub extension if needed.
	opts, valid := options(inv, []string{"origin", "hat", "machine", "trust-root-file"},
		"operator-bearer-file", "connect")
	// A given --connect is the word none or an address, as in the product.
	address, connectGiven := opts["connect"]
	if !valid || os.Getenv("XDG_CONFIG_HOME") == "" || connectGiven && address != "none" && !connectShape.MatchString(address) {
		return reply(inv.Stdout, 2, refused(installOp, "usage_invalid"))
	}
	failure := func() int { return reply(inv.Stdout, 1, refused(installOp, "internal_error")) }
	dir := configDir()
	origin, hat, machine := opts["origin"], opts["hat"], opts["machine"]
	trustFile := opts["trust-root-file"]
	configPath := filepath.Join(dir, "client.json")
	var current map[string]any
	raw, readErr := os.ReadFile(configPath)
	parsed := json.Unmarshal(raw, &current) == nil
	// An omitted --connect keeps the saved address for the same origin, and
	// the word none clears it, as the product does.
	var connect any
	if !connectGiven {
		if current["origin"] == origin {
			connect = current["connect"]
		}
	} else if address != "none" {
		connect = address
	}
	config := map[string]any{
		"schema_version": float64(1), "origin": origin, "hat": hat, "machine": machine,
		"connect": connect, "trust_root_file": trustFile, "provider_program": "claude",
	}
	bearersChanged := false
	if bearerFile, given := opts["operator-bearer-file"]; given {
		trust, err := os.ReadFile(trustFile)
		if err != nil {
			return failure()
		}
		// A conflict is resolved under the same lock used to publish the store.
		trustHash := hash(trust)
		if err := os.MkdirAll(dir, 0700); err != nil {
			return failure()
		}
		err = updateBearerStore(dir, func(store *bearerStore) error {
			populated := store.Operator != nil || store.Base != nil || len(store.Sessions) != 0 || len(store.Pending) != 0
			different := store.Origin != origin || store.Hat != hat || store.TrustRootSHA256 != trustHash
			if populated && different && !modeIs("ignore-tuple") {
				return errTupleConflict
			}
			secret, err := os.ReadFile(bearerFile)
			if err != nil {
				return err
			}
			operator := operatorBearer{Bearer: strings.TrimSuffix(string(secret), "\n")}
			bearersChanged = different || store.SchemaVersion != 1 || !reflect.DeepEqual(store.Operator, &operator)
			store.SchemaVersion, store.Origin, store.Hat, store.TrustRootSHA256 = 1, origin, hat, trustHash
			store.Operator = &operator
			return nil
		})
		if errors.Is(err, errTupleConflict) {
			return reply(inv.Stdout, 2, refused(installOp, "state_conflict"))
		}
		if err != nil {
			return failure()
		}
	}
	configChanged := !parsed || !reflect.DeepEqual(current, config)
	if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
		return failure()
	}
	if configChanged {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return failure()
		}
		if err := writeJSON(configPath, config); err != nil {
			return failure()
		}
	}
	e := ok(installOp, map[string]string{"config_file": configPath, "origin": origin, "hat": hat, "machine": machine})
	if !configChanged && !bearersChanged {
		e.Code, e.Message = "unchanged", "Already in the requested state; nothing changed."
	}
	return reply(inv.Stdout, 0, e)
}

func writeJSON(path string, value any) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return writeAtomic(path, data)
}

func readBearerStore(dir string) (bearerStore, bool, error) {
	var store bearerStore
	var raw []byte
	err := retryBriefly(func() (err error) {
		raw, err = os.ReadFile(filepath.Join(dir, "bearers.json"))
		return err
	})
	if errors.Is(err, os.ErrNotExist) {
		return store, false, nil
	}
	if err != nil {
		return store, false, err
	}
	return store, true, json.Unmarshal(raw, &store)
}

func updateBearerStore(dir string, fn func(*bearerStore) error) error {
	unlock, err := lockBearerStore(filepath.Join(dir, "bearers.json.lock"))
	if err != nil {
		return err
	}
	defer unlock()
	store, exists, err := readBearerStore(dir)
	if err != nil {
		return err
	}
	before, err := json.Marshal(store)
	if err != nil {
		return err
	}
	if err := fn(&store); err != nil {
		return err
	}
	if store.Sessions == nil {
		store.Sessions = []sessionBearer{}
	}
	if store.Pending == nil {
		store.Pending = []json.RawMessage{}
	}
	after, err := json.Marshal(store)
	if err != nil || (exists && string(before) == string(after)) {
		return err
	}
	return retryBriefly(func() error { return writeAtomic(filepath.Join(dir, "bearers.json"), after) })
}
