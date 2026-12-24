package buildgate

import (
	"encoding/json"
	"errors"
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
	// run returns the script's log and the file that GitHub would read. Each file is written to RUNNER_TEMP first.
	run := func(t *testing.T, id, result string, files map[string]string, env ...string) (string, string, error) {
		t.Helper()
		dir := t.TempDir()
		files["script.sh"] = shard.get("jobs", "gate").step(id).get("run").str()
		for name, content := range files {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		cmd := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", filepath.Join(dir, "script.sh"))
		cmd.Env = append([]string{"PATH=" + os.Getenv("PATH"), "RUNNER_TEMP=" + dir, result + "=" + filepath.Join(dir, "result")}, env...)
		log, runErr := cmd.CombinedOutput()
		data, err := os.ReadFile(filepath.Join(dir, "result"))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			t.Fatal(err)
		}
		return string(log), string(data), runErr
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
			log, output, err := run(t, "manifest", "GITHUB_OUTPUT", map[string]string{"shard-result.json": tc.manifest})
			if tc.refused == "" {
				if err != nil || output != "manifest="+tc.manifest {
					t.Errorf("%v: published %d bytes\n%s", err, len(output), log)
				}
			} else if err == nil || output != "" || !strings.Contains(log, tc.refused) {
				t.Errorf("%v: published %d bytes, want a refusal that says %q\n%s", err, len(output), tc.refused, log)
			}
		})
	}
	t.Run("four largest manifests fit into NEEDS", func(t *testing.T) {
		needs := map[string]any{"select": map[string]any{"result": "success", "outputs": map[string]string{}}}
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
			log, summary, err := run(t, "summary", "GITHUB_STEP_SUMMARY", files, "RUNNER_OS=Linux", "SHARD=1/3", "CANDIDATE_OUTCOME=failure", "CANDIDATE_SECONDS=",
				"FORMAT2_OUTCOME=skipped", "FORMAT2_SECONDS=", "GATE_OUTCOME=skipped", "GATE_SECONDS=", "MIGRATION_OUTCOME=", "TRACE_OUTCOME=skipped")
			if err != nil || strings.Contains(summary, none) != tc.want || strings.Contains(summary, evidence) != tc.want {
				t.Errorf("%v: launch evidence wanted %v\n%s%s", err, tc.want, log, summary)
			}
		})
	}
}
