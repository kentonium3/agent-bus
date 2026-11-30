package storage

// OnCommitting runs fn before commit. A hook can register further hooks.
func (tx *Tx) OnCommitting(fn func(*Tx) error) {
	if !tx.writable {
		panic(errReadOnly)
	}
	tx.onCommitting = append(tx.onCommitting, fn)
}

// OnCommitted runs fn after a durable commit or successful no-op, before the next writer starts.
// Callbacks cannot access the transaction or reenter the store.
func (tx *Tx) OnCommitted(fn func()) {
	if !tx.writable {
		panic(errReadOnly)
	}
	tx.onCommitted = append(tx.onCommitted, fn)
}

type migrationCommit struct {
	validate     func(*Tx) error
	engineCommit func(func() error) error
}

// SkipEmptyCommit lets a successful no-op leave the on-disk snapshot unchanged.
func (tx *Tx) SkipEmptyCommit() { tx.skipEmptyCommit = true }

func (tx *Tx) commit() error { return tx.commitWith(nil) }

func (tx *Tx) commitWith(migration *migrationCommit) error {
	if !tx.writable {
		return errReadOnly
	}
	for i := 0; i < len(tx.onCommitting); i++ {
		if err := tx.onCommitting[i](tx); err != nil {
			return err
		}
	}
	commit := tx.engine.Commit
	if tx.skipEmptyCommit && !tx.wrote && migration == nil {
		// Close empty updates without changing the database's snapshot bytes.
		commit = tx.engine.Rollback
	}
	if migration != nil {
		if err := migration.validate(tx); err != nil {
			return err
		}
		if migration.engineCommit != nil {
			commit = func() error { return migration.engineCommit(tx.engine.Commit) }
		}
	}
	tx.writable = false
	if err := commit(); err != nil {
		if migration != nil {
			return &MigrationCommitError{Err: err}
		}
		return err
	}
	tx.committed = true
	for _, fn := range tx.onCommitted {
		fn()
	}
	return nil
}
