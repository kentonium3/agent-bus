package load

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const CoverageDelegationFile = "coverage-delegation.json"

type CoverageDelegation struct {
	Code, Owner string
}

var packageID = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

// ReadCoverageDelegations reads only the declaring package's optional metadata.
// A nil slice and nil error indicate the file is absent.
func ReadCoverageDelegations(dir string) ([]CoverageDelegation, error) {
	data, err := os.ReadFile(filepath.Join(dir, CoverageDelegationFile))
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.New(fileProblem(err, "coverage delegation file"))
	}
	var items []json.RawMessage
	if json.Unmarshal(data, &items) != nil || items == nil {
		return nil, errors.New("expected an array of coverage delegations")
	}
	delegations := make([]CoverageDelegation, 0, len(items))
	seen := make(map[string]bool)
	for i, item := range items {
		entry, err := decodeDelegation(item)
		if err != nil {
			return nil, fmt.Errorf("entry %d: %w", i, err)
		}
		if seen[entry.Code] {
			return nil, fmt.Errorf("duplicate delegation for code %q (owner %q)", entry.Code, entry.Owner)
		}
		seen[entry.Code] = true
		delegations = append(delegations, entry)
	}
	return delegations, nil
}

func decodeDelegation(item json.RawMessage) (CoverageDelegation, error) {
	decoder := json.NewDecoder(bytes.NewReader(item))
	token, _ := decoder.Token() // The array decoder already checked JSON syntax.
	invalid := errors.New("expected an object with exactly code and owner as non-empty strings")
	if token != json.Delim('{') {
		return CoverageDelegation{}, invalid
	}
	fields := make(map[string]string, 2)
	for decoder.More() {
		key, _ := decoder.Token()
		name := key.(string)
		var value string
		if _, exists := fields[name]; exists || decoder.Decode(&value) != nil || strings.TrimSpace(value) == "" {
			return CoverageDelegation{}, invalid
		}
		fields[name] = value
	}
	code, owner := fields["code"], fields["owner"]
	if len(fields) != 2 || code == "" || owner == "" {
		return CoverageDelegation{}, invalid
	}
	if !packageID.MatchString(owner) {
		return CoverageDelegation{}, fmt.Errorf("code %q: invalid owner package id %q", code, owner)
	}
	return CoverageDelegation{Code: code, Owner: owner}, nil
}
