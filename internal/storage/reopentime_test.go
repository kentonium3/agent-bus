package storage

import (
	"errors"
	"runtime"
	"testing"
)

func setTestStoreFormat(s *Store, version int) error {
	return s.Update(func(tx *Tx) error {
		meta, err := tx.Meta()
		if err != nil {
			return err
		}
		meta.FormatVersion = version
		return tx.writeMeta(meta)
	})
}

func TestReopenTime(t *testing.T) {
	root := t.TempDir()
	s, err := Create(root, exampleMeta(), nil, nil)
	mustOK(t, err)
	if s.reopenRecorded || s.ReopenTime() != 0 {
		t.Errorf("Create reopen time = %v, recorded = %t; want no reopen measurement", s.ReopenTime(), s.reopenRecorded)
	}
	mustOK(t, s.Close())

	s, err = Open(root, nil, Options{})
	mustOK(t, err)
	if !s.reopenRecorded || s.ReopenTime() < 0 || (runtime.GOOS == "linux" && s.ReopenTime() == 0) {
		t.Errorf("Open reopen time = %v, recorded = %t; want a recorded duration", s.ReopenTime(), s.reopenRecorded)
	}
	mustOK(t, setTestStoreFormat(s, CurrentFormat+1))
	mustOK(t, s.Close())

	s, err = Open(root, nil, Options{})
	var format *FormatError
	if s != nil || !errors.As(err, &format) || format.Version != CurrentFormat+1 {
		t.Fatalf("Open returned store = %t, error = %v, want format refusal", s != nil, err)
	}
}
