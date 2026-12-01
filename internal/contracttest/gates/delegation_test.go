package gates

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/contracttest/validate"
)

func TestCoverageDelegation(t *testing.T) {
	checkRealTree(t, func(root string) []string {
		return checkDelegations(filepath.Join(root, "docs", "design"))
	})
}

func checkDelegations(root string) []string {
	dirs, err := os.ReadDir(root)
	if err != nil {
		return []string{"cannot read contract package directory"}
	}
	packages := make(map[string]string)
	for _, dir := range dirs {
		if dir.IsDir() {
			packages[dir.Name()] = filepath.Join(root, dir.Name())
		}
	}
	var failures []string
	declaredBy := make(map[string]string)
	for _, dir := range dirs {
		id := dir.Name()
		if !dir.IsDir() || !strings.HasSuffix(id, "-contracts") {
			continue
		}
		entries, err := load.ReadCoverageDelegations(packages[id])
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s/%s: %v", id, load.CoverageDelegationFile, err))
			continue
		}
		if len(entries) == 0 {
			continue
		}
		pkg, _ := load.Load(packages[id])
		codes, err := load.DeclaredCodes(pkg)
		for _, entry := range entries {
			label := fmt.Sprintf("%s: code %q, owner %q", id, entry.Code, entry.Owner)
			catalogueHasCode := slices.ContainsFunc(codes, func(code model.CodeEntry) bool { return code.Code == entry.Code })
			if prior, exists := declaredBy[entry.Code]; exists {
				failures = append(failures, fmt.Sprintf("%s: duplicate delegation (also declared by %s)", label, prior))
				continue
			}
			declaredBy[entry.Code] = label
			switch {
			case err != nil || !catalogueHasCode:
				failures = append(failures, label+": code is absent from the declaring catalogue")
			case packages[entry.Owner] == "":
				failures = append(failures, label+": unknown owner package")
			default:
				if reason := checkDelegationOwner(packages, id, entry); reason != "" {
					failures = append(failures, label+": "+reason)
				}
			}
		}
	}
	return failures
}

func checkDelegationOwner(packages map[string]string, declaring string, entry load.CoverageDelegation) string {
	seen := make(map[string]bool)
	for id := entry.Owner; packages[id] != "" && !seen[id]; {
		seen[id] = true
		base, err := load.BasePackageID(packages[id])
		if err != nil {
			return fmt.Sprintf("invalid base declaration in %s: %v", id, err)
		}
		if base == declaring && entry.Owner != declaring {
			pkg, findings := load.Load(packages[entry.Owner])
			if len(findings) != 0 {
				return fmt.Sprintf("cannot load owner package: %s: %s", findings[0].File, findings[0].Message)
			}
			if validate.LiteralCICodes(pkg)[entry.Code] {
				return ""
			}
			return "owner has no literal CI vector for code"
		}
		id = base
	}
	return "owner base chain does not include the declaring package"
}

func TestCoverageDelegationControls(t *testing.T) {
	for _, tc := range []struct {
		name, diagnostic string
	}{
		{"good", ""},
		{"unknown-owner", `base-contracts: code "sample", owner "missing-contracts": unknown owner package`},
		{"unrelated-owner", `base-contracts: code "sample", owner "owner-contracts": owner base chain does not include`},
		{"no-vector", `base-contracts: code "sample", owner "owner-contracts": owner has no literal CI vector`},
		{"no-ci", `base-contracts: code "sample", owner "owner-contracts": owner has no literal CI vector`},
		{"placeholder", `base-contracts: code "sample", owner "owner-contracts": owner has no literal CI vector`},
		{"fixture-only", `base-contracts: code "sample", owner "owner-contracts": owner has no literal CI vector`},
		{"misspelled", `base-contracts: code "sampl", owner "owner-contracts": code is absent`},
		{"two-owners", `other-contracts: code "sample", owner "second-contracts": duplicate delegation (also declared by base-contracts`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := readDelegationFixture(t, "good")
			if tc.name != "good" {
				maps.Copy(files, readDelegationFixture(t, tc.name))
			}
			root := t.TempDir()
			for path, data := range files {
				pkg, _, _ := strings.Cut(path, "/")
				for _, dir := range []string{pkg + "/schemas", pkg + "/vectors", filepath.Dir(path)} {
					if err := os.MkdirAll(filepath.Join(root, dir), 0700); err != nil {
						t.Fatal(err)
					}
				}
				if err := os.WriteFile(filepath.Join(root, pkg, "contract-tests.md"), nil, 0600); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(root, path), data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			got := checkDelegations(root)
			if tc.diagnostic == "" {
				if len(got) != 0 {
					t.Fatalf("got %v, want no findings", got)
				}
			} else if len(got) != 1 || !strings.Contains(got[0], tc.diagnostic) {
				t.Fatalf("got %v, want one finding containing %q", got, tc.diagnostic)
			}
		})
	}
}

// Control files overlay a small shared package tree.
func readDelegationFixture(t *testing.T, name string) map[string]json.RawMessage {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "delegation", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var files map[string]json.RawMessage
	if err := json.Unmarshal(data, &files); err != nil {
		t.Fatal(err)
	}
	return files
}
