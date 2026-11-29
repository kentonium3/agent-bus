//go:build windows

package platform

import (
	"errors"
	"io/fs"
	"testing"

	"golang.org/x/sys/windows"
)

func TestWindowsOwnerDACL(t *testing.T) {
	sid, err := currentSID()
	if err != nil {
		t.Fatal(err)
	}
	self := "(A;;FA;;;" + sid.String() + ")"
	owner := "O:" + sid.String() + "D:"
	for _, tt := range []struct {
		name, descriptor string
		valid            bool
	}{
		{"protected", owner + "P" + self, true},
		{"unprotected", owner + self, false},
		{"other principal", owner + "P" + self + "(A;;FR;;;WD)", false},
		{"other owner", "O:WDD:P" + self, false},
		{"empty", owner + "P", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			sd, err := windows.SecurityDescriptorFromString(tt.descriptor)
			if err != nil {
				t.Fatal(err)
			}
			err = checkOwnerDACL(sd, sid)
			if (tt.valid && err != nil) || (!tt.valid && !errors.Is(err, fs.ErrPermission)) {
				t.Fatalf("DACL check = %v, valid = %t", err, tt.valid)
			}
		})
	}
}
