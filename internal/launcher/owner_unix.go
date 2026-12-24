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
	return launchEntry(path, directory, ancestor, 0022)
}

// launchEntry checks an entry's kind and owner, and that nobody named in
// writers can write to it: 0022 is the trust rule, 0002 leaves the group out.
func launchEntry(path string, directory, ancestor bool, writers os.FileMode) bool {
	info, err := os.Lstat(path)
	if err != nil || directory && !info.IsDir() || !directory && !info.Mode().IsRegular() {
		return false
	}
	// A sticky ancestor such as /tmp protects the next entry, whose owner is also checked.
	return launchOwner(info) &&
		(info.Mode().Perm()&writers == 0 || ancestor && info.Mode()&os.ModeSticky != 0)
}

func launchOwner(info os.FileInfo) bool {
	uid := info.Sys().(*syscall.Stat_t).Uid
	return uid == 0 || uid == uint32(os.Geteuid())
}
