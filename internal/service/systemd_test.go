package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func systemdStep(args ...string) runnerStep {
	return runnerStep{args: append([]string{"--user"}, args...)}
}

func TestSystemdStates(t *testing.T) {
	for _, tc := range []struct {
		name, properties string
		exit             int
		want             Status
	}{
		{"active", "ActiveState=active\nSubState=running\nMainPID=42", 0, Status{Active, 42}},
		{"starting", "ActiveState=activating", 0, Status{State: Activating}},
		{"restarting", "ActiveState=failed\nSubState=auto-restart", 0, Status{State: Activating}},
		{"inactive", "ActiveState=inactive\nMainPID=0", 0, Status{State: Inactive}},
		{"failed", "ActiveState=failed", 0, Status{State: Failed}},
		{"not found", "LoadState=not-found\nActiveState=inactive", 1, Status{State: Absent}},
		{"transition", "ActiveState=deactivating\nSubState=stop-sigterm", 0, Status{State: Unknown}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			show := systemdStep("show", "-p", "LoadState,ActiveState,SubState,MainPID", testUnitName+".service")
			show.out, show.code = tc.properties+"\nUNRELATED="+leakMarker, tc.exit
			m := fakeManager(t, "linux", show)
			if got, err := m.Active(context.Background(), testUnitName); err != nil || got != tc.want {
				t.Fatalf("status = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestSystemdAvailability(t *testing.T) {
	probe := systemdStep("show-environment")
	probe.out = "UNRELATED=" + leakMarker
	unavailable := probe
	unavailable.code = 1
	m := fakeManager(t, "linux", probe, unavailable)
	ctx := context.Background()
	if err := m.Available(ctx); err != nil {
		t.Fatal("successful probe refused")
	}
	assertManagerRefusal(t, m.Available(ctx), contract.CodeServiceUnavailable,
		map[string]string{"manager": "systemd", "reason": "no_user_manager"})
}

func TestSystemdUnitFile(t *testing.T) {
	for _, useXDG := range []bool{true, false} {
		name := "home fallback"
		if useXDG {
			name = "xdg precedence"
		}
		t.Run(name, func(t *testing.T) {
			u := managerUnit(t)
			home := filepath.Join(u.InstallRoot, "home with 'spaces'")
			config := filepath.Join(home, ".config")
			quote := strings.NewReplacer(`\`, `\\`, `'`, `\'`)
			probe := systemdStep("show-environment")
			probe.out = "HOME=$'" + quote.Replace(home) + "'\nUNRELATED=" + leakMarker
			if useXDG {
				config = filepath.Join(u.InstallRoot, "xdg config")
				probe.out += "\nXDG_CONFIG_HOME=$'" + quote.Replace(config) + "'"
			}
			want := filepath.Join(config, "systemd", "user", u.Name+".service")
			prepareUnitFileParent(t, want)
			show := systemdStep("show", "-p", "LoadState,ActiveState,SubState,MainPID", u.Name+".service")
			show.out = "LoadState=loaded\nActiveState=active"
			m := fakeManager(t, "linux", probe, systemdStep("daemon-reload"), probe, show,
				systemdStep("disable", u.Name+".service"), systemdStep("stop", u.Name+".service"), systemdStep("daemon-reload"))
			content, err := Render("linux", u)
			if err != nil {
				t.Fatal("could not render service fixture")
			}
			ctx := context.Background()
			got, err := m.Register(ctx, u, content)
			if err != nil || got != want {
				t.Fatal("registered service was not published at the selected directory")
			}
			if data, err := os.ReadFile(want); err != nil || !bytes.Equal(data, content) {
				t.Fatal("published service differs from rendered unit")
			}
			if runtime.GOOS != "windows" {
				info, err := os.Stat(want)
				if err != nil || info.Mode().Perm() != 0600 {
					t.Fatal("service file is not owner-only")
				}
			}
			if err := m.Remove(ctx, u.Name, want); err != nil {
				t.Fatal("could not remove fake service")
			}
			if _, err := os.Stat(want); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("service file still exists")
			}
		})
	}
}

func TestSystemdCommandReadback(t *testing.T) {
	u := managerUnit(t)
	u.BusRoot = `/fixture/bus with space/%name/$value/"quoted"/back\slash`
	for _, format := range []string{"quoted show", "unquoted show", "literal dollar executable"} {
		t.Run(format, func(t *testing.T) {
			u := u
			if format == "literal dollar executable" {
				u.Exe = "/fixture/current/$agent-bus"
			}
			show := systemdStep("show", "-p", "ExecStart,FragmentPath,DropInPaths,NeedDaemonReload", u.Name+".service")
			argv := u.Exe + " controller run --root " + u.BusRoot
			if format == "quoted show" {
				// The quoted read-back form contains the expanded specifier value.
				argv = `"` + u.Exe + `" "controller" "run" "--root" "/fixture/bus with space/%name/$value/\"quoted\"/back\\slash"`
			}
			show.out = "ExecStart={ path=" + u.Exe + " ; argv[]=" + argv + " ; ignore_errors=no }\nUNRELATED=" + leakMarker
			if format != "quoted show" {
				file := filepath.Join(t.TempDir(), u.Name+".service")
				content, err := Render("linux", u)
				if err != nil || os.WriteFile(file, content, 0600) != nil {
					t.Fatal("could not write fragment fixture")
				}
				show.out += "\nFragmentPath=" + file + "\nDropInPaths=\nNeedDaemonReload=no"
			}
			assertReadback(t, fakeManager(t, "linux", show), u)
		})
	}
}

func TestSystemdStartStopOrder(t *testing.T) {
	for _, tc := range []struct {
		first, second string
		run           func(Manager, context.Context, string) error
	}{
		{"enable", "start", Manager.Start},
		{"disable", "stop", Manager.Stop},
	} {
		t.Run(tc.second, func(t *testing.T) {
			unit := testUnitName + ".service"
			first, second := systemdStep(tc.first, unit), systemdStep(tc.second, unit)
			ctx := context.Background()
			if err := tc.run(fakeManager(t, "linux", first, second), ctx, testUnitName); err != nil {
				t.Fatal("two-step operation failed")
			}
			second.out, second.code = leakMarker, 7
			if err := tc.run(fakeManager(t, "linux", first, second), ctx, testUnitName); err == nil ||
				err.Error() != "systemctl exit 7" {
				t.Fatal("second-step failure was not returned")
			}
		})
	}
}

func TestSystemdRemoveVerifiedUnit(t *testing.T) {
	for _, scenario := range []string{"present", "absent", "lost reply", "foreign fragment", "changed file"} {
		t.Run(scenario, func(t *testing.T) {
			content := []byte("owned unit")
			root, bus, rec := removalFixture(t, "systemd", content)
			rec.File = filepath.Join(root, "systemd", "user", rec.Unit+".service")
			if scenario != "absent" {
				prepareUnitFileParent(t, rec.File)
				body := content
				if scenario == "changed file" {
					body = []byte("edited unit")
				}
				writeServiceFixture(t, rec.File, body)
			}
			probe := systemdStep("show-environment")
			probe.out = "XDG_CONFIG_HOME=" + root
			state := systemdStep("show", "-p", "LoadState,ActiveState,SubState,MainPID", rec.Unit+".service")
			state.out = "LoadState=not-found"
			if scenario == "present" || scenario == "foreign fragment" {
				state.out = "LoadState=loaded\nActiveState=inactive"
			}
			steps := []runnerStep{probe}
			if scenario != "changed file" {
				steps = append(steps, state)
			}
			if scenario == "present" || scenario == "foreign fragment" {
				show := systemdStep("show", "-p", "ExecStart,FragmentPath,DropInPaths,NeedDaemonReload", rec.Unit+".service")
				file := rec.File
				if scenario == "foreign fragment" {
					file += "-other"
				}
				show.out = fmt.Sprintf("ExecStart={ path=%s ; argv[]=%q \"controller\" \"run\" \"--root\" %q ; }\nFragmentPath=%s", rec.Exec, rec.Exec, bus, file)
				steps = append(steps, show)
			}
			if scenario == "present" || scenario == "lost reply" {
				steps = append(steps, systemdStep("daemon-reload"))
			}
			err := RemoveUnit(t.Context(), fakeManager(t, "linux", steps...), root, rec)
			_, statErr := os.Lstat(rec.File)
			if scenario == "foreign fragment" || scenario == "changed file" {
				if err == nil || statErr != nil {
					t.Fatal("foreign unit file was not preserved")
				}
			} else if err != nil || !errors.Is(statErr, os.ErrNotExist) {
				t.Fatal("verified removal did not finish")
			}
		})
	}
}
