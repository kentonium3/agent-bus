//go:build windows

package run

import (
	"errors"
	"io"
	"io/fs"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/kentonium3/agent-bus/internal/platform"
	"golang.org/x/sys/windows"
)

func TestWindowsHarnessFixtureModes(t *testing.T) {
	t.Run("make_dir_0700", func(t *testing.T) {
		x := workspaceExecutor(t, t.TempDir())
		path := filepath.Join(x.tmp, "parent", "private")
		if err := x.changeFile("make_dir", "", platform.ToContractPath(path), "", "0700"); err != nil {
			t.Fatal(err)
		}
		if err := platform.CheckOwnerOnly(path); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("make_dir_0775", func(t *testing.T) {
		x := workspaceExecutor(t, t.TempDir())
		if err := x.changeFile("make_dir", "", "loose", "", "0775"); err != nil {
			t.Fatal(err)
		}
		checkWindowsLooseFixture(t, filepath.Join(x.tmp, "loose"), windows.WinWorldSid)
	})

	t.Run("loosen_config_dir", func(t *testing.T) {
		x := workspaceExecutor(t, t.TempDir())
		dirs, err := x.actor("worker")
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dirs.config, "agent-bus")
		if err := platform.CreateOwnerOnlyDir(path); err != nil {
			t.Fatal(err)
		}
		if err := platform.CheckOwnerOnly(path); err != nil {
			t.Fatal(err)
		}
		if err := x.changeFile("loosen_config_dir", "worker", "", "", "0775"); err != nil {
			t.Fatal(err)
		}
		checkWindowsLooseFixture(t, path, windows.WinWorldSid)
	})

	t.Run("write_file_0600", func(t *testing.T) {
		x := workspaceExecutor(t, t.TempDir())
		path := filepath.Join(x.tmp, "private-file")
		for _, content := range []string{"original", "replacement"} {
			if err := x.changeFile("write_file", "", platform.ToContractPath(path), content, "0600"); err != nil {
				t.Fatal(err)
			}
			file, err := platform.OpenOwnerOnly(path)
			if err != nil {
				t.Fatal(err)
			}
			data, err := io.ReadAll(file)
			if err := errors.Join(err, file.Close()); err != nil {
				t.Fatal(err)
			}
			if string(data) != content {
				t.Fatal("owner-only file has unexpected contents")
			}
		}
	})

	t.Run("write_file_0640", func(t *testing.T) {
		x := workspaceExecutor(t, t.TempDir())
		if err := x.changeFile("write_file", "", "loose-file", "fixture", "0640"); err != nil {
			t.Fatal(err)
		}
		checkWindowsLooseFixture(t, filepath.Join(x.tmp, "loose-file"), windows.WinBuiltinUsersSid)
	})
}

func checkWindowsLooseFixture(t *testing.T, path string, trusteeType windows.WELL_KNOWN_SID_TYPE) {
	t.Helper()
	if err := platform.CheckOwnerOnly(path); !errors.Is(err, fs.ErrPermission) {
		t.Fatalf("owner-only check for loose fixture = %v, want permission error", err)
	}
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	trustee, err := windows.CreateWellKnownSid(trusteeType)
	if err != nil {
		t.Fatal(err)
	}
	sd, err := windows.GetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.OWNER_SECURITY_INFORMATION|windows.DACL_SECURITY_INFORMATION)
	if err != nil {
		t.Fatal(err)
	}
	owner, _, err := sd.Owner()
	if err != nil || owner == nil || !owner.Equals(user.User.Sid) {
		t.Fatalf("loose fixture is not owned by the current user: %v", err)
	}
	control, _, err := sd.Control()
	if err != nil || control&windows.SE_DACL_PROTECTED == 0 {
		t.Fatalf("loose fixture DACL is not protected: %v", err)
	}
	acl, _, err := sd.DACL()
	if err != nil || acl == nil || acl.AceCount != 2 {
		t.Fatalf("expected two ACEs in the loose fixture DACL: %v", err)
	}
	const fileAllAccess = windows.STANDARD_RIGHTS_REQUIRED | windows.SYNCHRONIZE | 0x1ff
	var ownerFull, trusteeRead bool
	for i := range uint32(acl.AceCount) {
		var ace *windows.ACCESS_ALLOWED_ACE
		if err := windows.GetAce(acl, i, &ace); err != nil {
			t.Fatal(err)
		}
		if ace.Header.AceType != windows.ACCESS_ALLOWED_ACE_TYPE || ace.Header.AceFlags != 0 {
			t.Fatal("expected an explicit, non-inheriting allow ACE")
		}
		sid := (*windows.SID)(unsafe.Pointer(&ace.SidStart))
		ownerFull = ownerFull || sid.Equals(owner) && ace.Mask == fileAllAccess
		trusteeRead = trusteeRead || sid.Equals(trustee) && ace.Mask == windows.FILE_GENERIC_READ
	}
	if !ownerFull || !trusteeRead {
		t.Fatal("expected full access for the owner and read access for the fixture trustee")
	}
}
