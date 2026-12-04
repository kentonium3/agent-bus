package run

import (
	"fmt"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/platform"
)

// The tagged controller reads these fixture-owned records across reopens.
func (x *executor) handoverProof(reference, kind, key string, epoch uint64) error {
	if x.clock.wire == "" {
		return nil
	}
	path := filepath.Join(string(x.clock.wire), reference+"."+kind)
	return platform.WriteAtomic(path, fmt.Appendf(nil, "%s %d", key, epoch), 0600)
}
