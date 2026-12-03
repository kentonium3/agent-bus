//go:build windows

package platform

import (
	"encoding/binary"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

var flushPointer = windows.FlushFileBuffers

func syncReleaseFile(path string) error {
	file, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	defer file.Close()
	return file.Sync()
}

func publishDir(staging, final string) error { return publishNew(staging, final) }

func swapPointer(root, path, temp, target string) error {
	target, err := filepath.Abs(filepath.Join(root, target))
	if err != nil {
		return err
	}
	data, err := junctionData(target)
	if err != nil {
		return err
	}
	file, err := openJunction(path)
	if errors.Is(err, fs.ErrNotExist) {
		return publishJunction(temp, path, data)
	}
	if err != nil {
		return err
	}
	defer file.Close()
	handle := windows.Handle(file.Fd())
	if err := checkJunction(handle); err != nil {
		return &os.PathError{Op: "check junction", Path: path, Err: err}
	}
	return setJunction(file, data, true)
}

func openJunction(path string) (*os.File, error) {
	return openWindowsObject(path, windows.GENERIC_WRITE, shareReplace)
}

func publishJunction(temp, path string, data []byte) error {
	if err := CreateOwnerOnlyDir(temp); err != nil {
		return err
	}
	defer os.Remove(temp)
	file, err := openJunction(temp)
	if err != nil {
		return err
	}
	defer file.Close()
	err = setJunction(file, data, false)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return publishNew(temp, path)
}

// CheckPointerOwnerOnly checks the DACL of the junction itself.
func CheckPointerOwnerOnly(path string) error {
	_, err := inspectRepairHandle(path, nil, checkJunction)
	return err
}

// RepairPointerOwnerOnly repairs the verified junction without following it.
func RepairPointerOwnerOnly(path string, before os.FileInfo) (bool, error) {
	return inspectRepairHandle(path, before, checkJunction)
}

func checkJunction(handle windows.Handle) error {
	var data [windows.MAXIMUM_REPARSE_DATA_BUFFER_SIZE]byte
	var size uint32
	if err := windows.DeviceIoControl(handle, windows.FSCTL_GET_REPARSE_POINT, nil, 0, &data[0], uint32(len(data)), &size, nil); err != nil {
		return err
	}
	if size < 8 || binary.LittleEndian.Uint32(data[:]) != windows.IO_REPARSE_TAG_MOUNT_POINT {
		return fs.ErrInvalid
	}
	return nil
}

func setJunction(file *os.File, data []byte, published bool) error {
	handle := windows.Handle(file.Fd())
	var size uint32
	if err := windows.DeviceIoControl(handle, windows.FSCTL_SET_REPARSE_POINT, &data[0], uint32(len(data)), nil, 0, &size, nil); err != nil {
		return &os.PathError{Op: "set junction", Path: file.Name(), Err: err}
	}
	if err := flushPointer(handle); err != nil {
		cause := &os.PathError{Op: "flush junction", Path: file.Name(), Err: err}
		if published {
			return &PublishedUnconfirmed{Err: cause}
		}
		return cause
	}
	return nil
}

func junctionData(target string) ([]byte, error) {
	const ntPrefix = `\??\`
	var substitute string
	if path, ok := strings.CutPrefix(target, `\\?\`); ok {
		substitute = ntPrefix + path
	} else if path, ok := strings.CutPrefix(target, `\\`); ok {
		substitute = ntPrefix + `UNC\` + path
	} else {
		substitute = ntPrefix + target
	}
	subName, err := windows.UTF16FromString(substitute)
	if err != nil {
		return nil, err
	}
	printName, err := windows.UTF16FromString(target)
	if err != nil {
		return nil, err
	}

	// The offsets are in bytes from the start of the path buffer. Lengths
	// exclude each NUL terminator, which is still included in the buffer.
	const headerSize = 16
	printOffset := 2 * len(subName)
	length := headerSize + printOffset + 2*len(printName)
	if length > windows.MAXIMUM_REPARSE_DATA_BUFFER_SIZE {
		return nil, fs.ErrInvalid
	}
	data := make([]byte, length)
	binary.LittleEndian.PutUint32(data[0:], windows.IO_REPARSE_TAG_MOUNT_POINT)
	binary.LittleEndian.PutUint16(data[4:], uint16(length-8))
	binary.LittleEndian.PutUint16(data[10:], uint16(printOffset-2))
	binary.LittleEndian.PutUint16(data[12:], uint16(printOffset))
	binary.LittleEndian.PutUint16(data[14:], uint16(2*(len(printName)-1)))
	for i, unit := range subName {
		binary.LittleEndian.PutUint16(data[headerSize+2*i:], unit)
	}
	for i, unit := range printName {
		binary.LittleEndian.PutUint16(data[headerSize+printOffset+2*i:], unit)
	}
	return data, nil
}
