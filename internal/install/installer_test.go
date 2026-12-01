package install

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRetainInstallerFromReleaseAndCheckHash(t *testing.T) {
	root := tempInstallRoot(t)
	release := filepath.Join(root, "releases", "example")
	if err := os.MkdirAll(release, 0700); err != nil {
		t.Fatal(err)
	}
	source := filepath.Join(release, installedBinaryName())
	binary := []byte("original installer binary")
	writeReleaseFixtureFile(t, source, binary)

	retained, err := materializeInstaller(root, source)
	want := filepath.Join(root, "installer", releaseDigest(binary)[:12], installedBinaryName())
	if err != nil || retained != want {
		t.Fatalf("retained installer = %q, %v, want %q", retained, err, want)
	}
	assertStageFile(t, retained, binary)
	if same, err := materializeInstaller(root, source); err != nil || same != retained {
		t.Fatalf("repeat = %q, %v", same, err)
	}
	tampered := append([]byte(nil), binary...)
	tampered[0] ^= 1
	if err := os.WriteFile(retained, tampered, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := materializeInstaller(root, source); err == nil {
		t.Fatal("reused a corrupt installer")
	}
	assertStageFile(t, retained, tampered)
}
