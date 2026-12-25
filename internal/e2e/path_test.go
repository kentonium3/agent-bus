package e2e

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
)

const (
	serverName = "bus.example.test"
	origin     = "https://" + serverName + ":8443"
	hat        = "example-hat"
	project    = "example-project"
	noteBody   = "Example message for the worker."
)

type envelope struct {
	SchemaVersion int             `json:"schema_version"`
	Operation     string          `json:"operation"`
	Status        string          `json:"status"`
	Code          contract.Code   `json:"code"`
	Data          json.RawMessage `json:"data"`
}

func checkReply(t *testing.T, step, operation string, args []string, raw []byte, exit, wantExit int, wantCode contract.Code) envelope {
	t.Helper()
	var reply envelope
	if json.Unmarshal(raw, &reply) != nil {
		t.Fatalf("%s %q: exit %d, expected %d; no JSON envelope", step, args, exit, wantExit)
	}
	wantStatus := contract.Status(wantCode)
	if exit != wantExit || reply.SchemaVersion != 1 || reply.Operation != operation || reply.Status != wantStatus || reply.Code != wantCode {
		// Only print known protocol labels. Free-form fields and process output
		// can contain credentials if the implementation under test regresses.
		gotOperation, gotCode, gotStatus := "[redacted]", "[redacted]", "[redacted]"
		if reply.Operation == operation {
			gotOperation = operation
		}
		switch reply.Code {
		case contract.CodeOK, contract.CodeUnchanged, contract.CodeBusy, contract.CodeUsageInvalid,
			contract.CodeRequestInvalid, contract.CodeCredentialMissing, contract.CodeUnauthenticated,
			contract.CodeInsecureEndpoint, contract.CodeForbidden, contract.CodeStateConflict, contract.CodeNotFound,
			contract.CodeRecordCorrupt, contract.CodeChoiceRequired, contract.CodeRoleVacant,
			contract.CodeResponseInvalid, contract.CodeBusUnreachable, contract.CodeInternalError,
			contract.CodeServiceUnverified, contract.CodeServiceUnavailable, contract.CodeControllerUnmanaged,
			contract.CodeRestartRequired, contract.CodeUnsafeLocation, contract.CodeUpdateIncomplete:
			gotCode = string(reply.Code)
		}
		switch reply.Status {
		case "ok", "refused", "denied", "error":
			gotStatus = reply.Status
		}
		t.Fatalf("%s %q: expected exit %d, %s/%s; got exit %d and redacted envelope {schema_version:%d operation:%s status:%s code:%s data:[redacted]}",
			step, args, wantExit, wantStatus, wantCode, exit, reply.SchemaVersion, gotOperation, gotStatus, gotCode)
	}
	return reply
}

func decodeData(t *testing.T, reply envelope, dst any) {
	t.Helper()
	if len(reply.Data) == 0 || bytes.Equal(reply.Data, []byte("null")) || json.Unmarshal(reply.Data, dst) != nil {
		t.Fatalf("%s: unexpected data shape (redacted)", reply.Operation)
	}
}

// clientDeadline bounds one client command a test runs. It sits above the
// client's default response timeout of 30 s (internal/cli/config.go), so a
// client that gets no answer replies with its own envelope before the test
// kills it, and a test never mistakes its own kill for a client answer. It
// must exceed that 30 s plus any --wait a call passes; no e2e call passes one
// today. It covers one 30 s transport phase, not dial, write and read added
// together.
const clientDeadline = 45 * time.Second

// clientResult is what one bounded client command left behind. killed is
// read off the context and never off the exit code: a killed child exits 1 on
// Windows and -1 elsewhere.
type clientResult struct {
	out               []byte
	exit              int
	started, killed   bool
	deadline, elapsed time.Duration
}

// runClient runs the client command that prepare builds under deadline.
// prepare gets the bounded context and may set fields such as Stderr; it must
// leave Stdout unset.
func runClient(parent context.Context, deadline time.Duration, prepare func(context.Context) *exec.Cmd) clientResult {
	ctx, cancel := context.WithTimeout(parent, deadline)
	defer cancel()
	cmd := prepare(ctx)
	began := time.Now()
	out, err := cmd.Output()
	result := clientResult{out: out, exit: -1, deadline: deadline, elapsed: time.Since(began)}
	if cmd.ProcessState != nil {
		result.started, result.exit = true, cmd.ProcessState.ExitCode()
	}
	result.killed = err != nil && ctx.Err() != nil
	return result
}

// client runs one of the actor's commands under deadline.
func (a actor) client(parent context.Context, deadline time.Duration, args ...string) clientResult {
	return runClient(parent, deadline, func(ctx context.Context) *exec.Cmd { return a.command(ctx, args...) })
}

// killText is the failure for a command the test's own deadline ended. It
// prints no command output, as checkReply prints none.
func (result clientResult) killText(step string, args []string) string {
	return fmt.Sprintf("%s %q: killed by the test at its %s client deadline after %s; the client had not answered",
		step, args, result.deadline, result.elapsed.Round(time.Millisecond))
}

// requireAnswered fails the test when its deadline killed the command, so the
// kill is never reported as a missing envelope.
func (result clientResult) requireAnswered(t *testing.T, step string, args []string) {
	t.Helper()
	if result.killed {
		t.Fatal(result.killText(step, args))
	}
}

type actor struct {
	bin, home string
}

func (a actor) command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, a.bin, append(args, "--json")...)
	cmd.Env = a.env()
	return cmd
}

// env is the whole environment of an actor's commands: its own scratch home
// and nothing of the account that runs the tests.
func (a actor) env() []string {
	return []string{
		"HOME=" + a.home,
		"XDG_CONFIG_HOME=" + filepath.Join(a.home, "config"),
		"XDG_STATE_HOME=" + filepath.Join(a.home, "state"),
		"PATH=" + os.Getenv("PATH"),
	}
}

func (a actor) run(t *testing.T, step string, exit int, code contract.Code, args ...string) envelope {
	t.Helper()
	result := a.client(context.Background(), clientDeadline, args...)
	if !result.started {
		t.Fatalf("%s %q: process could not start", step, args)
	}
	result.requireAnswered(t, step, args)
	return checkReply(t, step, args[0]+"."+args[1], args, result.out, result.exit, exit, code)
}

func runOK(t *testing.T, a actor, step string, args ...string) envelope {
	t.Helper()
	return a.run(t, step, 0, contract.CodeOK, args...)
}

type controller struct {
	cmd  *exec.Cmd
	out  bytes.Buffer
	done chan struct{}
}

func startController(t *testing.T, a actor, root string) *controller {
	t.Helper()
	server := &controller{cmd: a.command(context.Background(), "controller", "run", "--root", root), done: make(chan struct{})}
	server.cmd.Stdout = &server.out
	if err := server.cmd.Start(); err != nil {
		t.Fatal("controller run could not start")
	}
	go func() {
		_ = server.cmd.Wait()
		close(server.done)
	}()
	t.Cleanup(func() {
		select {
		case <-server.done:
			return
		default:
			_ = server.cmd.Process.Kill()
			<-server.done
		}
	})
	return server
}

func (server *controller) stop(t *testing.T, root string) {
	t.Helper()
	if err := server.cmd.Process.Signal(syscall.SIGTERM); err != nil {
		select {
		case <-server.done:
			checkReply(t, "controller exited before SIGTERM", "controller.run", server.cmd.Args[1:], server.out.Bytes(),
				server.cmd.ProcessState.ExitCode(), 0, contract.CodeOK)
		default:
		}
		t.Fatal("controller run could not be signaled")
	}
	select {
	case <-server.done:
		var data struct{ Root string }
		decodeData(t, checkReply(t, "stop controller", "controller.run", server.cmd.Args[1:], server.out.Bytes(),
			server.cmd.ProcessState.ExitCode(), 0, contract.CodeOK), &data)
		if data.Root != root {
			t.Fatal("controller run returned a different root")
		}
	case <-time.After(10 * time.Second):
		t.Fatal("controller run did not stop after SIGTERM")
	}
}

func (server *controller) ready(t *testing.T, trustPath, listen string) {
	t.Helper()
	if generation := server.readyAt(t, trustPath, listen); generation != 1 {
		t.Fatalf("health.ready: expected ready at generation 1, got generation %d", generation)
	}
}

// readyAt waits for health.ready and returns the store generation it reports.
func (server *controller) readyAt(t *testing.T, trustPath, listen string) uint64 {
	t.Helper()
	roots := x509.NewCertPool()
	raw, err := os.ReadFile(trustPath)
	if err != nil || !roots.AppendCertsFromPEM(raw) {
		t.Fatal("cannot load the configured TLS trust root")
	}
	transport := &http.Transport{TLSClientConfig: &tls.Config{
		RootCAs: roots, ServerName: serverName, MinVersion: tls.VersionTLS12,
	}}
	defer transport.CloseIdleConnections()
	client := &http.Client{
		Transport: transport, Timeout: time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://"+listen+"/v1/health/ready", nil)
	if err != nil {
		t.Fatal("could not construct health request")
	}
	ticker := time.NewTicker(25 * time.Millisecond)
	defer ticker.Stop()
	for {
		response, err := client.Do(request)
		if err == nil {
			var out bytes.Buffer
			_, readErr := out.ReadFrom(http.MaxBytesReader(nil, response.Body, 1<<20))
			response.Body.Close()
			if readErr != nil {
				t.Fatal("could not read health.ready envelope")
			}
			reply := checkReply(t, "health readiness", "health.ready", nil, out.Bytes(), response.StatusCode, 200, contract.CodeOK)
			var data struct {
				Store      string
				Generation uint64
			}
			decodeData(t, reply, &data)
			if data.Store != "ready" {
				t.Fatal("health.ready: the store is not ready")
			}
			return data.Generation
		}
		select {
		case <-server.done:
			checkReply(t, "controller exited before readiness", "controller.run", server.cmd.Args[1:], server.out.Bytes(),
				server.cmd.ProcessState.ExitCode(), 0, contract.CodeOK)
			t.Fatal("controller exited before health.ready")
		case <-ctx.Done():
			t.Fatalf("health.ready did not respond successfully over pinned TLS (last error type %T)", err)
		case <-ticker.C:
		}
	}
}

func buildBinary(t *testing.T) (string, string) {
	t.Helper()
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(root)
		if parent == root {
			t.Fatal("could not find module root")
		}
		root = parent
	}
	bin := filepath.Join(t.TempDir(), "agent-bus")
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/agent-bus")
	cmd.Dir = root
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("go build: %v\n%s", err, out)
	}
	return bin, root
}

func freeLoopbackAddress(t *testing.T) string {
	t.Helper()
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return addr
}

func writeFile(t *testing.T, name string, data []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func fixtureExport(t *testing.T, moduleRoot string) string {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(moduleRoot, "docs/design/slice-1-contracts/vectors/fixtures/project.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Steps []struct {
			HTTP struct {
				Path string
				Body struct{ Export map[string]json.RawMessage }
			}
		}
	}
	if err := json.Unmarshal(raw, &fixture); err != nil {
		t.Fatal("could not decode the project fixture")
	}
	for _, step := range fixture.Steps {
		if step.HTTP.Path != "/v1/governance/publish" {
			continue
		}
		export := step.HTTP.Body.Export
		var roles []json.RawMessage
		if err := json.Unmarshal(export["roles"], &roles); err != nil {
			t.Fatal("could not decode fixture roles")
		}
		selected := make([]json.RawMessage, 0, 2)
		for _, raw := range roles {
			var role struct{ Role string }
			if err := json.Unmarshal(raw, &role); err != nil {
				t.Fatal("could not decode a fixture role")
			}
			if role.Role == "lead" || role.Role == "worker" {
				selected = append(selected, raw)
			}
		}
		if len(selected) != 2 {
			t.Fatal("project fixture did not supply both roles")
		}
		export["roles"] = marshal(t, selected)
		return writeFile(t, "policy.json", marshal(t, export))
	}
	t.Fatal("project fixture has no governance.publish export")
	return ""
}

func marshal(t *testing.T, value any) []byte {
	t.Helper()
	raw, err := json.Marshal(value)
	if err != nil {
		t.Fatal("could not encode the test export")
	}
	return raw
}

func newRef(t *testing.T) string {
	t.Helper()
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		t.Fatal("could not generate a conversation reference")
	}
	id[6] = id[6]&0x0f | 0x40
	id[8] = id[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:])
}

func requireMode(t *testing.T, path string, mode os.FileMode) {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil || info.Mode() != mode {
		t.Fatalf("unexpected mode or missing %s, want %v", filepath.Base(path), mode)
	}
}

var (
	digestPattern   = regexp.MustCompile(`^[0-9a-f]{64}$`)
	intentPattern   = regexp.MustCompile(`^j-[0-9a-z]{26}$`)
	deliveryPattern = regexp.MustCompile(`^d-[0-9a-z]{26}$`)
)

func TestFirstIntegratedPath(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the real controller lifecycle test requires Linux and SIGTERM")
	}
	bin, moduleRoot := buildBinary(t)
	operator, lead, worker := actor{bin, t.TempDir()}, actor{bin, t.TempDir()}, actor{bin, t.TempDir()}
	root, listen := filepath.Join(physicalTempDir(t), "bus"), freeLoopbackAddress(t)
	trust, bearer := filepath.Join(root, "trust-root.crt"), filepath.Join(root, "operator.bearer")
	runOK(t, operator, "configure controller", "controller", "configure", "--root", root,
		"--hat", hat, "--origin", origin, "--listen", listen)
	requireMode(t, root, os.ModeDir|0700)
	for _, name := range []string{"endpoint.json", "store.db", "trust-root.crt", "tls-server.crt", "tls-server.private", "operator.bearer"} {
		requireMode(t, filepath.Join(root, name), 0600)
	}

	server := startController(t, operator, root)
	server.ready(t, trust, listen)
	server.stop(t, root)
	server = startController(t, operator, root)
	server.ready(t, trust, listen)
	operator.run(t, "concurrent controller", 2, contract.CodeBusy, "controller", "run", "--root", root)

	for _, entry := range []struct {
		name  string
		actor actor
	}{{"operator", operator}, {"lead", lead}, {"worker", worker}} {
		args := []string{"install", "configure", "--origin", origin, "--hat", hat, "--machine", "example-" + entry.name,
			"--trust-root-file", trust, "--connect", listen}
		if entry.name == "operator" {
			args = append(args, "--operator-bearer-file", bearer)
		}
		runOK(t, entry.actor, "install "+entry.name, args...)
	}
	secret := filepath.Join(t.TempDir(), "registration.bearer")
	runOK(t, operator, "issue registration", "identity", "issue", "--max-registrations", "2", "--expires-in-seconds", "3600", "--secret-out", secret)
	runOK(t, lead, "register lead", "identity", "register", "--registration-secret-file", secret, "--provider", "claude_code", "--model", "example-model")
	runOK(t, worker, "register worker", "identity", "register", "--registration-secret-file", secret, "--provider", "claude_code", "--model", "example-model")

	runOK(t, operator, "create project", "project", "configure", "--project", project, "--create")
	exportFile := fixtureExport(t, moduleRoot)
	var plan struct {
		Digest   string `json:"project_digest"`
		Revision int    `json:"expected_revision"`
		Roles    []struct{ Role, Digest string }
	}
	decodeData(t, runOK(t, operator, "plan governance", "governance", "plan", "--export-file", exportFile), &plan)
	if !digestPattern.MatchString(plan.Digest) || plan.Revision != 0 {
		t.Fatal("plan governance: invalid project digest or starting revision")
	}
	runOK(t, operator, "publish governance", "governance", "publish", "--export-file", exportFile,
		"--digest", plan.Digest, "--expected-revision", strconv.Itoa(plan.Revision))

	leadRef, workerRef := newRef(t), newRef(t)
	join := func(a actor, role, ref string) {
		t.Helper()
		var joined struct{ Intent struct{ ID, State string } }
		decodeData(t, runOK(t, a, "join "+role, "session", "join", "--project", project, "--role", role, "--conversation", ref, "--workspace-ref", "example-workspace-"+role), &joined)
		state := "awaiting_acknowledgement"
		if role == "lead" {
			state = "awaiting_approval"
		}
		if !intentPattern.MatchString(joined.Intent.ID) || joined.Intent.State != state {
			t.Fatalf("join %s: expected a valid intent in %s", role, state)
		}
		if role == "lead" {
			runOK(t, operator, "approve lead", "project", "configure", "--project", project, "--approve-intent", joined.Intent.ID, "--role", role)
		}
		for _, candidate := range plan.Roles {
			if candidate.Role == role && digestPattern.MatchString(candidate.Digest) {
				runOK(t, a, "acknowledge "+role, "governance", "acknowledge", "--conversation", ref, "--intent", joined.Intent.ID, "--digest", candidate.Digest)
				return
			}
		}
		t.Fatalf("plan governance: missing %s digest", role)
	}
	join(lead, "lead", leadRef)
	join(worker, "worker", workerRef)

	var sent struct{ Message struct{ ID string } }
	decodeData(t, runOK(t, lead, "send message", "message", "send", "--conversation", leadRef, "--to", "role:worker", "--kind", "question",
		"--body-file", writeFile(t, "message.txt", []byte(noteBody))), &sent)
	type inbox struct {
		Items []struct {
			Delivery struct{ ID string }
			Message  struct{ ID, Body string }
		}
	}
	read := func(step string) inbox {
		var result inbox
		decodeData(t, runOK(t, worker, step, "message", "read", "--conversation", workerRef), &result)
		return result
	}
	before := read("read sent message")
	if len(before.Items) != 1 || sent.Message.ID == "" || before.Items[0].Message.ID != sent.Message.ID ||
		before.Items[0].Message.Body != noteBody || !deliveryPattern.MatchString(before.Items[0].Delivery.ID) {
		t.Fatalf("read sent message: expected one delivery for the sent note, got %d items (redacted)", len(before.Items))
	}
	runOK(t, worker, "acknowledge delivery", "message", "ack", "--conversation", workerRef, "--delivery", before.Items[0].Delivery.ID)
	if after := read("read after acknowledgement"); len(after.Items) != 0 {
		t.Fatalf("read after acknowledgement: expected empty inbox, got %d items (redacted)", len(after.Items))
	}
	runOK(t, lead, "leave lead session", "session", "leave", "--conversation", leadRef)
	runOK(t, worker, "leave worker session", "session", "leave", "--conversation", workerRef)
	server.stop(t, root)
}
