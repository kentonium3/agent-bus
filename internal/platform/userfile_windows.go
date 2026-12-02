//go:build windows

package platform

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

func publishUserFile(dir, name string, data []byte) error {
	if strings.ContainsRune(name, ':') || strings.TrimRight(name, ". ") != name {
		return os.ErrInvalid
	}
	// Hold the verified directory without sharing deletion through the replace.
	parent, err := openWindowsFile(extendedReadPath(dir), windows.READ_CONTROL|windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, windows.OPEN_EXISTING,
		windows.FILE_FLAG_OPEN_REPARSE_POINT|windows.FILE_FLAG_BACKUP_SEMANTICS, nil)
	if err != nil {
		return err
	}
	defer parent.Close()
	handle := windows.Handle(parent.Fd())
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(handle, &info); err != nil {
		return err
	}
	if info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY == 0 || info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
		return os.ErrPermission
	}
	sd, err := windows.GetSecurityInfo(handle, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	owner, _, err := sd.Owner()
	if err != nil {
		return err
	}
	sid, err := currentSID()
	if err != nil {
		return err
	}
	if owner == nil || !sid.Equals(owner) {
		return os.ErrPermission
	}

	path := extendedReadPath(filepath.Join(dir, name))
	target, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	attrs, err := windows.GetFileAttributes(target)
	switch {
	case err == nil && attrs&(windows.FILE_ATTRIBUTE_DIRECTORY|windows.FILE_ATTRIBUTE_REPARSE_POINT|windows.FILE_ATTRIBUTE_DEVICE) != 0:
		return os.ErrPermission
	case err != nil && !errors.Is(err, os.ErrNotExist):
		return err
	}
	// The strict writer sets a protected owner-only DACL on its temporary
	// file before moving it into place with write-through.
	return WriteAtomicStrict(path, data, 0600)
}
