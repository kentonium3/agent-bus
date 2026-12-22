package fixture

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

const MaxHTTPBody = 16 << 20

func RequestBody(step *model.HTTPStep) ([]byte, error) {
	if step.PadToBytes != nil {
		value, err := match.Decode(step.Body)
		object, ok := value.(map[string]any)
		if err != nil || !ok || step.BodyText != nil {
			return nil, errors.New("body padding requires a JSON object")
		}
		object["padding"] = ""
		raw, err := json.Marshal(object)
		if err != nil || *step.PadToBytes < len(raw) {
			return nil, errors.New("body padding target is too small")
		}
		if *step.PadToBytes > MaxHTTPBody {
			return nil, errors.New("body padding target exceeds the runner limit")
		}
		object["padding"] = strings.Repeat("x", *step.PadToBytes-len(raw))
		return json.Marshal(object)
	}
	if step.BodyText != nil {
		return []byte(*step.BodyText), nil
	}
	return step.Body, nil
}

func SendHTTP(ctx context.Context, client *http.Client, origin string, step *model.HTTPStep, query string, omitContentType bool, lookup func(string) (any, error), plant string) (match.HTTPResponse, error) {
	var result match.HTTPResponse
	if !strings.HasPrefix(step.Path, "/") {
		return result, errors.New("invalid HTTP path")
	}
	body, err := RequestBody(step)
	if err != nil {
		return result, err
	}
	req, err := http.NewRequestWithContext(ctx, step.Method, origin+step.Path, bytes.NewReader(body))
	if err != nil {
		return result, errors.New("invalid HTTP request")
	}
	req.URL.RawQuery = query
	for name, value := range step.Headers {
		req.Header.Set(name, value)
	}
	if step.Method == http.MethodPost {
		if omitContentType {
			req.Header.Del("Content-Type")
		} else {
			req.Header.Set("Content-Type", "application/json")
		}
	}
	if step.IdempotencyKey != nil {
		req.Header.Set("Idempotency-Key", *step.IdempotencyKey)
	} else {
		req.Header.Del("Idempotency-Key")
	}
	if len(step.Auth) != 0 && string(step.Auth) != "null" {
		var auth struct{ Bearer, Literal *string }
		if json.Unmarshal(step.Auth, &auth) != nil || (auth.Bearer == nil) == (auth.Literal == nil) {
			return result, errors.New("invalid HTTP authorization")
		}
		if auth.Bearer != nil {
			value, err := lookup(*auth.Bearer)
			if err != nil {
				return result, errors.New("/http/auth/bearer: undefined variable")
			}
			bearer, ok := value.(string)
			if !ok {
				return result, errors.New("bearer variable is not text")
			}
			req.Header.Set("Authorization", "Bearer "+bearer)
		} else {
			req.Header.Set("Authorization", "Bearer "+*auth.Literal)
		}
	}
	start := time.Now()
	resp, err := client.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return result, errors.New("HTTP timeout")
		}
		return result, errors.New("HTTP request failed")
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(io.MultiReader(strings.NewReader(plant), resp.Body), MaxHTTPBody+1))
	if err != nil {
		return result, errors.New("cannot read HTTP response")
	}
	if len(data) > MaxHTTPBody {
		return result, errors.New("HTTP response exceeds size limit")
	}
	return match.HTTPResponse{Status: resp.StatusCode, Header: resp.Header, Body: data, Elapsed: time.Since(start)}, nil
}

// SendBearer sends the literal-bearer request used to provision test suites.
func SendBearer(ctx context.Context, client *http.Client, origin, method, path, key, bearer string, body []byte, plant string) (match.HTTPResponse, error) {
	auth, _ := json.Marshal(struct{ Literal string }{bearer})
	step := model.HTTPStep{Method: method, Path: "/v1/" + path, Auth: auth, Body: body,
		Headers: map[string]string{"Content-Type": "application/json"}}
	if key != "" {
		step.IdempotencyKey = &key
	}
	return SendHTTP(ctx, client, origin, &step, "", false, nil, plant)
}

// WaitReady polls the authenticated client transport for a successful readiness envelope.
func WaitReady(ctx context.Context, client *http.Client, origin string, exited <-chan struct{}) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	return waitReady(ctx, exited, func() <-chan time.Time { return ticker.C }, func() (bool, error) {
		resp, err := SendHTTP(ctx, client, origin, &model.HTTPStep{Method: http.MethodGet, Path: "/v1/health/ready"}, "", false, nil, "")
		if err == nil && resp.Status == http.StatusOK {
			var envelope struct{ Code string }
			return json.Unmarshal(resp.Body, &envelope) == nil && envelope.Code == "ok", nil
		}
		return false, nil
	})
}

// ErrExitedBeforeReady lets callers report the server's exit result.
var ErrExitedBeforeReady = errors.New("server exited before readiness")

// WaitTCPReady retries the supplied TCP dial until it connects, the server
// exits, or the caller's deadline expires. A successful dial reports its close error.
func WaitTCPReady(ctx context.Context, dial func() (net.Conn, error), exited <-chan struct{}) error {
	return waitReady(ctx, exited, func() <-chan time.Time { return time.After(10 * time.Millisecond) }, func() (bool, error) {
		conn, err := dial()
		if err != nil {
			return false, nil
		}
		return true, conn.Close()
	})
}

func waitReady(ctx context.Context, exited <-chan struct{}, retry func() <-chan time.Time, probe func() (bool, error)) error {
	for {
		if ready, err := probe(); ready {
			return err
		}
		select {
		case <-ctx.Done():
			return errors.New("server readiness timeout")
		case <-exited:
			return ErrExitedBeforeReady
		case <-retry():
		}
	}
}

// FreeAddr reserves a loopback address until the caller releases its listener.
func FreeAddr(host string) (addr string, release func() error, err error) {
	listener, err := net.Listen("tcp", net.JoinHostPort(host, "0"))
	if err != nil {
		return "", nil, err
	}
	return listener.Addr().String(), listener.Close, nil
}

func TrustRootPath(root string) string { return filepath.Join(root, "trust-root.crt") }

func ReadTrustRoot(root string) ([]byte, error) { return os.ReadFile(TrustRootPath(root)) }

func ReadOperatorBearer(root string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, "operator.bearer"))
	return strings.TrimSpace(string(data)), err
}

func InstallOperator(local *cli.Local, origin, hat, machine, trustPath, program, bearer string, trust []byte) error {
	if err := local.WriteConfig(cli.Config{SchemaVersion: 1, Origin: origin, Hat: hat, Machine: machine,
		TrustRootFile: trustPath, ProviderProgram: program, ResponseTimeoutSeconds: 5}, trust); err != nil {
		return err
	}
	_, err := local.InstallOperator(cli.ProvisioningTuple{Origin: origin, Hat: hat, TrustRootSHA256: fmt.Sprintf("%x", sha256.Sum256(trust))}, bearer)
	return err
}

func HostedClient(trust []byte) (*http.Client, error) {
	transport, err := HostedTransport(trust)
	if err != nil {
		return nil, err
	}
	return &http.Client{Transport: transport, Timeout: 5 * time.Second}, nil
}

// HostedTransport pins the fixture trust root and allows a caller-specific dialer.
func HostedTransport(trust []byte) (*http.Transport, error) {
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(trust) {
		return nil, errors.New("invalid fixture trust root")
	}
	return &http.Transport{TLSClientConfig: &tls.Config{RootCAs: pool, MinVersion: tls.VersionTLS12}}, nil
}

type HostedSeat struct {
	Project, Seat, Role, Machine, Driver, Workspace, Instructions string
	LaunchJoinSeconds                                             int
	RetirementSeconds                                             int
}

// ApplyTimers writes the seat's two timer overrides into the settings file of
// root, which configure has created. Timers are admin settings, so the export
// Provision publishes cannot state them. A seat without overrides leaves the
// file as it is. The controller reads the file at its next start.
func (s HostedSeat) ApplyTimers(root string) error {
	if s.LaunchJoinSeconds == 0 && s.RetirementSeconds == 0 {
		return nil
	}
	path := filepath.Join(root, "admin-settings.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var file map[string]any
	if err := json.Unmarshal(raw, &file); err != nil {
		return err
	}
	defaults, ok := file["defaults"].(map[string]any)
	if !ok {
		return errors.New("fixture settings file has no defaults")
	}
	if s.LaunchJoinSeconds != 0 {
		defaults["launch_join_seconds"] = s.LaunchJoinSeconds
	}
	if s.RetirementSeconds != 0 {
		defaults["retirement_seconds"] = s.RetirementSeconds
	}
	if raw, err = json.MarshalIndent(file, "", "  "); err != nil {
		return err
	}
	return os.WriteFile(path, append(raw, '\n'), 0o600)
}

// ExportRole is a role as a version 3 governance export states it.
type ExportRole struct {
	Role          string   `json:"role"`
	NeedsApproval bool     `json:"needs_approval"`
	Instructions  string   `json:"instructions"`
	Grants        []string `json:"grants"`
}

func (s HostedSeat) Provision(post func(path, key string, body map[string]any) []byte) error {
	post("project/configure", "project", map[string]any{"action": "create", "project": s.Project})
	export := map[string]any{
		"schema_version": 3, "source": map[string]string{"name": "spec-kitty", "revision": "1"}, "project": s.Project,
		"roles": []ExportRole{{Role: s.Role, Instructions: s.Instructions, Grants: []string{"send"}}},
	}
	var plan struct {
		Data struct {
			ProjectDigest string `json:"project_digest"`
		}
	}
	if err := json.Unmarshal(post("governance/plan", "", map[string]any{"export": export}), &plan); err != nil {
		return errors.New("cannot decode fixture governance plan")
	}
	post("governance/publish", "policy", map[string]any{"export": export, "approved_digest": plan.Data.ProjectDigest, "expected_revision": 0})
	post("seat/configure", "seat", map[string]any{"seat": s.Seat, "project": s.Project, "role": s.Role, "machine": s.Machine,
		"backend": "hosted", "provider": s.Driver, "workspace": s.Workspace})
	return nil
}
