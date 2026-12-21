package e2e

import (
	"context"
	"runtime"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func TestInstallApplyTiming(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("OI-56 specifies the full-apply timing on Linux CI")
	}
	format2, format3, moduleRoot := installRehearsalBinaries(t)
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Minute)
	defer cancel()
	r := newInstallRehearsal(t, format2, format3, moduleRoot, oiSessions-1, 16)
	r.buildOIPopulation(t, ctx)
	assertOIPopulation(t, r.status(t))
	r.installPrevious(t)

	update := r.release(t, "0.5.0", storage.CurrentFormat, format3)
	args, digest := r.applyArgs(t, update)
	start := time.Now()
	r.installer.run(t, "apply format-3 release at OI-56 scale", 0, contract.CodeRestartRequired, args...)
	elapsed := time.Since(start)
	t.Logf("OI-56 population sessions=%d messages=%d obligations=%d observations=%d apply_ms=%d goos=%s goarch=%s cpus=%d",
		oiSessions, oiMessages, oiObligations, oiObservations, elapsed.Milliseconds(), runtime.GOOS, runtime.GOARCH, runtime.NumCPU())
	if elapsed >= 10*time.Second {
		t.Errorf("OI-56 install apply took %s, want under 10 s", elapsed)
	}
	journal := r.journal(t, digest, "install.apply", contract.CodeRestartRequired)
	journal.requireMigration(t)
	journal.requireSteps(t, "switched", "migrating", "migrated", "checked")
	r.assertPointer(t, update, format3)
}
