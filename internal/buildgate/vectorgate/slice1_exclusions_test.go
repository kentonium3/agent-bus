package main

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/contracttest/run"
)

func TestSlice1Exclusions(t *testing.T) {
	wantExclusions := []string{
		"cl-launch-seat-workspace/windows", // The reused terminal-seat fixture is Linux and macOS only (kentonium3/agent-bus#335).
		"cl-launch-unsafe/windows",         // The POSIX group-readable fixture is platform-pending.
		"cl-run/windows",                   // Timed CLI signal delivery is unavailable on Windows.
		"cli-interrupted/windows",          // Timed CLI signal delivery is unavailable on Windows.
		"cli-kill-after-send/darwin",       // Relay requires Linux socket ownership.
		"cli-kill-after-send/windows",      // Relay requires Linux socket ownership.
	}

	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	pkg, findings := load.Load(filepath.Join(root, "docs/design/slice-1-contracts"))
	if len(findings) != 0 {
		t.Fatalf("load Slice-1: %v", findings)
	}
	t.Run("matches exact all-ci pin", func(t *testing.T) {
		if got := slice1Exclusions(t, pkg); !slices.Equal(got, wantExclusions) {
			t.Errorf("OS exclusions (vector/OS) = %v, want %v", got, wantExclusions)
		}
	})

	t.Run("rejects an unpinned pair", func(t *testing.T) {
		// Add a Windows-only preflight exclusion without modifying any frozen fixture.
		seed := &model.Suite{Vectors: []model.Vector{{
			ID: "unpinned-signal",
			Steps: []model.Step{{Kind: "cli", CLI: &model.CLIStep{
				Signal: []byte(`{"name":"SIGINT","after_seconds":1}`),
			}}},
		}}}
		seeded := *pkg
		seeded.Suites = append(slices.Clone(pkg.Suites), seed)
		wantSeeded := append(slices.Clone(wantExclusions), "unpinned-signal/windows")
		slices.Sort(wantSeeded)
		got := slice1Exclusions(t, &seeded)
		if !slices.Equal(got, wantSeeded) || slices.Equal(got, wantExclusions) {
			t.Errorf("seeded OS exclusions = %v, want exactly %v and a mismatch against the approved pin", got, wantSeeded)
		}
	})

	t.Run("matches exclusions outside all-ci", func(t *testing.T) {
		ids, pairs := slice1NonCIInventory(t, pkg)
		if want := []string{"lx-expired-before-sweep", "rh-durable-publication", "rh-power-loss", "st-request-expiry"}; !slices.Equal(ids, want) {
			t.Errorf("ci:false IDs = %v, want %v", ids, want)
		}
		want := []string{
			"rh-durable-publication/windows", // Timed CLI signal delivery.
			"rh-power-loss/darwin",           // Relay requires Linux socket ownership.
			"rh-power-loss/windows",
		}
		if !slices.Equal(pairs, want) {
			t.Errorf("OS declarations outside all-ci = %v, want %v", pairs, want)
		}
	})
}

func slice1NonCIInventory(t *testing.T, pkg *model.Package) (ids, pairs []string) {
	t.Helper()
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			if vector.CI == nil || *vector.CI {
				continue
			}
			ids = append(ids, vector.ID)
			setup := suite.Setup
			if vector.Setup != nil {
				setup = *vector.Setup
			}
			chain, err := fixtures(pkg, setup)
			if err != nil {
				t.Fatal(err)
			}
			// These rehearsals can also require an independent harness capability.
			for _, goos := range []string{"darwin", "linux", "windows"} {
				if slices.Contains(slices.Collect(run.PendingReasons(chain, &vector, run.Managed, goos)), "os:"+goos) {
					pairs = append(pairs, vector.ID+"/"+goos)
				}
			}
		}
	}
	slices.Sort(ids)
	slices.Sort(pairs)
	return ids, pairs
}

func slice1Exclusions(t *testing.T, pkg *model.Package) []string {
	t.Helper()
	var exclusions []string
	for _, goos := range []string{"darwin", "linux", "windows"} {
		expected, err := selectVectors(pkg, "all-ci", goos)
		if err != nil {
			t.Fatalf("select Slice-1 on %s: %v", goos, err)
		}
		for id, want := range expected {
			if want.declaredOSExclusion(goos) {
				exclusions = append(exclusions, id+"/"+goos)
			}
		}
	}
	slices.Sort(exclusions)
	return exclusions
}
