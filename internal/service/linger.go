package service

import (
	"bufio"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

var (
	lingerDir        = "/var/lib/systemd/linger"
	lingerPasswd     = "/etc/passwd"
	errLingerAccount = errors.New("could not verify account for linger")
)

type LingerInfo struct {
	Enabled bool   `json:"enabled"`
	Command string `json:"command"`
}

// Linger returns nil when the response should omit linger.
func Linger() (*LingerInfo, error) {
	if runtime.GOOS != "linux" {
		return nil, nil
	}
	return linger()
}

func linger() (*LingerInfo, error) {
	name, err := lingerAccount(strconv.Itoa(os.Getuid()))
	if err != nil {
		return nil, err
	}
	if name == "" {
		return nil, nil
	}
	_, err = os.Stat(filepath.Join(lingerDir, name))
	if err != nil && !os.IsNotExist(err) {
		return nil, errors.New("could not check linger status")
	}
	return &LingerInfo{Enabled: err == nil, Command: "loginctl enable-linger " + name}, nil
}

// Verify the UID against the local account file. os/user can cache a name
// taken from the environment when the UID has no account entry.
func lingerAccount(uid string) (string, error) {
	f, err := os.Open(lingerPasswd)
	if err != nil {
		return "", errLingerAccount
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		fields := strings.SplitN(scanner.Text(), ":", 7)
		if len(fields) == 7 && fields[2] == uid {
			name := fields[0]
			if filepath.IsLocal(name) && name != "." && filepath.Base(name) == name {
				return name, nil
			}
			return "", errLingerAccount
		}
	}
	if scanner.Err() != nil {
		return "", errLingerAccount
	}
	return "", nil
}
