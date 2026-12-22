package launcher

import (
	"os"
	"strconv"
	"testing"

	"golang.org/x/sys/unix"
)

// Risk guarded: only a real terminal on every handle may count as attended.
// The null device is a character device too, and it must not pass on either side.
func TestInteractiveNeedsRealTerminal(t *testing.T) {
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		t.Skip("no pseudo-terminal device:", err)
	}
	defer master.Close()
	number, err := unix.IoctlGetInt(int(master.Fd()), unix.TIOCGPTN)
	if err == nil {
		err = unix.IoctlSetPointerInt(int(master.Fd()), unix.TIOCSPTLCK, 0)
	}
	if err != nil {
		t.Fatal(err)
	}
	terminal, err := os.OpenFile("/dev/pts/"+strconv.Itoa(number), os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer terminal.Close()
	null, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer null.Close()
	if !Interactive(terminal, terminal) {
		t.Fatal("a pseudo-terminal did not read as a terminal")
	}
	if Interactive(null, terminal) || Interactive(terminal, null) {
		t.Fatal("null input or null output read as a terminal")
	}
}
