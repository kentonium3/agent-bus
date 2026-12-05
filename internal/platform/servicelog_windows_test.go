//go:build windows

package platform

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows"
)

const testServiceRoot = `C:\a bus`

func controllerLogFixture(t *testing.T) (exe, path string) {
	t.Helper()
	base, err := filepath.EvalSymlinks(t.TempDir())
	requireServiceLogOK(t, err)
	install := filepath.Join(base, "install")
	requireServiceLogOK(t, CreateOwnerOnlyDir(install))
	name := "agent-bus-controller-" + Sha12(ContractPathFor(testServiceRoot, true)) + ".log"
	return filepath.Join(install, "current", "agent-bus.exe"), filepath.Join(install, "logs", name)
}

func TestWindowsServiceLogSelection(t *testing.T) {
	pipe, pipeWriter, err := os.Pipe()
	requireServiceLogOK(t, err)
	defer pipe.Close()
	defer pipeWriter.Close()
	disk, err := os.CreateTemp(t.TempDir(), "stderr")
	requireServiceLogOK(t, err)
	defer disk.Close()
	nul, err := os.OpenFile("NUL", os.O_WRONLY, 0)
	requireServiceLogOK(t, err)
	defer nul.Close()
	invalid, err := os.CreateTemp(t.TempDir(), "closed")
	requireServiceLogOK(t, err)
	requireServiceLogOK(t, invalid.Close())

	for _, tc := range []struct {
		name, layout string
		stderr       *os.File
		file         bool
	}{
		{"invalid", `current\agent-bus.exe`, invalid, true},
		{"nul and mixed case", `CuRrEnT\AGENT-BUS.EXE`, nul, true},
		{"pipe", `current\agent-bus.exe`, pipeWriter, false},
		{"disk", `current\agent-bus.exe`, disk, false},
		{"release", `releases\x\agent-bus.exe`, invalid, false},
		{"wrong name", `current\something.exe`, invalid, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			exe, path := controllerLogFixture(t)
			exe = filepath.Join(filepath.Dir(filepath.Dir(exe)), tc.layout)
			writer, closeLog := ServiceLog(exe, tc.stderr, testServiceRoot)
			defer closeLog()
			if (writer != tc.stderr) != tc.file {
				t.Fatalf("file selected = %t, want %t", writer != tc.stderr, tc.file)
			}
			if tc.file {
				requireServiceLogOK(t, CheckOwnerOnly(filepath.Dir(path)))
				requireServiceLogOK(t, CheckOwnerOnly(path))
			} else if _, err := os.Lstat(filepath.Dir(path)); !os.IsNotExist(err) {
				t.Fatalf("fallback touched the logs directory: %v", err)
			}
		})
	}
}

func TestWindowsServiceLogRejectsUnsafePaths(t *testing.T) {
	for _, kind := range []string{"logs junction", "log junction", "log directory", "backup directory"} {
		t.Run(kind, func(t *testing.T) {
			exe, path := controllerLogFixture(t)
			logs := filepath.Dir(path)
			install := filepath.Dir(logs)
			target := filepath.Join(install, "releases", "safe")
			requireServiceLogOK(t, CreateOwnerOnlyDir(filepath.Dir(target)))
			requireServiceLogOK(t, CreateOwnerOnlyDir(target))
			if kind == "logs junction" {
				requireServiceLogOK(t, SwapPointer(install, "logs", filepath.Join("releases", "safe")))
			} else {
				requireServiceLogOK(t, CreateOwnerOnlyDir(logs))
				switch kind {
				case "log junction":
					target = filepath.Join(logs, "target")
					requireServiceLogOK(t, CreateOwnerOnlyDir(target))
					requireServiceLogOK(t, SwapPointer(logs, filepath.Base(path), "target"))
				case "log directory":
					requireServiceLogOK(t, CreateOwnerOnlyDir(path))
				case "backup directory":
					requireServiceLogOK(t, CreateOwnerOnlyDir(path+".1"))
				}
			}
			if kind == "backup directory" {
				lowerServiceLogCap(t)
				writer, closeLog := ServiceLog(exe, nil, testServiceRoot)
				requireServiceLogWrite(t, writer, "first\n")
				requireServiceLogWrite(t, writer, "second\n")
				requireServiceLogOK(t, closeLog())
				requireServiceLogContents(t, path, "first\nsecond\n")
				return
			}
			writer, closeLog := ServiceLog(exe, nil, testServiceRoot)
			defer closeLog()
			if writer != (*os.File)(nil) {
				t.Fatal("unsafe location selected")
			}
			entries, err := os.ReadDir(target)
			if err != nil || len(entries) != 0 {
				t.Fatalf("unsafe target was modified: entries=%d, err=%v", len(entries), err)
			}
		})
	}
}

func TestWindowsServiceLogRotation(t *testing.T) {
	for _, shareDelete := range []bool{true, false} {
		name := "rotation allowed"
		if !shareDelete {
			name = "rotation blocked"
		}
		t.Run(name, func(t *testing.T) {
			lowerServiceLogCap(t)
			exe, path := controllerLogFixture(t)
			writer, closeLog := ServiceLog(exe, nil, testServiceRoot)
			requireServiceLogWrite(t, writer, "first\n")
			requireServiceLogOK(t, closeLog())
			share := uint32(windows.FILE_SHARE_READ | windows.FILE_SHARE_WRITE)
			if shareDelete {
				share = shareReplace
			}
			reader, err := openOwnerOnly(path, windows.GENERIC_READ, share, false)
			requireServiceLogOK(t, err)
			defer reader.Close()

			// Reopen to prove size is seeded at open, and the file is append-only.
			writer, closeLog = ServiceLog(exe, nil, testServiceRoot)
			defer closeLog()
			requireServiceLogWrite(t, writer, "second\n")
			if shareDelete {
				requireServiceLogContents(t, path, "second\n")
				requireServiceLogContents(t, path+".1", "first\n")
				requireServiceLogWrite(t, writer, "third\n")
				requireServiceLogContents(t, path, "third\n")
				requireServiceLogContents(t, path+".1", "second\n")
			} else {
				requireServiceLogContents(t, path, "first\nsecond\n")
				requireServiceLogOK(t, reader.Close())
				requireServiceLogWrite(t, writer, "third\n")
				requireServiceLogContents(t, path, "first\nsecond\nthird\n")
				if _, err := os.Lstat(path + ".1"); !os.IsNotExist(err) {
					t.Fatalf("rotation retried after failed rename: %v", err)
				}
			}
		})
	}
}

func TestWindowsServiceLogLatchesAfterFailedCreate(t *testing.T) {
	lowerServiceLogCap(t)
	exe, path := controllerLogFixture(t)
	writer, closeLog := ServiceLog(exe, nil, testServiceRoot)
	defer closeLog()
	requireServiceLogWrite(t, writer, "first\n")

	original := flushReplacement
	t.Cleanup(func() { flushReplacement = original })
	attempts := 0
	flushReplacement = func(handle windows.Handle) error {
		attempts++
		// Plant a regular file after the rename so the exclusive create fails.
		plant, err := CreateOwnerOnly(path)
		requireServiceLogOK(t, err)
		requireServiceLogOK(t, plant.Close())
		return original(handle)
	}
	requireServiceLogWrite(t, writer, "second\n")
	requireServiceLogContents(t, path, "")
	requireServiceLogOK(t, os.Remove(path))
	requireServiceLogWrite(t, writer, "third\n")
	if attempts != 1 {
		t.Fatalf("create attempts = %d, want 1", attempts)
	}
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("create retried after it failed: %v", err)
	}
	requireServiceLogContents(t, path+".1", "first\n")
	if err := closeLog(); !errors.Is(err, os.ErrInvalid) {
		t.Fatalf("close after failed create = %v, want invalid file", err)
	}
}

func lowerServiceLogCap(t *testing.T) {
	t.Helper()
	old := serviceLogCap
	serviceLogCap = 7
	t.Cleanup(func() { serviceLogCap = old })
}

func requireServiceLogWrite(t *testing.T, writer io.Writer, text string) {
	t.Helper()
	if writer == (*os.File)(nil) {
		t.Fatal("controller log was not selected")
	}
	if n, err := io.WriteString(writer, text); n != len(text) || err != nil {
		t.Fatalf("log write = %d, %v", n, err)
	}
}

func requireServiceLogContents(t *testing.T, path, want string) {
	t.Helper()
	requireServiceLogOK(t, CheckOwnerOnly(path))
	got, err := ReadFile(path)
	requireServiceLogOK(t, err)
	if string(got) != want {
		t.Fatalf("log contents = %q, want %q", got, want)
	}
}

func requireServiceLogOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
