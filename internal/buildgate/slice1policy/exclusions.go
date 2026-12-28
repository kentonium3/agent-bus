// Package slice1policy holds the reviewed Slice-1 OS exclusions. It is data
// only: the vectorgate test pins it against what the gate observes, and
// civerify holds shard results to it.
package slice1policy

// Exclusions returns the active all-ci vectors approved for exclusion, as
// sorted "ID/GOOS" pairs. Each call returns a new slice.
func Exclusions() []string {
	return []string{
		"cl-launch-seat-workspace/windows", // The reused terminal-seat fixture is Linux and macOS only (kentonium3/agent-bus#335).
		"cl-launch-unsafe/windows",         // The POSIX group-readable fixture is platform-pending.
		"cl-location-not-writable/windows", // The mode-0500 fixture is a Unix mode, and the mapping is Unix only (D136).
		"cl-run/windows",                   // Timed CLI signal delivery is unavailable on Windows.
		"cli-interrupted/windows",          // Timed CLI signal delivery is unavailable on Windows.
		"cli-kill-after-send/darwin",       // Relay requires Linux socket ownership.
		"cli-kill-after-send/windows",      // Relay requires Linux socket ownership.
	}
}
