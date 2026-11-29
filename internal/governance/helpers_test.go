package governance

import (
	"encoding/json"
	"testing"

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
