//go:build windows

package platform

import "golang.org/x/sys/windows"

var _ = windows.LockFileEx
