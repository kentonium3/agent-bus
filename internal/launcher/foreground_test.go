package launcher

import (
	"errors"
	"os"
	"runtime"
	"strconv"
	"testing"
	"time"
)

// Risk guarded: a reused pid or a reboot must read as absent, and a failed
// probe as unknown, or a stale journal could release or adopt the wrong process.
func TestProviderIdentityMismatch(t *testing.T) {
	previousBoot, previousStart := readBootID, readProcessStart
	t.Cleanup(func() { readBootID, readProcessStart = previousBoot, previousStart })
	const bootA, bootB = "aaaaaaaa-0000-0000-0000-000000000000", "bbbbbbbb-0000-0000-0000-000000000000"
	boot, start, startErr := bootA, "100", error(nil)
	readBootID = func() (string, error) { return boot, nil }
	readProcessStart = func(int) (string, error) { return start, startErr }
	identity := ProcessIdentity{PID: 7, Start: "100", Boot: bootA}
	check := func(name string, want Observation) {
		t.Helper()
		if got := identity.Probe(); got != want {
			t.Errorf("%s = %s, want %s", name, got, want)
		}
	}
	check("matching identity", Alive)
	start = "101"
	check("reused pid", Absent)
	start, boot = "100", bootB
	if bootIDExact {
		check("another boot", Absent)
	} else { // A wall-clock boot id drifts; the matching start stamp decides.
		check("drifted boot id, same process", Alive)
	}
	boot, startErr = bootA, errNoProcess
	check("no such pid", Absent)
	startErr = errors.New("access denied")
	check("denied probe", Unknown)
	identity.Start = ""
	check("journal without an identity", Unknown)
}

// Risk guarded (round 5, F4): "another boot proves absence" is contracted on
// every system the seat vectors run on. An id taken from the wall clock drifts
// and can prove nothing, so Linux and macOS must each name the boot exactly:
// the same value on every read, and never a clock reading.
func TestBootIdentityIsExact(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "darwin" {
		t.Skip("this system has no exact boot id; the start stamp or the terminal decides")
	}
	const anotherBoot = "00000000-0000-0000-0000-000000000000"
	first, err := systemBootID()
	second, _ := systemBootID()
	_, clock := strconv.ParseInt(first, 10, 64)
	if err != nil || first == "" || first != second || clock == nil || !bootIDExact || !comparableBoot(first) || !Rebooted(anotherBoot) || Rebooted(first) {
		t.Fatalf("boot id %q then %q (%v), exact %v, another boot proves a reboot %v", first, second, err, bootIDExact, Rebooted(anotherBoot))
	}
}

// Risk guarded (round 6): a journal written before the boot id became the
// kernel's boot session id carries a boot time in seconds. It is in another
// format, not from another boot, so it must prove nothing: the start stamp
// decides, and a live provider must never read as absent after an upgrade.
func TestOldFormatBootIDProvesNothing(t *testing.T) {
	previousBoot, previousStart := readBootID, readProcessStart
	t.Cleanup(func() { readBootID, readProcessStart = previousBoot, previousStart })
	readBootID = func() (string, error) { return "11111111-2222-3333-4444-555555555555", nil }
	readProcessStart = func(int) (string, error) { return "100", nil }
	const seconds = "1766400000"
	if got := (ProcessIdentity{PID: 7, Start: "100", Boot: seconds}).Probe(); got != Alive {
		t.Errorf("live provider under an old-format boot id = %s, want %s", got, Alive)
	}
	if got := (ProcessIdentity{PID: 7, Start: "99", Boot: seconds}).Probe(); got != Absent {
		t.Errorf("reused pid under an old-format boot id = %s, want %s", got, Absent)
	}
	if Rebooted(seconds) {
		t.Error("an old-format boot id proved a reboot")
	}
	another := "99999999-2222-3333-4444-555555555555"
	if got := (ProcessIdentity{PID: 7, Start: "100", Boot: another}).Probe(); bootIDExact && (got != Absent || !Rebooted(another)) {
		t.Errorf("another boot = %s, rebooted %v", got, Rebooted(another))
	}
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
	if Interactive(null) || Interactive(regular) || Interactive(nil) {
		t.Fatal("a redirect to the null device or a file read as a terminal")
	}
	launch := Launch{ID: "l-00000000000000000000000001", Program: "/bin/sh", Directory: dir, Args: []string{"-c", "echo inherited; exec sleep 30"}}
	provider, err := StartForeground(launch, null, regular, regular)
	if err != nil {
		t.Fatal(err)
	}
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
	// terminate is the step after Stop's first check: the pid can change hands
	// there, so it must verify again while it holds the process.
	if stale.Stop() != Absent || terminate(stale) == nil || identity.Probe() != Alive {
		t.Fatal("a mismatched identity stopped the live process")
	}
	systemStart := readProcessStart
	readProcessStart = func(int) (string, error) { return "", errors.New("access denied") }
	denied, refused := identity.Stop(), terminate(identity)
	readProcessStart = systemStart
	if denied != Unknown || refused == nil || identity.Probe() != Alive {
		t.Fatalf("a denied probe stopped the live process: %s, %v", denied, refused)
	}
	want := Absent
	if runtime.GOOS != "linux" { // No stable handle: nothing is signalled.
		want = Unknown
	}
	if got := identity.Stop(); got != want {
		t.Fatalf("stop of the verified provider = %s, want %s", got, want)
	}
	provider.Abort()
	if out, _ := os.ReadFile(dir + "/out"); string(out) != "inherited\n" {
		t.Fatalf("provider output = %q", out)
	}
}

// Risk guarded: a provider that cannot be identified must not be left running,
// because no journal could ever name it or let a stop reach it.
func TestForegroundUnidentifiedProviderIsEnded(t *testing.T) {
	needNativeShell(t)
	systemStart := readProcessStart
	t.Cleanup(func() { readProcessStart = systemStart })
	readProcessStart = func(int) (string, error) { return "", errors.New("access denied") }
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	launch := Launch{ID: "l-00000000000000000000000001", Program: "/bin/sh", Directory: t.TempDir(), Args: []string{"-c", "exec sleep 30"}}
	provider, err := StartForeground(launch, null, null, null)
	if err == nil || provider == nil || provider.cmd.ProcessState == nil {
		t.Fatalf("provider = %+v, %v", provider, err)
	}
}
