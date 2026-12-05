package identity

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestIssueAndRegister(t *testing.T) {
	const epoch = 3
	store := storagetest.TempStore(t, Families(), nil)
	agentID := "a-" + strings.Repeat("0", 26)
	var spec core.AgentSpec
	calls := 0
	service := New(store.Owner("identity"), nil, Deps{Agents: &fakeAgents{
		CreateAgentFunc: func(_ *storage.Tx, received core.AgentSpec) (string, error) {
			spec = received
			calls++
			return agentID, nil
		},
	}})
	issueBody, err := json.Marshal(map[string]any{
		"schema_version": 1, "bearer_sha256": bearerHash("example-registration"),
		"max_registrations": 1, "expires_in_seconds": 60,
	})
	if err != nil {
		t.Fatal(err)
	}
	var keyID string
	write(t, store, "identity.issue", func(tx *storage.Tx) error {
		if err := tx.SetIdentityEpoch(epoch); err != nil {
			return err
		}
		result, err := service.issue(&op.Call{Tx: tx, Now: tx.Now(), Body: issueBody})
		if err != nil {
			return err
		}
		view := result.Data.(map[string]any)["registration"].(registrationView)
		keyID = view.ID
		if result.Code != contract.CodeOK || !strings.HasPrefix(keyID, "r-") ||
			view != (registrationView{ID: keyID, MaxRegistrations: 1, Status: "active",
				ExpiresAt: contract.FormatTime(sampleTime.Add(time.Minute))}) {
			t.Fatalf("unexpected issue result: %+v", result)
		}
		stored, found, err := getRecord[registrationKey](service.owned.In(tx), "registration_keys", keyID)
		if err != nil || !found || stored.registrationView != view || stored.Hash != bearerHash("example-registration") || stored.Epoch != epoch {
			t.Fatal("registration record did not match issue result")
		}
		return nil
	})
	registerCall := func(tx *storage.Tx, bearer string) (contract.Result, error) {
		t.Helper()
		principal, err := service.Issuer().Lookup(tx, op.Registration, "example-registration")
		if err != nil {
			t.Fatal(err)
		}
		body, err := json.Marshal(map[string]any{
			"schema_version": 1, "bearer_sha256": bearerHash(bearer), "machine": "example-workstation",
			"provider": "codex", "model": "example-model", "capabilities_declared": []string{},
		})
		if err != nil {
			t.Fatal(err)
		}
		return service.register(&op.Call{Tx: tx, Now: tx.Now(), Principal: principal, Body: body})
	}
	assertRefusal := func(name string, want *contract.Refusal, attempt func(*storage.Tx) error) {
		t.Helper()
		write(t, store, name, func(tx *storage.Tx) error {
			before := tx.Generation()
			if err := attempt(tx); !reflect.DeepEqual(err, want) {
				t.Errorf("refusal = %#v, want %#v", err, want)
			}
			if tx.Generation() != before {
				t.Error("refusal changed generation")
			}
			return nil
		})
	}
	conflict := contract.Refuse(contract.CodeStateConflict)
	assertRefusal("identity.issue", conflict, func(tx *storage.Tx) error {
		_, err := service.issue(&op.Call{Tx: tx, Now: tx.Now(), Body: issueBody})
		return err
	})
	assertRefusal("identity.register", conflict, func(tx *storage.Tx) error {
		_, err := registerCall(tx, "example-registration")
		return err
	})
	write(t, store, "identity.register", func(tx *storage.Tx) error {
		result, err := registerCall(tx, "example-base")
		if err != nil {
			return err
		}
		data := result.Data.(map[string]any)
		base := data["base"].(map[string]any)
		id := base["id"].(string)
		aud := audience{Origin: "https://bus.example.test", Hat: "example"}
		wantAgent := core.AgentView{ID: agentID, Machine: "example-workstation", Provider: "codex",
			Model: "example-model", CapabilitiesDeclared: []string{}, RegisteredAt: contract.FormatTime(sampleTime)}
		if result.Code != contract.CodeOK || !reflect.DeepEqual(data["agent"], wantAgent) || base["audience"] != aud {
			t.Fatalf("unexpected register result: %+v", result)
		}
		if spec.BaseID != id || spec.Machine != wantAgent.Machine || spec.Provider != wantAgent.Provider ||
			spec.Model != wantAgent.Model || !reflect.DeepEqual(spec.CapabilitiesDeclared, wantAgent.CapabilitiesDeclared) {
			t.Errorf("unexpected agent creation arguments: %+v", spec)
		}
		bucket := service.owned.In(tx)
		key, exists, err := getRecord[registrationKey](bucket, "registration_keys", keyID)
		if err != nil || !exists || key.Uses != 1 || key.Epoch != epoch {
			t.Fatalf("registration use was not recorded: %v", err)
		}
		hash := bearerHash("example-base")
		entry, exists, err := getRecord[credential](bucket, "credentials", id)
		want := credential{ID: id, Kind: "base", Subject: agentID, Hash: hash, Epoch: epoch,
			Capabilities: []string{}, Audience: aud, IssuedAt: contract.FormatTime(sampleTime)}
		if err != nil || !exists || !reflect.DeepEqual(entry, want) {
			t.Fatalf("wrong base credential record: %v", err)
		}
		index, exists, err := getRecord[credentialIndex](bucket, "credential_by_hash", hash)
		if err != nil || !exists || index.Target != id {
			t.Fatalf("wrong base credential index: %v", err)
		}
		return nil
	})
	// An exhausted key cannot use a hash collision to distinguish existing credentials.
	for _, bearer := range []string{"example-base", "example-unused"} {
		assertRefusal("identity.register", opaque401, func(tx *storage.Tx) error {
			_, err := registerCall(tx, bearer)
			return err
		})
	}
	if calls != 1 {
		t.Errorf("CreateAgent called %d times, want 1", calls)
	}
}

func TestRevokeKeyAndAgent(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	agent := "a-" + strings.Repeat("0", 26)
	base := "c-" + strings.Repeat("0", 26)
	key := "r-" + strings.Repeat("0", 26)
	retired := []contract.Effect{{Kind: "session", Target: "example-target", Result: "applied"}}
	calls := 0
	fake := &fakeAgents{RetireAgentSessionsFunc: func(_ *storage.Tx, id string, at time.Time) ([]contract.Effect, error) {
		if id != agent || !at.Equal(sampleTime) {
			t.Fatal("unexpected retirement arguments")
		}
		calls++
		return retired, nil
	}}
	service := New(store.Owner("identity"), nil, Deps{Agents: fake})
	write(t, store, "identity.issue", func(tx *storage.Tx) error {
		entry := registrationKey{registrationView: registrationView{ID: key, Status: "active", ExpiresAt: contract.FormatTime(sampleTime.Add(time.Hour)), MaxRegistrations: 1}, Hash: bearerHash("example-registration"), Epoch: 1}
		if err := service.owned.In(tx).PutRecord("registration_keys", []any{key}, entry); err != nil {
			return err
		}
		cred, err := newCredential(tx, base, "base", agent, bearerHash("example-base"), "")
		if err != nil {
			return err
		}
		return service.putNewCredential(tx, cred)
	})
	for _, tc := range []struct {
		field, id string
		effects   []contract.Effect
	}{
		{"registration_key", key, []contract.Effect{{Kind: "registration_key", Target: key, Result: "applied"}}},
		{"agent", agent, append([]contract.Effect{{Kind: "credential", Target: base, Result: "applied"}}, retired...)},
	} {
		body, err := json.Marshal(map[string]any{"schema_version": 1, tc.field: tc.id})
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []contract.Code{contract.CodeOK, contract.CodeUnchanged} {
			write(t, store, "identity.revoke", func(tx *storage.Tx) error {
				before := tx.Generation()
				result, err := service.revoke(&op.Call{Tx: tx, Now: sampleTime, Body: body})
				if err != nil {
					return err
				}
				if result.Code != want {
					t.Errorf("revoke %s: got %s, want %s", tc.field, result.Code, want)
				}
				effects := tc.effects
				if want == contract.CodeUnchanged {
					effects = []contract.Effect{}
					if tx.Generation() != before {
						t.Error("repeated revoke changed generation")
					}
				}
				if got := result.Data.(map[string]any)["effects"]; !reflect.DeepEqual(got, effects) {
					t.Errorf("effects = %+v, want %+v", got, effects)
				}
				return nil
			})
		}
	}
	if calls != 1 {
		t.Errorf("retirement calls = %d", calls)
	}
}
