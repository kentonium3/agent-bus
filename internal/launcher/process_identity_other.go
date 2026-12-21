//go:build !linux && !darwin && !windows

package launcher

import "errors"

const bootSlackSeconds = 0

var errNoProbe = errors.New("process identity is not supported on this platform")

func systemBootID() (string, error)          { return "", errNoProbe }
func systemProcessStart(int) (string, error) { return "", errNoProbe }
