package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/install"
)

func hostedControllerConfig(root string, check install.HostedTargetCheck) api.Config {
	return withHosted(api.Config{Root: root}, check)
}

func TestHostedSwitchFenceVector(t *testing.T) {
	t.Run("hc-switch-refused", func(t *testing.T) {
		root := os.Getenv("AGENT_BUS_4C_FENCE_ROOT")
		if root == "" {
			t.Skip("managed hosted switch vector supplies its provisioned suite")
		}
		endpoint, err := os.ReadFile(filepath.Join(root, "endpoint.json"))
		hostedVectorOK(t, err)
		var ep contract.EndpointFile
		hostedVectorOK(t, json.Unmarshal(endpoint, &ep))
		bearer, err := os.ReadFile(filepath.Join(root, "operator.bearer"))
		hostedVectorOK(t, err)
		trust, err := os.ReadFile(filepath.Join(root, "trust-root.crt"))
		hostedVectorOK(t, err)
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(trust) {
			t.Fatal("fixture controller trust root did not parse")
		}
		dialer := &net.Dialer{Timeout: time.Second}
		transport := &http.Transport{
			TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12},
			DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
				return dialer.DialContext(ctx, network, ep.Listen)
			},
		}
		t.Cleanup(transport.CloseIdleConnections)
		client := &http.Client{Transport: transport, Timeout: 10 * time.Second}

		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
		pauseCheck := func() (install.HostedTargetCheck, <-chan struct{}, context.CancelFunc) {
			paused, release := context.WithCancel(ctx)
			entered := make(chan struct{})
			var first atomic.Bool
			return func(root, program, home string) error {
				if first.CompareAndSwap(false, true) {
					close(entered)
					<-paused.Done()
				}
				return install.CheckHostedTarget(root, program, home)
			}, entered, release
		}
		admissionCheck, admissionEntered, releaseAdmission := pauseCheck()
		defer releaseAdmission()
		serverDone := make(chan struct{})
		var serverErr error
		go func() {
			defer close(serverDone)
			serverErr = api.Run(ctx, hostedControllerConfig(root, admissionCheck))
		}()
		t.Cleanup(func() {
			cancel()
			<-serverDone
			hostedVectorOK(t, serverErr)
		})
		for {
			conn, err := dialer.DialContext(ctx, "tcp", ep.Listen)
			if err == nil {
				hostedVectorOK(t, conn.Close())
				break
			}
			select {
			case <-serverDone:
				t.Fatalf("controller exited before readiness: %v", serverErr)
			case <-ctx.Done():
				t.Fatal("controller did not become ready")
			case <-time.After(10 * time.Millisecond):
			}
		}

		type reply struct {
			status int
			body   []byte
			err    error
		}
		const seat = "example-hosted-claude"
		start := func(key string) reply {
			body := `{"schema_version":1,"seat":"` + seat + `","mode":"new","launch_proof_sha256":"` + strings.Repeat("0", 64) + `"}`
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, ep.Origin+"/v1/seat/start", strings.NewReader(body))
			if err != nil {
				return reply{err: err}
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(string(bearer)))
			req.Header.Set("Idempotency-Key", key)
			resp, err := client.Do(req)
			if err != nil {
				return reply{err: err}
			}
			defer resp.Body.Close()
			raw, err := io.ReadAll(resp.Body)
			return reply{status: resp.StatusCode, body: raw, err: err}
		}
		configure := func(entry entryPoint, setting string) reply {
			var out bytes.Buffer
			exit := entry([]string{"controller", "configure", "--root", root, "--hosted-backend", setting, "--json"}, nil, &out, io.Discard)
			return reply{status: exit, body: out.Bytes()}
		}
		assertReply := func(t *testing.T, got reply, status int, want []byte) {
			t.Helper()
			hostedVectorOK(t, got.err)
			if got.status != status || !bytes.Equal(bytes.TrimSpace(got.body), want) {
				var envelope struct{ Code contract.Code }
				_ = json.Unmarshal(got.body, &envelope)
				t.Fatalf("unexpected reply status/exit %d (want %d) and code %q", got.status, status, envelope.Code)
			}
		}
		configured := func(code contract.Code, setting string) []byte {
			return contract.Envelope("controller.configure", contract.Result{Code: code, Data: map[string]any{
				"hosted_backend": map[string]string{"setting": setting, "source": "feature_record", "health": "ok"},
			}})
		}
		busy := contract.Refuse(contract.CodeBusy)
		busy.RetryAfter = 1
		closed := contract.Refuse(contract.CodeCouldNotCheck).WithData(map[string]string{"seat": seat}).
			WithCommand("agent-bus controller status --root ROOT")

		if !t.Run("switch-holds-fence", func(t *testing.T) {
			check, entered, release := pauseCheck()
			defer release()
			done := make(chan reply, 1)
			go func() { done <- configure(controllerDispatch(check), "on") }()
			select {
			case <-entered:
			case got := <-done:
				t.Fatalf("configure returned before its target check (exit %d)", got.status)
			case <-ctx.Done():
				t.Fatal("configure did not reach its target check")
			}
			assertReply(t, start("example-key-4c-0018"), http.StatusConflict, contract.RefusalEnvelope("seat.start", busy))
			release()
			select {
			case got := <-done:
				assertReply(t, got, 0, configured(contract.CodeUnchanged, "on"))
			case <-ctx.Done():
				t.Fatal("configure did not finish after its target check was released")
			}
		}) {
			return
		}
		t.Run("admission-holds-fence", func(t *testing.T) {
			done := make(chan reply, 1)
			go func() { done <- start("example-key-4c-0017") }()
			select {
			case <-admissionEntered:
			case got := <-done:
				t.Fatalf("authenticated start returned before its target check (status %d)", got.status)
			case <-ctx.Done():
				t.Fatal("authenticated start did not reach its target check")
			}
			assertReply(t, configure(commandMain, "off"), 2, contract.RefusalEnvelope("controller.configure", busy))
			// Another authenticated start can share the fence while the first is paused.
			assertReply(t, start("example-key-4c-shared-admission"), http.StatusServiceUnavailable, contract.RefusalEnvelope("seat.start", closed))
			releaseAdmission()
			select {
			case got := <-done:
				assertReply(t, got, http.StatusServiceUnavailable, contract.RefusalEnvelope("seat.start", closed))
			case <-ctx.Done():
				t.Fatal("start did not finish after its target check was released")
			}
			assertReply(t, configure(commandMain, "off"), 0, configured(contract.CodeOK, "off"))
		})
	})
}

func TestHostedOwnershipVector(t *testing.T) {
	t.Run("hc-switch-unsafe", func(t *testing.T) {
		program, home := os.Getenv("AGENT_BUS_4C_PROGRAM"), os.Getenv("AGENT_BUS_4C_HOME")
		suiteUID, launchUID := os.Getenv("AGENT_BUS_4C_SUITE_UID"), os.Getenv("AGENT_BUS_4C_LAUNCH_UID")
		if program == "" && home == "" && suiteUID == "" && launchUID == "" {
			t.Skip("managed ownership vector supplies its isolated fixture")
		}
		if program == "" || home == "" || suiteUID != strconv.Itoa(os.Geteuid()) || launchUID != strconv.Itoa(os.Geteuid()+1) {
			t.Fatal("managed ownership fixture lacks distinct suite and launch UIDs")
		}
		invocations := filepath.Join(filepath.Dir(program), "invocations")
		before, err := os.ReadFile(invocations)
		hostedVectorOK(t, err)
		physical, err := filepath.EvalSymlinks(t.TempDir())
		hostedVectorOK(t, err)
		root := filepath.Join(physical, "suite")
		t.Setenv("XDG_CONFIG_HOME", physical)
		t.Setenv("XDG_STATE_HOME", physical)

		// Model the selected effective launch UID without running an account
		// switch. The suite files keep the process's real effective UID. Change
		// only the observed owner of the same executable for the refusal cases.
		var wrongOwner atomic.Bool
		access := install.HostedTargetAccess{
			LaunchUID: func(string) string { return launchUID },
			PathOwner: func(path string, _ os.FileInfo) string {
				if path == program && wrongOwner.Load() {
					return suiteUID
				}
				return launchUID
			},
		}
		entry := controllerDispatch(access.Check)
		var bearer string
		run := func(t *testing.T, want contract.Code, role string, args ...string) {
			t.Helper()
			var out, stderr bytes.Buffer
			argv := append(args, "--root", root, "--json")
			if exit := entry(argv, nil, &out, &stderr); exit != contract.ExitCode(want) {
				t.Fatalf("CLI exited %d for %s, want %d", exit, args[0], contract.ExitCode(want))
			}
			got := out.Bytes()
			checkHostedVectorReply(t, got, want, role)
			for _, path := range []string{program, home} {
				if bytes.Contains(got, []byte(path)) || bytes.Contains(stderr.Bytes(), []byte(path)) {
					t.Fatal("hosted reply disclosed a private target path")
				}
			}
			if bearer != "" && (bytes.Contains(got, []byte(bearer)) || bytes.Contains(stderr.Bytes(), []byte(bearer))) {
				t.Fatal("hosted reply disclosed a credential")
			}
		}
		listener, err := net.Listen("tcp", "127.0.0.1:0")
		hostedVectorOK(t, err)
		listen := listener.Addr().String()
		hostedVectorOK(t, listener.Close())
		origin := "https://" + listen
		run(t, contract.CodeOK, "", "controller", "configure", "--hat", "example", "--origin", origin, "--listen", listen)
		trustPath := filepath.Join(root, "trust-root.crt")
		trust, err := os.ReadFile(trustPath)
		hostedVectorOK(t, err)
		rawBearer, err := os.ReadFile(filepath.Join(root, "operator.bearer"))
		hostedVectorOK(t, err)
		bearer = strings.TrimSpace(string(rawBearer))
		local, err := cli.DefaultLocal()
		hostedVectorOK(t, err)
		hostedVectorOK(t, local.WriteConfig(cli.Config{SchemaVersion: 1, Origin: origin, Hat: "example", Machine: "example-machine",
			TrustRootFile: trustPath, ProviderProgram: "claude", ResponseTimeoutSeconds: 5}, trust))
		_, err = local.InstallOperator(cli.ProvisioningTuple{Origin: origin, Hat: "example", TrustRootSHA256: fmt.Sprintf("%x", sha256.Sum256(trust))}, bearer)
		hostedVectorOK(t, err)

		ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
		stopped := make(chan error, 1)
		go func() { stopped <- api.Run(ctx, hostedControllerConfig(root, access.Check)) }()
		waited := false
		t.Cleanup(func() {
			cancel()
			if !waited {
				hostedVectorOK(t, <-stopped)
			}
		})
		for {
			conn, err := net.DialTimeout("tcp", listen, 100*time.Millisecond)
			if err == nil {
				hostedVectorOK(t, conn.Close())
				break
			}
			select {
			case err := <-stopped:
				waited = true
				t.Fatalf("controller exited before readiness: %v", err)
			case <-ctx.Done():
				t.Fatal("controller did not become ready")
			case <-time.After(10 * time.Millisecond):
			}
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(trust) {
			t.Fatal("fixture controller trust root did not parse")
		}
		transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}
		t.Cleanup(transport.CloseIdleConnections)
		client := &http.Client{Transport: transport, Timeout: 5 * time.Second}
		post := func(t *testing.T, path, key string, body map[string]any, want contract.Code, role string) []byte {
			t.Helper()
			body["schema_version"] = 1
			raw, err := json.Marshal(body)
			hostedVectorOK(t, err)
			req, err := http.NewRequestWithContext(ctx, http.MethodPost, origin+"/v1/"+path, bytes.NewReader(raw))
			hostedVectorOK(t, err)
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+bearer)
			if key != "" {
				req.Header.Set("Idempotency-Key", "example-hosted-owner-"+key)
			}
			resp, err := client.Do(req)
			hostedVectorOK(t, err)
			defer resp.Body.Close()
			got, err := io.ReadAll(resp.Body)
			hostedVectorOK(t, err)
			if resp.StatusCode != contract.HTTPStatus(want, 200) {
				t.Fatalf("%s HTTP status %d, want %d", path, resp.StatusCode, contract.HTTPStatus(want, 200))
			}
			checkHostedVectorReply(t, got, want, role)
			if bytes.Contains(got, []byte(program)) || bytes.Contains(got, []byte(home)) || bytes.Contains(got, []byte(bearer)) {
				t.Fatal("HTTP reply disclosed a path or credential")
			}
			return got
		}
		const project, seat = "example-project", "example-seat"
		post(t, "project/configure", "project", map[string]any{"action": "create", "project": project}, contract.CodeOK, "")
		export := map[string]any{
			"schema_version": 1, "source": map[string]string{"name": "spec-kitty", "revision": "1"}, "project": project,
			"roles": []core.RoleEntry{{Role: "worker", Limit: 4, Capacity: 2, Instructions: "Work on the fixture.", Grants: []string{"send"}}},
			"expiry": core.Expiry{SessionLeaseSeconds: 60, HeartbeatSeconds: 10, RetirementSeconds: 120,
				ObservationIntervalSeconds: 10, HandoverLeaseSeconds: 30, JoinIntentSeconds: 60, LaunchJoinSeconds: 30, StallNotBegunSeconds: 20},
		}
		var plan struct {
			Data struct {
				ProjectDigest string `json:"project_digest"`
			}
		}
		hostedVectorOK(t, json.Unmarshal(post(t, "governance/plan", "", map[string]any{"export": export}, contract.CodeOK, ""), &plan))
		post(t, "governance/publish", "policy", map[string]any{"export": export, "approved_digest": plan.Data.ProjectDigest,
			"expected_revision": 0}, contract.CodeOK, "")
		post(t, "seat/configure", "seat", map[string]any{"seat": seat, "project": project, "role": "worker", "machine": "example-machine",
			"backend": "hosted", "provider": "claude_code", "workspace": physical}, contract.CodeOK, "")

		configure := []string{"controller", "configure", "--hosted-backend", "on", "--hosted-program", program, "--hosted-home", home}
		start := []string{"start", "--seat", seat, "--new"}
		rawStart := func(t *testing.T, key string, want contract.Code, role string) {
			post(t, "seat/start", key, map[string]any{"seat": seat, "mode": "new",
				"launch_proof_sha256": fmt.Sprintf("%x", sha256.Sum256(nil))}, want, role)
		}
		assertUnused := func(t *testing.T) {
			t.Helper()
			after, err := os.ReadFile(invocations)
			if err != nil || !bytes.Equal(after, before) {
				t.Fatal("hosted target was invoked")
			}
		}
		t.Run("safe-control", func(t *testing.T) {
			run(t, contract.CodeOK, "", configure...)
			run(t, contract.CodeCouldNotCheck, "", start...)
			rawStart(t, "safe", contract.CodeCouldNotCheck, "")
			assertUnused(t)
		})
		wrongOwner.Store(true)
		t.Run("configure", func(t *testing.T) {
			run(t, contract.CodeUnsafeLocation, "config", configure...)
			assertUnused(t)
		})
		t.Run("cli-start", func(t *testing.T) {
			run(t, contract.CodeUnsafeLocation, "launch_account", start...)
			assertUnused(t)
		})
		t.Run("raw-http", func(t *testing.T) {
			rawStart(t, "unsafe", contract.CodeUnsafeLocation, "launch_account")
			assertUnused(t)
		})
	})
}

func checkHostedVectorReply(t *testing.T, body []byte, want contract.Code, role string) {
	t.Helper()
	var got struct {
		Code contract.Code
		Data json.RawMessage
	}
	if json.Unmarshal(body, &got) != nil || got.Code != want {
		t.Fatalf("hosted ownership response code %s, want %s", got.Code, want)
	}
	if role != "" {
		var data map[string]string
		if json.Unmarshal(got.Data, &data) != nil || !reflect.DeepEqual(data, map[string]string{"role": role}) {
			t.Fatal("unsafe ownership response did not contain the exact symbolic role")
		}
	}
}

func hostedVectorOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
