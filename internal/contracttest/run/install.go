package run

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func init() {
	register(registration{"release_fixture", withProviderArgs(handleReleaseFixture), managedOnly})
	register(registration{"install_inspect", withProviderArgs(handleInstallInspect), managedOnly})
	register(registration{"store_stamp", withProviderArgs(handleStoreStamp), managedOnly})
	register(registration{"run_until_marker", withProviderArgs(handleRunUntilMarker), managedOnly})
}

const releaseFixtureDir = "release-fixtures"

type releaseFixtureArgs struct {
	Into, Binary, Version string
	StoreFormat           *int `json:"store_format"`
	AlterArtefact         bool `json:"alter_artefact"`
	OtherPlatform         bool `json:"other_platform"`
}

type fixtureArtefact struct {
	OS     string `json:"os"`
	Arch   string `json:"arch"`
	File   string `json:"file"`
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
}

func handleReleaseFixture(ctx context.Context, x *executor, args releaseFixtureArgs) error {
	if args.Into == "" {
		return errors.New("release_fixture requires into")
	}
	format, _ := strconv.Atoi(string(x.vars.currentFormat))
	if args.Binary == "secondary" {
		format = 2
	}
	if args.StoreFormat != nil {
		format = *args.StoreFormat
	}
	if args.Version == "" {
		args.Version = "1.0.0"
	}
	binary, real, err := x.releaseBinary(ctx, args.Binary, format)
	if err != nil {
		return err
	}

	base := filepath.Join(x.tmp, releaseFixtureDir)
	if err := x.workspaceMkdir(base, 0700); err != nil {
		return errors.New("cannot create release fixture directory")
	}
	scratch, err := os.MkdirTemp(base, "build-")
	if err != nil {
		return errors.New("cannot create temporary release fixture")
	}
	defer os.RemoveAll(scratch)
	arch := runtime.GOARCH
	if args.OtherPlatform {
		arch = "arm64"
		if runtime.GOARCH == arch {
			arch = "amd64"
		}
	}
	artefact := fixtureArtefact{OS: runtime.GOOS, Arch: arch, File: releaseExecutable()}
	path := filepath.Join(scratch, artefact.File)
	artefact.Size, artefact.SHA256, err = copyReleaseArtefact(binary, path)
	if err != nil {
		return errors.New("cannot copy release fixture artefact")
	}
	if args.AlterArtefact {
		// Change the bytes while preserving the size so only the digest check fails.
		file, err := os.OpenFile(path, os.O_RDWR, 0)
		if err != nil {
			return errors.New("cannot open artefact for alteration")
		}
		var first [1]byte
		_, err = file.ReadAt(first[:], 0)
		if err == nil {
			first[0] ^= 1
			_, err = file.WriteAt(first[:], 0)
		}
		if errors.Join(err, file.Close()) != nil {
			return errors.New("cannot alter release fixture artefact")
		}
	}
	manifest, err := json.Marshal(struct {
		SchemaVersion int               `json:"schema_version"`
		Version       string            `json:"version"`
		StoreFormat   int               `json:"store_format"`
		Artefacts     []fixtureArtefact `json:"artefacts"`
	}{1, args.Version, format, []fixtureArtefact{artefact}})
	if err != nil {
		return err
	}
	digest := fmt.Sprintf("%x", sha256.Sum256(manifest))
	id := args.Version + "-" + digest[:12]
	// Invalid versions are useful fixtures. Do not use an unsafe version as a path.
	name := id
	if strings.ContainsAny(id, "/\\:") || !filepath.IsLocal(id) {
		name = digest
	}
	if err := os.WriteFile(filepath.Join(scratch, "release.json"), manifest, 0600); err != nil {
		return errors.New("cannot write release fixture manifest")
	}
	if real != "" {
		if err := os.WriteFile(filepath.Join(scratch, "real-bin"), []byte(real), 0600); err != nil {
			return errors.New("cannot write release helper configuration")
		}
	}
	dir := filepath.Join(base, name)
	// A fixture with a corrupted artefact must not replace a clean one.
	if args.AlterArtefact {
		dir += "-corrupt"
	}
	state := x.state("release-fixture.publish", func() any { return new(sync.Mutex) }).(*sync.Mutex)
	state.Lock()
	defer state.Unlock()
	if _, err := os.Stat(dir); errors.Is(err, os.ErrNotExist) {
		if err := os.Rename(scratch, dir); err != nil {
			return errors.New("cannot publish release fixture")
		}
	} else if err != nil {
		return errors.New("cannot inspect release fixture directory")
	}
	return x.vars.commit(map[string]match.Value{
		args.Into + ".dir": {V: dir}, args.Into + ".manifest_sha256": {V: digest},
		args.Into + ".release_id": {V: id},
	})
}

func releaseExecutable() string {
	if runtime.GOOS == "windows" {
		return "agent-bus.exe"
	}
	return "agent-bus"
}

func (x *executor) releaseBinary(ctx context.Context, kind string, format int) (binary, real string, err error) {
	var selector string
	switch kind {
	case "primary":
	case "secondary":
		selector = format2Selector
	case "wrapper", "stall":
		if format == 2 {
			selector = format2Selector
		}
	default:
		return "", "", errors.New("unknown release fixture binary")
	}
	real, err = x.selectCLI(selector)
	if err != nil {
		return "", "", err
	}
	if real == "" {
		return "", "", errors.New("release fixture requires a CLI binary")
	}
	if kind != "wrapper" && kind != "stall" {
		return real, "", nil
	}
	real, err = filepath.Abs(real)
	if err != nil {
		return "", "", errors.New("cannot resolve real CLI binary")
	}
	build := x.state("release-fixture.build."+kind, func() any {
		return sync.OnceValues(func() (string, error) {
			dir, err := os.MkdirTemp(x.tmp, "release-helper-")
			if err != nil {
				return "", errors.New("cannot create release helper build directory")
			}
			path := filepath.Join(dir, releaseExecutable())
			cmd := exec.CommandContext(ctx, "go", "build", "-o", path,
				"github.com/kentonium3/agent-bus/internal/contracttest/releasefixture/"+kind)
			cmd.Env = append(cmd.Environ(), "GOTOOLCHAIN=go1.27.4")
			if err := cmd.Run(); err != nil {
				return "", fmt.Errorf("cannot build %s release helper: %w", kind, err)
			}
			return path, nil
		})
	}).(func() (string, error))
	binary, err = build()
	return binary, real, err
}

func copyReleaseArtefact(source, path string) (int64, string, error) {
	input, err := os.Open(source)
	if err != nil {
		return 0, "", err
	}
	defer input.Close()
	output, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0700)
	if err != nil {
		return 0, "", err
	}
	digest := sha256.New()
	size, err := io.Copy(io.MultiWriter(output, digest), input)
	return size, fmt.Sprintf("%x", digest.Sum(nil)), errors.Join(err, output.Close())
}

type storeStampArgs struct {
	Root, Into string
	Expect     json.RawMessage
}

func handleStoreStamp(_ context.Context, x *executor, args storeStampArgs) error {
	if args.Root == "" || args.Into == "" {
		return errors.New("store_stamp requires root and into")
	}
	x.serverMu.Lock()
	defer x.serverMu.Unlock()
	if x.serverRunningLocked() {
		return errors.New("server is running")
	}
	relative, err := x.workspacePath(args.Root)
	if err != nil {
		return err
	}
	db, err := openRegular(x.workspace, filepath.Join(relative, "store.db"), os.O_RDONLY)
	if err != nil {
		return err
	}
	db.Close()
	root, err := filepath.EvalSymlinks(filepath.Join(x.tmp, relative))
	if err != nil {
		return errors.New("cannot resolve store stamp root")
	}
	handle, err := x.storeAccess().open(root, false)
	if err != nil {
		return err
	}
	stamp := make(map[string]any)
	err = useStore(handle, func(h storeHandle) error {
		records, err := h.scan("storage", "meta")
		if err != nil {
			return err
		}
		if len(records) != 1 || len(records[0].key) != 1 || records[0].key[0] != "meta" {
			return errors.New("expected one storage/meta record with key meta")
		}
		var meta struct {
			Format     *uint64 `json:"format_version"`
			Generation *uint64 `json:"generation"`
		}
		if json.Unmarshal(records[0].raw, &meta) != nil || meta.Format == nil || meta.Generation == nil {
			return errors.New("invalid storage/meta stamp")
		}
		stamp["format"] = json.Number(strconv.FormatUint(*meta.Format, 10))
		stamp["generation"] = json.Number(strconv.FormatUint(*meta.Generation, 10))
		return nil
	})
	if err != nil {
		return err
	}
	if err := inspectMembers(args.Expect, stamp); err != nil {
		return err
	}
	return x.vars.commit(map[string]match.Value{
		args.Into + ".format": {V: stamp["format"]}, args.Into + ".generation": {V: stamp["generation"]},
	})
}

type installInspectArgs struct {
	InstallRoot string `json:"install_root"`
	OperationID string `json:"operation_id"`
	Into        string
	Expect      json.RawMessage
	Files       map[string]string
	Roots       map[string]string
}

func handleInstallInspect(ctx context.Context, x *executor, args installInspectArgs) error {
	root, err := x.installPath(args.InstallRoot)
	if err != nil {
		return err
	}
	want, err := inspectExpectation(args.Expect)
	if err != nil {
		return err
	}
	got := map[string]any{"pointer": nil, "pointer_release_id": nil, "record": nil}
	target, err := x.workspace.Readlink(filepath.Join(root, "current"))
	if err == nil {
		got["pointer"] = target
		if !filepath.IsAbs(target) {
			target = filepath.Join(x.tmp, root, target)
		}
		releases := filepath.Join(x.tmp, root, "releases")
		id, err := filepath.Rel(releases, target)
		if err != nil || !filepath.IsLocal(id) || id == "." || id != filepath.Base(id) {
			return errors.New("current pointer does not target an immediate release directory")
		}
		if _, err := x.installPath(filepath.Join(releases, id)); err != nil {
			return err
		}
		got["pointer_release_id"] = id
	} else if !errors.Is(err, fs.ErrNotExist) {
		return errors.New("cannot read current pointer")
	}
	record, err := inspectJSON(x.workspace, filepath.Join(root, "install-pointer.json"))
	if err != nil {
		return err
	}
	if record != nil {
		got["record"] = record
	}
	if _, hasJournal := want["journal"]; hasJournal || args.OperationID != "" || want["service_steps"] != nil || want["runs"] != nil || want["retention"] != nil || want["targets"] != nil {
		journalDir, pathErr := x.installPath(filepath.Join(root, "journal"))
		if pathErr != nil {
			return pathErr
		}
		got["journal"], err = inspectJournal(x.workspace, journalDir, args.OperationID)
		if err != nil {
			return err
		}
	}
	if journal := stepMembers(got["journal"]); stepMembers(stepMembers(want["journal"])["step_counts"]) != nil && journal != nil {
		counts := make(map[string]any)
		for name := range stepMembers(stepMembers(want["journal"])["step_counts"]) {
			count := 0
			for _, step := range journalSteps(journal) {
				if stepMembers(step)["name"] == name {
					count++
				}
			}
			counts[name] = json.Number(strconv.Itoa(count))
		}
		journal["step_counts"] = counts
	}
	if err := x.inspectSuites(ctx, root, args, want, got); err != nil {
		return err
	}
	if want["root_exists"] != nil {
		_, err := x.workspace.Lstat(root)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return errors.New("cannot inspect install root")
		}
		got["root_exists"] = err == nil
	}
	if want["root_owner_only"] != nil {
		got["root_owner_only"] = platform.CheckOwnerOnly(filepath.Join(x.tmp, root)) == nil
	}
	if want["retention"] != nil {
		got["retention"], err = x.inspectRetention(root, record, stepMembers(got["journal"]))
		if err != nil {
			return err
		}
	}
	if targets := stepMembers(want["targets"]); targets != nil {
		if err := x.inspectTargets(root, targets, stepMembers(got["journal"])); err != nil {
			return err
		}
		delete(want, "targets")
	}
	if len(args.Files) > 0 {
		if *x.providerFixtureSeeded() {
			args.Files["outside_provider_assets"] = providerOutside
		}
		files := make(map[string]any, len(args.Files))
		modes := make(map[string]any, len(args.Files))
		for label, path := range args.Files {
			path, err := x.installPath(path)
			if err != nil {
				return fmt.Errorf("invalid file binding %q", label)
			}
			files[label], err = inspectFile(x.workspace, path)
			if err != nil {
				return fmt.Errorf("cannot digest install evidence %q: %w", label, err)
			}
			modes[label], err = inspectEvidence(x.workspace, path, true)
			if err != nil {
				return fmt.Errorf("cannot check install evidence permissions %q", label)
			}
		}
		got["files"] = files
		got["file_permissions"] = modes
	}
	if previous, ok := want["same_files_as"]; ok {
		before := stepMembers(previous)["files"]
		if before == nil || got["files"] == nil {
			return errors.New("missing prior file observation")
		}
		if equal, _ := match.Equal(before, got["files"]); !equal {
			return errors.New("install file observations changed")
		}
		if equal, _ := match.Equal(stepMembers(previous)["file_permissions"], got["file_permissions"]); !equal {
			return errors.New("install file permissions changed")
		}
		delete(want, "same_files_as")
	}
	if previous, ok := want["same_as"]; ok {
		// A refused operation can add a journal while preserving all protected files.
		// Compare the full protected observation, excluding the operation journal.
		observed := make(map[string]any)
		for key, value := range got {
			if key != "journal" {
				observed[key] = value
			}
		}
		if equal, _ := match.Equal(previous, observed); !equal {
			return errors.New("install observations changed")
		}
		delete(want, "same_as")
	}
	if err := compareInspection(want, got, ""); err != nil {
		return err
	}
	if args.Into != "" {
		return x.bind(args.Into, got)
	}
	return nil
}

func inspectJSON(root *os.Root, path string) (map[string]any, error) {
	raw, err := readInstallRecord(root, path)
	if err != nil || raw == nil {
		return nil, err
	}
	value, err := match.Decode(raw)
	doc, ok := value.(map[string]any)
	if err != nil || !ok {
		return nil, errors.New("invalid install record JSON")
	}
	return doc, nil
}

func readInstallRecord(root *os.Root, path string) ([]byte, error) {
	if _, err := root.Lstat(path); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	file, err := openRegular(root, path, os.O_RDONLY)
	if err != nil {
		return nil, errors.New("cannot open install record")
	}
	defer file.Close()
	const limit = 4 << 20
	raw, err := io.ReadAll(io.LimitReader(file, limit+1))
	if err != nil || len(raw) > limit {
		return nil, errors.New("cannot read install record")
	}
	return raw, nil
}

func inspectJournal(root *os.Root, dir, id string) (any, error) {
	if id != "" {
		if !filepath.IsLocal(id) || id == "." || strings.ContainsAny(id, "/\\:") {
			return nil, errors.New("invalid operation ID")
		}
		journal, err := inspectJSON(root, filepath.Join(dir, id+".json"))
		if journal == nil {
			return nil, err
		}
		return journal, err
	}
	entries, err := fs.ReadDir(root.FS(), filepath.ToSlash(dir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.New("cannot list update journals")
	}
	var open, latest map[string]any
	var last time.Time
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		journal, err := inspectJSON(root, filepath.Join(dir, entry.Name()))
		if err != nil {
			path := filepath.Join(dir, entry.Name())
			raw, readErr := readInstallRecord(root, path)
			id := strings.TrimSuffix(entry.Name(), ".json")
			if readErr == nil && !json.Valid(raw) && closedJournalHeader(raw, id) != 0 &&
				platform.CheckOwnerOnly(filepath.Join(root.Name(), path)) == nil {
				continue
			}
			return nil, err
		}
		if journal["state"] == "open" {
			if open != nil {
				return nil, errors.New("multiple open update journals")
			}
			open = journal
		}
		info, err := entry.Info()
		if err != nil {
			return nil, errors.New("cannot inspect update journal")
		}
		if latest == nil || !info.ModTime().Before(last) {
			latest, last = journal, info.ModTime()
		}
	}
	if open != nil {
		return open, nil
	}
	if latest != nil {
		return latest, nil
	}
	return nil, nil
}

func inspectFile(root *os.Root, path string) (any, error) {
	return inspectEvidence(root, path, false)
}

func inspectEvidence(root *os.Root, path string, permissions bool) (any, error) {
	info, err := root.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, errors.New("cannot stat path")
	}
	read := func(name string, info fs.FileInfo) (any, error) {
		if info.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return nil, errors.New("linked evidence path")
		}
		if permissions {
			return map[string]any{"mode": json.Number(strconv.Itoa(int(info.Mode().Perm()))),
				"owner_only": platform.CheckOwnerOnly(filepath.Join(root.Name(), name)) == nil}, nil
		}
		if info.IsDir() {
			return nil, nil
		}
		return fileSHA256(root, name)
	}
	if !info.IsDir() {
		return read(path, info)
	}
	tree := make(map[string]any)
	base := filepath.ToSlash(filepath.Clean(path))
	err = fs.WalkDir(root.FS(), base, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || name == base && !permissions {
			return err
		}
		label := strings.TrimPrefix(name, base+"/")
		if name == base {
			label = "."
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		tree[label], err = read(filepath.FromSlash(name), info)
		return err
	})
	if err != nil {
		return nil, errors.New("cannot inspect evidence directory tree")
	}
	return tree, nil
}

func inspectExpectation(raw json.RawMessage) (map[string]any, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	value, err := match.Decode(raw)
	want, ok := value.(map[string]any)
	if err != nil || !ok {
		return nil, errors.New("invalid inspection expectation")
	}
	return want, nil
}

func inspectMembers(raw json.RawMessage, observed map[string]any) error {
	want, err := inspectExpectation(raw)
	if err != nil {
		return err
	}
	return compareInspection(want, observed, "")
}

func compareInspection(want, got map[string]any, path string) error {
	for key, expected := range want {
		location := path + "/" + key
		if location == "/journal/steps_in_order" {
			if !orderedJournalSteps(expected, got["steps"]) {
				return errors.New("journal step order did not match")
			}
			continue
		}
		actual, exists := got[key]
		if !exists {
			return fmt.Errorf("inspection missing member at %s", location)
		}
		if nested, ok := expected.(map[string]any); ok {
			if observed, ok := actual.(map[string]any); ok && observed != nil {
				if err := compareInspection(nested, observed, location); err != nil {
					return err
				}
				continue
			}
		}
		if equal, _ := match.Equal(expected, actual); !equal {
			return fmt.Errorf("inspection mismatch at %s", location)
		}
	}
	return nil
}

func orderedJournalSteps(want, got any) bool {
	expected, ok := want.([]any)
	steps, stepsOK := got.([]any)
	if !ok || !stepsOK {
		return false
	}
	for _, value := range steps {
		if len(expected) == 0 {
			break
		}
		step, _ := value.(map[string]any)
		name, valid := expected[0].(string)
		if valid && step["name"] == name {
			expected = expected[1:]
		}
	}
	return len(expected) == 0
}

type runUntilMarkerArgs struct {
	Actor, Marker, Into, Phase string
	Argv                       []string
	Env                        map[string]string
	Timeout                    float64 `json:"timeout_seconds"`
}

func handleRunUntilMarker(ctx context.Context, x *executor, args runUntilMarkerArgs) error {
	if args.Into == "" || len(args.Argv) < 3 || args.Argv[0] != "agent-bus" ||
		args.Argv[1] != "install" || (args.Argv[2] != "apply" && args.Argv[2] != "rollback") {
		return errors.New("run_until_marker requires install apply or rollback and an into binding")
	}
	marker, err := x.installPath(args.Marker)
	if err != nil {
		return err
	}
	if name := filepath.Base(marker); name != "stall.pid" && name != "stall.ready" {
		return errors.New("invalid stall marker")
	}
	install, err := x.installPath(cliOption(args.Argv[3:], "--install-root"))
	release := filepath.Dir(marker)
	if err != nil || filepath.Dir(release) != filepath.Join(install, "releases") {
		return errors.New("stall marker is outside the requested install releases")
	}
	for _, option := range []string{"--root", "--source"} {
		if value := cliOption(args.Argv[3:], option); value != "" {
			if _, err := x.installPath(value); err != nil {
				return err
			}
		}
	}
	for variable := range args.Env {
		if x.service == nil || variable != prefixVariable && variable != runtimeVariable {
			return errors.New("unexpected stall environment binding")
		}
	}
	timeout := 15 * time.Second
	if args.Phase == "binary_probe" {
		if args.Argv[2] != "apply" || cliOption(args.Argv[3:], "--root") != "" || x.service == nil {
			return errors.New("binary probe stall requires a guarded rootless apply")
		}
		source, err := x.installPath(cliOption(args.Argv[3:], "--source"))
		if err != nil || source != filepath.Join(releaseFixtureDir, filepath.Base(release)) {
			return errors.New("binary probe stall release source did not match")
		}
		timeout = 90 * time.Second
	} else if args.Phase != "" {
		return errors.New("invalid stall phase")
	}
	if args.Timeout != 0 {
		timeout, err = seconds(args.Timeout)
		if err != nil || timeout <= 0 {
			return errors.New("invalid marker timeout")
		}
	}
	bound, err := net.Listen("tcp", "localhost:0")
	if err != nil {
		return fmt.Errorf("cannot listen for stall helper: %w", err)
	}
	defer bound.Close()
	listener := bound.(*net.TCPListener)
	if !listener.Addr().(*net.TCPAddr).IP.IsLoopback() {
		return errors.New("stall listener must be loopback")
	}

	mode := "migrate"
	if args.Argv[2] == "rollback" {
		mode = "probe"
	}
	if args.Phase != "" {
		mode = args.Phase
	}
	armPath := filepath.Join(releaseFixtureDir, filepath.Base(release))
	for _, name := range []string{"stall.arm", "stall.addr", "stall.pid", "stall.ready"} {
		if _, err := x.installPath(filepath.Join(armPath, name)); err != nil {
			return err
		}
	}
	disarm, err := armReleaseStall(x.workspace, release, mode, listener.Addr().String())
	if err != nil {
		return err
	}
	defer disarm()

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	child, err := x.command(ctx, args.Actor, args.Argv[1:], args.Env)
	if err != nil {
		return err
	}
	if err := child.Start(); err != nil {
		return errors.New("cannot start installer")
	}
	done := make(chan error, 1)
	go func() { done <- child.Wait() }()
	waited := false
	defer func() {
		if !waited {
			_ = child.Process.Kill()
			<-done
		}
	}()

	dir := filepath.Join(releaseFixtureDir, filepath.Base(filepath.Dir(marker)))
	tick := time.NewTicker(10 * time.Millisecond)
	defer tick.Stop()
	for {
		// The vectors name stall.pid. stall.ready commits that PID after the
		// helper has connected, so a partial write cannot trigger the kill.
		if info, err := x.workspace.Lstat(filepath.Join(dir, "stall.ready")); err == nil {
			if !info.Mode().IsRegular() {
				return errors.New("invalid stall readiness marker")
			}
			break
		} else if !errors.Is(err, fs.ErrNotExist) {
			return errors.New("cannot inspect stall readiness marker")
		}
		select {
		case <-ctx.Done():
			return errors.New("timed out waiting for stall marker")
		case <-done:
			waited = true
			return errors.New("installer exited before the stall marker")
		case <-tick.C:
		}
	}
	pidFile, err := openRegular(x.workspace, filepath.Join(dir, "stall.pid"), os.O_RDONLY)
	if err != nil {
		return errors.New("cannot read stall helper PID")
	}
	pidBytes, err := io.ReadAll(io.LimitReader(pidFile, 32))
	pidFile.Close()
	pid, parseErr := strconv.Atoi(strings.TrimSpace(string(pidBytes)))
	if err != nil || parseErr != nil || pid <= 1 || pid == os.Getpid() || pid == child.Process.Pid {
		return errors.New("invalid stall helper PID")
	}
	// Collect the connected helper before signaling either process so closing
	// this socket also releases the helper if a later verification fails.
	confirmationDeadline := time.Now().Add(5 * time.Second)
	if err := listener.SetDeadline(confirmationDeadline); err != nil {
		return errors.New("cannot set stall listener deadline")
	}
	conn, err := listener.Accept()
	if err != nil {
		return errors.New("cannot accept stall helper connection")
	}
	defer conn.Close()
	if err := conn.SetReadDeadline(confirmationDeadline); err != nil {
		return errors.New("cannot set stall connection deadline")
	}
	want := strconv.Itoa(pid) + "\n"
	line := make([]byte, len(want))
	if _, err := io.ReadFull(conn, line); err != nil || string(line) != want {
		return errors.New("stall connection did not confirm the recorded PID")
	}

	// Only the installer is our child. The socket confirms the helper's PID
	// before either process is terminated.
	killErr := child.Process.Kill()
	waitErr := <-done
	waited = true
	var exit *exec.ExitError
	installerKilled := killErr == nil && errors.As(waitErr, &exit)
	if err := terminateStallHelper(pid, conn, confirmationDeadline); err != nil {
		return err
	}
	if args.Phase == "binary_probe" {
		journal, err := inspectJournal(x.workspace, filepath.Join(install, "journal"), "")
		if err != nil || stepMembers(journal)["state"] != "open" || !orderedJournalSteps([]any{"controller_stopping", "controller_stopped"}, stepMembers(journal)["steps"]) {
			return errors.New("binary probe marker preceded the owned stop")
		}
	}
	if !installerKilled {
		return errors.New("installer did not terminate from the requested kill")
	}
	return x.vars.commit(map[string]match.Value{
		args.Into + ".pid":    {V: json.Number(strconv.Itoa(pid))},
		args.Into + ".marker": {V: filepath.Join(x.tmp, dir, filepath.Base(marker))},
	})
}

func armReleaseStall(root *os.Root, dir, mode, address string) (func(), error) {
	// The vector names an installed release, but its verified directory must
	// contain only the pinned manifest and executable, even during recovery.
	armDir := filepath.Join(releaseFixtureDir, filepath.Base(dir))
	for _, name := range []string{"stall.pid", "stall.ready"} {
		if _, err := root.Lstat(filepath.Join(armDir, name)); !errors.Is(err, fs.ErrNotExist) {
			return nil, errors.New("stall marker already exists or is inaccessible")
		}
	}
	if mode == "probe" {
		if _, err := root.Stat(dir); err != nil {
			return nil, errors.New("cannot locate stall release directory")
		}
		if err := root.Remove(filepath.Join(dir, "stall.arm")); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, errors.New("cannot consume rollback stall arm")
		}
	}
	addr := filepath.Join(armDir, "stall.addr")
	arm := filepath.Join(armDir, "stall.arm")
	if err := root.WriteFile(addr, []byte(address), 0600); err != nil {
		return nil, errors.New("cannot configure stall listener")
	}
	cleanup := func() {
		_ = root.Remove(arm)
		_ = root.Remove(addr)
	}
	if err := root.WriteFile(arm, []byte(mode), 0600); err != nil {
		cleanup()
		return nil, errors.New("cannot arm stall release")
	}
	return cleanup, nil
}
