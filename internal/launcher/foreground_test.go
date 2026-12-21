package launcher

import (
	"errors"
	"os"
	"testing"
	"time"
)

// Risk guarded: a reused pid or a reboot must read as absent, and a failed
// probe as unknown, or a stale journal could release or adopt the wrong process.
func TestProviderIdentityMismatch(t *testing.T) {
	previousBoot, previousStart := readBootID, readProcessStart
	t.Cleanup(func() { readBootID, readProcessStart = previousBoot, previousStart })
	boot, start, startErr := "boot-a", "100", error(nil)
	readBootID = func() (string, error) { return boot, nil }
	readProcessStart = func(int) (string, error) { return start, startErr }
	identity := ProcessIdentity{PID: 7, Start: "100", Boot: "boot-a"}
	check := func(name string, want Observation) {
		t.Helper()
		if got := identity.Probe(); got != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
	check("matching identity", Alive)
	start = "101"
	check("reused pid", Absent)
	start, boot = "100", "boot-b"
	check("another boot", Absent)
	boot, startErr = "boot-a", errNoProcess
	check("no such pid", Absent)
	startErr = errors.New("access denied")
	check("denied probe", Unknown)
	identity.Start = ""
	check("journal without an identity", Unknown)
}

// Risk guarded: the provider must run on the caller's own handles and stay
// identifiable and stoppable by its identity alone, never by its launcher.
func TestForegroundIdentityAndVerifiedStop(t *testing.T) {
	needNativeShell(t)
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	dir := t.TempDir()
	regular, err := os.Create(dir + "/out")
	if err != nil {
		t.Fatal(err)
	}
	defer regular.Close()
	if !Interactive(null) || Interactive(null, regular) {
		t.Fatal("terminal detection misread a character device or a redirected stream")
	}
	launch := Launch{ID: "l-00000000000000000000000001", Program: "/bin/sh", Directory: dir, Args: []string{"-c", "echo inherited; exec sleep 30"}}
	provider, err := StartForeground(launch, null, regular, regular)
	if err != nil {
		t.Fatal(err)
	}
	go provider.Wait()
	for range 100 { // The shell writes before it becomes the long-lived process.
		if out, _ := os.ReadFile(dir + "/out"); len(out) != 0 {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	identity := provider.Identity
	if identity.Probe() != Alive {
		t.Fatalf("running provider = %s (%+v)", identity.Probe(), identity)
	}
	stale := identity
	stale.Start += "0"
	if stale.Stop() != Absent || identity.Probe() != Alive {
		t.Fatal("a mismatched identity stopped the live process")
	}
	if identity.Stop() != Absent {
		t.Fatal("the verified provider did not stop")
	}
	if out, _ := os.ReadFile(dir + "/out"); string(out) != "inherited\n" {
		t.Fatalf("provider output = %q", out)
	}
}
