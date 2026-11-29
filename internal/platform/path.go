package platform

import (
	"errors"
	"regexp"
	"runtime"
	"strings"
)

var (
	windowsDrive = regexp.MustCompile("^[A-Za-z]:/")
	windowsUNC   = regexp.MustCompile("^//[^/:?*\"<>|]+/[^/:?*\"<>|]+(/|$)")
)

// ToContractPath encodes an absolute native path for a slash-rooted field.
func ToContractPath(native string) string {
	return toContractPath(native, runtime.GOOS == "windows")
}

// FromContractPath decodes a contract path to native separators.
func FromContractPath(path string) (string, error) {
	return fromContractPath(path, runtime.GOOS == "windows")
}

func toContractPath(native string, windows bool) string {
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
