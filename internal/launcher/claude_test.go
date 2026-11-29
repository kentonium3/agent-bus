package launcher

import "testing"

func TestClaudeVersionFloor(t *testing.T) {
	for _, tc := range []struct {
		stdout, floor string
		want          bool
	}{
		{"0.9.0", ClaudeVersionFloor, false},
		{"1.0.0", ClaudeVersionFloor, true},
		{"1.1.0 (Claude Code)", ClaudeVersionFloor, true},
		{"1.0", ClaudeVersionFloor, true},
		{"v1.0.0", ClaudeVersionFloor, false},
		{"1.0.0-beta", ClaudeVersionFloor, true},
		{"1.10.0", "1.9.0", true},
		{"1.9.0", "1.10.0", false},
		{"Claude Code 1.0.0", ClaudeVersionFloor, true},
		{"version\n1.0.0", ClaudeVersionFloor, false},
		{"0.9.0 1.0.0", ClaudeVersionFloor, false},
		{"", ClaudeVersionFloor, false},
		{"0001.00000.0", ClaudeVersionFloor, true},
		{"10000000000000000000000000000000.0", ClaudeVersionFloor, true},
	} {
		if got := meetsFloor(tc.stdout, tc.floor); got != tc.want {
			t.Errorf("version %q against %q = %v, want %v", tc.stdout, tc.floor, got, tc.want)
		}
	}
}
