package main

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func TestSlice1Exclusions(t *testing.T) {
	wantExclusions := []string{
		"cl-configure/windows",
		"cl-install-conversation/windows",
		"cl-install/windows",
		"cl-provider-floor/windows",
		"cl-run/windows",
		"cli-discard/windows",
		"cli-interrupted/windows",
		"cli-kill-after-send/darwin",
		"cli-kill-after-send/windows",
		"cli-register-wrong/windows",
		"cli-retry-key-file/windows",
		"rec-ack-nonce-lost/windows",
		"rec-attach-rotation-lost/windows",
	}

	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	pkg, findings := load.Load(filepath.Join(root, "docs/design/slice-1-contracts"))
	if len(findings) != 0 {
		t.Fatalf("load Slice-1: %v", findings)
	}
	if got := slice1Exclusions(t, pkg); !slices.Equal(got, wantExclusions) {
		t.Errorf("OS exclusions (vector/OS) = %v, want %v", got, wantExclusions)
	}

	t.Run("rejects an unpinned pair", func(t *testing.T) {
		// Add a Windows-only preflight exclusion without modifying any frozen fixture.
		seed := &model.Suite{Vectors: []model.Vector{{
			ID: "wp01-unpinned",
			Steps: []model.Step{{Kind: "cli", CLI: &model.CLIStep{
				Signal: []byte(`{"name":"SIGINT","after_seconds":1}`),
			}}},
		}}}
		seeded := *pkg
		seeded.Suites = append(slices.Clone(pkg.Suites), seed)
		wantSeeded := append(slices.Clone(wantExclusions), "wp01-unpinned/windows")
		slices.Sort(wantSeeded)
		got := slice1Exclusions(t, &seeded)
		if !slices.Equal(got, wantSeeded) || slices.Equal(got, wantExclusions) {
			t.Errorf("seeded OS exclusions = %v, want exactly %v and a mismatch against the approved pin", got, wantSeeded)
		}
	})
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
