//go:build windows

package platform

import (
	"io"
	"os"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const shareReplace = windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE | windows.FILE_SHARE_DELETE

// ReadFile reads a file while allowing concurrent atomic replacement.
func ReadFile(path string) ([]byte, error) {
	f, err := openWindowsFile(extendedReadPath(path), windows.GENERIC_READ, shareReplace, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, nil)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}

func extendedReadPath(path string) string {
	// Preserve the long-path support of os.ReadFile for user-supplied paths.
	if path == "" {
		return path
	}
	full, err := windows.FullPath(path)
	if err != nil || len(full) < 248 || strings.HasPrefix(full, `\\?\`) || strings.HasPrefix(full, `\\.\`) {
		return path
	}
	if strings.HasPrefix(full, `\\`) {
		return `\\?\UNC\` + full[2:]
	}
	return `\\?\` + full
}

func currentSID() (*windows.SID, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return nil, err
	}
	return user.User.Sid, nil
}

func ownerSecurity() (*windows.SecurityAttributes, error) {
	sid, err := currentSID()
	if err != nil {
		return nil, err
	}
	// Set owner and protected DACL at creation, including under an elevated
	// token whose default owner might be the Administrators group.
	id := sid.String()
	sd, err := windows.SecurityDescriptorFromString("O:" + id + "D:P(A;;FA;;;" + id + ")")
	if err != nil {
		return nil, err
	}
	return &windows.SecurityAttributes{
		Length:             uint32(unsafe.Sizeof(windows.SecurityAttributes{})),
		SecurityDescriptor: sd,
	}, nil
}

// CreateOwnerOnly creates a new regular file with a protected owner-only DACL.
func CreateOwnerOnly(path string) (*os.File, error) {
	return createOwnerOnly(path, shareReplace)
}

func createOwnerOnly(path string, share uint32) (*os.File, error) {
	sa, err := ownerSecurity()
	if err != nil {
		return nil, err
	}
	return openWindowsFile(path, windows.GENERIC_READ|windows.GENERIC_WRITE, share, windows.CREATE_NEW, windows.FILE_ATTRIBUTE_NORMAL, sa)
}

// CreateOwnerOnlyDir creates a directory with a protected owner-only DACL.
// The parent must exist.
func CreateOwnerOnlyDir(path string) error {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return err
	}
	sa, err := ownerSecurity()
	if err != nil {
		return err
	}
	if err := windows.CreateDirectory(p, sa); err != nil {
		return &os.PathError{Op: "mkdir", Path: path, Err: err}
	}
	return nil
}

// OpenOwnerOnly opens a regular file read-only without following a final
// reparse point and verifies ownership and permissions on the opened handle.
func OpenOwnerOnly(path string) (*os.File, error) {
	return openOwnerOnly(path, windows.GENERIC_READ, shareReplace, false)
}

// CheckOwnerOnly verifies the owner and DACL of a regular file or directory.
func CheckOwnerOnly(path string) error {
	f, err := openOwnerOnly(path, windows.READ_CONTROL|windows.FILE_READ_ATTRIBUTES,
		shareReplace, true)
	if err != nil {
		return err
	}
	return f.Close()
}

// CheckOwnerOnlyFile verifies an open regular file's ownership and permissions.
func CheckOwnerOnlyFile(f *os.File) error { return checkOwnerHandle(windows.Handle(f.Fd()), false) }

func openWindowsFile(path string, access, share, disposition, flags uint32, sa *windows.SecurityAttributes) (*os.File, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	h, err := windows.CreateFile(p, access, share, sa, disposition, flags, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(h), path), nil
}

func openOwnerOnly(path string, access, share uint32, allowDir bool) (*os.File, error) {
	f, err := openWindowsFile(path, access, share, windows.OPEN_EXISTING,
		windows.FILE_FLAG_OPEN_REPARSE_POINT|windows.FILE_FLAG_BACKUP_SEMANTICS, nil)
	if err != nil {
		return nil, err
	}
	if err := checkOwnerHandle(windows.Handle(f.Fd()), allowDir); err != nil {
		f.Close()
		return nil, &os.PathError{Op: "check owner-only access", Path: path, Err: err}
	}
	return f, nil
}

func checkOwnerHandle(h windows.Handle, allowDir bool) error {
	kind, err := windows.GetFileType(h)
	if err != nil {
		return err
	}
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(h, &info); err != nil {
		return err
	}
	if kind != windows.FILE_TYPE_DISK || info.FileAttributes&windows.FILE_ATTRIBUTE_REPARSE_POINT != 0 ||
		!allowDir && info.FileAttributes&windows.FILE_ATTRIBUTE_DIRECTORY != 0 {
		return os.ErrPermission
	}
	sd, err := windows.GetSecurityInfo(h, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	sid, err := currentSID()
	if err != nil {
		return err
	}
	return checkOwnerDACL(sd, sid)
}

func checkOwnerDACL(sd *windows.SECURITY_DESCRIPTOR, sid *windows.SID) error {
	owner, _, err := sd.Owner()
	if err != nil {
		return err
	}
	control, _, err := sd.Control()
	if err != nil {
		return err
	}
	acl, _, err := sd.DACL()
	if err != nil {
		return err
	}
	if owner == nil || !sid.Equals(owner) || control&windows.SE_DACL_PROTECTED == 0 || acl == nil || acl.AceCount == 0 {
		return os.ErrPermission
	}
	grantsAccess := false
	for i := uint32(0); i < uint32(acl.AceCount); i++ {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(acl, i, &ace); err != nil {
			return err
		}
		if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE ||
			!sid.Equals((*windows.SID)(unsafe.Pointer(&ace.SidStart))) {
			return os.ErrPermission
		}
		grantsAccess = grantsAccess || ace.Header.AceFlags&windows.INHERIT_ONLY_ACE == 0 && ace.Mask != 0
	}
	if !grantsAccess {
		return os.ErrPermission
	}
	return nil
}
