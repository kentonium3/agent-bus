package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/buildgate/slice1policy"
)

// namePattern is the frozen form of suite names and vector IDs.
var namePattern = regexp.MustCompile(`^[a-z0-9-]+$`)

// target is the run that the shard results must belong to.
type target struct {
	goos, sha, runID string
	count, attempt   int
}

// activeInventory returns the IDs of every vector without ci:false in the
// suites under contracts/vectors, outside the fixture subtree. Anything that
// could hide a suite is an error.
func activeInventory(contracts string) (map[string]bool, error) {
	root := filepath.Join(contracts, "vectors")
	suites, ids, active := map[string]bool{}, map[string]bool{}, map[string]bool{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		switch {
		case err != nil:
			return err
		case path == root || path == filepath.Join(root, "fixtures"):
			if !entry.IsDir() {
				return fmt.Errorf("%s: not a directory", path)
			}
			if path != root {
				return filepath.SkipDir
			}
		case entry.IsDir():
		case !entry.Type().IsRegular():
			return fmt.Errorf("%s: not a regular file", path)
		case strings.HasSuffix(path, ".json"):
			if err := readSuite(path, suites, ids, active); err != nil {
				return fmt.Errorf("%s: %w", path, err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(active) == 0 {
		return nil, errors.New("no active vectors")
	}
	return active, nil
}

func readSuite(path string, suites, ids, active map[string]bool) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	suite, err := object(data)
	if err != nil {
		return err
	}
	name, err := nameField(suite, "suite")
	if err != nil {
		return err
	}
	if suites[name] {
		return fmt.Errorf("duplicate suite %s", name)
	}
	suites[name] = true
	var vectors []json.RawMessage
	if err := field(suite, "vectors", &vectors); err != nil {
		return err
	}
	for i, raw := range vectors {
		vector, err := object(raw)
		if err != nil {
			return fmt.Errorf("vector %d: %w", i, err)
		}
		id, err := nameField(vector, "id")
		if err != nil {
			return fmt.Errorf("vector %d: %w", i, err)
		}
		if ids[id] {
			return fmt.Errorf("duplicate vector %s", id)
		}
		ids[id] = true
		ci := true
		if _, present := vector["ci"]; present {
			if err := field(vector, "ci", &ci); err != nil {
				return fmt.Errorf("vector %s: %w", id, err)
			}
		}
		if ci {
			active[id] = true
		}
	}
	return nil
}

// verifyShards checks that the latest record of each slot succeeded for this
// run and that together they account for every active ID exactly once, excluded
// where the policy says so and passed otherwise. It returns the excluded count.
func verifyShards(want target, inventory map[string]bool, workers []byte) (int, error) {
	approved := map[string]bool{}
	for _, pair := range slice1policy.Exclusions() {
		id, goos, _ := strings.Cut(pair, "/")
		if goos != want.goos {
			continue
		}
		if !inventory[id] {
			return 0, fmt.Errorf("exclusion %s names no active vector", pair)
		}
		approved[id] = true
	}

	var entries []json.RawMessage
	if err := json.Unmarshal(workers, &entries); err != nil {
		return 0, fmt.Errorf("workers file: %w", err)
	}
	slots := map[int]bool{}
	seen := map[string]bool{}
	for i, raw := range entries {
		slot, result, manifest, err := workerEntry(raw)
		if err != nil {
			return 0, fmt.Errorf("worker entry %d (slot %d): %w", i, slot, err)
		}
		if slot < 1 || slot > want.count {
			return 0, fmt.Errorf("slot %d: outside 1..%d", slot, want.count)
		}
		if slots[slot] {
			return 0, fmt.Errorf("slot %d: duplicate record", slot)
		}
		slots[slot] = true
		if result != "success" {
			return 0, fmt.Errorf("slot %d: latest result is %q", slot, result)
		}
		passed, excluded, err := readManifest(want, slot, manifest)
		if err != nil {
			return 0, fmt.Errorf("slot %d: %w", slot, err)
		}
		for _, list := range []struct {
			ids      []string
			excluded bool
		}{{passed, false}, {excluded, true}} {
			for _, id := range list.ids {
				switch {
				case !inventory[id]:
					return 0, fmt.Errorf("slot %d: %q is not an active vector", slot, id)
				case seen[id]:
					return 0, fmt.Errorf("slot %d: duplicate vector %s", slot, id)
				case list.excluded && !approved[id]:
					return 0, fmt.Errorf("slot %d: vector %s is excluded without approval on %s", slot, id, want.goos)
				case !list.excluded && approved[id]:
					return 0, fmt.Errorf("slot %d: vector %s must be excluded on %s", slot, id, want.goos)
				}
				seen[id] = true
			}
		}
	}
	// The loop ends at the first gap, so a large count costs nothing.
	for slot := 1; len(slots) < want.count; slot++ {
		if !slots[slot] {
			return 0, fmt.Errorf("slot %d: no record", slot)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(inventory)) {
		if !seen[id] {
			return 0, fmt.Errorf("vector %s is in no shard result", id)
		}
	}
	return len(approved), nil
}

// workerEntry reads one {slot, result, manifest} record of the workers file.
func workerEntry(raw []byte) (slot int, result, manifest string, err error) {
	entry, err := object(raw)
	if err != nil {
		return 0, "", "", err
	}
	// The slot comes first so that any other fault can name it.
	if err := field(entry, "slot", &slot); err != nil {
		return 0, "", "", err
	}
	err = fields(entry, map[string]any{"slot": &slot, "result": &result, "manifest": &manifest})
	return slot, result, manifest, err
}

// readManifest checks one slot's result document against its record and the
// run, and returns its two ID lists.
func readManifest(want target, slot int, manifest string) (passed, excluded []string, err error) {
	document, err := object([]byte(manifest))
	if err != nil {
		return nil, nil, fmt.Errorf("manifest: %w", err)
	}
	var version, attempt, inner, count int
	var sha, runID, goos string
	if err := fields(document, map[string]any{
		"version": &version, "sha": &sha, "run_id": &runID, "attempt": &attempt, "goos": &goos,
		"slot": &inner, "count": &count, "passed": &passed, "excluded": &excluded,
	}); err != nil {
		return nil, nil, fmt.Errorf("manifest: %w", err)
	}
	switch {
	case version != 1:
		err = fmt.Errorf("version %d, want 1", version)
	case sha != want.sha:
		err = fmt.Errorf("sha %q, want %s", sha, want.sha)
	case runID != want.runID:
		err = fmt.Errorf("run_id %q, want %s", runID, want.runID)
	case goos != want.goos:
		err = fmt.Errorf("goos %q, want %s", goos, want.goos)
	case inner != slot:
		err = fmt.Errorf("manifest slot %d does not match its record", inner)
	case count != want.count:
		err = fmt.Errorf("count %d, want %d", count, want.count)
	case attempt < 1 || attempt > want.attempt:
		err = fmt.Errorf("attempt %d is outside 1..%d", attempt, want.attempt)
	case len(passed)+len(excluded) == 0:
		err = errors.New("empty assignment")
	}
	return passed, excluded, err
}

// object decodes exactly one JSON object. Keys keep their spelling, and a
// repeated key is an error rather than a silent override.
func object(data []byte) (map[string]json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	if token, err := decoder.Token(); err != nil || token != json.Delim('{') {
		return nil, errors.New("not a JSON object")
	}
	members := map[string]json.RawMessage{}
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			return nil, err
		}
		name, _ := key.(string)
		if _, repeated := members[name]; repeated {
			return nil, fmt.Errorf("repeated key %q", name)
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
		members[name] = value
	}
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, errors.New("data after the JSON object")
	}
	return members, nil
}

// field decodes a required, non-null member.
func field(members map[string]json.RawMessage, name string, into any) error {
	raw, present := members[name]
	if !present || string(raw) == "null" {
		return fmt.Errorf("%s is missing or null", name)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return nil
}

// fields decodes an object that has exactly the named members.
func fields(members map[string]json.RawMessage, into map[string]any) error {
	for _, name := range slices.Sorted(maps.Keys(into)) {
		if err := field(members, name, into[name]); err != nil {
			return err
		}
	}
	for _, name := range slices.Sorted(maps.Keys(members)) {
		if _, known := into[name]; !known {
			return fmt.Errorf("unknown key %q", name)
		}
	}
	return nil
}

func nameField(members map[string]json.RawMessage, name string) (string, error) {
	var value string
	if err := field(members, name, &value); err != nil {
		return "", err
	}
	if !namePattern.MatchString(value) {
		return "", fmt.Errorf("%s %q is not a frozen name", name, value)
	}
	return value, nil
}
