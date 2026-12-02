package run

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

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

	// Resolve the native path from the confined handle. Verify the identity
	// before changing security in case the path was replaced during the open.
	path, err := fixtureNativePath(windows.Handle(file.Fd()))
	if err != nil {
		return fmt.Errorf("GetFinalPathNameByHandle: %w", err)
	}
	h, err := windows.CreateFile(path, windows.READ_CONTROL|windows.WRITE_DAC|windows.FILE_READ_ATTRIBUTES,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING,
		windows.FILE_FLAG_BACKUP_SEMANTICS|windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return fmt.Errorf("CreateFile for DACL update: %w", err)
	}
	opened := os.NewFile(uintptr(h), file.Name())
	defer opened.Close()
	actual, err := opened.Stat()
	if err != nil {
		return err
	}
	if !os.SameFile(info, actual) {
		return errors.New("fixture changed while opening for DACL update")
	}

	sd, err := windows.GetSecurityInfo(h, windows.SE_FILE_OBJECT, windows.OWNER_SECURITY_INFORMATION)
	if err != nil {
		return fmt.Errorf("GetSecurityInfo (owner): %w", err)
	}
	owner, _, err := sd.Owner()
	if err != nil {
		return fmt.Errorf("read security descriptor owner: %w", err)
	}
	if owner == nil {
		return errors.New("security descriptor has no owner")
	}
	// Keep the owner's full access and grant read access to a separate SID on
	// this object alone so the product has a genuinely loose fixture to reject.
	loose, err := windows.SecurityDescriptorFromString("D:P(A;;FA;;;" + owner.String() + ")(A;;FR;;;" + trustee + ")")
	if err != nil {
		return fmt.Errorf("build fixture DACL: %w", err)
	}
	dacl, _, err := loose.DACL()
	if err != nil {
		return fmt.Errorf("read fixture DACL: %w", err)
	}
	if err := windows.SetSecurityInfo(h, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION, nil, nil, dacl, nil); err != nil {
		return fmt.Errorf("SetSecurityInfo (protected DACL): %w", err)
	}
	return nil
}

// GetFinalPathNameByHandle returns a NUL-terminated extended Windows path.
func fixtureNativePath(h windows.Handle) (*uint16, error) {
	buf := make([]uint16, windows.MAX_PATH)
	for {
		n, err := windows.GetFinalPathNameByHandle(h, &buf[0], uint32(len(buf)), 0)
		if err != nil {
			return nil, err
		}
		if n < uint32(len(buf)) {
			return &buf[0], nil
		}
		buf = make([]uint16, n+1)
	}
}
