package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"

	"github.com/kentonium3/agent-bus/internal/contracttest/run"
)

// runMetadata identifies the CI run that produced a result.
type runMetadata struct {
	sha, runID string
	attempt    int
}

var (
	commitSHA       = regexp.MustCompile(`^[0-9a-f]{40}$`)
	positiveDecimal = regexp.MustCompile(`^[1-9][0-9]*$`)
)

func runMetadataFromEnv() (runMetadata, error) {
	meta := runMetadata{sha: os.Getenv("GITHUB_SHA"), runID: os.Getenv("GITHUB_RUN_ID")}
	if !commitSHA.MatchString(meta.sha) {
		return meta, errors.New("GITHUB_SHA must be a 40-digit lowercase commit SHA")
	}
	if !positiveDecimal.MatchString(meta.runID) {
		return meta, errors.New("GITHUB_RUN_ID must be a positive integer")
	}
	attempt := os.Getenv("GITHUB_RUN_ATTEMPT")
	n, err := strconv.Atoi(attempt)
	if err != nil || !positiveDecimal.MatchString(attempt) {
		return meta, errors.New("GITHUB_RUN_ATTEMPT must be a positive integer")
	}
	meta.attempt = n
	return meta, nil
}

// shardResult is the wire form of one successful shard.
type shardResult struct {
	Version  int      `json:"version"`
	SHA      string   `json:"sha"`
	RunID    string   `json:"run_id"`
	Attempt  int      `json:"attempt"`
	GOOS     string   `json:"goos"`
	Slot     int      `json:"slot"`
	Count    int      `json:"count"`
	Passed   []string `json:"passed"`
	Excluded []string `json:"excluded"`
}

// newShardResult records the observed outcomes. They must account for every
// assigned vector exactly once as passed or excluded.
func newShardResult(meta runMetadata, goos string, spec shardSpec, assigned map[string]expectation, out classification) (shardResult, error) {
	ids := func(results []run.VectorResult) []string {
		list := make([]string, 0, len(results))
		for _, result := range results {
			list = append(list, result.ID)
		}
		slices.Sort(list)
		return list
	}
	result := shardResult{
		Version: 1, SHA: meta.sha, RunID: meta.runID, Attempt: meta.attempt, GOOS: goos,
		Slot: spec.slot, Count: spec.count, Passed: ids(out.passes), Excluded: ids(out.excluded),
	}
	observed := slices.Concat(result.Passed, result.Excluded)
	slices.Sort(observed)
	if !slices.Equal(observed, slices.Sorted(maps.Keys(assigned))) {
		return shardResult{}, fmt.Errorf("shard %d/%d: passed and excluded vectors do not match the assignment", spec.slot, spec.count)
	}
	return result, nil
}

// checkDestination refuses a result path that is already taken, before any vector runs.
func checkDestination(path string) error {
	switch _, err := os.Lstat(path); {
	case errors.Is(err, fs.ErrNotExist):
		return nil
	case err != nil:
		return fmt.Errorf("result file: %w", err)
	}
	return fmt.Errorf("result file %s already exists", path)
}

// publishResult writes a complete sibling file and links it into place, so the
// destination is never partial and an existing file is never replaced.
func publishResult(path string, result shardResult) (err error) {
	data, err := json.Marshal(result)
	if err != nil {
		return fmt.Errorf("result file: %w", err)
	}
	temp, err := os.CreateTemp(filepath.Dir(path), ".shard-result-*")
	if err != nil {
		return fmt.Errorf("result file: %w", err)
	}
	defer func() {
		// The destination keeps its own link to the data.
		_ = os.Remove(temp.Name())
		if err != nil {
			err = fmt.Errorf("result file: %w", err)
		}
	}()
	_, writeErr := temp.Write(append(data, '\n'))
	if err := errors.Join(writeErr, temp.Close()); err != nil {
		return err
	}
	return os.Link(temp.Name(), path)
}
