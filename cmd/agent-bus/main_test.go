package main

import (
	"io"
	"slices"
	"testing"
)

func TestDispatch(t *testing.T) {
	for _, tt := range []struct {
		args []string
		want int
	}{
		{[]string{"attach", "--conversation", "example"}, 3},
		{[]string{"session", "status"}, 4},
		{nil, 4},
	} {
		called := 0
		entry := func(exit int) entryPoint {
			return func(args []string, _ io.Reader, _, _ io.Writer) int {
				called++
				if !slices.Equal(args, tt.args) {
					t.Errorf("received %v, want %v", args, tt.args)
				}
				return exit
			}
		}
		if got := run(tt.args, nil, io.Discard, io.Discard, entry(4), entry(3)); got != tt.want || called != 1 {
			t.Errorf("run(%v) = %d with %d calls, want %d and one call", tt.args, got, called, tt.want)
		}
	}
}
