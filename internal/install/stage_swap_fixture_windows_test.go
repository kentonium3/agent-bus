//go:build windows

package install

import (
	"os"
	"testing"

	"golang.org/x/sys/windows"
)

// stageSwapID reads the volume and file index from its own no-follow handle,
// independently of the production capture.
func stageSwapID(t *testing.T, path string) stageSwapFileID {
	t.Helper()
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		t.Fatalf("encode fixture path %s: %v", path, err)
	}
	h, err := windows.CreateFile(name, windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil,
		windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		t.Fatalf("open fixture %s: %v", path, &os.PathError{Op: "open", Path: path, Err: err})
	}
	defer windows.CloseHandle(h)
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(h, &info); err != nil {
		t.Fatalf("identify fixture %s: %v", path, err)
	}
	return stageSwapFileID{info.VolumeSerialNumber, info.FileIndexHigh, info.FileIndexLow}
}

// stageSwapSecurity returns the owner and DACL as SDDL.
func stageSwapSecurity(t *testing.T, path string) string {
	t.Helper()
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatalf("read fixture security of %s: %v", path, err)
	}
	return sd.String()
}
