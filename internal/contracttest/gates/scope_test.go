package gates

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var scopePatterns = []struct {
	label   string
	pattern *regexp.Regexp
}{
	{"seat operation", regexp.MustCompile(`\bseat\.(configure|start|report|pause|status)\b`)},
	{"wake handover operation", regexp.MustCompile(`wake\.handover_`)},
	{"launch command", regexp.MustCompile(`agent-bus start\b`)},
	{"launch child", regexp.MustCompile(`launch-child`)},
	{"seats anchor", regexp.MustCompile(`\]\(#seats\)`)},
	{"terminal backend anchor", regexp.MustCompile(`\]\(#terminal-backend\)`)},
	{"rollback journal state", rollingBack},
	{"reverse export", reverseExport},
}

var countedRepeat = regexp.MustCompile(`\{([0-9]+)(?:,([0-9]*))?\}`)

func oversizedRepeat(pattern string) bool {
	for _, match := range countedRepeat.FindAllStringSubmatch(pattern, -1) {
		for _, bound := range match[1:] {
			if bound == "" {
				continue
			}
			n, err := strconv.ParseUint(bound, 10, 64)
			if err != nil || n > 1000 {
				return true
			}
		}
	}
	return false
}

func checkScope(root string) []string {
	var failures []string
	walkFiles(root, sliceOne, &failures, func(path string) {
		data, ok := readFile(root, path, &failures)
		if !ok {
			return
		}
		for _, rule := range scopePatterns {
			for _, match := range rule.pattern.FindAllIndex(data, -1) {
				if path == freezeMD && (rule.label == "seat operation" || rule.label == "launch child") && isD63FreezeRow(data, match[0]) {
					continue
				}
				line := 1 + bytes.Count(data[:match[0]], []byte("\n"))
				failures = append(failures, violation(path, line, rule.label))
			}
		}
		if strings.HasPrefix(path, sliceOne+"/schemas/") && strings.HasSuffix(path, ".json") {
			checkSchemaRepeats(path, data, &failures)
		}
	})
	walkFiles(root, "internal/schemacheck", &failures, func(path string) {
		data, ok := readFile(root, path, &failures)
		if !ok {
			return
		}
		for i, line := range markdownLines(data) {
			for _, token := range []string{"compilePattern", "UseRegexpEngine"} {
				if strings.Contains(line, token) {
					failures = append(failures, violation(path, i+1, token))
				}
			}
		}
	})
	return failures
}

func isD63FreezeRow(data []byte, offset int) bool {
	start := bytes.LastIndexByte(data[:offset], '\n') + 1
	row, _, _ := bytes.Cut(data[start:], []byte("\n"))
	// Only the ruled cross-slice wording in the frozen D63 row is in scope.
	const digest = "9ff587ac915337b8342cf64df819ce634d671be76d19cc9d0d81903db873a6b1"
	return bytes.HasPrefix(row, []byte("| D63 |")) &&
		fmt.Sprintf("%x", sha256.Sum256(bytes.TrimSuffix(row, []byte("\r")))) == digest
}

func checkSchemaRepeats(path string, data []byte, failures *[]string) {
	var schema any
	if err := json.Unmarshal(data, &schema); err != nil {
		*failures = append(*failures, path+": invalid schema JSON")
		return
	}
	check := func(pattern string) {
		if !oversizedRepeat(pattern) {
			return
		}
		encoded, _ := json.Marshal(pattern)
		index := max(0, bytes.Index(data, encoded))
		line := 1 + bytes.Count(data[:index], []byte("\n"))
		*failures = append(*failures, violation(filepath.ToSlash(path), line, "counted repeat above 1000"))
	}
	var visit func(any)
	visit = func(value any) {
		switch value := value.(type) {
		case map[string]any:
			if pattern, ok := value["pattern"].(string); ok {
				check(pattern)
			}
			if properties, ok := value["patternProperties"].(map[string]any); ok {
				for pattern := range properties {
					check(pattern)
				}
			}
			for _, child := range value {
				visit(child)
			}
		case []any:
			for _, child := range value {
				visit(child)
			}
		}
	}
	visit(schema)
}

func TestScope(t *testing.T) {
	checkRealTree(t, checkScope)
	checkControl(t, checkScope, "scope", "seat operation", "wake handover operation",
		"launch command", "launch child", "seats anchor", "terminal backend anchor",
		"rollback journal state", "reverse export", "compilePattern", "UseRegexpEngine")
	checkControl(t, checkScope, "repeats", "counted repeat above 1000",
		"counted repeat above 1000", "counted repeat above 1000")
}
