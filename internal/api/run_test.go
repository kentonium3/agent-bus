package api

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"io"
	"maps"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/governance"
	"github.com/kentonium3/agent-bus/internal/install"
	"github.com/kentonium3/agent-bus/internal/membership"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

type fixedClock time.Time

func (clock fixedClock) Now() time.Time { return time.Time(clock) }

func TestRunConfiguredThroughSymlinkedParent(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal("cannot resolve fixture directory")
	}
	alias := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(parent, alias); err != nil {
		if runtime.GOOS == "windows" {
			t.Skip("cannot create directory symlink")
		}
		t.Fatal("cannot create directory symlink")
	}
	root, throughAlias := filepath.Join(parent, "controller"), filepath.Join(alias, "controller")
	options := map[string]string{"root": throughAlias, "origin": testOrigin, "hat": "example", "listen": "localhost:0"}
	configure := install.ControllerConfigureWithHosted(Families(), nil, install.CheckHostedTarget)
	first, err := configure(t.Context(), options, nil)
	if err != nil || first.Code != contract.CodeOK {
		t.Fatalf("configure through parent symlink: %s, %v", first.Code, err)
	}
	fields := map[string]string{
		"root": root, "endpoint_file": filepath.Join(root, "endpoint.json"),
		"operator_bearer_file": filepath.Join(root, "operator.bearer"), "trust_root_file": filepath.Join(root, "trust-root.crt"),
	}
	result := first.Data.(map[string]string)
	for field, want := range fields {
		if result[field] != want {
			t.Errorf("configure result has a nonphysical %s", field)
		}
	}
	raw, err := os.ReadFile(fields["endpoint_file"])
	var paths map[string]json.RawMessage
	if err != nil || json.Unmarshal(raw, &paths) != nil {
		t.Fatal("cannot read configured endpoint")
	}
	for field, name := range map[string]string{
		"trust_root_file": "trust-root.crt", "tls_certificate_file": "tls-server.crt", "tls_private_file": "tls-server.private",
	} {
		var path string
		if err := json.Unmarshal(paths[field], &path); err != nil || path != platform.ToContractPath(filepath.Join(root, name)) {
			t.Errorf("configured endpoint has a nonphysical %s", field)
		}
	}
	for _, requested := range []string{throughAlias, root} {
		options["root"] = requested
		repeat, err := configure(t.Context(), options, nil)
		if err != nil || repeat.Code != contract.CodeUnchanged {
			t.Fatalf("reconfigure same root: %s, %v", repeat.Code, err)
		}
		for field, want := range fields {
			if repeat.Data.(map[string]string)[field] != want {
				t.Errorf("reconfigure result has a nonphysical %s", field)
			}
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel() // Exercise startup through certificate loading without opening a listener.
	if err := Run(ctx, Config{Root: root}); err != nil {
		t.Errorf("startup rejected physical paths: %v", err)
	}
	if _, err := platform.VerifiedPath(throughAlias); !errors.Is(err, os.ErrPermission) {
		t.Error("startup path validation accepted a symlink ancestor")
	}
}

func TestStartupTransaction(t *testing.T) {
	store := storagetest.TempStore(t, nil, nil)
	before := generation(t, store)
	restart := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var caught *storage.Tx
	catchUp := func(tx *storage.Tx, at time.Time) error {
		if !at.Equal(restart) || !tx.Now().Equal(restart) {
			t.Fatal("catch-up got the wrong restart instant")
		}
		caught = tx
		tx.SetNow(at.Add(-time.Minute))
		tx.Change(storage.Change{By: "rule", Name: "retirement"})
		return writeExample(tx, exampleKey)
	}
	floor := func(tx *storage.Tx, at time.Time) error {
		if tx != caught || !tx.Now().Equal(restart) || !at.Equal(restart) || tx.Generation() != before+1 {
			t.Fatal("floor did not follow catch-up in the same transaction at restart")
		}
		return nil
	}
	if err := startup(store, fixedClock(restart), catchUp, floor); err != nil {
		t.Fatal(err)
	}
	if generation(t, store) != before+1 {
		t.Fatal("startup did not commit")
	}
}

func TestRunMissingAndBusy(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(parent, "controller")
	ctx := context.Background()
	assertRootNotFound(t, root, Run(ctx, Config{Root: root}))
	if err := platform.CreateOwnerOnlyDir(root); err != nil {
		t.Fatal(err)
	}
	requested := root + string(os.PathSeparator) + "."
	assertRootNotFound(t, requested, Run(ctx, Config{Root: requested}))
	writeEndpoint(t, root, endpointFixture)
	assertRootNotFound(t, root, Run(ctx, Config{Root: root}))
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: testOrigin}, Families(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()
	err = Run(ctx, Config{Root: root})
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != contract.CodeBusy || refusal.RetryAfter != 1 {
		t.Fatalf("second run: %v", err)
	}
}

func startServer(t *testing.T, handler http.Handler, certificate tls.Certificate) (*http.Server, string, testDialer, func()) {
	t.Helper()
	listener, dial := testListener(t)
	server := newServer(handler, certificate)
	stop := runTestServer(t, server, listener)
	return server, listener.Addr().String(), dial, stop
}

func runTestServer(t *testing.T, server *http.Server, listener net.Listener) func() {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	var err error
	go func() {
		defer close(done)
		err = serve(ctx, server, listener, func(ctx context.Context) error {
			<-ctx.Done()
			return ctx.Err()
		})
	}()
	stop := func() {
		cancel()
		// A connection still reading TLS or HTTP headers need not be idle
		// when shutdown starts. Allow the server's configured read budget.
		budget := max(server.ReadHeaderTimeout, server.ReadTimeout)
		shutdown, stop := context.WithTimeout(context.WithoutCancel(t.Context()), budget)
		defer stop()
		select {
		case <-done:
		case <-shutdown.Done():
			t.Errorf("waiting for test HTTP server shutdown: %v", shutdown.Err())
			return
		}
		if err != nil {
			t.Errorf("server shutdown: %v", err)
		}
	}
	t.Cleanup(stop)
	return stop
}

func TestServeShutdownWaitsForActiveRequest(t *testing.T) {
	cert := testCertificate(t)
	synctest.Test(t, func(t *testing.T) {
		listener := &pipeListener{incoming: make(chan net.Conn), closed: make(chan struct{})}
		entered, release := make(chan struct{}), make(chan struct{})
		server := newServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			close(entered)
			<-release
			w.WriteHeader(http.StatusNoContent)
		}), cert)
		stop := runTestServer(t, server, listener)
		client, err := listener.dial(t.Context(), "", "")
		attachMust(t, err)
		defer client.Close()
		secured := tls.Client(client, &tls.Config{InsecureSkipVerify: true})
		_, err = io.WriteString(secured, "GET / HTTP/1.1\r\nHost: localhost\r\nConnection: close\r\n\r\n")
		attachMust(t, err)
		drained := make(chan struct{})
		go func() {
			defer close(drained)
			_, _ = io.Copy(io.Discard, secured)
		}()
		<-entered
		go func() {
			<-listener.closed
			// Model an active request outlasting the former three-second
			// fixture limit without sleeping in real time.
			time.Sleep(4 * time.Second)
			close(release)
		}()
		stop()
		select {
		case <-release:
		default:
			t.Fatal("shutdown returned before the active request was released")
		}
		<-drained
	})
}

func TestServeHealthAndCancelDuringHeldRead(t *testing.T) {
	reading := make(chan struct{})
	operation := pollOperation(time.Minute, func() []string {
		close(reading)
		return []string{}
	})
	store, app := fixture(t, operation)
	if err := startup(store, fixedClock(time.Now()),
		func(tx *storage.Tx, _ time.Time) error {
			tx.Change(storage.Change{By: "rule", Name: "retirement"})
			return writeExample(tx, exampleKey)
		},
		func(*storage.Tx, time.Time) error { return nil }); err != nil {
		t.Fatal(err)
	}
	_, address, dial, stop := startServer(t, testHandler(store, app), testCertificate(t))
	transport := &http.Transport{DialContext: dial, TLSClientConfig: &tls.Config{InsecureSkipVerify: true}}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, Timeout: 4 * time.Second}
	root := "https://" + address
	response, err := client.Get(root + "/v1/health/ready")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(response.Body)
	response.Body.Close()
	if err != nil || response.StatusCode != 200 || !strings.Contains(string(body), `"generation":2`) {
		t.Fatalf("ready after startup: %d, %s, %v", response.StatusCode, body, err)
	}
	req, err := http.NewRequest("GET", root+"/v1/message/read", nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer example-session")
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		response, err := client.Do(req)
		if err == nil {
			response.Body.Close()
		}
	}()
	receive(t, reading)
	stop()
	receive(t, finished)
}

func TestServeBusyEnvelope(t *testing.T) {
	operation := pollOperation(0, nil)
	refusal := contract.Refuse(contract.CodeBusy)
	refusal.RetryAfter = 1
	store, app := fixture(t, operation)
	app.Authenticator = &fakeAuthenticator{LookupFunc: func(*storage.Tx, op.BearerKind, string) (op.Principal, error) {
		return op.Principal{}, refusal
	}}
	w := respond(testHandler(store, app), request("GET", "/v1/message/read", "", "example-session"))
	assertRefusal(t, w, operation.Name, refusal)
	if w.Header().Get("Retry-After") != "1" {
		t.Fatal("missing Retry-After")
	}
}

func controllerFixture(t *testing.T, first func(*storage.Store, *storage.Tx) error) (root, keyPath string) {
	t.Helper()
	root = filepath.Join(physicalTempDir(t), "controller")
	if err := platform.CreateOwnerOnlyDir(root); err != nil {
		t.Fatal(err)
	}
	cert := testCertificate(t)
	certPath, keyPath := filepath.Join(root, "server.crt"), filepath.Join(root, "server.private")
	key, err := x509.MarshalPKCS8PrivateKey(cert.PrivateKey)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []struct {
		path, kind string
		der        []byte
	}{
		{certPath, "CERTIFICATE", cert.Certificate[0]}, {keyPath, "PRIVATE KEY", key},
	} {
		if err := platform.WriteAtomic(file.path, pem.EncodeToMemory(&pem.Block{Type: file.kind, Bytes: file.der}), 0600); err != nil {
			t.Fatal("failed to write TLS fixture")
		}
	}
	writeEndpoint(t, root, strings.NewReplacer("/C:/example/server.crt", platform.ToContractPath(certPath),
		"/C:/example/server.private", platform.ToContractPath(keyPath)).Replace(endpointFixture))
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: testOrigin}, Families(), first)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	// A controller root has a settings file; a start without one is refused.
	settingstest.Write(t, root, adminsettings.File{})
	return root, keyPath
}

func TestRunRejectsUnsafeRestoredControllerFiles(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("fixture uses Unix modes and symlinks")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	for _, kind := range []string{"root mode", "root link", "root ancestor link", "database mode", "database link", "key mode", "key link"} {
		t.Run(kind, func(t *testing.T) {
			root, key := controllerFixture(t, nil)
			db := filepath.Join(root, "store.db")
			var err error
			switch kind {
			case "root mode":
				err = os.Chmod(root, 0755)
			case "root link", "root ancestor link":
				alias := filepath.Join(t.TempDir(), "alias")
				if kind == "root ancestor link" {
					err = os.Symlink(filepath.Dir(root), alias)
					root = filepath.Join(alias, filepath.Base(root))
				} else {
					err = os.Symlink(root, alias)
					root = alias
				}
			case "database mode":
				err = os.Chmod(db, 0660)
			case "key mode":
				err = os.Chmod(key, 0644)
			case "database link", "key link":
				target := db
				if kind == "key link" {
					target = key
				}
				moved := target + ".original"
				if err = os.Rename(target, moved); err == nil {
					err = os.Symlink(moved, target)
				}
			}
			if err != nil {
				t.Fatal("failed to prepare unsafe fixture")
			}
			if err := Run(ctx, Config{Root: root}); err == nil {
				t.Fatal("controller accepted unsafe location")
			}
		})
	}
}

func TestRunPublishesMissedAlertAfterRestartFloor(t *testing.T) {
	restart := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	deadline := restart.Add(-time.Minute)
	agent, err := contract.NewID('a')
	if err != nil {
		t.Fatal(err)
	}
	requestID, err := contract.NewID('m')
	if err != nil {
		t.Fatal(err)
	}
	deliveryID, err := contract.NewID('d')
	if err != nil {
		t.Fatal(err)
	}
	var lead string
	root, _ := controllerFixture(t, func(store *storage.Store, tx *storage.Tx) error {
		const project = "example-project"
		source := governance.SpecKittyExport{}
		export := json.RawMessage(`{
			"schema_version":3,"source":{"name":"spec-kitty","revision":"1"},"project":"example-project",
			"roles":[{"role":"lead","needs_approval":false,"instructions":"Lead the project.","grants":["send"]}]
		}`)
		compiled, err := source.Compile(export)
		if err != nil {
			return err
		}
		body, err := json.Marshal(map[string]any{"export": export, "approved_digest": compiled.ProjectDigest, "expected_revision": 0})
		if err != nil {
			return err
		}
		owner := store.Owner("governance")
		tx.SetNow(deadline.Add(-time.Minute - time.Second))
		tx.Change(storage.Change{By: "command", Name: "project.configure"})
		if err := owner.In(tx).PutRecord("projects", []any{project}, map[string]any{"id": project, "enabled": true}); err != nil {
			return err
		}
		tx.Change(storage.Change{By: "command", Name: "governance.publish"})
		ops := governance.New(owner, fixedClock(tx.Now()), governance.Deps{Source: source}).Ops()
		publish := ops[slices.IndexFunc(ops, func(candidate op.Op) bool { return candidate.Name == "governance.publish" })]
		if _, err := publish.Handle(&op.Call{Tx: tx, Now: tx.Now(), Body: body}); err != nil {
			return err
		}
		lead = seedGateSession(t, tx, store.Owner("membership"), deadline.Add(-time.Second), agent,
			"lead-conversation", "idle", core.RuleSessionLease)
		bucket := store.Owner("messaging").In(tx)
		if err := bucket.PutRecord("messages", []any{uint64(1)}, map[string]any{
			"id": requestID, "sequence": 1, "conversation": "example-project", "kind": "request",
			"sender": core.MessageSender{Kind: "session", Agent: agent, Session: lead, Role: "lead"},
			"to":     []string{lead}, "recipients": []string{lead}, "subject": nil, "body": "Example work.",
			"reply_to": nil, "outcome": nil, "work_ref": nil, "alert": nil, "intent_sha256": nil,
		}); err != nil {
			return err
		}
		if err := bucket.PutRecord("deliveries", []any{deliveryID}, map[string]any{
			"id": deliveryID, "message": map[string]any{"id": requestID, "sequence": 1}, "recipient": lead,
			"consumption": "pending", "handover": "not_handed", "effect_key": strings.Repeat("0", 64),
			"claim": nil, "claim_epoch": 0, "handover_lease": nil, "handover_epoch": 0, "evidence": []any{}, "external_effect": nil,
		}); err != nil {
			return err
		}
		if err := bucket.PutRecord("obligations", []any{requestID, lead}, map[string]any{
			"id": "example-obligation", "request": requestID, "assignee": lead, "requester": lead,
			"state": "open", "delivery": deliveryID, "cancel_requested": false, "reply": nil,
		}); err != nil {
			return err
		}
		return bucket.PutIndex("deadlines", []any{uint64(deadline.UnixMilli()), core.RuleNotBegun, deliveryID}, nil)
	})
	assertAlert := func(phase string) string {
		t.Helper()
		store, err := storage.Open(root, Families(), storage.Options{})
		if err != nil {
			t.Fatal(err)
		}
		defer store.Close()
		alerts, messages := store.Owner("manager"), store.Owner("messaging")
		var alert struct {
			Message *string `json:"message"`
		}
		if err := store.View(func(tx *storage.Tx) error {
			raw, found, err := alerts.In(tx).Get("alerts", []any{core.RuleNotBegun, deliveryID, uint64(1)})
			if err != nil {
				return err
			}
			if !found {
				t.Fatalf("%s: the missed alert row is absent", phase)
			}
			if err := json.Unmarshal(raw, &alert); err != nil {
				return err
			}
			if alert.Message == nil || *alert.Message == "" {
				t.Fatalf("%s: the missed alert has no message after the floor", phase)
			}

			count := 0
			delivered := false
			err = messages.In(tx).Scan("messages", nil, func(_ []any, raw []byte) error {
				count++
				var message struct {
					ID         string   `json:"id"`
					Kind       string   `json:"kind"`
					To         []string `json:"to"`
					Recipients []string `json:"recipients"`
				}
				if err := json.Unmarshal(raw, &message); err != nil {
					return err
				}
				if message.ID == *alert.Message {
					delivered = message.Kind == "alert" && slices.Equal(message.To, []string{lead}) &&
						slices.Equal(message.Recipients, []string{lead})
				}
				return nil
			})
			if err != nil {
				return err
			}
			if count != 2 {
				t.Fatalf("%s: expected one alert message, got %d total messages", phase, count)
			}
			if !delivered {
				t.Fatalf("%s: alert message %q is missing or not addressed to lead session %q", phase, *alert.Message, lead)
			}
			return nil
		}); err != nil {
			t.Fatalf("%s: inspect alert delivery: %v", phase, err)
		}
		return *alert.Message
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	config := Config{Root: root, Clock: fixedClock(restart)}
	if err := Run(ctx, config); err != nil {
		t.Fatalf("first Run: %v", err)
	}
	firstMessage := assertAlert("after first Run")

	if err := Run(ctx, config); err != nil {
		t.Fatalf("second Run: %v", err)
	}
	if secondMessage := assertAlert("after second Run"); secondMessage != firstMessage {
		t.Fatalf("second Run changed the alert message from %q to %q", firstMessage, secondMessage)
	}
}

func writeSettings(t *testing.T, root, content string) {
	t.Helper()
	if err := adminsettings.Replace(root, []byte(content)); err != nil {
		t.Fatal(err)
	}
}

// runRefused runs the controller on root and returns its refusal with the
// service log it wrote, which on this OS is standard error.
func runRefused(t *testing.T, root string) (*contract.Refusal, []map[string]any) {
	t.Helper()
	stopped, cancel := context.WithCancel(context.Background())
	cancel()
	logs, err := os.Create(filepath.Join(t.TempDir(), "service.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer logs.Close()
	stderr := os.Stderr
	os.Stderr = logs
	err = Run(stopped, Config{Root: root})
	os.Stderr = stderr
	var refusal *contract.Refusal
	if err != nil && !errors.As(err, &refusal) {
		t.Fatalf("run failed without a refusal: %v", err)
	}
	raw, readErr := os.ReadFile(logs.Name())
	if readErr != nil {
		t.Fatal(readErr)
	}
	var lines []map[string]any
	for line := range bytes.Lines(raw) {
		checkControllerSchema(t, "local.log-line:1", line)
		var entry map[string]any
		if err := json.Unmarshal(line, &entry); err != nil {
			t.Fatal(err)
		}
		lines = append(lines, entry)
	}
	return refusal, lines
}

// Risk: the controller starts on values the admin did not choose, names only
// the first fault, or refuses where only the service manager can see it
// (FR-003, FR-005). Run refuses before it serves: a store that needs the
// migration first, then a missing file, then an invalid one with every
// failure. Each refusal exits 2 and reaches the service log, which is open
// before the store; the settings refusals carry their exact command.
func TestRunRequiresAValidSettingsFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the service log is a file on Windows")
	}
	root, _ := controllerFixture(t, nil)
	if err := os.Remove(adminsettings.Path(root)); err != nil {
		t.Fatal(err)
	}
	refused := func(code contract.Code, command, logged string) *contract.Refusal {
		t.Helper()
		refusal, lines := runRefused(t, root)
		if refusal == nil || refusal.Code != code || refusal.Command != command || contract.ExitCode(code) != 2 {
			t.Fatalf("run = %+v, want %s with %q", refusal, code, command)
		}
		want := map[string]any{"level": "error", "component": "api", "event": "start", "status": "refused", "code": logged}
		if len(lines) != 1 {
			t.Fatalf("service log = %v, want the one refusal", lines)
		}
		for name, value := range want {
			if lines[0][name] != value {
				t.Errorf("logged %s = %v, want %v", name, lines[0][name], value)
			}
		}
		return refusal
	}

	// The migrate command is named for a format that command accepts, as
	// controller start names it. No command helps a newer store.
	setFormat(t, root, storage.CurrentFormat-1)
	refused(contract.CodeMigrationRequired, "agent-bus controller migrate --root "+root, "migration_required")
	setFormat(t, root, storage.CurrentFormat+1)
	refused(contract.CodeMigrationRequired, "", "migration_required")
	setFormat(t, root, storage.CurrentFormat)

	refusal := refused(contract.CodeAdminSettingsMissing, "agent-bus controller settings init --root "+root, "admin_settings_missing")
	if !reflect.DeepEqual(refusal.Data, map[string]any{"path": platform.ToContractPath(adminsettings.Path(root))}) {
		t.Errorf("missing data = %v", refusal.Data)
	}

	writeSettings(t, root, `{"schema_version":1,"hat":"example","defaults":{"session_lease_seconds":0,"heartbeat_seconds":0},"projects":{},"program_floors":{}}`)
	refusal = refused(contract.CodeAdminSettingsInvalid, "agent-bus controller settings check --root "+root, "admin_settings_invalid")
	data, _ := refusal.Data.(map[string]any)
	failures, _ := data["failures"].([]adminsettings.Failure)
	if len(failures) != 2 || failures[0].Pointer != "/defaults/session_lease_seconds" || failures[1].Reason != adminsettings.ReasonOutOfBounds {
		t.Errorf("failures = %+v, want both out-of-bounds members", failures)
	}

	writeSettings(t, root, `{"schema_version":1,"hat":"example","defaults":{"session_lease_seconds":45},"projects":{},"program_floors":{}}`)
	refusal, lines := runRefused(t, root)
	if refusal != nil || len(lines) != 2 || lines[0]["event"] != "start" || lines[0]["status"] != nil || lines[1]["event"] != "shutdown" {
		t.Fatalf("run on a valid file: %v, log %v", refusal, lines)
	}
}

// Risk: a store file that was cut short kills the controller inside the
// engine, so the service restarts it without end and the admin is told
// nothing (agent-bus#322). Run refuses it as a corrupt store, leaves the file
// alone and points at the restore command's help: the snapshot to restore is
// the admin's choice.
func TestRunRefusesAStoreCutShort(t *testing.T) {
	root, _ := controllerFixture(t, nil)
	path := filepath.Join(root, "store.db")
	// Past the two metadata pages, where the engine itself does not refuse.
	size := int64(3 * os.Getpagesize())
	if err := os.Truncate(path, size); err != nil {
		t.Fatal(err)
	}
	stopped, cancel := context.WithCancel(context.Background())
	cancel()
	var refusal *contract.Refusal
	if err := Run(stopped, Config{Root: root}); !errors.As(err, &refusal) || refusal.Code != contract.CodeRecordCorrupt ||
		refusal.Command != "agent-bus controller restore --help" || !reflect.DeepEqual(refusal.Data, map[string]any{"role": "store"}) {
		t.Fatalf("run on a cut store = %v (%+v), want record_corrupt for the store with the restore help", err, refusal)
	}
	if info, err := os.Stat(path); err != nil || info.Size() != size {
		t.Errorf("the cut store is now %d bytes: %v", info.Size(), err)
	}
}

// Risk: a long root puts a member the run's response schema does not have
// into its migration refusal. The long command is left out whole.
func TestRunLeavesOutAMigrateCommandItCannotCarry(t *testing.T) {
	long := filepath.Join("/srv", strings.Repeat("a", 300))
	var refusal *contract.Refusal
	if !errors.As(formatRefused(storage.CurrentFormat-1, long), &refusal) || refusal.Command != "" ||
		!reflect.DeepEqual(refusal.Data, map[string]any{"from_version": storage.CurrentFormat - 1}) {
		t.Fatalf("run over an old store at a long root = %+v", refusal)
	}
}

func setFormat(t *testing.T, root string, format int) {
	t.Helper()
	store, err := stoppedstore.Open(root, stoppedstore.ReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	rows, err := store.Scan("storage", "meta")
	if err != nil || len(rows) != 1 {
		t.Fatalf("metadata rows = %d, %v", len(rows), err)
	}
	var meta map[string]any
	if err := json.Unmarshal(rows[0].Raw, &meta); err != nil {
		t.Fatal(err)
	}
	meta["format_version"] = format
	raw, _ := json.Marshal(meta)
	if err := errors.Join(store.Put("storage", "meta", rows[0].Key, raw), store.Close()); err != nil {
		t.Fatal(err)
	}
}

// Risk: the loaded value stops at Run and a reader keeps another source. The
// value wire receives is the one governance serves to every reader.
func TestWireServesTheLoadedSettings(t *testing.T) {
	root, _ := controllerFixture(t, nil)
	writeSettings(t, root, `{"schema_version":1,"hat":"example","defaults":{"handover_lease_seconds":45},"projects":{},"program_floors":{}}`)
	settings, err := adminsettings.Require(root, "example", root)
	if err != nil {
		t.Fatal(err)
	}
	store := storagetest.TempStore(t, Families(), nil)
	app := wire(store, store.Owner("membership"), platform.SystemClock{}, testOrigin, "example", nil, root, Config{settings: settings})
	if err := store.View(func(tx *storage.Tx) error {
		expiry, _, err := app.Governance.Expiry(tx, "example-project")
		if expiry.HandoverLeaseSeconds != 45 || expiry.SessionLeaseSeconds != 90 {
			t.Errorf("served handover %d and lease %d, want the file's 45 and the built-in 90", expiry.HandoverLeaseSeconds, expiry.SessionLeaseSeconds)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

// Risk: a restart applies an admin edit to deadlines already stored, misses a
// reader, or stales an acknowledgement (FR-009, FR-011, C-003). The export
// states other values than the file throughout, so a reader that kept the
// export as its source fails here. After the restart a join presented before
// the edit keeps its stored presentation and deadline, a new join and the
// minted lease use the new values, and the digest presented before the edit
// still mints.
func TestRestartAppliesSettingsToNewDeadlinesOnly(t *testing.T) {
	root := t.TempDir()
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: testOrigin}, Families(), nil)
	attachMust(t, err)
	t.Cleanup(func() { _ = store.Close() })
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	edit := func(joinIntent, lease, heartbeat, limit int) *adminsettings.Settings {
		return settingsWith(t, func(file *adminsettings.File) {
			file.Defaults["join_intent_seconds"], file.Defaults["heartbeat_seconds"] = joinIntent, heartbeat
			file.Projects[wiringProject].Timers["session_lease_seconds"] = lease
			file.Projects[wiringProject].RoleLimits["worker"] = limit
		})
	}
	f := newWiringFixtureWithConfig(t, store, Config{Root: root, Clock: fixedClock(now), settings: edit(70, 80, 7, 3)})
	after := func(seconds int) string { return contract.FormatTime(now.Add(time.Duration(seconds) * time.Second)) }
	type joinView struct {
		Intent core.IntentView
		Policy struct {
			Policy struct {
				Role   core.RoleEntry
				Expiry map[string]int
			}
		}
	}
	join := func(bearer string) joinView {
		t.Helper()
		var joined joinView
		f.ok(f.post("session/join", wiringBase, bearer, map[string]any{"conversation_ref": bearer, "project": wiringProject,
			"role": "worker", "workspace_ref": "example-workspace", "bearer_sha256": wiringHash(bearer)}), 200, &joined)
		return joined
	}
	mint := func(intent core.IntentView, bearer string) core.SessionView {
		t.Helper()
		var minted struct{ Session core.SessionView }
		f.ok(f.post("governance/acknowledge", wiringBase, "mint-"+bearer, map[string]any{"intent": intent.ID, "digest": f.digest}), 200, &minted)
		return minted.Session
	}
	presented := func(lease, heartbeat, joinIntent int) map[string]int {
		return map[string]int{"session_lease_seconds": lease, "heartbeat_seconds": heartbeat, "join_intent_seconds": joinIntent,
			"retirement_seconds": 120, "observation_interval_seconds": 10, "handover_lease_seconds": 30, "launch_join_seconds": 30, "stall_not_begun_seconds": 20}
	}
	check := func(phase string, got joinView, limit int, timers map[string]int, deadline string) {
		t.Helper()
		if role := got.Policy.Policy.Role; role.Limit != limit || role.Capacity != 2 {
			t.Errorf("%s: presented limit %d and capacity %d, want %d and 2", phase, role.Limit, role.Capacity, limit)
		}
		if !maps.Equal(got.Policy.Policy.Expiry, timers) {
			t.Errorf("%s: presented timers %v, want %v", phase, got.Policy.Policy.Expiry, timers)
		}
		if got.Intent.Deadline != deadline {
			t.Errorf("%s: join deadline %s, want %s", phase, got.Intent.Deadline, deadline)
		}
	}
	const first, second = "example-before-edit", "example-after-edit"
	pending := join(first)
	check("before the edit", pending, 3, presented(80, 7, 70), after(70))

	// The admin edits the file; only a restart applies it.
	attachMust(t, store.Close())
	store, err = storage.Open(root, Families(), storage.Options{})
	attachMust(t, err)
	t.Cleanup(func() { _ = store.Close() })
	f.store = store
	f.h = (Config{Clock: fixedClock(now)}).newHandler(store, testOrigin,
		wire(store, store.Owner("membership"), fixedClock(now), testOrigin, "example", nil, root, Config{settings: edit(200, 300, 9, 2)}))

	check("a join presented before the edit", join(first), 3, presented(80, 7, 70), after(70))
	check("a join after the edit", join(second), 2, presented(300, 9, 200), after(200))
	if session := mint(pending.Intent, first); session.LeaseDeadline != after(300) {
		t.Errorf("minted lease deadline %s, want the new lease %s", session.LeaseDeadline, after(300))
	}
}

// Risk (NFR-005, D109): a restart shortens or extends an away hold, dates the
// catch-up transitions from the restart, floors an away row, or applies a
// transition twice. Downtime here crosses the hold's end and the retirement of
// one away session, and the lease of one stored-live session.
func TestStartupAppliesAwayHoldAndRetirementBeforeTheFloor(t *testing.T) {
	f := newWakeSelfFixture(t)
	lapse := f.deadline()
	f.clock.at = f.clock.at.Add(30 * time.Second)
	const liveBearer = "example-live-at-restart"
	live := f.mint(f.join(liveBearer, "example-wake-self-workspace"), liveBearer)
	if err := f.h.app.Sweeper.Sweep(lapse); err != nil {
		t.Fatal(err)
	}
	assertNoticeEpisodeSessionState(f.wiringFixture, f.session, "away")
	held := lapse.Add(membership.AwayHold)
	retired := contract.FormatTime(held.Add(120 * time.Second)) // the fixture's retirement window
	f.clock.at = held.Add(time.Hour)
	for range 2 { // a second restart replays nothing
		if err := f.h.app.start(f.store, f.clock); err != nil {
			t.Fatal(err)
		}
		if err := f.store.View(func(tx *storage.Tx) error {
			away, _, err := f.h.app.Membership.Session(tx, f.session)
			if err != nil {
				return err
			}
			if away.State != "retired" || away.RetireDeadline == nil || *away.RetireDeadline != retired ||
				away.Retirement == nil || *away.Retirement != (core.SessionRetirement{Cause: "rule", At: retired}) {
				t.Fatalf("away session after restart = %+v, retirement %+v; want rule retirement at %s", away, away.Retirement, retired)
			}
			floored, _, err := f.h.app.Membership.Session(tx, live)
			if err == nil && (floored.State != "idle" || floored.LeaseDeadline != contract.FormatTime(f.clock.at.Add(90*time.Second))) {
				t.Fatalf("stored-live session after restart = %+v; want the restart floor", floored)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
	}
	var record struct{ Revision uint64 }
	if err := json.Unmarshal(f.record(), &record); err != nil || record.Revision != 4 {
		t.Fatalf("away session revision = %d (%v), want 4: one write per transition", record.Revision, err)
	}
}
