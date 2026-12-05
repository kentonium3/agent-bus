package launcher

import (
	"errors"
	"os"
	"os/user"
	"path/filepath"
	"strconv"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func ResolveLaunchAccount(configured *string, named bool) (account *user.User, err error) {
	account = &user.User{Uid: strconv.Itoa(os.Geteuid())}
	if named {
		account, err = user.LookupId(account.Uid)
	}
	if configured != nil {
		return user.Lookup(*configured)
	}
	return account, err
}

// CheckHostedTarget compares path metadata against the selected launch UID.
func CheckHostedTarget(program, home, uid string, owner func(string, os.FileInfo) string) error {
	if uid == "" {
		return contract.Refuse(contract.CodeCouldNotCheck)
	}
	if owner == nil {
		owner = func(_ string, info os.FileInfo) string { return hostedPathOwner(info) }
	}
	unsafe := contract.Refuse(contract.CodeUnsafeLocation).WithData(map[string]string{"role": "launch_account"})
	for i, path := range []string{program, home} {
		if !filepath.IsAbs(path) || filepath.Clean(path) != path {
			return unsafe
		}
		for parent := filepath.Dir(path); ; parent = filepath.Dir(parent) {
			info, err := os.Lstat(parent)
			if err != nil {
				return hostedPathError(err, unsafe)
			}
			observed := owner(parent, info)
			if !info.IsDir() || (observed != uid && observed != "0") ||
				info.Mode().Perm()&0022 != 0 && info.Mode()&os.ModeSticky == 0 {
				return unsafe
			}
			if parent == filepath.Dir(parent) {
				break
			}
		}
		info, err := os.Lstat(path)
		if err != nil {
			return hostedPathError(err, unsafe)
		}
		if owner(path, info) != uid || info.Mode().Perm()&0022 != 0 {
			return unsafe
		}
		if i == 1 {
			if !info.IsDir() {
				return unsafe
			}
		} else if !info.Mode().IsRegular() || !hostedSingleLink(info) || info.Mode().Perm()&0100 == 0 ||
			info.Mode()&(os.ModeSetuid|os.ModeSetgid) != 0 {
			return unsafe
		}
	}
	return nil
}

func hostedPathError(err error, unsafe error) error {
	if errors.Is(err, os.ErrNotExist) || errors.Is(err, os.ErrPermission) {
		return contract.Refuse(contract.CodeCouldNotCheck)
	}
	return unsafe
}
