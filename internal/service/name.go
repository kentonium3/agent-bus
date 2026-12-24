package service

import (
	"errors"
	"regexp"

	"github.com/kentonium3/agent-bus/internal/platform"
)

// DefaultPrefix is the unit name prefix used by normal installs.
const DefaultPrefix = "agent-bus-"

var testPrefix = regexp.MustCompile("^agent-bus-test-[a-z0-9]{6,16}-$")

// ValidTestPrefix reports whether p is a test-only unit prefix.
func ValidTestPrefix(p string) bool {
	return testPrefix.MatchString(p)
}

// UnitName names a unit for the contract path of the physical bus root.
// Callers resolve symlinks and convert the path before calling UnitName.
func UnitName(prefix, busRootContractPath string) (string, error) {
	return unitName(prefix, KindController, busRootContractPath)
}

func unitName(prefix string, kind Kind, key string) (string, error) {
	if prefix != DefaultPrefix && !ValidTestPrefix(prefix) {
		return "", errors.New("invalid unit name prefix")
	}
	return prefix + string(kind) + "-" + Sha12(key), nil
}

// Sha12 returns the first twelve lowercase hex digits of the bus root's hash.
func Sha12(busRootContractPath string) string {
	return platform.Sha12(busRootContractPath)
}
