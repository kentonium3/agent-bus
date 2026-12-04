//go:build unix || windows

package platform

import "io"

// ReadOwnerFile reads the whole file after an owner-only open.
func ReadOwnerFile(path string) ([]byte, error) {
	file, err := OpenOwnerOnly(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(file)
}
