// Package stubseed defines the synthetic identity used by the bearer stub.
package stubseed

import (
	"crypto/sha256"
	"fmt"
)

const (
	BaseID  = "c-00000000000000000000000001"
	AgentID = "a-00000000000000000000000001"
	Base    = "synthetic-worker-base"
)

func Fingerprint(bearer string) string {
	return fmt.Sprintf("%x", sha256.Sum256([]byte(bearer)))
}

// Session returns a synthetic value derived from the stub's randomly minted
// session ID. The tests can check for leaks even when a control discards it.
func Session(id string, incarnation int) string {
	return fmt.Sprintf("%x", sha256.Sum256(fmt.Appendf(nil, "bearer stub/%s/%d", id, incarnation)))
}
