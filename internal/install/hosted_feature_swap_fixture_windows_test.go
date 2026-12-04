package install

import (
	"os"
	"reflect"
	"testing"

	"golang.org/x/sys/windows"
)

// hostedIdentityPending reports whether a FileInfo still defers its volume and
// index to a lazy path reopen. It reads Go's unexported Windows fileStat path
// field without triggering the load; ok is false when that field is absent.
func hostedIdentityPending(info os.FileInfo) (pending, ok bool) {
	v := reflect.ValueOf(info)
	if v.Kind() != reflect.Pointer || v.IsNil() || v.Elem().Kind() != reflect.Struct {
		return false, false
	}
	field := v.Elem().FieldByName("path")
	if !field.IsValid() || field.Kind() != reflect.String {
		return false, false
	}
	return field.String() != "", true
}

// hostedSecurity returns the owner and DACL of the object opened at path as
// SDDL, read from its own handle.
func hostedSecurity(t *testing.T, path string) string {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	sd, err := windows.GetSecurityInfo(windows.Handle(f.Fd()), windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	return sd.String()
}
