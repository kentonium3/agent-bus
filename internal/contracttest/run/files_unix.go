//go:build unix

package run

import "os"

func chmodFixture(file *os.File, mode os.FileMode) error {
	return file.Chmod(mode)
}
