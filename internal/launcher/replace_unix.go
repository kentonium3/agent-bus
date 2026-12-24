//go:build !windows

package launcher

import "syscall"

func replaceProcess(path string, argv, env []string) (int, error) {
	return 1, syscall.Exec(path, append([]string{path}, argv...), env)
}
