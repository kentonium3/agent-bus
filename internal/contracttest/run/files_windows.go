package run

import (
	"os"

	"golang.org/x/sys/windows"
)

var reopenFixture = windows.NewLazySystemDLL("kernel32.dll").NewProc("ReOpenFile")

func chmodFixture(file *os.File, mode os.FileMode) error {
	info, err := file.Stat()
	if err != nil {
		return err
	}
	var trustee string
	switch {
	case mode == 0775 && info.IsDir():
		trustee = "WD" // Everyone
	case mode == 0640 && info.Mode().IsRegular():
		trustee = "BU" // Built-in Users
	default:
		return os.ErrInvalid
	}
	h := windows.Handle(file.Fd())
	sd, err := windows.GetSecurityInfo(h, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		return err
	}
	owner, _, err := sd.Owner()
	if err != nil {
		return err
	}
	// Keep the owner's full access and grant read access to a separate SID on
	// this object alone so the product has a genuinely loose fixture to reject.
	loose, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;" + owner.String() + ")(A;;GR;;;" + trustee + ")")
	if err != nil {
		return err
	}
	dacl, _, err := loose.DACL()
	if err != nil {
		return err
	}
	// Reopen the rooted handle with WRITE_DAC without looking up its path again.
	reopened, _, err := reopenFixture.Call(uintptr(h), windows.WRITE_DAC,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, windows.FILE_FLAG_BACKUP_SEMANTICS)
	if windows.Handle(reopened) == windows.InvalidHandle {
		return err
	}
	defer windows.CloseHandle(windows.Handle(reopened))
	return windows.SetSecurityInfo(windows.Handle(reopened), windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil)
}
