package launcher

import (
	"errors"
	"os"
	"os/exec"
)

func replaceProcess(path string, argv, env []string) (int, error) {
	cmd := exec.Command(path, argv...)
	cmd.Env, cmd.Stdin, cmd.Stdout, cmd.Stderr = env, os.Stdin, os.Stdout, os.Stderr
	var exit *exec.ExitError
	if err := cmd.Run(); err != nil && !errors.As(err, &exit) {
		return 1, err
	}
	return cmd.ProcessState.ExitCode(), nil
}
