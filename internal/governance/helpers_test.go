package governance

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"

	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func tempStore(t testing.TB, families []storage.Family, first func(*storage.Store, *storage.Tx) error) *storage.Store {
	t.Helper()
	store, err := storage.Create(t.TempDir(), storage.Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, families, first)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := store.Close(); err != nil {
			t.Error(err)
		}
	})
	return store
}

type fakeIntents struct {
	Intents
	IntentFunc        func(tx *storage.Tx, project, intentID string) (core.IntentView, bool, error)
	ApproveIntentFunc func(tx *storage.Tx, project, intentID, approvalID string) (core.IntentView, error)
}

var _ Intents = (*fakeIntents)(nil)

func (f *fakeIntents) Intent(tx *storage.Tx, project, intentID string) (core.IntentView, bool, error) {
	if f.IntentFunc != nil {
		return f.IntentFunc(tx, project, intentID)
	}
	return f.Intents.Intent(tx, project, intentID)
}
func (f *fakeIntents) ApproveIntent(tx *storage.Tx, project, intentID, approvalID string) (core.IntentView, error) {
	if f.ApproveIntentFunc != nil {
		return f.ApproveIntentFunc(tx, project, intentID, approvalID)
	}
	return f.Intents.ApproveIntent(tx, project, intentID, approvalID)
}

type fakeSource struct {
	Source
	CompileFunc func(export json.RawMessage) (Compiled, error)
}

var _ Source = (*fakeSource)(nil)

func (f *fakeSource) Compile(export json.RawMessage) (Compiled, error) {
	if f.CompileFunc != nil {
		return f.CompileFunc(export)
	}
	return f.Source.Compile(export)
}

type fakeAcknowledgements func(*storage.Tx, string, string, func(session, role string) (string, error), time.Time) ([]string, error)

func (f fakeAcknowledgements) MarkStale(tx *storage.Tx, project, scope string, digestFor func(session, role string) (string, error), at time.Time) ([]string, error) {
	return f(tx, project, scope, digestFor, at)
}

type fakeNotifier func(*storage.Tx, string, string, string, string) (string, error)

func (f fakeNotifier) PublishInstructionChanged(tx *storage.Tx, project, session, scope, digest string) (string, error) {
	return f(tx, project, session, scope, digest)
}

// Drive the exported operation with a real store reservation and the same
// intent identity as the HTTP pipeline, without starting a server.
func runKeyedTestOp(t *testing.T, operation op.Op, tx *storage.Tx, key string, body json.RawMessage) error {
	t.Helper()
	principal := op.Principal{Kind: op.Operator, CredentialID: "example-operator"}
	if operation.Policy(body, principal).Key != op.KeyFromHeader {
		t.Fatal("operation is not keyed")
	}
	if _, refusal := contract.Decode(body, operation.Shape); refusal != nil {
		return refusal
	}
	scope := []any{"operator", principal.CredentialID}
	digest, err := contract.IntentSHA256(operation.Name, body)
	if err != nil {
		return err
	}
	saved, exists, err := tx.Reservation(scope, key)
	if err != nil {
		return err
	}
	if exists {
		if saved.Operation != operation.Name || saved.IntentSHA256 != digest {
			return contract.Refuse(contract.CodeRetryKeyReused)
		}
		return tx.Replay(scope, key)
	}
	result, err := operation.Handle(&op.Call{Tx: tx, Now: sampleTime, Principal: principal, Body: body})
	if err != nil {
		return err
	}
	return tx.Reserve(scope, key, storage.Reservation{Operation: operation.Name, Owner: operation.Owner, IntentSHA256: digest,
		Result: storage.ReservedResult{Status: contract.Status(result.Code), Code: string(result.Code), HTTPStatus: operation.OK, Data: marshal(t, result.Data)}})
}
