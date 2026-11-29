package hygiene

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"strings"
	"unicode/utf8"
)

type allowance struct {
	glob      string
	detector  string
	recursive bool
}

func loadAllowlist(filename string) ([]allowance, error) {
	raw, err := os.ReadFile(filename)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.New("could not read .hygiene-allow")
	}
	if !utf8.Valid(raw) {
		return nil, errors.New(".hygiene-allow is not valid UTF-8")
	}
	var rules []allowance
	for index, line := range strings.Split(string(raw), "\n") {
		line, _, _ = strings.Cut(line, "#")
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) != 2 {
			return nil, fmt.Errorf(".hygiene-allow:%d: expected a path glob and detector", index+1)
		}
		glob, recursive := strings.CutPrefix(fields[0], "**/")
		if _, err := path.Match(glob, ""); err != nil || glob == "" {
			return nil, fmt.Errorf(".hygiene-allow:%d: invalid path glob", index+1)
		}
		detector := fields[1]
		if strings.HasPrefix(detector, "pattern:") {
			return nil, fmt.Errorf(".hygiene-allow:%d: detector cannot be suppressed", index+1)
		}
		rules = append(rules, allowance{glob, detector, recursive})
	}
	return rules, nil
}

func isAllowed(rules []allowance, relative, detector string) bool {
	if relative == "" {
		return false
	}
	for _, rule := range rules {
		if rule.detector != detector {
			continue
		}
		suffix := relative
		for {
			if matched, _ := path.Match(rule.glob, suffix); matched {
				return true
			}
			_, rest, hasDirectory := strings.Cut(suffix, "/")
			if !rule.recursive || !hasDirectory {
				break
			}
			suffix = rest
		}
	}
	return false
}
