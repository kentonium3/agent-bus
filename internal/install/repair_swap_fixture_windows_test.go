package install

import (
	"bytes"
	"encoding/binary"
	"io"
	"os"
	"runtime"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

func openRepairSwapFixture(t *testing.T, path string, access uint32) *os.File {
	t.Helper()
	name, err := windows.UTF16PtrFromString(path)
	maintenanceOK(t, err)
	handle, err := windows.CreateFile(name, access,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT|windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	maintenanceOK(t, err)
	return os.NewFile(uintptr(handle), path)
}

func snapshotRepairSwap(t *testing.T, path string) repairSwapSnapshot {
	t.Helper()
	file := openRepairSwapFixture(t, path, windows.GENERIC_READ)
	defer file.Close()
	info, err := file.Stat()
	maintenanceOK(t, err)
	sd, err := windows.GetSecurityInfo(windows.Handle(file.Fd()), windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	maintenanceOK(t, err)
	owner, _, err := sd.Owner()
	maintenanceOK(t, err)
	acl, _, err := sd.DACL()
	maintenanceOK(t, err)
	if owner == nil || acl == nil {
		t.Fatal("fixture must have an owner and a DACL")
	}
	// The Windows ACL header stores the total byte size at offset two.
	aclStart := (*byte)(unsafe.Pointer(acl))
	header := unsafe.Slice(aclStart, 8)
	dacl := bytes.Clone(unsafe.Slice(aclStart, binary.LittleEndian.Uint16(header[2:4])))
	snapshot := repairSwapSnapshot{info: info, owner: owner.String(), dacl: dacl}
	runtime.KeepAlive(sd)
	if info.Mode().IsRegular() {
		snapshot.contents, err = io.ReadAll(file)
		maintenanceOK(t, err)
	}
	return snapshot
}

func widenRepairSwapDACL(t *testing.T, path string) {
	t.Helper()
	file := openRepairSwapFixture(t, path, windows.READ_CONTROL|windows.WRITE_DAC)
	defer file.Close()
	handle := windows.Handle(file.Fd())
	sd, err := windows.GetSecurityInfo(handle, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	maintenanceOK(t, err)
	owner, _, err := sd.Owner()
	maintenanceOK(t, err)
	wider, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;" + owner.String() + ")(A;;FR;;;WD)")
	maintenanceOK(t, err)
	acl, _, err := wider.DACL()
	maintenanceOK(t, err)
	maintenanceOK(t, windows.SetSecurityInfo(handle, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, acl, nil))
	runtime.KeepAlive(wider)
}

func replaceRepairSwapFile(t *testing.T, from, to string) {
	t.Helper()
	source, err := windows.UTF16PtrFromString(from)
	maintenanceOK(t, err)
	dest, err := windows.UTF16PtrFromString(to)
	maintenanceOK(t, err)
	maintenanceOK(t, windows.MoveFileEx(source, dest, windows.MOVEFILE_REPLACE_EXISTING))
}
