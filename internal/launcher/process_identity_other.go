//go:build !linux && !darwin && !windows

package launcher

import "errors"

const bootIDExact = false

var errNoProbe = errors.New("process identity is not supported on this platform")

func systemBootID() (string, error)          { return "", errNoProbe }
func systemProcessStart(int) (string, error) { return "", errNoProbe }
func terminate(ProcessIdentity) error        { return errNoProbe }
func isTerminal(uintptr) bool                { return false }
