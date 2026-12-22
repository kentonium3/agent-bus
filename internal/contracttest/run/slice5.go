package run

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const (
	manifestSchema = "urn:agent-bus:contract:local.snapshot-manifest:1"
	logLineSchema  = "urn:agent-bus:contract:local.log-line:1"
)

func init() {
	register(registration{"counter_wait", withProviderArgs(handleCounterWait), managedOnly})
	register(registration{"snapshot_inspect", withProviderArgs(handleSnapshotInspect), nil})
	register(registration{"file_inspect", withProviderArgs(handleFileInspect), nil})
	register(registration{"log_capture", withProviderArgs(handleLogCapture), managedOnly})
	register(registration{"file_mutate", withProviderArgs(handleFileMutate), fileMutateSupport})
}

type counterWaitArgs struct {
	Counter        string   `json:"counter"`
	AtLeast        uint64   `json:"at_least"`
	TimeoutSeconds *float64 `json:"timeout_seconds"`
}

func handleCounterWait(ctx context.Context, x *executor, args counterWaitArgs) error {
	duration := 30 * time.Second
	if args.TimeoutSeconds != nil {
		var err error
		duration, err = seconds(*args.TimeoutSeconds)
		if err != nil || duration <= 0 || duration > 120*time.Second {
			return errors.New("invalid counter_wait timeout")
		}
	}
	ctx, cancel := context.WithTimeout(ctx, duration)
	defer cancel()
	ticker := time.NewTicker(250 * time.Millisecond)
	defer ticker.Stop()
	step := &model.HTTPStep{
		Actor: "operator", Method: http.MethodGet, Path: "/v1/controller/status",
		Auth: json.RawMessage(`{"bearer":"operator.bearer"}`),
	}
	for ctx.Err() == nil {
		response, err := x.sendHTTP(ctx, step, "", false)
		if err == nil && response.Status == http.StatusOK {
			var body struct {
				Data struct{ Counters map[string]uint64 }
			}
			if json.Unmarshal(response.Body, &body) == nil {
				if value, ok := body.Data.Counters[args.Counter]; ok && value >= args.AtLeast {
					return nil
				}
			}
		}
		select {
		case <-ctx.Done():
		case <-ticker.C:
		}
	}
	if errors.Is(ctx.Err(), context.Canceled) {
		return context.Canceled
	}
	return errors.New("counter_wait: counter did not reach its minimum in time")
}

type snapshotInspectArgs struct {
	Snapshot       string          `json:"snapshot"`
	ExpectManifest json.RawMessage `json:"expect_manifest"`
	Into           string          `json:"into"`
}

func handleSnapshotInspect(_ context.Context, x *executor, args snapshotInspectArgs) error {
	name, err := x.relativeFileVar(args.Snapshot)
	if err != nil || filepath.Base(name) != name || !strings.HasSuffix(name, ".db") {
		return errors.New("invalid snapshot basename")
	}
	root, err := x.openBusRoot()
	if err != nil {
		return err
	}
	defer root.Close()
	if err := checkOwnerOnly(root, "snapshots"); err != nil {
		return errors.New("snapshot directory is not owner-only")
	}
	path := filepath.Join("snapshots", name)
	if err := checkOwnerOnly(root, path); err != nil {
		return errors.New("snapshot database is not owner-only")
	}
	raw, err := root.ReadFile(path + ".manifest.json")
	if err != nil || x.schemas(manifestSchema, raw) != nil {
		return errors.New("invalid snapshot manifest")
	}
	actual, err := match.Decode(raw)
	if err != nil {
		return errors.New("invalid snapshot manifest")
	}
	want, err := match.Decode(args.ExpectManifest)
	if equal, _ := match.Equal(want, actual); err != nil || !equal {
		return errors.New("snapshot manifest differs")
	}
	manifest := actual.(map[string]any)
	digest, err := fileSHA256(root, path)
	if err != nil || manifest["sha256"] != digest {
		return errors.New("snapshot database digest differs from manifest")
	}
	// From format 7 the name covers the store and settings digests together.
	key := digest
	if settings, ok := manifest["admin_settings"].(map[string]any); ok {
		member := filepath.Join("snapshots", fmt.Sprintf("admin-settings-%s.json", settings["sha256"]))
		stored, err := root.ReadFile(member)
		if err != nil || checkOwnerOnly(root, member) != nil || fmt.Sprint(len(stored)) != fmt.Sprint(settings["size"]) ||
			fmt.Sprintf("%x", sha256.Sum256(stored)) != settings["sha256"] {
			return errors.New("snapshot settings file is missing, not owner-only, or differs from manifest")
		}
		key = fmt.Sprintf("%x", sha256.Sum256(fmt.Appendf(nil, "%s\n%s", digest, settings["sha256"])))
	}
	if name != fmt.Sprintf("store-f%s-g%s-%s.db", manifest["format_version"], manifest["generation"], key[:12]) {
		return errors.New("snapshot basename differs from manifest")
	}
	if args.Into == "" {
		return errors.New("missing binding name")
	}
	bindings := map[string]match.Value{
		args.Into:                {V: name},
		args.Into + ".sha256_12": {V: key[:12]},
	}
	for key, value := range manifest {
		bindings[args.Into+"."+key] = match.Value{V: value}
	}
	return x.vars.commit(bindings)
}

type fileInspectArgs struct {
	PathVar string `json:"path_var"`
	Expect  struct {
		Exists          *bool  `json:"exists"`
		OwnerOnly       bool   `json:"owner_only"`
		SizeLessThanVar string `json:"size_less_than_var"`
		SHA256Var       string `json:"sha256_var"`
	} `json:"expect"`
}

func handleFileInspect(_ context.Context, x *executor, args fileInspectArgs) error {
	path, err := x.relativeFileVar(args.PathVar)
	if err != nil {
		return err
	}
	root, err := x.openBusRoot()
	if err != nil {
		return err
	}
	defer root.Close()
	info, err := root.Stat(path)
	expect := args.Expect
	wantMissing := expect.Exists != nil && !*expect.Exists
	switch {
	case errors.Is(err, os.ErrNotExist) && wantMissing:
		return nil
	case err != nil || wantMissing:
		return errors.New("file existence check failed")
	}
	if expect.OwnerOnly {
		if err := checkOwnerOnly(root, path); err != nil {
			return errors.New("file is not owner-only")
		}
	}
	if expect.SizeLessThanVar != "" {
		value, err := x.vars.Lookup(expect.SizeLessThanVar)
		if err != nil {
			return errors.New("size variable is unavailable")
		}
		number, _ := value.V.(json.Number)
		size, err := number.Int64()
		if err != nil || info.Size() >= size {
			return errors.New("file size is not below the bound size")
		}
	}
	if expect.SHA256Var == "" {
		return nil
	}
	digest, err := fileSHA256(root, path)
	if err != nil {
		return errors.New("cannot hash file")
	}
	return x.bindOrCompareDigest(expect.SHA256Var, digest, "file")
}

func (x *executor) bindOrCompareDigest(name, digest, subject string) error {
	if name == "" {
		return errors.New("missing digest binding name")
	}
	x.vars.mu.Lock()
	defer x.vars.mu.Unlock()
	bound, exists := x.vars.values[name]
	if exists {
		if bound.V != digest {
			return fmt.Errorf("%s digest differs", subject)
		}
		return nil
	}
	if name == match.CurrentFormat {
		return errReservedFormat
	}
	x.vars.commitLocked(map[string]match.Value{name: {V: digest}})
	return nil
}

func (x *executor) relativeFileVar(name string) (string, error) {
	value, err := x.vars.Lookup(name)
	path, _ := value.V.(string)
	if err != nil || !validFilePath(path) {
		return "", errors.New("expected a root-relative file path")
	}
	return path, nil
}

func validFilePath(path string) bool {
	return filepath.IsLocal(path) && !strings.ContainsRune(path, '\\') &&
		!slices.Contains(strings.Split(path, "/"), "..")
}

func validMutationPath(path string) bool {
	return validFilePath(path) && !strings.ContainsRune(path, ':') && filepath.Clean(path) != "."
}

func (x *executor) openBusRoot() (*os.Root, error) {
	path := x.vars.storedString("root")
	if path == "" {
		return nil, errors.New("bus root is unavailable")
	}
	relative, err := x.workspacePath(path)
	if err != nil {
		return nil, errors.New("bus root is outside the vector workspace")
	}
	root, err := x.workspace.OpenRoot(relative)
	if err != nil {
		return nil, errors.New("cannot open bus root")
	}
	return root, nil
}

func checkOwnerOnly(root *os.Root, path string) error {
	// Resolve through the root before the platform-specific mode/owner or DACL check.
	if _, err := root.Stat(path); err != nil {
		return err
	}
	return platform.CheckOwnerOnly(filepath.Join(root.Name(), path))
}

func fileSHA256(root *os.Root, path string) (string, error) {
	file, err := openRegular(root, path, os.O_RDONLY)
	if err != nil {
		return "", err
	}
	defer file.Close()
	digest := sha256.New()
	if _, err := io.Copy(digest, file); err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", digest.Sum(nil)), nil
}

func openRegular(root *os.Root, path string, flags int) (*os.File, error) {
	info, err := root.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errors.New("expected a regular file")
	}
	return root.OpenFile(path, flags, 0)
}

type logCaptureArgs struct {
	Into           string   `json:"into"`
	ValidateSchema string   `json:"validate_schema"`
	ForbidMarkers  []string `json:"forbid_markers"`
	EventsInOrder  []string `json:"events_in_order"`
}

func handleLogCapture(_ context.Context, x *executor, args logCaptureArgs) error {
	x.serverMu.Lock()
	if x.server == nil {
		x.serverMu.Unlock()
		return errors.New("log_capture: server has not started")
	}
	log := x.server.stderr.snapshot()
	x.serverMu.Unlock()
	if args.ValidateSchema != logLineSchema {
		return errors.New("invalid log_capture schema")
	}
	markers, err := x.vars.texts(args.ForbidMarkers)
	if err != nil {
		return errors.New("log_capture: forbidden marker variable is unavailable")
	}
	if err := match.StderrNotContains(log, markers); err != nil {
		return matcherError(err)
	}
	events := args.EventsInOrder
	lines := make([]any, 0)
	for i, line := range bytes.Split(log, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		doc, err := match.Decode(line)
		record, ok := doc.(map[string]any)
		if err != nil || !ok || x.schemas(logLineSchema, line) != nil {
			return fmt.Errorf("log_capture: invalid log line %d", i+1)
		}
		if len(events) > 0 && record["event"] == events[0] {
			events = events[1:]
		}
		lines = append(lines, record)
	}
	if len(events) != 0 {
		return errors.New("log_capture: required events did not occur in order")
	}
	return x.bind(args.Into, lines)
}

type fileMutateArgs struct {
	Op      string          `json:"op"`
	Path    *string         `json:"path"`
	PathVar *string         `json:"path_var"`
	To      string          `json:"to"`
	Offset  *int64          `json:"offset"`
	Pointer *string         `json:"pointer"`
	Value   json.RawMessage `json:"value"`
	Mode    string          `json:"mode"`
}

func fileMutateSupport(step model.Step, mode Mode, goos string) string {
	var args fileMutateArgs
	if goos == "windows" && json.Unmarshal(step.Harness.Args, &args) == nil && args.Op == "chmod" {
		return nonWindows(step, mode, goos)
	}
	return ""
}

func handleFileMutate(_ context.Context, x *executor, args fileMutateArgs) error {
	if (args.Path == nil) == (args.PathVar == nil) {
		return errors.New("file_mutate: expected one path source")
	}
	var path string
	if args.PathVar != nil {
		var err error
		path, err = x.relativeFileVar(*args.PathVar)
		if err != nil {
			return err
		}
	} else {
		path = *args.Path
	}
	if !validMutationPath(path) ||
		((args.Op == "copy" || args.Op == "rename") && !validMutationPath(args.To)) {
		return errors.New("file_mutate: expected a root-relative file path")
	}
	x.serverMu.Lock()
	defer x.serverMu.Unlock()
	if x.server != nil && !x.server.stopped {
		select {
		case <-x.server.done:
		default:
			return errors.New("file_mutate: server is running")
		}
	}
	root, err := x.openBusRoot()
	if err != nil {
		return err
	}
	defer root.Close()
	if err := mutateFile(root, path, args); err != nil {
		return errors.New("file_mutate: operation failed")
	}
	return nil
}

func mutateFile(root *os.Root, path string, args fileMutateArgs) error {
	invalid := errors.New("invalid file mutation")
	switch args.Op {
	case "delete":
		return root.Remove(path)
	case "rename":
		return root.Rename(path, args.To)
	case "copy":
		source, err := openRegular(root, path, os.O_RDONLY)
		if err != nil {
			return err
		}
		defer source.Close()
		dest, err := root.OpenFile(args.To, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if err != nil {
			return err
		}
		_, err = io.Copy(dest, source)
		if err := errors.Join(err, dest.Close()); err != nil {
			_ = root.Remove(args.To)
			return err
		}
		return nil
	case "chmod":
		mode, err := strconv.ParseUint(args.Mode, 8, 9)
		if err != nil || runtime.GOOS == "windows" {
			return invalid
		}
		file, err := openRegular(root, path, os.O_RDONLY)
		if err != nil {
			return err
		}
		defer file.Close()
		return file.Chmod(os.FileMode(mode))
	case "flip_byte", "set_json_member":
		file, err := openRegular(root, path, os.O_RDWR)
		if err != nil {
			return err
		}
		err = editFile(file, args)
		return errors.Join(err, file.Close())
	default:
		return invalid
	}
}

func editFile(file *os.File, args fileMutateArgs) error {
	if args.Op == "flip_byte" {
		if args.Offset == nil || *args.Offset < 0 {
			return errors.New("invalid flip offset")
		}
		var data [1]byte
		if _, err := file.ReadAt(data[:], *args.Offset); err != nil {
			return err
		}
		data[0] ^= 0xff
		_, err := file.WriteAt(data[:], *args.Offset)
		return err
	}
	if args.Pointer == nil {
		return errors.New("missing JSON pointer")
	}
	raw, err := io.ReadAll(file)
	if err != nil {
		return err
	}
	doc, err := match.Decode(raw)
	if err != nil {
		return err
	}
	value, err := match.Decode(args.Value)
	if err != nil {
		return err
	}
	doc, err = match.Set(doc, *args.Pointer, value)
	if err != nil {
		return err
	}
	data, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	if _, err := file.WriteAt(data, 0); err != nil {
		return err
	}
	return file.Truncate(int64(len(data)))
}

var agoSeconds = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)?$`)

func (x *executor) storeWriteSubst(subst map[string]string) (map[string]string, error) {
	resolved := make(map[string]string, len(subst))
	for pointer, source := range subst {
		if age, ok := strings.CutPrefix(source, "ago:"); ok {
			value, err := strconv.ParseFloat(age, 64)
			offset, durationErr := seconds(value)
			if err != nil || durationErr != nil || !agoSeconds.MatchString(age) {
				return nil, errors.New("invalid store_write age")
			}
			source = "template:" + x.clock.stamp(-offset)
		}
		resolved[pointer] = source
	}
	return resolved, nil
}
