// Package fixture provides process, HTTP and stopped-store helpers for contract tests.
package fixture

import (
	"errors"
	"os/exec"
	"time"
)

// StartServer starts a managed child and keeps stdin open until it exits.
func StartServer(child *exec.Cmd, done chan struct{}, direct bool) error {
	// Keep stdin open for the server's lifetime.
	stdin, err := child.StdinPipe()
	if err != nil {
		return errors.New("cannot open server stdin")
	}
	if err := startManagedServer(child, done, direct); err != nil {
		stdin.Close()
		return errors.New("cannot start server")
	}
	return nil
}

func waitServer(child *exec.Cmd, done chan struct{}) {
	_ = child.Wait()
	close(done)
}

func startChild(child *exec.Cmd, done chan struct{}) error {
	if err := child.Start(); err != nil {
		return err
	}
	go waitServer(child, done)
	return nil
}

func GracefulStop(send func() error, kill func(), done <-chan struct{}, grace time.Duration) error {
	select {
	case <-done:
		return nil
	default:
	}
	if send() == nil {
		timer := time.NewTimer(grace)
		defer timer.Stop()
		select {
		case <-done:
			return nil
		case <-timer.C:
		}
	}
	kill()
	return errors.New("server_stop: graceful stop failed; fell back to kill")
}

func killChild(child *exec.Cmd, done chan struct{}) {
	select {
	case <-done:
	default:
		_ = child.Process.Kill()
		<-done
	}
}
