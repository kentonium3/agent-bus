//go:build unix

package platform

import "golang.org/x/sys/unix"

var _ = unix.Flock
