//go:build !windows

package platform

import (
	"io"
	"os"
)

func ServiceLog(_ string, stderr *os.File, _ string) (io.Writer, func() error) {
	return stderr, func() error { return nil }
}
