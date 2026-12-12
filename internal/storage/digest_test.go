package storage

import "testing"

func digestAndGeneration(t *testing.T, s *Store) (digest string, generation uint64) {
	t.Helper()
	mustOK(t, s.View(func(tx *Tx) error {
		var err error
		digest, err = tx.ContentDigest()
		if err != nil {
			return err
		}
		meta, err := tx.Meta()
		generation = meta.Generation
		return err
	}))
	return digest, generation
}

func TestContentDigest(t *testing.T) {
	families := []Family{projectFamily(), {"identity/credential_by_hash", Index, indexShape(textShape), false}}
	first := func(s *Store, tx *Tx) error {
		stampTestTx(tx)
		meta, err := tx.Meta()
		mustOK(t, err)
		meta.RecordMeta = tx.stamp(RecordMeta{ID: "meta"}, tx.Generation())
		mustOK(t, tx.writeMeta(meta))
		mustOK(t, s.Owner("identity").In(tx).PutIndex("credential_by_hash", []any{"example"}, "example"))
		return s.Owner("governance").In(tx).PutRecord("projects", []any{"example"}, map[string]any{
			"id": "example", "enabled": true,
		})
	}
	a := tempStore(t, families, first)
	b := tempStore(t, []Family{families[1], families[0]}, first)
	before, generation := digestAndGeneration(t, a)
	if got, _ := digestAndGeneration(t, b); got != before {
		t.Fatalf("identical content produced different digests: %s and %s", before, got)
	}
	assertGeneration(t, a, generation)

	key := []any{"extra"}
	mustOK(t, a.Update(func(tx *Tx) error {
		stampTestTx(tx)
		return a.owners["governance"].In(tx).PutRecord("projects", key, map[string]any{
			"id": "extra", "enabled": true,
		})
	}))
	added, _ := digestAndGeneration(t, a)
	if added == before {
		t.Error("adding a record did not change the digest")
	}
	mustOK(t, a.Update(func(tx *Tx) error {
		stampTestTx(tx)
		return a.owners["governance"].In(tx).Delete("projects", key)
	}))
	if got, gen := digestAndGeneration(t, a); got == before || got == added || gen != generation+2 {
		t.Errorf("unexpected digest or generation after deletion: %s, %d", got, gen)
	}
	assertGeneration(t, a, generation+2)
}
