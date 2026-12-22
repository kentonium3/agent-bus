package e2e

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

func installRehearsalBinaries(t *testing.T) (format2, format3, moduleRoot string) {
	t.Helper()
	if os.Getenv("AGENT_BUS_FORMAT3_BIN") == "" {
		t.Skip("set AGENT_BUS_FORMAT3_BIN to the HEAD binary to run the install rehearsal")
	}
	format2, format3, moduleRoot = migrationRehearsalBinaries(t)
	for _, path := range []*string{&format2, &format3} {
		absolute, err := filepath.Abs(*path)
		if err != nil {
			t.Fatal("could not resolve the rehearsal binary")
		}
		*path = absolute
	}
	return format2, format3, moduleRoot
}

func installBinaryName() string {
	if runtime.GOOS == "windows" {
		return "agent-bus.exe"
	}
	return "agent-bus"
}

type installRehearsal struct {
	*rehearsal
	rootDir, moduleRoot string
	installer           actor
	previous, head      string
}

func newInstallRehearsal(t *testing.T, format2, format3, moduleRoot string, workers, capacity int) *installRehearsal {
	t.Helper()
	r := setupHistoricalRehearsal(t, format2, moduleRoot, workers, capacity)
	return &installRehearsal{
		rehearsal: r, rootDir: filepath.Join(physicalTempDir(t), "install root"), moduleRoot: moduleRoot,
		installer: actor{format3, r.operator.home}, previous: format2, head: format3,
	}
}

type rehearsalRelease struct{ dir, pin, id string }

func (r *installRehearsal) release(t *testing.T, version string, format int, binary string) rehearsalRelease {
	t.Helper()
	name := installBinaryName()
	raw := readRehearsalFile(t, binary)
	manifest := marshal(t, map[string]any{
		"schema_version": 1, "version": version, "store_format": format,
		"artefacts": []map[string]any{{
			"os": runtime.GOOS, "arch": runtime.GOARCH, "file": name,
			"sha256": fmt.Sprintf("%x", sha256.Sum256(raw)), "size": len(raw),
		}},
	})
	pin := fmt.Sprintf("%x", sha256.Sum256(manifest))
	id := version + "-" + pin[:12]
	// The existing wrapper locates real-bin under release-fixtures/<release-id>
	// by walking up from the staged release.
	dir := filepath.Join(filepath.Dir(r.rootDir), "release-fixtures", id)
	if err := os.MkdirAll(dir, 0700); err != nil {
		t.Fatal("could not create local release source")
	}
	if os.WriteFile(filepath.Join(dir, name), raw, 0700) != nil ||
		os.WriteFile(filepath.Join(dir, "release.json"), manifest, 0600) != nil {
		t.Fatal("could not write local release source")
	}
	return rehearsalRelease{dir, pin, id}
}

func (r *installRehearsal) wrappedRelease(t *testing.T) rehearsalRelease {
	t.Helper()
	binary := filepath.Join(t.TempDir(), installBinaryName())
	cmd := exec.CommandContext(t.Context(), "go", "build", "-o", binary, "./internal/contracttest/releasefixture/wrapper")
	cmd.Dir = r.moduleRoot
	cmd.Env = append(cmd.Environ(), "GOTOOLCHAIN=go1.27.4")
	if err := cmd.Run(); err != nil {
		t.Fatalf("could not build the wrapper release (%T)", err)
	}
	release := r.release(t, "0.5.0", storage.CurrentFormat, binary)
	if err := os.WriteFile(filepath.Join(release.dir, "real-bin"), []byte(r.head), 0600); err != nil {
		t.Fatal("could not configure the wrapper release")
	}
	return release
}

func (r *installRehearsal) applyArgs(t *testing.T, release rehearsalRelease) ([]string, string) {
	t.Helper()
	flags := []string{"--install-root", r.rootDir, "--source", release.dir, "--sha256", release.pin, "--root", r.root}
	var data struct {
		Plan struct {
			Digest string
			Scope  struct{ Kind string }
		}
	}
	decodeData(t, runOK(t, r.installer, "plan release", append([]string{"install", "plan"}, flags...)...), &data)
	if data.Plan.Scope.Kind != "binary+store" || !digestPattern.MatchString(data.Plan.Digest) {
		t.Fatal("expected a binary+store approval digest")
	}
	return append(append([]string{"install", "apply"}, flags...), "--approve", data.Plan.Digest, "--yes"), data.Plan.Digest
}

func (r *installRehearsal) installPrevious(t *testing.T) rehearsalRelease {
	t.Helper()
	stopRehearsal(t, r.server)
	release := r.release(t, "0.4.0", 2, r.previous)
	args, _ := r.applyArgs(t, release)
	r.installer.run(t, "install the pinned release", 0, contract.CodeRestartRequired, args...)
	r.assertPointer(t, release, r.previous)
	return release
}

func (r *installRehearsal) pointer(t *testing.T) string {
	t.Helper()
	target, err := platform.ReadPointer(filepath.Join(r.rootDir, "current"))
	if err != nil {
		t.Fatalf("could not read the active release pointer (%T)", err)
	}
	return target
}

func (r *installRehearsal) currentBinary() string {
	return filepath.Join(r.rootDir, "current", installBinaryName())
}

func (r *installRehearsal) assertPointer(t *testing.T, release rehearsalRelease, binary string) {
	t.Helper()
	target := r.pointer(t)
	if !filepath.IsAbs(target) {
		target = filepath.Join(r.rootDir, target)
	}
	relative, err := filepath.Rel(r.rootDir, target)
	if err != nil || relative != filepath.Join("releases", release.id) ||
		fileHash(t, r.currentBinary()) != fileHash(t, binary) {
		t.Fatal("the pointer did not select the expected release binary")
	}
}

func (r *installRehearsal) restartInstalled(t *testing.T, binary string) {
	t.Helper()
	r.operator.bin = r.currentBinary()
	r.restart(t)
	r.operator.bin, r.lead.bin, r.worker.bin = binary, binary, binary
}

type installJournalStep struct {
	Name, Outcome, Direction, Case string
}

type installJournal struct {
	Operation, State string
	Result           contract.Code
	Approval         struct{ Digest string }
	Steps            []installJournalStep
	Migration        *struct {
		Evidence         string
		PreStamp         struct{ Format int } `json:"pre_stamp"`
		TargetFormat     int                  `json:"target_format"`
		IntentGeneration uint64               `json:"intent_generation"`
		GenerationAfter  uint64               `json:"generation_after"`
		SnapshotSHA256   string               `json:"snapshot_sha256"`
	}
}

func (r *installRehearsal) journal(t *testing.T, digest, operation string, result contract.Code) installJournal {
	t.Helper()
	dir := filepath.Join(r.rootDir, "journal")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal("could not read the install journal directory")
	}
	var found []installJournal
	for _, entry := range entries {
		var journal installJournal
		if json.Unmarshal(readRehearsalFile(t, filepath.Join(dir, entry.Name())), &journal) != nil {
			t.Fatal("could not decode the install journal")
		}
		if journal.Approval.Digest == digest && journal.Operation == operation {
			found = append(found, journal)
		}
	}
	if len(found) != 1 || found[0].State != "closed" || found[0].Result != result {
		t.Fatalf("expected one closed %s journal with result %s", operation, result)
	}
	return found[0]
}

func (j installJournal) requireSteps(t *testing.T, names ...string) {
	t.Helper()
	next := 0
	for _, step := range j.Steps {
		if step.Name == names[next] && step.Outcome == "ok" {
			next++
			if next == len(names) {
				return
			}
		}
	}
	t.Fatalf("missing ordered install journal steps %v", names[next:])
}

func (j installJournal) requireMigration(t *testing.T) {
	t.Helper()
	m := j.Migration
	if m == nil || m.Evidence != "chain" || m.PreStamp.Format != 2 || m.TargetFormat != storage.CurrentFormat ||
		m.GenerationAfter <= m.IntentGeneration || !digestPattern.MatchString(m.SnapshotSHA256) {
		t.Fatal("expected journal evidence of a committed format-2 to current-format migration")
	}
}

func (j installJournal) requireAutomaticRollback(t *testing.T, mode string) {
	t.Helper()
	for _, step := range j.Steps {
		switch step.Name {
		case "checked":
			t.Fatal("the new release unexpectedly passed its health check")
		case "rolling_back":
			if step.Direction != "automatic" || step.Case != mode {
				t.Fatalf("expected automatic rollback case %s", mode)
			}
		}
	}
}

func sendInstallRehearsalMessage(t *testing.T, lead rehearsalSession, keyFile, bodyFile string, replayed bool) map[string]any {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := lead.command(ctx, "message", "send", "--conversation", lead.ref, "--to", "role:worker",
		"--kind", "question", "--body-file", bodyFile, "--retry-key-file", keyFile)
	raw, err := cmd.Output()
	if err != nil && cmd.ProcessState == nil {
		t.Fatal("could not start the keyed message command")
	}
	reply := checkReply(t, "send keyed message", "message.send", nil, raw, cmd.ProcessState.ExitCode(), 0, contract.CodeOK)
	var flags struct{ Replayed bool }
	if json.Unmarshal(raw, &flags) != nil || flags.Replayed != replayed {
		t.Fatalf("expected keyed message replayed=%t", replayed)
	}
	var result map[string]any
	decodeData(t, reply, &result)
	return result
}
