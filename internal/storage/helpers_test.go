package storage

import "testing"

func tempStore(t testing.TB, families []Family, first func(*Store, *Tx) error) *Store {
	t.Helper()
	store, err := Create(t.TempDir(), Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, families, first)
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
