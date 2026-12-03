//go:build linux || darwin

package launcher

import (
	"os"
	"strconv"
	"syscall"
)

func hostedPathOwner(info os.FileInfo) string {
	return strconv.FormatUint(uint64(info.Sys().(*syscall.Stat_t).Uid), 10)
}

func hostedSingleLink(info os.FileInfo) bool { return info.Sys().(*syscall.Stat_t).Nlink == 1 }

func ownedDirectory(path string) bool {
	info, err := os.Lstat(path)
	return err == nil && info.IsDir() && info.Mode().Perm() == 0700 &&
		info.Sys().(*syscall.Stat_t).Uid == uint32(os.Geteuid())
}

func trustedHome(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir() && info.Mode().Perm()&0022 == 0 &&
		info.Sys().(*syscall.Stat_t).Uid == uint32(os.Geteuid())
}

func trustedLaunchEntry(path string, directory, ancestor bool) bool {
	info, err := os.Lstat(path)
	if err != nil || directory && !info.IsDir() || !directory && !info.Mode().IsRegular() {
		return false
	}
	uid := info.Sys().(*syscall.Stat_t).Uid
	// A sticky ancestor such as /tmp protects the next entry, whose owner is also checked.
	return (uid == 0 || uid == uint32(os.Geteuid())) &&
		(info.Mode().Perm()&0022 == 0 || ancestor && info.Mode()&os.ModeSticky != 0)
}
