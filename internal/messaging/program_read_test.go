package messaging

import (
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract/shapetest"
)

// TestProgramReadShape guards against drift between the query decoder and schema.
func TestProgramReadShape(t *testing.T) {
	shapetest.AssertMatches(t, programReadShape, "urn:agent-bus:contract:op.program.read.request:1")
}
