package run

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"maps"
	"net"
	"net/http"
	"net/http/httptest"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/contracttest/run/testdata/bearerpkg/processlog"
	"github.com/kentonium3/agent-bus/internal/contracttest/run/testdata/bearerpkg/stubseed"
)

const (
	bearerConcurrent = "bearer-concurrent-rejoin"
	bearerSerial     = "bearer-serial-rejoin"
	bearerA          = "example-conv-worker"
	bearerB          = "example-conv-worker-b"
)

func bearerFrozenSources(t *testing.T) (string, []string) {
	t.Helper()
	frozen := filepath.Join("..", "..", "..", "docs", "design", "slice-1-contracts")
	paths := []string{"catalogue.json", "surfaces.md"}
	for _, fixture := range []string{"root", "project", "team", "team_cli"} {
		paths = append(paths, filepath.Join("vectors", "fixtures", fixture+".json"))
	}
	err := filepath.WalkDir(filepath.Join(frozen, "schemas"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(frozen, path)
		if err == nil {
			paths = append(paths, relative)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return frozen, paths
}

func bearerPackage(t *testing.T) *model.Package {
	t.Helper()
	frozen, paths := bearerFrozenSources(t)
	dir := t.TempDir()
	copyFile := func(source, path string) {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(source, path))
		if err != nil {
			t.Fatal(err)
		}
		dest := filepath.Join(dir, path)
		if err := os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(dest, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, path := range paths {
		copyFile(frozen, path)
	}
	synthetic := filepath.Join("testdata", "bearerpkg")
	err := filepath.WalkDir(filepath.Join(synthetic, "vectors"), func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(synthetic, path)
		if err == nil {
			copyFile(synthetic, relative)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	copyFile(synthetic, "contract-tests.md")
	pkg, findings := load.Load(dir)
	if len(findings) != 0 {
		t.Fatalf("load bearer package: %+v", findings)
	}
	return pkg
}

func TestBearerPackageLoads(t *testing.T) {
	pkg := bearerPackage(t)
	var ids []string
	for _, suite := range pkg.Suites {
		for _, vector := range suite.Vectors {
			ids = append(ids, vector.ID)
		}
	}
	want := []string{bearerConcurrent, bearerSerial, bearerConcurrent + "-root", bearerSerial + "-root"}
	if !slices.Equal(ids, want) || len(pkg.Index) != len(want) {
		t.Fatalf("unexpected vector IDs or index: %v", ids)
	}
	frozen, paths := bearerFrozenSources(t)
	for _, path := range paths {
		original, sourceErr := os.ReadFile(filepath.Join(frozen, path))
		copied, copyErr := os.ReadFile(filepath.Join(pkg.Root, path))
		if sourceErr != nil || copyErr != nil || !bytes.Equal(original, copied) {
			t.Errorf("frozen copy differs: %s", path)
		}
	}
}

func bearerAction(step model.Step) string {
	if step.Harness != nil {
		return step.Harness.Action
	}
	return step.Kind
}

func bearerCLIConversation(step model.Step, noun, verb string) string {
	if step.CLI == nil || step.CLI.Actor != "worker" {
		return ""
	}
	args := step.CLI.Argv
	if len(args) < 3 || !slices.Equal(args[:3], []string{"agent-bus", noun, verb}) {
		return ""
	}
	if noun == "session" && (bearerArg(args, "--project") == "" || bearerArg(args, "--role") == "") {
		return ""
	}
	return bearerArg(args, "--conversation")
}

func bearerArg(argv []string, flag string) string {
	if i := slices.Index(argv, flag); i >= 0 && i+1 < len(argv) && !strings.HasPrefix(argv[i+1], "--") {
		return argv[i+1]
	}
	return ""
}

func bearerSafeSuffix(steps []model.Step) bool {
	for _, step := range steps {
		if step.HTTP != nil {
			return false
		}
		for _, binding := range step.Subst {
			if strings.Contains(strings.ToLower(binding), "bearer") {
				return false
			}
		}
		if bearerAction(step) == "background" {
			var group groupArgs
			if json.Unmarshal(step.Harness.Args, &group) != nil || !bearerSafeSuffix(group.Steps) {
				return false
			}
		}
	}
	return true
}

func TestBearerVectorShape(t *testing.T) {
	pkg := bearerPackage(t)
	suffixes := make(map[bool][]any)
	commands := make(map[string]any)
	for _, vector := range pkg.Suites[0].Vectors {
		t.Run(vector.ID, func(t *testing.T) {
			first := slices.IndexFunc(vector.Steps, func(step model.Step) bool { return bearerAction(step) == "background" })
			if first < 0 {
				t.Fatal("rejoin background groups missing")
			}
			suffix := vector.Steps[first:]
			if !bearerSafeSuffix(suffix) {
				t.Fatal("suffix contains an HTTP step or a bearer substitution")
			}
			serial := strings.HasPrefix(vector.ID, bearerSerial)
			groupOrder := []string{"background", "background", "join_background", "join_background"}
			if serial {
				groupOrder[1], groupOrder[2] = groupOrder[2], groupOrder[1]
			}
			if len(suffix) != 6 {
				t.Fatal("expected both rejoin groups and waits followed by two top-level reads")
			}
			joins := make(map[string]string)
			joinedConversations := make(map[string]bool)
			for i, action := range groupOrder {
				step := suffix[i]
				if bearerAction(step) != action {
					t.Fatal("background and join_background order differs")
				}
				var group groupArgs
				if json.Unmarshal(step.Harness.Args, &group) != nil || group.Name == "" {
					t.Fatal("invalid rejoin group arguments")
				}
				if action == "join_background" {
					if joins[group.Name] == "" {
						t.Fatal("wait does not name a distinct preceding rejoin group")
					}
					joins[group.Name] = ""
					continue
				}
				if len(group.Steps) != 1 {
					t.Fatal("each rejoin group must hold one worker session join")
				}
				join := group.Steps[0]
				conversation := bearerCLIConversation(join, "session", "join")
				if _, duplicate := joins[group.Name]; duplicate || joinedConversations[conversation] || (conversation != bearerA && conversation != bearerB) {
					t.Fatal("expected distinct groups with worker session joins carrying conversation, project and role")
				}
				joins[group.Name] = conversation
				joinedConversations[conversation] = true
				checkBearerCommand(t, commands, "join "+conversation, join)
			}
			reads := make(map[string]bool)
			for _, read := range suffix[4:] {
				conversation := bearerCLIConversation(read, "message", "read")
				if reads[conversation] || (conversation != bearerA && conversation != bearerB) {
					t.Fatal("expected top-level worker message reads for both conversations after both waits")
				}
				reads[conversation] = true
				checkBearerCommand(t, commands, "read "+conversation, read)
			}
			if !strings.HasSuffix(vector.ID, "-root") {
				stopped, waited := false, false
				for _, step := range vector.Steps[:first] {
					if step.Harness == nil {
						continue
					}
					args, _ := step.Harness.DecodeArgs()
					stopped = stopped || (step.Harness.Action == "heartbeat_stop" && args["actor"] == "worker")
					waited = waited || (stopped && step.Harness.Action == "wait" && args["seconds"] == json.Number("8"))
				}
				if !waited {
					t.Fatal("team prefix must stop the worker heartbeat and wait eight seconds before rejoining")
				}
			}
			var decoded []any
			for _, step := range suffix {
				doc, err := match.Decode(step.Raw)
				if err != nil {
					t.Fatal(err)
				}
				decoded = append(decoded, doc)
			}
			if prior, seen := suffixes[serial]; seen && !reflect.DeepEqual(prior, decoded) {
				t.Fatal("team and root suffixes differ")
			}
			suffixes[serial] = decoded
		})
	}
}

func checkBearerCommand(t *testing.T, commands map[string]any, key string, step model.Step) {
	t.Helper()
	doc, err := match.Decode(step.Raw)
	if err != nil {
		t.Fatal(err)
	}
	if prior, seen := commands[key]; seen && !reflect.DeepEqual(prior, doc) {
		t.Fatalf("same command differs between suffixes: %s", key)
	}
	commands[key] = doc
}

type processRecord = processlog.Record

var (
	errBearerRecord  = errors.New("bearer process record missing")
	errBearerOverlap = errors.New("bearer rejoins not overlapped")
	errBearerFresh   = errors.New("bearer read not from a fresh process")
	errBearerStore   = errors.New("bearer replacements not published before reads")
)

func readBearerProcesses(data []byte) ([]processRecord, error) {
	var records []processRecord
	lines := bufio.NewScanner(bytes.NewReader(data))
	for lines.Scan() {
		var record processRecord
		var fields map[string]json.RawMessage
		if json.Unmarshal(lines.Bytes(), &fields) != nil || len(fields) != 5 ||
			json.Unmarshal(lines.Bytes(), &record) != nil || record.Conversation == "" ||
			record.PID <= 0 || record.Start <= 0 || record.Exit < record.Start {
			return nil, errBearerRecord
		}
		records = append(records, record)
	}
	if lines.Err() != nil {
		return nil, errBearerRecord
	}
	return records, nil
}

func checkBearerProcesses(records []processRecord) error {
	joins := make(map[string]processRecord)
	reads := make(map[string]processRecord)
	for _, record := range records {
		var group map[string]processRecord
		switch record.Kind {
		case "join":
			group = joins
		case "read":
			group = reads
		default:
			return errBearerRecord
		}
		if _, duplicate := group[record.Conversation]; duplicate {
			return errBearerRecord
		}
		group[record.Conversation] = record
	}
	if len(joins) != 2 || len(reads) != 2 {
		return errBearerRecord
	}
	for conversation := range joins {
		if _, found := reads[conversation]; !found {
			return errBearerRecord
		}
	}
	pair := slices.Collect(maps.Values(joins))
	a, b := pair[0], pair[1]
	if a.PID == b.PID || max(a.Start, b.Start) >= min(a.Exit, b.Exit) {
		return errBearerOverlap
	}
	for _, read := range reads {
		if read.PID == a.PID || read.PID == b.PID || read.Start <= max(a.Exit, b.Exit) {
			return errBearerFresh
		}
	}
	return nil
}

func gradeBearer(t *testing.T, trial bearerTrial, vectorID string) (outcome, reason string) {
	t.Helper()
	report := trial.report
	if report.Total != 1 || len(report.Results) != 1 || report.Results[0].ID != vectorID {
		t.Fatal("bearer runner did not report exactly the requested vector")
	}
	result := report.Results[0]
	if result.Outcome != "passed" {
		return result.Outcome, result.Reason
	}
	if trial.storeErr != nil {
		return "failed", trial.storeErr.Error()
	}
	if err := checkBearerProcesses(trial.records); err != nil {
		return "failed", err.Error()
	}
	return "passed", ""
}

func TestCheckBearerProcesses(t *testing.T) {
	good := []processRecord{
		{Kind: "join", Conversation: bearerA, PID: 1, Start: 10, Exit: 20},
		{Kind: "join", Conversation: bearerB, PID: 2, Start: 15, Exit: 25},
		{Kind: "read", Conversation: bearerA, PID: 3, Start: 26, Exit: 30},
		{Kind: "read", Conversation: bearerB, PID: 4, Start: 31, Exit: 35},
	}
	for _, tc := range []struct {
		name string
		edit func([]processRecord) []processRecord
		want error
	}{
		{"overlap with fresh reads", nil, nil},
		{"touching", func(r []processRecord) []processRecord { r[1].Start = 20; return r }, errBearerOverlap},
		{"disjoint", func(r []processRecord) []processRecord { r[1].Start = 21; return r }, errBearerOverlap},
		{"single observation", func(r []processRecord) []processRecord { r[1].Exit = r[1].Start; return r }, errBearerOverlap},
		{"same join PID", func(r []processRecord) []processRecord { r[1].PID = r[0].PID; return r }, errBearerOverlap},
		{"reused PID", func(r []processRecord) []processRecord { r[3].PID = 1; return r }, errBearerFresh},
		{"early read", func(r []processRecord) []processRecord { r[2].Start = 24; return r }, errBearerFresh},
		{"read at join exit", func(r []processRecord) []processRecord { r[2].Start = 25; return r }, errBearerFresh},
		{"missing join", func(r []processRecord) []processRecord { return r[1:] }, errBearerRecord},
		{"duplicate conversation", func(r []processRecord) []processRecord { r[1].Conversation = bearerA; return r }, errBearerRecord},
		{"unmatched read", func(r []processRecord) []processRecord { r[2].Conversation = "other"; return r }, errBearerRecord},
	} {
		t.Run(tc.name, func(t *testing.T) {
			records := slices.Clone(good)
			if tc.edit != nil {
				records = tc.edit(records)
			}
			if got := checkBearerProcesses(records); got != tc.want {
				t.Errorf("process evidence error = %v, want %v", got, tc.want)
			}
		})
	}
	t.Run("malformed line", func(t *testing.T) {
		if _, err := readBearerProcesses([]byte("{broken}\n")); err != errBearerRecord {
			t.Errorf("malformed record error = %v, want %v", err, errBearerRecord)
		}
	})
}

type bearerBuild struct {
	sync.Once
	data []byte
	err  error
}

var bearerBuilds sync.Map // Build arguments → *bearerBuild.

func installBearerBinary(t *testing.T, dir, name, source string, flags ...string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	ldflags := strings.Join(flags, " ")
	buildValue, _ := bearerBuilds.LoadOrStore(source+"\n"+ldflags, new(bearerBuild))
	build := buildValue.(*bearerBuild)
	build.Do(func() {
		output := filepath.Join(t.TempDir(), name)
		cmd := exec.Command("go", "build", "-ldflags", ldflags, "-o", output, source)
		if data, err := cmd.CombinedOutput(); err != nil {
			build.err = fmt.Errorf("build bearer test binary: %w\n%s", err, data)
			return
		}
		build.data, build.err = os.ReadFile(output)
	})
	if build.err != nil {
		t.Fatal(build.err)
	}
	binary := filepath.Join(dir, name)
	if err := os.WriteFile(binary, build.data, 0700); err != nil {
		t.Fatal(err)
	}
	return binary
}

func installBearerStub(t *testing.T, dir, mode string) string {
	return installBearerBinary(t, dir, "stubtarget", "./testdata/stubtarget",
		"-X main.stubMode="+mode, "-X main.bearerControlDir=stub-records")
}

func installBearerWrapper(t *testing.T, dir, target string, flags ...string) string {
	flags = append(flags, "-X 'main.target="+target+"'", "-X main.recordDir=wrapper-records")
	return installBearerBinary(t, dir, "overlapcli", "./testdata/bearerpkg/overlapcli", flags...)
}

type bearerTrial struct {
	report   Report
	records  []processRecord
	address  string
	storeErr error
}

type bearerStoredSecrets struct {
	Base     *struct{ Bearer string }
	Sessions []struct {
		Conversation    string `json:"conversation_ref"`
		Session, Bearer string
	}
	Pending []struct{ Bearer string }
}

func checkBearerReplacements(before, after, proposed map[string]string) error {
	for _, conversation := range []string{bearerA, bearerB} {
		previous, current := before[conversation], after[conversation]
		if previous == "" || current == "" || current == previous || current != proposed[conversation] {
			return errBearerStore
		}
	}
	return nil
}

type bearerJoinObserver struct {
	mu           sync.Mutex
	fingerprints map[string]string
}

func (o *bearerJoinObserver) fingerprintsAfterJoins(proposedDir string) map[string]string {
	if proposedDir != "" {
		fingerprints := make(map[string]string)
		for _, conversation := range []string{bearerA, bearerB} {
			if raw, err := os.ReadFile(processlog.Marker(proposedDir, "replacement", conversation)); err == nil {
				fingerprints[conversation] = string(raw)
			}
		}
		return fingerprints
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	return maps.Clone(o.fingerprints)
}

func (o *bearerJoinObserver) observe(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost && r.URL.Path == "/v1/session/join" {
			body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 64<<10))
			_ = r.Body.Close()
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			r.Body = io.NopCloser(bytes.NewReader(body))
			var join struct {
				Conversation string `json:"conversation_ref"`
				Fingerprint  string `json:"bearer_sha256"`
			}
			if json.Unmarshal(body, &join) == nil && (join.Conversation == bearerA || join.Conversation == bearerB) {
				digest, err := hex.DecodeString(join.Fingerprint)
				o.mu.Lock()
				prior, seen := o.fingerprints[join.Conversation]
				if err != nil || len(digest) != sha256.Size || (seen && prior != join.Fingerprint) {
					// Conflicting or invalid evidence cannot be repaired by a later retry.
					join.Fingerprint = ""
				}
				o.fingerprints[join.Conversation] = join.Fingerprint
				o.mu.Unlock()
			}
		}
		next.ServeHTTP(w, r)
	})
}

// Route the worker through a test-only observer after setup and before its rejoins.
func (o *bearerJoinObserver) start(x *executor) error {
	relay := x.relayState()
	cert, err := relay.certificate(x)
	if err != nil {
		return errBearerStore
	}
	roots := relay.trustRoots(x)
	if roots == nil {
		return errBearerStore
	}
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return errBearerStore
	}
	if err := x.updateClient("worker", "connect", listener.Addr().String()); err != nil {
		listener.Close()
		return err
	}
	target := &url.URL{Scheme: "https", Host: x.vars.storedString("relay.connect")}
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, ServerName: "bus.example.test"}}
	proxy := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			r.SetURL(target)
			r.Out.Host = r.In.Host
		},
		Transport: transport,
		ErrorLog:  log.New(io.Discard, "", 0),
	}
	server := &http.Server{
		Handler: o.observe(proxy), ErrorLog: proxy.ErrorLog,
		TLSConfig: &tls.Config{Certificates: []tls.Certificate{*cert}},
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = server.Serve(tls.NewListener(listener, server.TLSConfig))
	}()
	x.cleanup(func() error {
		defer transport.CloseIdleConnections()
		err := server.Close()
		// Close the listener even if Serve has not registered it yet.
		_ = listener.Close()
		<-done
		return err
	})
	return nil
}

func TestBearerReplacementFingerprints(t *testing.T) {
	before := map[string]string{bearerA: stubseed.Fingerprint("before-a"), bearerB: stubseed.Fingerprint("before-b")}
	after := map[string]string{bearerA: stubseed.Fingerprint("after-a"), bearerB: stubseed.Fingerprint("after-b")}
	for _, mismatch := range []bool{false, true} {
		name := "matching"
		if mismatch {
			name = "changed but mismatched"
		}
		t.Run(name, func(t *testing.T) {
			observer := bearerJoinObserver{fingerprints: make(map[string]string)}
			for _, conversation := range []string{bearerA, bearerB} {
				fingerprint := after[conversation]
				if mismatch && conversation == bearerB {
					fingerprint = after[bearerA]
				}
				body := fmt.Sprintf(`{"conversation_ref":%q,"bearer_sha256":%q}`, conversation, fingerprint)
				handler := observer.observe(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
					raw, err := io.ReadAll(r.Body)
					if err != nil || string(raw) != body {
						t.Fatal("observer changed the forwarded join body")
					}
				}))
				handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, "/v1/session/join", strings.NewReader(body)))
			}
			got := checkBearerReplacements(before, after, observer.fingerprintsAfterJoins(""))
			if mismatch && got != errBearerStore || !mismatch && got != nil {
				t.Fatalf("replacement check returned %v", got)
			}
		})
	}
}

// Observe the synthetic workspace while the runner still owns it. Instrument
// only the test registry; both the fixture and vector run through their normal handlers.
func runBearerTrial(t *testing.T, pkg *model.Package, id, cli, recordDir, proposedDir string, preset map[string]match.Value) bearerTrial {
	t.Helper()
	if err := os.Mkdir(recordDir, 0700); err != nil {
		t.Fatal(err)
	}
	trial := bearerTrial{storeErr: errBearerStore}
	var before map[string]string
	var collect func() (map[string]string, error)
	observer := bearerJoinObserver{fingerprints: make(map[string]string)}
	secrets := []string{stubseed.Base}
	reg := defaultRegistry()
	entry := reg.byName["background"]
	background := entry.handler
	entry.handler = func(ctx context.Context, x *executor, step model.Step, original []byte, pointer string) error {
		if before == nil {
			trial.address = x.vars.storedString("server.listen")
			dirs, err := x.actor("worker")
			if err != nil {
				return err
			}
			collect = func() (map[string]string, error) {
				raw, err := x.workspaceRead(filepath.Join(dirs.config, "agent-bus", "bearers.json"))
				var store bearerStoredSecrets
				if err != nil || json.Unmarshal(raw, &store) != nil {
					return nil, errors.New("cannot inspect synthetic actor store")
				}
				if store.Base != nil {
					secrets = append(secrets, store.Base.Bearer)
				}
				fingerprints := make(map[string]string)
				for _, item := range store.Sessions {
					secrets = append(secrets, item.Bearer)
					if item.Bearer != "" {
						fingerprints[item.Conversation] = stubseed.Fingerprint(item.Bearer)
					}
					if strings.HasSuffix(id, "-root") {
						secrets = append(secrets, stubseed.Session(item.Session, 1), stubseed.Session(item.Session, 2))
					}
				}
				for _, item := range store.Pending {
					secrets = append(secrets, item.Bearer)
				}
				return fingerprints, nil
			}
			before, err = collect()
			if err != nil {
				return err
			}
			if proposedDir == "" {
				if err := observer.start(x); err != nil {
					return err
				}
			}
			x.cleanup(func() error {
				x.vars.mu.Lock()
				for _, value := range x.vars.values {
					if text, ok := value.V.(string); ok && value.Secret {
						secrets = append(secrets, text)
					}
				}
				x.vars.mu.Unlock()
				if _, err := collect(); err != nil {
					return err
				}
				retryDir := filepath.Join(dirs.state, "agent-bus", "attempts")
				names, err := os.ReadDir(retryDir)
				if errors.Is(err, fs.ErrNotExist) {
					return nil
				}
				if err != nil {
					return errors.New("cannot inspect synthetic attempts")
				}
				for _, name := range names {
					if name.IsDir() || filepath.Ext(name.Name()) != ".json" {
						continue
					}
					var attempt struct {
						RetryKey string `json:"retry_key"`
					}
					raw, err := x.workspaceRead(filepath.Join(retryDir, name.Name()))
					if err != nil || json.Unmarshal(raw, &attempt) != nil {
						return errors.New("cannot inspect synthetic attempt keys")
					}
					secrets = append(secrets, attempt.RetryKey)
				}
				return nil
			})
			if err := os.WriteFile(filepath.Join(recordDir, "rejoins"), nil, 0600); err != nil {
				return errors.New("cannot mark bearer rejoin phase")
			}
		}
		return background(ctx, x, step, original, pointer)
	}
	reg.byName["background"] = entry

	entry = reg.byName["join_background"]
	join := entry.handler
	completed := 0
	entry.handler = func(ctx context.Context, x *executor, step model.Step, original []byte, pointer string) error {
		if err := join(ctx, x, step, original, pointer); err != nil {
			return err
		}
		completed++
		if completed == 2 && collect != nil {
			// Save the verdict now and let the fresh reads test authentication.
			after, err := collect()
			trial.storeErr = err
			if err == nil {
				trial.storeErr = checkBearerReplacements(before, after, observer.fingerprintsAfterJoins(proposedDir))
			}
		}
		return nil
	}
	reg.byName["join_background"] = entry

	trial.report = runWithRegistry(t.Context(), pkg, Options{CLI: cli, Only: []string{id}, Preset: preset}, reg)
	raw, err := os.ReadFile(filepath.Join(recordDir, "processes.jsonl"))
	if err == nil {
		trial.records, _ = readBearerProcesses(raw)
	}
	setupRaw, _ := os.ReadFile(filepath.Join(recordDir, "setup-processes.jsonl"))
	wire, err := json.Marshal(trial.report)
	if err != nil {
		t.Fatal("cannot encode bearer report")
	}
	for _, row := range trial.report.Results {
		wire = fmt.Appendf(wire, "\n%s %s %s", row.Outcome, row.ID, row.Reason)
	}
	for _, secret := range secrets {
		if secret != "" && (bytes.Contains(wire, []byte(secret)) || bytes.Contains(raw, []byte(secret)) || bytes.Contains(setupRaw, []byte(secret))) {
			t.Fatal("bearer evidence contains a credential or retry key")
		}
	}
	return trial
}

func stubBearerPreset() map[string]match.Value {
	return map[string]match.Value{
		"worker.base":        {V: stubseed.BaseID},
		"worker.agent":       {V: stubseed.AgentID},
		"worker.base_bearer": {V: stubseed.Base, Secret: true},
	}
}

func bearerReadPointer(t *testing.T, pkg *model.Package, id, label string) string {
	t.Helper()
	for _, vector := range pkg.Suites[0].Vectors {
		if vector.ID == id {
			for _, step := range vector.Steps {
				if step.Label == label {
					return step.Pointer
				}
			}
		}
	}
	t.Fatal("named bearer read step missing")
	return ""
}

func runStubBearer(t *testing.T, mode, id, wantOutcome, wantReason, failedRead string) {
	t.Helper()
	requireLoopback(t)
	dir := t.TempDir()
	pkg := bearerPackage(t)
	stub := installBearerStub(t, dir, mode)
	records := filepath.Join(dir, "stub-records")
	trial := runBearerTrial(t, pkg, id, stub, records, records, stubBearerPreset())
	outcome, reason := gradeBearer(t, trial, id)
	if runtime.GOOS == "windows" && outcome == "pending" {
		if reason != "os:windows" {
			t.Fatalf("%s %s %s", id, outcome, reason)
		}
		t.Skip(reason)
	}
	if failedRead == "" && trial.report.Results[0].Outcome != "passed" {
		t.Fatalf("runner expected to pass: %s %s %s", id, outcome, reason)
	}
	if failedRead != "" {
		wantReason = bearerReadPointer(t, pkg, id, failedRead) + ": CLI exit code differs"
	}
	if mode == "lost-update" || mode == "pending-promote" {
		if err := checkBearerProcesses(trial.records); err != nil {
			t.Errorf("%s control did not observe overlapping rejoins followed by fresh reads: %v", mode, err)
		}
	}
	matchesReason := reason == wantReason
	if failedRead != "" {
		matchesReason = strings.HasPrefix(reason, wantReason+" (expected 0, actual ")
	}
	if outcome != wantOutcome || !matchesReason {
		t.Fatalf("%s graded %s (%s); want %s (%s)", id, outcome, reason, wantOutcome, wantReason)
	}
	if wantOutcome == "failed" {
		if failedRead != "" {
			t.Logf("%s %s %s (%s)", id, outcome, reason, failedRead)
		} else {
			t.Logf("%s runner passed, graded %s: %s", id, outcome, reason)
		}
	}
}

func TestBearerStubConcurrent(t *testing.T) {
	runStubBearer(t, "", bearerConcurrent+"-root", "passed", "", "")
}

func TestBearerStubSerialised(t *testing.T) {
	runStubBearer(t, "", bearerSerial+"-root", "failed", errBearerOverlap.Error(), "")
}

func TestBearerStubLostUpdate(t *testing.T) {
	runStubBearer(t, "lost-update", bearerConcurrent+"-root", "failed", "", "read-b")
}

func TestBearerStubMemoryOnly(t *testing.T) {
	runStubBearer(t, "memory-only", bearerConcurrent+"-root", "failed", "", "read-a")
}

func TestBearerStubPendingPromotion(t *testing.T) {
	runStubBearer(t, "pending-promote", bearerConcurrent+"-root", "failed", errBearerStore.Error(), "")
}

func TestBearerWrapperDelayedReap(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the bearer wrapper requires Linux")
	}
	dir := t.TempDir()
	target := installBearerBinary(t, dir, "lifetarget", "./testdata/bearerpkg/lifetarget")
	wrapper := installBearerWrapper(t, dir, filepath.Base(target))
	records := filepath.Join(dir, "wrapper-records")
	if err := os.Mkdir(records, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(records, "delay-reap"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancel)
	if err := exec.CommandContext(ctx, wrapper, "session", "join", "--conversation", "short").Run(); err != nil {
		t.Fatal(err)
	}
	finished := time.Now().UnixNano()
	raw, err := os.ReadFile(filepath.Join(records, "setup-processes.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	processes, err := readBearerProcesses(raw)
	if err != nil || len(processes) != 1 || processes[0].Start == processes[0].Exit {
		t.Fatal("expected one observed child lifetime")
	}
	if gap := time.Duration(finished - processes[0].Exit); gap < processlog.ReapDelay {
		t.Errorf("recorded lifetime includes the delayed reap: only %s elapsed after the last observation", gap)
	}
}

func TestBearerWrapperCancellation(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the bearer wrapper requires Linux")
	}
	for _, tc := range []struct {
		name  string
		flags []string
		alive bool
	}{
		{name: "supervised"},
		{name: "unsupervised control", flags: []string{"-X main.unsupervised=1"}, alive: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			target := installBearerBinary(t, dir, "lifetarget", "./testdata/bearerpkg/lifetarget")
			wrapper := installBearerWrapper(t, dir, filepath.Base(target), tc.flags...)
			pidFile := filepath.Join(dir, "child.pid")
			childPID := func() int {
				raw, _ := os.ReadFile(pidFile)
				pid, _ := strconv.Atoi(string(raw))
				return pid
			}
			cmd := exec.Command(wrapper, "message", "read", "--conversation", "long")
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if cmd.ProcessState == nil {
					_ = cmd.Process.Kill()
					_ = cmd.Wait()
				}
				if pid := childPID(); pid > 0 && processlog.Running(pid) {
					child, err := os.FindProcess(pid)
					if err != nil {
						t.Error(err)
						return
					}
					_ = child.Kill()
					_ = child.Release()
					if !processlog.Wait(func() bool { return !processlog.Running(pid) }) {
						t.Error("synthetic child survived cleanup")
					}
				}
			})
			if !processlog.Wait(func() bool {
				pid := childPID()
				return pid > 0 && processlog.Running(pid)
			}) {
				t.Fatal("synthetic child did not publish a live PID")
			}
			pid := childPID()
			if err := cmd.Process.Kill(); err != nil {
				t.Fatal(err)
			}
			_ = cmd.Wait()
			if tc.alive {
				time.Sleep(100 * time.Millisecond)
				if !processlog.Running(pid) {
					t.Error("unsupervised child did not survive wrapper cancellation")
				}
			} else if !processlog.Wait(func() bool { return !processlog.Running(pid) }) {
				t.Error("supervised child survived wrapper cancellation")
			}
		})
	}
}

func TestBearerWrapperOverStub(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the bearer wrapper requires Linux")
	}
	requireLoopback(t)
	runWrappedBearer(t, true, "")
}

func TestBearerStoreHandIn(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("CONTRACT_TEST_BEARER_CLI hand-in requires Linux")
	}
	target := os.Getenv("CONTRACT_TEST_BEARER_CLI")
	if target == "" {
		t.Skip("CONTRACT_TEST_BEARER_CLI is unset")
	}
	absolute, err := filepath.Abs(target)
	if err != nil {
		t.Skip("CONTRACT_TEST_BEARER_CLI does not name an existing file")
	}
	if info, err := os.Stat(absolute); err != nil || !info.Mode().IsRegular() {
		t.Skip("CONTRACT_TEST_BEARER_CLI does not name an existing file")
	}
	requireLoopback(t)
	runWrappedBearer(t, false, absolute)
}

func runWrappedBearer(t *testing.T, stub bool, target string) {
	t.Helper()
	pkg := bearerPackage(t)
	for _, tc := range []struct{ id, outcome, reason string }{
		{bearerConcurrent, "passed", ""},
		{bearerSerial, "failed", errBearerOverlap.Error()},
	} {
		id := tc.id
		if stub {
			id += "-root"
		}
		dir := t.TempDir()
		var preset map[string]match.Value
		var proposedDir string
		if stub {
			target = filepath.Base(installBearerStub(t, dir, ""))
			proposedDir = filepath.Join(dir, "stub-records")
			if err := os.Mkdir(proposedDir, 0700); err != nil {
				t.Fatal(err)
			}
			preset = stubBearerPreset()
		}
		wrapper := installBearerWrapper(t, dir, target)
		trial := runBearerTrial(t, pkg, id, wrapper, filepath.Join(dir, "wrapper-records"), proposedDir, preset)
		outcome, reason := gradeBearer(t, trial, id)
		if outcome != tc.outcome || reason != tc.reason {
			t.Errorf("%s %s %s", id, outcome, reason)
		} else {
			t.Logf("%s %s %s", id, outcome, reason)
		}
		if stub && trial.address != "" {
			conn, err := net.DialTimeout("tcp", trial.address, time.Second)
			if err == nil {
				conn.Close()
				t.Error("wrapped fixture left a listening process")
			}
		}
	}
}
