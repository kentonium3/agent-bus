package service

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const (
	prefixVariable = "AGENT_BUS_TEST_UNIT_PREFIX"
	fixturePrefix  = "agent-bus-test-alpha01-"
	siblingPrefix  = "agent-bus-test-bravo02-"
)

func unsetTestPrefix(t *testing.T) {
	t.Helper()
	t.Setenv(prefixVariable, "")
	if err := os.Unsetenv(prefixVariable); err != nil {
		t.Fatal("unset test prefix")
	}
}

func TestResolveUnitNameGuard(t *testing.T) {
	for _, tc := range []struct {
		name, prefix, installMarker, busMarker string
		change                                 func(*testing.T, string)
		want                                   string
	}{
		{name: "unset uses default", want: DefaultPrefix},
		{name: "both match", prefix: fixturePrefix, installMarker: fixturePrefix, busMarker: fixturePrefix + "\n", want: fixturePrefix},
		{name: "missing install marker", prefix: fixturePrefix, busMarker: fixturePrefix},
		{name: "only install marker", prefix: fixturePrefix, installMarker: fixturePrefix},
		{name: "prefix alone", prefix: fixturePrefix},
		{name: "unreadable marker", prefix: fixturePrefix, installMarker: fixturePrefix, busMarker: fixturePrefix, change: unreadableAllocation},
		{name: "symlinked marker", prefix: fixturePrefix, installMarker: fixturePrefix, busMarker: fixturePrefix, change: symlinkAllocation},
		{name: "wrong content", prefix: fixturePrefix, installMarker: fixturePrefix, busMarker: leakMarker},
		{name: "sibling allocation", prefix: fixturePrefix, installMarker: siblingPrefix, busMarker: siblingPrefix},
		{name: "malformed prefix even with matching markers", prefix: leakMarker, installMarker: leakMarker, busMarker: leakMarker},
		{name: "explicit empty prefix"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if tc.want == DefaultPrefix {
				unsetTestPrefix(t)
			} else {
				t.Setenv(prefixVariable, tc.prefix)
			}
			install, bus := serviceRoot(t), serviceRoot(t)
			if tc.installMarker != "" {
				writeServiceFixture(t, filepath.Join(install, allocationMarker), []byte(tc.installMarker))
			}
			if tc.busMarker != "" {
				writeServiceFixture(t, filepath.Join(bus, allocationMarker), []byte(tc.busMarker))
			}
			if tc.change != nil {
				tc.change(t, filepath.Join(bus, allocationMarker))
			}

			calls := 0
			m := testManager(t, "windows", func(context.Context, string, []string, []string) ([]byte, int, error) {
				calls++
				return nil, 0, nil
			})
			name, err := ResolveUnitName(install, bus)
			if err == nil {
				err = m.Start(context.Background(), name)
			}
			if tc.want == "" {
				var refusal *contract.Refusal
				if !errors.As(err, &refusal) || refusal.Code != contract.CodeUsageInvalid ||
					name != "" || calls != 0 {
					t.Fatal("invalid allocation must refuse before the first manager mutation")
				}
				if strings.Contains(err.Error(), leakMarker) ||
					strings.Contains(string(contract.RefusalEnvelope("controller.start", refusal)), leakMarker) {
					t.Fatal("allocation refusal exposed fixture data")
				}
				return
			}
			want, wantErr := UnitName(tc.want, platform.ToContractPath(bus))
			if err != nil || wantErr != nil || name != want || calls != 1 {
				t.Fatal("valid allocation did not resolve the expected unit and reach the fake runner")
			}
		})
	}
}

func TestResolveUnitNameRefusesHardLinkedAllocation(t *testing.T) {
	t.Setenv(prefixVariable, fixturePrefix)
	install, bus := serviceRoot(t), serviceRoot(t)
	marker := filepath.Join(install, allocationMarker)
	writeServiceFixture(t, marker, []byte(fixturePrefix))
	if err := os.Link(marker, filepath.Join(bus, allocationMarker)); err != nil {
		t.Fatal("create allocation marker hard link across the two roots")
	}
	calls := 0
	m := testManager(t, "windows", func(context.Context, string, []string, []string) ([]byte, int, error) {
		calls++
		return nil, 0, nil
	})
	name, err := ResolveUnitName(install, bus)
	if err == nil {
		err = m.Start(context.Background(), name)
	}
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeUsageInvalid || name != "" || calls != 0 {
		t.Fatal("hard-linked allocation must refuse before the first manager mutation")
	}
}

func unreadableAllocation(t *testing.T, path string) {
	t.Helper()
	if runtime.GOOS != "windows" {
		if err := os.Chmod(path, 0000); err != nil {
			t.Fatal("remove allocation marker access")
		}
		return
	}
	// A regular file with an inherited DACL cannot be opened as owner-only.
	if err := os.Remove(path); err != nil {
		t.Fatal("remove protected allocation marker")
	}
	if err := os.WriteFile(path, []byte(fixturePrefix), 0600); err != nil {
		t.Fatal("write allocation marker without a protected DACL")
	}
}

func symlinkAllocation(t *testing.T, path string) {
	t.Helper()
	target := path + ".target"
	if err := os.Rename(path, target); err != nil {
		t.Fatal("move allocation marker to link target")
	}
	if err := os.Symlink(target, path); err != nil {
		const privilegeNotHeld = syscall.Errno(1314)
		if runtime.GOOS == "windows" && (errors.Is(err, os.ErrPermission) || errors.Is(err, privilegeNotHeld)) {
			t.Skip("creating symlinks requires Windows Developer Mode or privilege")
		}
		t.Fatal("create symlinked allocation marker")
	}
}
