package gates

import (
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

var markdownLink = regexp.MustCompile(`\]\(([^)]+)\)`)

func headingSlug(heading string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case unicode.IsLetter(r), unicode.IsNumber(r), unicode.IsMark(r), r == '-', r == '_':
			return unicode.ToLower(r)
		case r == ' ':
			return '-'
		default:
			return -1
		}
	}, heading)
}

func checkLinks(root string) []string {
	var failures []string
	for _, name := range []string{"README.md", "surfaces.md", "contract-tests.md", "freeze.md"} {
		path := sliceOne + "/" + name
		data, ok := readFile(root, path, &failures)
		if !ok {
			continue
		}
		lines := markdownLines(data)
		headings, _ := markdownStructure(lines)
		anchors := make(map[string]bool)
		for i := range lines {
			heading, ok := headings[i]
			if !ok {
				continue
			}
			base := headingSlug(heading)
			slug := base
			for n := 1; anchors[slug]; n++ {
				slug = base + "-" + strconv.Itoa(n)
			}
			anchors[slug] = true
		}
		for i, line := range lines {
			for _, match := range markdownLink.FindAllStringSubmatch(line, -1) {
				target, err := url.Parse(strings.Trim(match[1], "<>"))
				switch {
				case err != nil:
					failures = append(failures, violation(path, i+1, "invalid link target"))
				case target.IsAbs() || target.Host != "":
					continue
				case target.Path == "" && target.Fragment != "":
					if !anchors[target.Fragment] {
						failures = append(failures, violation(path, i+1, "dangling anchor"))
					}
				case target.Path != "":
					dest := filepath.Join(root, sliceOne, filepath.FromSlash(target.Path))
					if _, err := os.Stat(dest); err != nil {
						failures = append(failures, violation(path, i+1, "missing relative link target"))
					}
				}
			}
		}
	}
	return failures
}

func TestLinks(t *testing.T) {
	checkRealTree(t, checkLinks)
	checkControl(t, checkLinks, "links", "dangling anchor")
}
