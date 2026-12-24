package main

import (
	"bytes"
	"cmp"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
)

// embeddedWeights holds scheduling costs in seconds. They affect placement only.
//
//go:embed weights.json
var embeddedWeights []byte

type shardWeights struct {
	Version        int                           `json:"version"`
	DefaultSeconds float64                       `json:"default_seconds"`
	ByOS           map[string]map[string]float64 `json:"by_os"`
}

func loadWeights(data []byte) (shardWeights, error) {
	var weights shardWeights
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&weights); err != nil {
		return shardWeights{}, fmt.Errorf("shard weights: %w", err)
	}
	if _, err := decoder.Token(); err != io.EOF {
		return shardWeights{}, errors.New("shard weights: data after the document")
	}
	if weights.Version != 1 || weights.DefaultSeconds != 2 {
		return shardWeights{}, errors.New("shard weights: version must be 1 and default_seconds 2")
	}
	if !slices.Equal(slices.Sorted(maps.Keys(weights.ByOS)), []string{"darwin", "linux", "windows"}) {
		return shardWeights{}, errors.New("shard weights: by_os must name darwin, linux and windows")
	}
	for goos, costs := range weights.ByOS {
		for id, seconds := range costs {
			if seconds < 0.1 || math.Abs(seconds*10-math.Round(seconds*10)) > 1e-6 {
				return shardWeights{}, fmt.Errorf("shard weights: %s %s must be a positive multiple of 0.1", goos, id)
			}
		}
	}
	return weights, nil
}

// tenths is the cost of a vector in tenths of a second, so that sums are exact.
func (weights shardWeights) tenths(goos, id string) int {
	seconds, listed := weights.ByOS[goos][id]
	if !listed {
		seconds = weights.DefaultSeconds
	}
	return int(math.Round(seconds * 10))
}

type shardSpec struct{ slot, count int }

var shardSyntax = regexp.MustCompile(`^([1-9][0-9]*)/([1-9][0-9]*)$`)

func parseShard(value string) (shardSpec, error) {
	invalid := fmt.Errorf("--shard %q: want i/N with 1 <= i <= N", value)
	match := shardSyntax.FindStringSubmatch(value)
	if match == nil {
		return shardSpec{}, invalid
	}
	slot, slotErr := strconv.Atoi(match[1])
	count, countErr := strconv.Atoi(match[2])
	if slotErr != nil || countErr != nil || slot > count {
		return shardSpec{}, invalid
	}
	return shardSpec{slot, count}, nil
}

// assignShard partitions the whole selection, OS exclusions included, and
// returns the requested slot. Vectors go heaviest first, then by ID, to the slot
// with the least weight, then the fewest vectors, then the lowest number.
func assignShard(spec shardSpec, expected map[string]expectation, goos string, weights shardWeights) (map[string]expectation, error) {
	if spec.count > len(expected) {
		return nil, fmt.Errorf("--shard %d/%d: only %d active vectors", spec.slot, spec.count, len(expected))
	}
	ids := slices.SortedFunc(maps.Keys(expected), func(a, b string) int {
		return cmp.Or(cmp.Compare(weights.tenths(goos, b), weights.tenths(goos, a)), cmp.Compare(a, b))
	})
	loads, sizes := make([]int, spec.count), make([]int, spec.count)
	assigned := map[string]expectation{}
	for _, id := range ids {
		next := 0
		for i := 1; i < spec.count; i++ {
			if cmp.Or(cmp.Compare(loads[i], loads[next]), cmp.Compare(sizes[i], sizes[next])) < 0 {
				next = i
			}
		}
		loads[next] += weights.tenths(goos, id)
		sizes[next]++
		if next == spec.slot-1 {
			assigned[id] = expected[id]
		}
	}
	return assigned, nil
}
