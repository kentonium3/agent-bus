"""Makes a clone of agent-bus with faults in the product, for the fault check.

    python3 faults.py REVISION NEW_DIRECTORY

It only patches the clone that it makes itself. The directory must not exist, and
must not lie inside any git repository, so no checkout can ever get a fault.
A build chooses the fault with -ldflags; runs.py does that. See reference.md.
"""
import subprocess
import sys
from pathlib import Path

MODULE = "github.com/kentonium3/agent-bus"
# Every fault, and the marks with a count that prove that it fired.
FAULTS = {
    "retain-live": "live",  # The clean-up pass takes every session for an ended one.
    "retain-all": "pass.",  # The same, and it ignores the age of the records.
    "idle-count": "idle",   # A pass that removes nothing still writes its counter.
    "beat-fails": "beat",   # The 30-second beat reports a failure.
    # A slow machine gets less far before the first pass and the first beat. With
    # "-soon" the pass comes after 1 second, not 5, and a beat comes every second, not
    # every 30. So a fast machine shows what a slow one would see.
    "retain-all-soon": "pass.",
    "beat-fails-soon": "beat",
    # No fault: one more pass when the controller stops. It shows what a pass would
    # remove after the last jump, where a batch can move the first pass to.
    "pass-late": "late",
}

SEED = '''package platform

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Seed selects a fault. SeedMarks is the file that gets a line for each event.
// Both are set at build time. Without a fault the marks show what today's product does.
var Seed, SeedMarks string

var seedStart = time.Now()

func SeedIs(fault string) bool { return strings.TrimSuffix(Seed, "-soon") == fault }

// SeedTime shortens a time for the faults that come soon.
func SeedTime(usual time.Duration) time.Duration {
	if strings.HasSuffix(Seed, "-soon") {
		return time.Second
	}
	return usual
}

// SeedMark writes: parent process, process, milliseconds since the start, event, count.
func SeedMark(event string, count int) {
	file, err := os.OpenFile(SeedMarks, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	fmt.Fprintf(file, "%d %d %d %s %d\\n", os.Getppid(), os.Getpid(), time.Since(seedStart).Milliseconds(), event, count)
}
'''

PATCHES = {
    "internal/status/retention.go": [
        ('''	if len(ended) != 0 {
		cutoff := now.Add(-rule.Age)
''', '''	really := len(ended)
	if platform.SeedIs("retain-live") || platform.SeedIs("retain-all") {
		_ = s.owned.In(tx).Scan(observationsFamily, nil, func(key []any, _ []byte) error { ended[key[0].(string)] = true; return nil })
		if receipts, err := tx.Receipts(sessionRefresh); err == nil {
			for _, r := range receipts {
				var data struct{ Session struct{ ID string } }
				if json.Unmarshal(r.Data, &data) == nil && data.Session.ID != "" {
					ended[data.Session.ID] = true
				}
			}
		}
		platform.SeedMark("live", len(ended)-really)
	}
	if len(ended) != 0 {
		cutoff := now.Add(-rule.Age)
		if platform.SeedIs("retain-all") {
			cutoff = now
		}
'''),
        ('''	if count != 0 {
		if err := addStoredCounter''', '''	platform.SeedMark("pass."+rule.Name, count)
	if count == 0 && platform.SeedIs("idle-count") {
		platform.SeedMark("idle", 1)
	}
	if count != 0 || platform.SeedIs("idle-count") {
		if err := addStoredCounter'''),
    ],
    "internal/status/maintain.go": [
        ('''	beatTicks, stopBeat := tick(s.intervals.Beat)
''', '''	beatTicks, stopBeat := tick(platform.SeedTime(s.intervals.Beat))
'''),
        ('''	retentionTicks, stopRetention := tick(s.intervals.RetentionFirst)
''', '''	retentionTicks, stopRetention := tick(platform.SeedTime(s.intervals.RetentionFirst))
'''),
        ('''	first := true
''', '''	first := true
	platform.SeedMark("up", 1)
	defer platform.SeedMark("down", 1)
	if platform.SeedIs("pass-late") {
		defer func() {
			platform.SeedMark("late", 1)
			if err := s.runRetention(store); err != nil {
				panic(err)
			}
		}()
	}
'''),
        ('''	err := s.deps.Ready()
	s.beatOutcome(ComponentAPI, err)
''', '''	err := s.deps.Ready()
	failed := 0
	if platform.SeedIs("beat-fails") {
		err, failed = context.DeadlineExceeded, 1
	}
	platform.SeedMark("beat", failed)
	s.beatOutcome(ComponentAPI, err)
'''),
    ],
}


def clone(source, revision, target):
    """Clones one revision, without a way back to the source."""
    target = Path(target).resolve()
    if target.exists():
        raise SystemExit(f"{target} exists already. This script patches only a clone that it makes itself.")
    for folder in target.parents:
        if (folder / ".git").exists():
            raise SystemExit(f"{target} lies inside the repository {folder}. Choose a directory outside.")
    for command in (["clone", "--quiet", "--no-checkout", str(source), str(target)],
                    ["-C", str(target), "checkout", "--quiet", "--detach", revision],
                    ["-C", str(target), "remote", "remove", "origin"]):
        subprocess.run(["git", *command], check=True)
    return target


def make(source, revision, target):
    target = clone(source, revision, target)
    (target / "internal/platform/seed.go").write_text(SEED)
    for name, pairs in PATCHES.items():
        text = (target / name).read_text()
        for old, new in pairs:
            if text.count(old) != 1:
                raise SystemExit(f"{name}: the product changed, so this patch no longer fits:\n{old}")
            text = text.replace(old, new)
        (target / name).write_text(text)
    return target


if __name__ == "__main__":
    if len(sys.argv) != 3:
        raise SystemExit(__doc__)
    print(make(Path(__file__).resolve().parents[4], *sys.argv[1:]))
