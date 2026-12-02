package platform

import (
	"io/fs"
	"path/filepath"
	"strings"
)

// PublishUserFile atomically replaces a regular file in an existing user-owned
// directory. The file is owner-only. Directory permissions are left intact.
func PublishUserFile(dir, name string, data []byte) error {
	if dir == "" || !validPointerName(name) || strings.ContainsAny(name, "/\\\x00") {
		return fs.ErrInvalid
	}
	return publishUserFile(filepath.Clean(dir), name, data)
}
