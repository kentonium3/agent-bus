package membership

import (
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract/shapetest"
)

func TestSliceTwoRequestShapes(t *testing.T) {
	shapetest.AssertMatches(t, offerShape, "urn:agent-bus:contract:op.session.offer.request:1")
	shapetest.AssertMatches(t, cancelShape, "urn:agent-bus:contract:op.session.cancel.request:1")
	shapetest.AssertMatches(t, programStatusShape, "urn:agent-bus:contract:op.program.status.request:1")
}
