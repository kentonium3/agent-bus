//go:build !windows

package platform

import (
	"os"
	"testing"
)

func TestServiceLogKeepsStderr(t *testing.T) {
	for _, exe := range []string{"/install/current/agent-bus", "/test/bin/agent-bus"} {
		got, closeLog := ServiceLog(exe, os.Stderr, "/bus")
		if got != os.Stderr {
			t.Fatal("controller log was diverted from stderr")
		}
		if err := closeLog(); err != nil {
			t.Fatal(err)
		}
	}
}
