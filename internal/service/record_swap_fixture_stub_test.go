//go:build !windows

package service_test

import (
	"errors"
	"testing"
)

// The swap tests skip before reaching these helpers on other systems.

func fixtureID(string) (fixtureFileID, error) { return fixtureFileID{}, errors.ErrUnsupported }

func fixtureSecurity(t *testing.T, _ string) string {
	t.Helper()
	t.Fatal("fixture security is Windows-only")
	return ""
}

func widenFixtureDACL(t *testing.T, _ string) {
	t.Helper()
	t.Fatal("fixture DACL widening is Windows-only")
}
