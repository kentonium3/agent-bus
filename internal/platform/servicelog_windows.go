package platform

import (
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

var serviceLogCap int64 = 8 << 20

type serviceLog struct {
	file     *os.File
	size     int64
	noRotate bool
}

func ServiceLog(exe string, stderr *os.File, root string) (io.Writer, func() error) {
	keep := func() error { return nil }
	exe = filepath.Clean(exe)
	current := filepath.Dir(exe)
	kind, _ := windows.GetFileType(windows.Handle(stderr.Fd()))
	if kind == windows.FILE_TYPE_PIPE || kind == windows.FILE_TYPE_DISK ||
		!filepath.IsAbs(exe) || !strings.EqualFold(filepath.Base(exe), "agent-bus.exe") ||
		!strings.EqualFold(filepath.Base(current), "current") {
		return stderr, keep
	}
	install, err := VerifiedPath(filepath.Dir(current))
	if err != nil || CheckOwnerOnly(install) != nil {
		return stderr, keep
	}
	dir := filepath.Join(install, "logs")
	if err := CreateOwnerOnlyDir(dir); err != nil {
		info, statErr := os.Lstat(dir)
		if !os.IsExist(err) || statErr != nil || !info.IsDir() || CheckOwnerOnly(dir) != nil {
			return stderr, keep
		}
	}
	path := filepath.Join(dir, "agent-bus-controller-"+Sha12(ContractPathFor(root, true))+".log")
	file, err := openOwnerOnlyAppend(path)
	if os.IsNotExist(err) {
		file, err = CreateOwnerOnly(path)
	}
	info, statErr := file.Stat()
	if err != nil || statErr != nil || MatchOwnerPath(path, info) != nil {
		file.Close()
		return stderr, keep
	}
	w := &serviceLog{file: file, size: info.Size()}
	return w, func() error { return w.file.Close() }
}

func (w *serviceLog) Write(p []byte) (int, error) {
	if w.file != nil && !w.noRotate && w.size+int64(len(p)) > serviceLogCap {
		path := w.file.Name()
		w.file.Close()
		if renamed, _ := replaceOpenFile(path, path+".1", filepath.Dir(path)); renamed {
			w.file, _ = CreateOwnerOnly(path)
			w.size = 0
		} else {
			w.file, _ = openOwnerOnlyAppend(path)
			w.noRotate = true
		}
	}
	n, err := w.file.Write(p)
	w.size += int64(n)
	w.noRotate = w.noRotate || err != nil
	return len(p), nil
}
