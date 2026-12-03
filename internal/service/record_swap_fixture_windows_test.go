//go:build windows

package service_test

import (
	"os"
	"testing"

	"golang.org/x/sys/windows"
)

// fixtureID reads the volume and file index from its own no-follow handle,
// independently of the production capture.
func fixtureID(path string) (fixtureFileID, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return fixtureFileID{}, err
	}
	h, err := windows.CreateFile(name, windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return fixtureFileID{}, &os.PathError{Op: "open", Path: path, Err: err}
	}
	defer windows.CloseHandle(h)
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(h, &info); err != nil {
		return fixtureFileID{}, &os.PathError{Op: "identify", Path: path, Err: err}
	}
	return fixtureFileID{info.VolumeSerialNumber, info.FileIndexHigh, info.FileIndexLow}, nil
}

// fixtureSecurity returns the owner and DACL as SDDL.
func fixtureSecurity(t *testing.T, path string) string {
	t.Helper()
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatalf("read fixture security of %s: %v", path, err)
	}
	return sd.String()
}

// widenFixtureDACL keeps the owner and adds read access for Everyone, which
// repair rewrites to an owner-only DACL when it visits the path.
func widenFixtureDACL(t *testing.T, path string) {
	t.Helper()
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		t.Fatalf("read fixture owner of %s: %v", path, err)
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil {
		t.Fatalf("fixture %s has no usable owner", path)
	}
	loose, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;" + owner.String() + ")(A;;FR;;;WD)")
	if err != nil {
		t.Fatal("build loose fixture DACL")
	}
	dacl, _, err := loose.DACL()
	if err != nil {
		t.Fatal("read loose fixture DACL")
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil); err != nil {
		t.Fatalf("widen fixture DACL of %s: %v", path, err)
	}
}
