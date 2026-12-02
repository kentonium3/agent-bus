package service

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"testing"
)

func setLingerFixture(t *testing.T, accounts string) {
	t.Helper()
	dir, passwd := lingerDir, lingerPasswd
	lingerDir = t.TempDir()
	lingerPasswd = filepath.Join(lingerDir, "passwd")
	t.Cleanup(func() { lingerDir, lingerPasswd = dir, passwd })
	if err := os.WriteFile(lingerPasswd, []byte(accounts), 0600); err != nil {
		t.Fatal("write temporary account file")
	}
}

func TestLinger(t *testing.T) {
	if runtime.GOOS != "linux" {
		if info, err := Linger(); err != nil || info != nil {
			t.Fatal("linger should be omitted outside Linux")
		}
		return
	}
	const name = "fixture-account"
	setLingerFixture(t, name+":x:"+strconv.Itoa(os.Getuid())+":1000::/:/bin/sh\n")
	checkJSON := func(want string) {
		t.Helper()
		info, err := Linger()
		if err != nil || info == nil {
			t.Fatal("expected a known linger status")
		}
		raw, err := json.Marshal(info)
		if err != nil || string(raw) != want {
			t.Fatal("linger JSON should contain exactly the enabled flag and enable command")
		}
	}
	checkJSON(`{"enabled":false,"command":"loginctl enable-linger fixture-account"}`)
	if err := os.WriteFile(filepath.Join(lingerDir, name), nil, 0600); err != nil {
		t.Fatal("write temporary linger marker")
	}
	checkJSON(`{"enabled":true,"command":"loginctl enable-linger fixture-account"}`)
}

func TestLingerDirectoryBackedAccount(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("linger is Linux-only")
	}
	// A directory-backed account has no matching row in the local account file.
	setLingerFixture(t, "other-account:x:"+strconv.Itoa(os.Getuid()+1)+":1000::/:/bin/sh\n")
	info, err := Linger()
	if err != nil || info != nil {
		t.Fatal("an unmapped UID should omit linger without an error")
	}
	raw, err := json.Marshal(struct {
		Linger *LingerInfo `json:"linger,omitempty"`
	}{Linger: info})
	if err != nil || string(raw) != "{}" {
		t.Fatal("the response should omit linger for an unmapped UID")
	}
}

func TestLingerIgnoresUserEnvironmentForUnmappedUID(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("linger is Linux-only")
	}
	t.Setenv("USER", leakMarker)
	setLingerFixture(t, "")
	if err := os.WriteFile(filepath.Join(lingerDir, leakMarker), nil, 0600); err != nil {
		t.Fatal("write temporary linger marker")
	}
	if info, err := Linger(); err != nil || info != nil {
		t.Fatal("an unmapped UID should omit linger even with USER and a matching marker")
	}
}
