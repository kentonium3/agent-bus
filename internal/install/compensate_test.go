package install

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestCompensationResumesAfterProcessDeath(t *testing.T) {
	for _, point := range []string{"after put-back", "after remove current", "after remove install-pointer.json"} {
		t.Run(point, func(t *testing.T) {
			root, bus := tempInstallRoot(t), applyStore(t, 2)
			opts, plan := rollbackApplyOptions(t, root, bus, "1.0.0", 4)
			exe, err := os.Executable()
			maintenanceOK(t, err)
			ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, exe, "-test.run=^TestApplyInterruptedChild$", "--",
				root, opts["source"], opts["sha256"], bus, opts["approve"], point, "mispackaged")
			out, err := cmd.CombinedOutput()
			var exit *exec.ExitError
			if !errors.As(err, &exit) || exit.ExitCode() != 42 {
				t.Fatalf("did not reach %q: %v\n%s", point, err, out)
			}
			target := ""
			if point == "after put-back" {
				target = plan.Release.ID
			}
			assertApplyPointer(t, root, target)
			record, err := readPointerRecord(root)
			maintenanceOK(t, err)
			if (record == nil) != (point == "after remove install-pointer.json") {
				t.Fatal("unexpected pointer record at compensation boundary")
			}
			entry, err := findOpenJournal(root)
			maintenanceOK(t, err)
			if entry == nil || entry.Migration == nil || !entry.Migration.canRestore() {
				t.Fatal("missing operation or migration evidence")
			}
			applyRollbackAttempt(t, opts, contract.CodePostSwitchCheckFailed)
			assertApplyPointer(t, root, "")
			record, err = readPointerRecord(root)
			maintenanceOK(t, err)
			if record != nil {
				t.Fatal("pointer record survived compensation")
			}
			after, err := rollbackFileHash(bus, maintenanceDB)
			maintenanceOK(t, err)
			if after != *entry.Migration.SnapshotSHA256 {
				t.Fatal("compensation did not leave the verified snapshot in place")
			}
		})
	}
}
