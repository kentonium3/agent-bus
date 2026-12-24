package buildgate

import (
	"encoding/json"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestShardScripts runs two scripts of slice1-shard.yml. The required Ubuntu row always runs it.
func TestShardScripts(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("bash on PATH can be another system's")
	}
	if _, err := exec.LookPath("bash"); err != nil {
		if runtime.GOOS == "linux" {
			t.Fatal(err)
		}
		t.Skip(err)
	}
	text, err := fs.ReadFile(os.DirFS(moduleRoot(t)), shardWorkflow)
	if err != nil {
		t.Fatal(err)
	}
	shard, err := parseYAML(string(text))
	if err != nil {
		t.Fatal(err)
	}
	// run writes the files to RUNNER_TEMP first.
	run := func(t *testing.T, id string, files, values map[string]string, extra ...string) stepRun {
		t.Helper()
		dir := t.TempDir()
		for name, content := range files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		return runStep(t, shard.get("jobs", "gate").step(id), dir, values, append(extra, "RUNNER_TEMP="+dir)...)
	}

	const limit = 15000                            // bytes, with the final newline
	largest := strings.Repeat(`"`, limit-1) + "\n" // a quote takes two bytes in the reducer's variable
	for _, tc := range []struct{ name, manifest, refused string }{
		{"one line", `{"version":1}` + "\n", ""},
		{"largest", largest, ""},
		{"one byte too many", `"` + largest, "15001 bytes"},
		{"no final newline", `{"version":1}`, "one complete line"},
		{"two lines", "{}\nextra=unused\n", "one complete line"},
		{"text after the line", "{}\nextra=unused", "one complete line"},
		{"zero byte after the line", "{}\n\x00", "one complete line"},
		{"empty", "", "one complete line"},
	} {
		t.Run("publish "+tc.name, func(t *testing.T) {
			got := run(t, "manifest", map[string]string{"shard-result.json": tc.manifest}, nil)
			if tc.refused == "" {
				if got.failed || got.output != "manifest="+tc.manifest {
					t.Errorf("failed %v: published %d bytes\n%s", got.failed, len(got.output), got.log)
				}
			} else if !got.failed || got.output != "" || !strings.Contains(got.log, tc.refused) {
				t.Errorf("failed %v: published %d bytes, want a refusal that says %q\n%s", got.failed, len(got.output), tc.refused, got.log)
			}
		})
	}
	t.Run("four largest manifests fit into NEEDS", func(t *testing.T) {
		selected := map[string]string{}
		for _, family := range selectFamilies {
			selected[family] = "omit:" + family
		}
		needs := map[string]any{"select": map[string]any{"result": "success", "outputs": selected}}
		for _, job := range []string{"s1_windows_1", "s1_windows_2", "s1_windows_3", "s1_windows_4"} {
			needs[job] = map[string]any{"result": "success", "outputs": map[string]string{"manifest": strings.TrimSpace(largest)}}
		}
		value, err := json.MarshalIndent(needs, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		if size := len("NEEDS=") + len(value) + 1; size > 128<<10 {
			t.Errorf("the variable takes %d bytes, but Linux allows %d", size, 128<<10)
		}
	})

	const none, evidence = "No format-2 child launch was recorded.", "#### Format-2 evidence"
	for _, tc := range []struct {
		name, log string
		want      bool
	}{
		{"failed build", "", true},
		{"owner", "shard owns st-migrate-format-2\nproduct failures (1)\n", true},
		{"other shard", "passed (1)\n", false},
	} {
		t.Run("summary "+tc.name, func(t *testing.T) {
			files := map[string]string{}
			if tc.log != "" {
				files["vectorgate.txt"] = tc.log
			}
			got := run(t, "summary", files, map[string]string{
				"inputs.slot }}/${{ inputs.count": "1/3", "steps.gate.outputs.probe": "",
				"steps.candidate.outcome": "failure", "steps.candidate.outputs.seconds": "",
				"steps.format2.outcome": "skipped", "steps.format2.outputs.seconds": "",
				"steps.gate.outcome": "skipped", "steps.gate.outputs.seconds": "", "steps.probe_trace.outcome": "skipped",
			}, "RUNNER_OS=Linux")
			if got.failed || strings.Contains(got.summary, none) != tc.want || strings.Contains(got.summary, evidence) != tc.want {
				t.Errorf("failed %v: launch evidence wanted %v\n%s%s", got.failed, tc.want, got.log, got.summary)
			}
		})
	}
}
