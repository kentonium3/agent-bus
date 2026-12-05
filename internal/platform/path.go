package platform

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"regexp"
	"runtime"
	"strings"
)

var (
	windowsDrive = regexp.MustCompile("^[A-Za-z]:/")
	windowsUNC   = regexp.MustCompile("^//[^/:?*\"<>|]+/[^/:?*\"<>|]+(/|$)")
)

// Sha12 returns the first twelve lowercase hex digits of the bus root's hash.
func Sha12(busRootContractPath string) string {
	sum := sha256.Sum256([]byte(busRootContractPath))
	return hex.EncodeToString(sum[:6])
}

// ToContractPath encodes an absolute native path for a slash-rooted field.
func ToContractPath(native string) string {
	return ContractPathFor(native, runtime.GOOS == "windows")
}

// FromContractPath decodes a contract path to native separators.
func FromContractPath(path string) (string, error) {
	return fromContractPath(path, runtime.GOOS == "windows")
}

// ContractPathFor encodes a native path using the specified platform convention.
func ContractPathFor(native string, windows bool) string {
	if !windows {
		return native
	}
	path := strings.ReplaceAll(native, "\\", "/")
	if windowsDrive.MatchString(path) {
		return "/" + path
	}
	return path
}

func fromContractPath(path string, windows bool) (string, error) {
	if !windows {
		return path, nil
	}
	unc := windowsUNC.MatchString(path) && !strings.HasPrefix(path, "//./") && !strings.HasPrefix(path, "//../")
	if strings.ContainsAny(path, "\\\x00") || !unc && (!strings.HasPrefix(path, "/") || !windowsDrive.MatchString(path[1:])) {
		return "", errors.New("invalid Windows contract path")
	}
	if !unc {
		path = path[1:]
	}
	return strings.ReplaceAll(path, "/", "\\"), nil
}
