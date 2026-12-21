package run

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
)

func TestHostedVectorsManagedPreflight(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	pkg, findings := load.Load(filepath.Join(root, "docs", "design", "slice-4-contracts"))
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	found := 0
	for _, suite := range pkg.Suites {
		if suite.Suite != "hosted" {
			continue
		}
		for i := range suite.Vectors {
			v := &suite.Vectors[i]
			found++
			if v.CI == nil || !*v.CI {
				t.Errorf("%s must be active", v.ID)
			}
			setup := suite.Setup
			if v.Setup != nil {
				setup = *v.Setup
			}
			chain, err := FixtureChain(pkg, setup)
			if err != nil {
				t.Fatal(err)
			}
			for _, goos := range []string{"linux", "darwin"} {
				if reason, pending := Preflight(chain, v, Managed, goos); pending {
					t.Errorf("%s on %s has a managed gap: %s", v.ID, goos, reason)
				}
				if _, pending := Preflight(chain, v, External, goos); !pending {
					t.Errorf("%s on %s must require a managed fixture", v.ID, goos)
				}
			}
		}
	}
	if found != 14 {
		t.Fatalf("found %d hosted vectors, want 14", found)
	}
}

func TestHostedBaseFixtureRequiresSeparateExecutable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("hosted base fixture uses POSIX executables")
	}
	dir := t.TempDir()
	base, candidate := filepath.Join(dir, "base"), filepath.Join(dir, "candidate")
	for _, path := range []string{base, candidate} {
		if err := os.WriteFile(path, nil, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if got, err := hostedBasePath(candidate, base); err != nil || got != base {
		t.Fatalf("separate fixture executable: %v", err)
	}
	for _, input := range []string{"", candidate, dir, filepath.Join(dir, "missing")} {
		if _, err := hostedBasePath(candidate, input); err == nil {
			t.Error("accepted missing, unsuitable or candidate-as-base input")
		}
	}
	x := &executor{cli: candidate, vectorID: "hc-seat-configure-reopen"}
	x.hostedState().base.Store(&base)
	if x.hostedBinary(candidate) != base || x.hostedBinary("format2") != "format2" {
		t.Fatal("base must replace only the primary CLI in the old-suite phase")
	}
	x.hostedState().base.Store(nil)
	if x.hostedBinary(candidate) != candidate {
		t.Fatal("candidate must own strict reopen")
	}
}

func TestHostedStatusAbsenceAndProjection(t *testing.T) {
	const shape = `{"data":{"store":{"format":3,"binary_format":3},"counters":{"codes.disabled":2}%s}}`
	for _, tc := range []struct {
		field string
		args  hostedStatusArgs
		ok    bool
	}{
		{"", hostedStatusArgs{Disabled: true}, true},
		{`,"hosted_backend":null`, hostedStatusArgs{}, false},
		{`,"hosted_backend":{"setting":"off","source":"default","health":"ok"}`, hostedStatusArgs{}, false},
		{`,"hosted_backend":{"setting":"off","source":"feature_record","health":"ok"}`, hostedStatusArgs{Setting: "off", Source: "feature_record", Health: "ok"}, true},
		{`,"hosted_backend":{"setting":"on","source":"feature_record","health":"ok","program":"redacted"}`, hostedStatusArgs{Setting: "on", Source: "feature_record", Health: "ok"}, false},
	} {
		if err := checkHostedStatus([]byte(strings.Replace(shape, "%s", tc.field, 1)), tc.args, "3"); (err == nil) != tc.ok {
			t.Errorf("unexpected status verdict for args %+v: %v", tc.args, err)
		}
	}
}
