package hygiene

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"
	"unicode"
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
		if strings.HasPrefix(detector, "pattern:") || detector == nodeIDIdentity {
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

const nodeIDIdentity = "node_id_identity"

var nodeIDDigest = regexp.MustCompile(`[0-9a-fA-F]{12}`)

type identities struct {
	digests          map[string]struct{}
	privatePathParts map[string]struct{}
}

func loadIdentities(filename string) (identities, error) {
	if filename == "" {
		return identities{}, nil
	}
	raw, err := os.ReadFile(filename)
	if err != nil {
		return identities{}, errors.New("could not read private identities file")
	}
	if !utf8.Valid(raw) {
		return identities{}, errors.New("private identities file is not valid UTF-8")
	}
	result := identities{make(map[string]struct{}), make(map[string]struct{})}
	for index, line := range strings.Split(string(raw), "\n") {
		pair, _, _ := strings.Cut(line, "#")
		pair = strings.TrimSpace(pair)
		if pair == "" {
			continue
		}
		host, user, ok := strings.Cut(pair, ":")
		if !ok || host == "" || user == "" || strings.Contains(user, ":") ||
			strings.ContainsFunc(pair, unicode.IsSpace) {
			return identities{}, fmt.Errorf("private identities file:%d: expected hostname:username", index+1)
		}
		sum := sha256.Sum256([]byte(pair))
		digest := hex.EncodeToString(sum[:6])
		result.digests[digest] = struct{}{}
		result.privatePathParts[digest] = struct{}{}
		result.privatePathParts[strings.ToLower(host)] = struct{}{}
		result.privatePathParts[strings.ToLower(user)] = struct{}{}
	}
	return result, nil
}

func (ids identities) matches(line string) bool {
	if len(ids.digests) == 0 {
		return false
	}
	for _, match := range nodeIDDigest.FindAllStringIndex(line, -1) {
		start, end := match[0], match[1]
		if !wordBefore(line, start) && !wordAfter(line, end) {
			if _, found := ids.digests[strings.ToLower(line[start:end])]; found {
				return true
			}
		}
	}
	return false
}

func (ids identities) redactPath(label string) bool {
	label = strings.ToLower(label)
	for part := range ids.privatePathParts {
		if strings.Contains(label, part) {
			return true
		}
	}
	return false
}
