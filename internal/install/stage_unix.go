//go:build unix

package install

import (
	"os"
	"syscall"
)

func privateReleaseMode(_ string, info os.FileInfo, mode os.FileMode) bool {
	return info.Mode() == mode && info.Sys().(*syscall.Stat_t).Uid == uint32(os.Getuid())
}
