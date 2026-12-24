package gates

import (
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/contracttest/run"
)

func TestSlice4aActiveVectors(t *testing.T) {
	wantIDs := strings.Fields(`
		entry-attach-pointers
		entry-wake-questions
		lx-away-overdue-pure-read
		lx-away-return-pure-read
		wake-cli-interrupted
		wake-notify-cached-off
		wake-notify-cached-on
		wake-notify-default-progress
		wake-notify-group-policy
		wake-notify-muted
		wake-notify-no-cache
		wake-prefs-busy
		wake-prefs-cli
		wake-prefs-cli-uncertain
		wake-prefs-cli-unsafe
		wake-prefs-declare
		wake-prefs-invalid
		wake-prefs-pipeline
		wake-program-event
		wake-self-busy
		wake-self-departed
		wake-self-expired
		wake-self-own
		wake-self-selector
		wake-status-ack-needs-action
		wake-status-ack-record-corrupt
		wake-status-busy
		wake-status-cli
		wake-status-cli-credential
		wake-status-cli-internal-error
		wake-status-cli-transport
		wake-status-cli-trust
		wake-status-expired
		wake-status-lead
		wake-status-malformed
		wake-status-operator
		wake-status-own
		wake-status-project-boundary
		wake-status-removed-lead
		wake-status-worker
	`)
	parkedIDs := strings.Fields(`
		entry-channel-boundary
	`)
	wantExclusions := []string{
		"wake-cli-interrupted/windows",
		"wake-prefs-cli-unsafe/windows",
	}

	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	pkg, findings := load.Load(filepath.Join(root, sliceFourA))
	if len(findings) != 0 {
		t.Fatalf("load slice 4a: %v", findings)
	}

	var activeIDs []string
	exclusions := make(map[string]bool)
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			active := !slices.Contains(parkedIDs, vector.ID)
			if vector.CI == nil || *vector.CI != active {
				t.Errorf("%s: %s must declare ci:%t", suite.File, vector.ID, active)
			} else if active {
				activeIDs = append(activeIDs, vector.ID)
			}
			setup := suite.Setup
			if vector.Setup != nil {
				setup = *vector.Setup
			}
			var chain []*model.Fixture
			for setup != "" {
				fixture := pkg.Fixtures[setup]
				if fixture == nil {
					t.Fatalf("%s: unknown fixture %q", vector.ID, setup)
				}
				chain = append(chain, fixture)
				if fixture.Extends == nil {
					break
				}
				setup = *fixture.Extends
			}
			for _, goos := range []string{"darwin", "linux", "windows"} {
				for reason := range run.PendingReasons(chain, &vector, run.Managed, goos) {
					if reason == "os:"+goos {
						exclusions[vector.ID+"/"+goos] = true
					}
				}
			}
		}
	}
	slices.Sort(activeIDs)
	if !slices.Equal(activeIDs, wantIDs) {
		t.Errorf("ci:true ids = %v, want %v", activeIDs, wantIDs)
	}
	if got := slices.Sorted(maps.Keys(exclusions)); !slices.Equal(got, wantExclusions) {
		t.Errorf("OS exclusions (vector/OS) = %v, want %v", got, wantExclusions)
	}
}
