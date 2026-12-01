//go:build !windows

package run

import (
	"errors"
	"io"
	"os"
	"time"
)

func terminateStallHelper(pid int, conn io.Reader, _ time.Time) error {
	helper, err := os.FindProcess(pid)
	if err != nil {
		return errors.New("cannot open stall helper process")
	}
	defer helper.Release()
	if err := helper.Kill(); err != nil {
		return errors.New("cannot terminate stall helper")
	}
	var one [1]byte
	if n, err := conn.Read(one[:]); n != 0 || err != io.EOF {
		return errors.New("stall helper termination did not produce EOF")
	}
	return nil
}
