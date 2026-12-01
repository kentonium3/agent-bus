package migrate

import "github.com/kentonium3/agent-bus/internal/storage"

// Stamp identifies a store and its committed format and generation.
type Stamp struct {
	Format         int
	Generation     uint64
	Hat, BusOrigin string
}

// ReadStamp probes an existing store under a shared root lock.
func ReadStamp(root string) (Stamp, error) {
	meta, err := storage.ReadMigrationMeta(root)
	if err != nil {
		return Stamp{}, err
	}
	return Stamp{Format: meta.FormatVersion, Generation: meta.Generation, Hat: meta.Hat, BusOrigin: meta.BusOrigin}, nil
}
