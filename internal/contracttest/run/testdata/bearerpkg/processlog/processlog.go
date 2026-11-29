// Package processlog records the lifetimes of synthetic bearer test processes.
package processlog

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const ReapDelay = 500 * time.Millisecond

type Record struct {
	Kind         string `json:"kind"`
	Conversation string `json:"conversation"`
	PID          int    `json:"pid"`
	Start        int64  `json:"start_ns"`
	Exit         int64  `json:"exit_ns"`
}

// Running checks whether a Linux process has yet to exit, including sleeping
// processes and excluding zombies. An unreadable status is not evidence of life.
func Running(pid int) bool {
	stat, err := os.ReadFile(filepath.Join("/proc", strconv.Itoa(pid), "stat"))
	// The command name can contain spaces and parentheses.
	end := bytes.LastIndexByte(stat, ')')
	if err != nil || end < 0 || end+2 >= len(stat) {
		return false
	}
	state := stat[end+2]
	return state != 'Z' && state != 'X' && state != 'x'
}

// BesideExecutable resolves a build-time path, which may be relocatable so the
// test can give each trial a clean directory without rebuilding the binary.
func BesideExecutable(path string) string {
	if path == "" || filepath.IsAbs(path) {
		return path
	}
	executable, err := os.Executable()
	if err != nil {
		panic("cannot locate test executable")
	}
	return filepath.Join(filepath.Dir(executable), path)
}

func Armed(dir string) bool {
	if dir == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(dir, "rejoins"))
	return err == nil
}

func Marker(dir, phase, conversation string) string {
	return filepath.Join(dir, fmt.Sprintf("%s-%x", phase, sha256.Sum256([]byte(conversation))))
}

func Wait(ready func() bool) bool {
	deadline := time.Now().Add(3 * time.Second)
	for !ready() {
		if !time.Now().Before(deadline) {
			return false
		}
		time.Sleep(time.Millisecond)
	}
	return true
}

func Barrier(dir, conversation string) error {
	own := Marker(dir, "join", conversation)
	if err := os.WriteFile(own, nil, 0600); err != nil {
		return err
	}
	Wait(func() bool {
		entries, _ := os.ReadDir(dir)
		for _, entry := range entries {
			if strings.HasPrefix(entry.Name(), "join-") && entry.Name() != filepath.Base(own) {
				return true
			}
		}
		return false
	})
	return nil
}

func Append(dir string, armed bool, record Record) error {
	if dir == "" {
		return nil
	}
	name := "setup-processes.jsonl"
	if armed {
		name = "processes.jsonl"
	}
	f, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	data, err := json.Marshal(record)
	if err != nil {
		return err
	}
	_, err = f.Write(append(data, '\n'))
	return err
}
