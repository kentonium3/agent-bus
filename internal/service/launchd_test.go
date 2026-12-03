package service

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

const launchTarget = "gui/123/" + testUnitName

func TestLaunchdStates(t *testing.T) {
	for _, tc := range []struct {
		name, print string
		exit        int
		want        Status
	}{
		{"running", "\tstate = running\n\tpid = 42", 0, Status{Active, 42}},
		{"throttled", "\tstate = waiting\n\tlast exit code = 3", 0, Status{State: Activating}},
		{"clean exit", "\tstate = not running\n\tlast exit code = 0", 0, Status{State: Inactive}},
		{"never exited", "\tstate = not running\n\tlast exit code = (never exited)", 0, Status{State: Inactive}},
		{"no exit evidence", "\tstate = waiting", 0, Status{State: Unknown}},
		{"not loaded", "", 113, Status{State: Absent}},
		{"garbage", "unrecognized output", 0, Status{State: Unknown}},
		{"malformed pid", "\tstate = running\n\tpid = invalid", 0, Status{State: Unknown}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := fakeManager(t, "darwin", runnerStep{[]string{"print", launchTarget}, tc.print + "\n" + leakMarker, tc.exit})
			if got, err := m.Active(context.Background(), testUnitName); err != nil || got != tc.want {
				t.Fatalf("status = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestLaunchdPlistReadbackAndRemoval(t *testing.T) {
	u := managerUnit(t)
	u.BusRoot = filepath.Join(u.InstallRoot, "bus & space")
	content, err := Render("darwin", u)
	if err != nil {
		t.Fatal("could not render plist fixture")
	}
	m := fakeManager(t, "darwin",
		runnerStep{[]string{"print", "gui/123"}, leakMarker, 0},
		runnerStep{[]string{"print", "gui/123"}, leakMarker, 1},
		runnerStep{[]string{"print", launchTarget}, launchdJob(u), 0},
		runnerStep{[]string{"bootout", launchTarget}, "", 0},
		runnerStep{[]string{"print", launchTarget}, "", 113},
		runnerStep{[]string{"bootout", launchTarget}, leakMarker, 113})
	ctx := context.Background()
	if err := m.Available(ctx); err != nil {
		t.Fatal("successful domain probe refused")
	}
	assertManagerRefusal(t, m.Available(ctx), contract.CodeServiceUnavailable,
		map[string]string{"manager": "launchd", "reason": "no_gui_domain"})
	want := filepath.Join(m.(*launchd).home, "Library", "LaunchAgents", u.Name+".plist")
	prepareUnitFileParent(t, want)
	file, err := m.Register(ctx, u, content)
	if err != nil || file != want {
		t.Fatal("plist publication failed")
	}
	assertReadback(t, m, u)
	if err := os.WriteFile(u.Log, []byte("fixture log"), 0600); err != nil {
		t.Fatal("could not write log fixture to service log directory")
	}
	if err := m.Remove(ctx, u.Name, file); err != nil {
		t.Fatal("unloaded job removal failed")
	}
	if _, err := os.Stat(file); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("plist still exists")
	}
	if _, err := os.Stat(u.Log); err != nil {
		t.Fatal("service log was removed")
	}
}

func launchdJob(u Unit) string {
	return launchTarget + " = {\n\tstate = running\n\tprogram = " + u.Exe +
		"\n\targuments = {\n\t\t" + u.Exe + "\n\t\tcontroller\n\t\trun\n\t\t--root\n\t\t" +
		u.BusRoot + "\n\t}\n\tpid = 42\n}\n"
}

func TestLaunchdRegisteredUsesLoadedCommand(t *testing.T) {
	u := managerUnit(t)
	other := u
	other.BusRoot = filepath.Join(u.InstallRoot, "other bus")
	loaded := runnerStep{[]string{"print", launchTarget}, launchdJob(other), 0}
	m := fakeManager(t, "darwin", loaded, loaded).(*launchd)
	file := m.file(u.Name)
	content, err := Render("darwin", u)
	if err != nil || os.MkdirAll(filepath.Dir(file), 0700) != nil || os.WriteFile(file, content, 0600) != nil {
		t.Fatal("could not write matching on-disk plist")
	}
	ctx := context.Background()
	exe, args, err := m.Registered(ctx, u.Name)
	if err != nil || !SameCommand(exe, args, other.Exe, other.BusRoot) || SameCommand(exe, args, u.Exe, u.BusRoot) {
		t.Fatal("ownership readback did not identify the loaded job for another bus")
	}
	if _, err := m.Register(ctx, u, content); err == nil {
		t.Fatal("registration accepted a loaded job for another bus")
	}
	if data, err := os.ReadFile(file); err != nil || !bytes.Equal(data, content) {
		t.Fatal("registration changed the plist for the mismatched job")
	}
}

func TestLaunchdRejectsMalformedProgramArguments(t *testing.T) {
	absent := runnerStep{[]string{"print", launchTarget}, "", 113}
	m := fakeManager(t, "darwin", absent, absent, absent).(*launchd)
	file := m.file(testUnitName)
	if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
		t.Fatal("could not create plist fixture directory")
	}
	for _, entries := range []string{
		"<key>ProgramArguments</key><dict><string>" + leakMarker + "</string></dict>",
		"<string>ProgramArguments</string><array><string>" + leakMarker + "</string></array>",
		"<key>ProgramArguments</key><array><string>/fixture/agent-bus</string></array><key>Program</key><string>" + leakMarker + "</string>",
	} {
		if err := os.WriteFile(file, []byte("<plist><dict>"+entries+"</dict></plist>"), 0600); err != nil {
			t.Fatal("could not write malformed plist fixture")
		}
		exe, args, err := m.Registered(context.Background(), testUnitName)
		if exe != "" || args != nil || err == nil || err.Error() != "launchd command unreadable" {
			t.Fatal("malformed plist returned an unredacted command or error")
		}
	}
}

func TestLaunchdStartStopOrder(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name, print, verb string
		printExit         int
		args              []string
	}{
		{"bootstrap", leakMarker, "bootstrap", 113, []string{"gui/123", "plist"}},
		{"kickstart", "\tstate = not running\n\tlast exit code = 0", "kickstart", 0, []string{launchTarget}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			args := append([]string{tc.verb}, tc.args...)
			if tc.verb == "bootstrap" {
				args[2] = filepath.Join(home, "Library", "LaunchAgents", testUnitName+".plist")
			}
			for _, exit := range []int{0, 7} {
				m := fakeManager(t, "darwin",
					runnerStep{[]string{"enable", launchTarget}, "", 0},
					runnerStep{[]string{"print", launchTarget}, tc.print, tc.printExit},
					runnerStep{args, leakMarker, exit}).(*launchd)
				m.home = home
				assertLaunchdActionExit(t, m.Start(ctx, testUnitName), exit)
			}
		})
	}
	for _, exit := range []int{0, 3, 7, 113} {
		m := fakeManager(t, "darwin",
			runnerStep{[]string{"disable", launchTarget}, "", 0},
			runnerStep{[]string{"bootout", launchTarget}, leakMarker, exit})
		want := exit
		if exit == 3 || exit == 113 {
			want = 0
		}
		assertLaunchdActionExit(t, m.Stop(ctx, testUnitName), want)
	}
}

func TestLaunchdBootoutIOErrorRequiresConfirmedAbsence(t *testing.T) {
	for _, tc := range []struct {
		name string
		code int
	}{
		{"unloaded", 113},
		{"still loaded", 0},
		{"query failed", 7},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := fakeManager(t, "darwin",
				runnerStep{[]string{"disable", launchTarget}, "", 0},
				runnerStep{[]string{"bootout", launchTarget}, leakMarker, 5},
				runnerStep{[]string{"print", launchTarget}, leakMarker, tc.code})
			err := m.Stop(t.Context(), testUnitName)
			if tc.code == 113 {
				if err != nil {
					t.Fatal("bootout did not accept confirmed absence")
				}
			} else if err == nil || err.Error() != "launchctl exit 5" {
				t.Fatal("bootout did not preserve the redacted failure")
			}
		})
	}
}

func TestLaunchdWaitStoppedRequiresUnloadedJob(t *testing.T) {
	bus := serviceRoot(t)
	synctest.Test(t, func(t *testing.T) {
		m := fakeManager(t, "darwin",
			runnerStep{[]string{"disable", launchTarget}, "", 0},
			runnerStep{[]string{"bootout", launchTarget}, "", 0},
			runnerStep{[]string{"print", launchTarget}, "\tstate = exiting\n\tpid = 42", 0},
			runnerStep{[]string{"print", launchTarget}, "\tstate = not running\n\tlast exit code = 0", 0},
			runnerStep{[]string{"print", launchTarget}, "", 113})
		if err := m.Stop(t.Context(), testUnitName); err != nil {
			t.Fatal("could not stop the job")
		}
		got, err := WaitStopped(t.Context(), m, testUnitName, bus, time.Now().Add(5*time.Second))
		if err != nil || got.State != Absent || got.WaitedSeconds < 2 {
			t.Fatal("stop did not wait for launchd to unload the job")
		}
	})
}

func assertLaunchdActionExit(t *testing.T, err error, code int) {
	t.Helper()
	if code == 0 && err != nil || code == 7 && (err == nil || err.Error() != "launchctl exit 7") {
		t.Fatal("unexpected launchd action outcome")
	}
}

func TestLaunchdRemoveVerifiedUnit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("launchd command readback requires a POSIX executable path")
	}
	for _, scenario := range []string{"present", "absent", "lost reply", "foreign command"} {
		t.Run(scenario, func(t *testing.T) {
			content := []byte("owned plist")
			root, bus, rec := removalFixture(t, "launchd", content)
			target := "gui/123/" + rec.Unit
			absent := runnerStep{[]string{"print", target}, "", 113}
			steps := []runnerStep{absent}
			if scenario == "present" || scenario == "foreign command" {
				exe := rec.Exec
				if scenario == "foreign command" {
					exe += "-foreign"
				}
				job := strings.Replace(launchdJob(Unit{Exe: exe, BusRoot: bus}), "\tstate = running", "\tstate = not running\n\tlast exit code = 0", 1)
				job = strings.Replace(job, "\tpid = 42\n", "", 1)
				query := runnerStep{[]string{"print", target}, job, 0}
				steps = []runnerStep{query, query}
			}
			if scenario == "present" {
				steps = append(steps, runnerStep{[]string{"bootout", target}, "", 0})
			}
			m := fakeManager(t, "darwin", steps...).(*launchd)
			m.home = root
			rec.File = m.file(rec.Unit)
			if scenario != "absent" {
				prepareUnitFileParent(t, rec.File)
				writeServiceFixture(t, rec.File, content)
			}
			err := RemoveUnit(t.Context(), m, root, rec)
			_, statErr := os.Lstat(rec.File)
			if scenario == "foreign command" {
				if err == nil || statErr != nil {
					t.Fatal("foreign launchd job or file was removed")
				}
			} else if err != nil || !errors.Is(statErr, os.ErrNotExist) {
				t.Fatal("verified removal did not finish")
			}
		})
	}
}
