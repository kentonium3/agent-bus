package identity

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func TestListCredentials(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	s := New(store.Owner("identity"), nil, Deps{})
	agent := "a-" + strings.Repeat("1", 26)
	session := "s-" + strings.Repeat("1", 26)
	operatorID := "c-" + strings.Repeat("2", 26)
	baseID := "c-" + strings.Repeat("3", 26)
	sessionID := "c-" + strings.Repeat("4", 26)
	revokedID := "c-" + strings.Repeat("1", 26)
	first := contract.FormatTime(sampleTime)
	later := contract.FormatTime(sampleTime.Add(time.Minute))
	expiry := contract.FormatTime(sampleTime.Add(time.Hour))
	want := []credentialView{
		{ID: operatorID, Kind: "operator", Subject: operatorID, IssuedAt: first},
		{ID: baseID, Kind: "base", Subject: agent, IssuedAt: first, ExpiresAt: &expiry},
		{ID: revokedID, Kind: "base", Subject: agent, IssuedAt: later, RevokedAt: &later},
		{ID: sessionID, Kind: "session", Subject: agent + "/" + session, IssuedAt: later, RenewedAt: &later},
	}
	registrationHash := bearerHash("example-registration")
	write(t, store, "identity.register", func(tx *storage.Tx) error {
		for i := len(want) - 1; i >= 0; i-- {
			view := want[i]
			entry, err := newCredential(tx, view.ID, view.Kind, view.Subject, bearerHash(view.ID), "")
			if err != nil {
				return err
			}
			entry.IssuedAt, entry.ExpiresAt, entry.RevokedAt, entry.RenewedAt = view.IssuedAt, view.ExpiresAt, view.RevokedAt, view.RenewedAt
			if err := s.putNewCredential(tx, entry); err != nil {
				return err
			}
		}
		reg := registrationKey{Hash: registrationHash, Epoch: 1, registrationView: registrationView{
			ID: "r-" + strings.Repeat("1", 26), ExpiresAt: expiry, Status: "active", MaxRegistrations: 1,
		}}
		return s.owned.In(tx).PutRecord("registration_keys", []any{reg.ID}, reg)
	})
	if err := store.View(func(tx *storage.Tx) error {
		operation := identityOp(t, s, "identity.list")
		result, err := operation.Handle(&op.Call{Tx: tx, Principal: op.Principal{Kind: op.Operator, CredentialID: operatorID}})
		if err != nil {
			return err
		}
		if result.Code != contract.CodeOK || !reflect.DeepEqual(result.Data, map[string]any{"credentials": want}) {
			t.Fatal("wrong credential inventory metadata or ordering")
		}
		raw, err := json.Marshal(result.Data)
		if err != nil {
			return err
		}
		if strings.Contains(string(raw), "hash") || strings.Contains(string(raw), registrationHash) {
			t.Fatal("credential inventory exposes hash information")
		}
		for _, view := range want {
			if strings.Contains(string(raw), bearerHash(view.ID)) {
				t.Fatal("credential inventory exposes a stored hash")
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestListEmptyStore(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	s := New(store.Owner("identity"), nil, Deps{})
	if err := store.View(func(tx *storage.Tx) error {
		result, err := s.list(&op.Call{Tx: tx})
		if err != nil {
			return err
		}
		raw, err := json.Marshal(result.Data)
		if err != nil {
			return err
		}
		if result.Code != contract.CodeOK || string(raw) != `{"credentials":[]}` {
			t.Fatal("empty inventory did not return an empty array")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestListOperation(t *testing.T) {
	operation := identityOp(t, &Service{}, "identity.list")
	if operation.Bearers != op.Operator || operation.Method != http.MethodGet ||
		operation.Owner != "identity" || operation.OK != http.StatusOK || operation.Shape == nil ||
		operation.Policy(nil, op.Principal{}) != (op.Policy{Header: op.HeaderForbidden, Key: op.KeyNone, Renew: op.RenewNever}) {
		t.Fatal("wrong identity.list registration")
	}
	if _, refusal := contract.DecodeQuery("", operation.Shape); refusal != nil {
		t.Fatal("shape rejected an empty query")
	}
	if _, refusal := contract.DecodeQuery("limit=1", operation.Shape); refusal == nil || refusal.Code != contract.CodeRequestInvalid {
		t.Fatal("shape accepted an unexpected query parameter")
	}
}
