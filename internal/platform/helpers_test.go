package platform_test

import (
	"testing"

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
