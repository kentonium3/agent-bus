package cli

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/certs"
)

func listenLoopback(t *testing.T) net.Listener {
	t.Helper()
	// Bind explicitly to loopback and report restricted sandbox sockets.
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.EACCES) {
		t.Skipf("loopback unavailable: %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
	return listener
}

func TestControllerResultShapes(t *testing.T) {
	for _, tc := range []struct {
		name, member string
		parent       string
	}{
		{"snapshot", "sha256", "manifest"},
		{"status", "components", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			op := "controller." + tc.name
			raw, err := os.ReadFile("../../docs/design/slice-5-contracts/vectors/" + tc.name + ".json")
			if err != nil {
				t.Fatal(err)
			}
			var suite struct {
				Vectors []struct {
					Steps []struct {
						Expect struct {
							Schema string
							Body   json.RawMessage
						}
					}
				}
			}
			if err := json.Unmarshal(raw, &suite); err != nil {
				t.Fatal(err)
			}
			var body json.RawMessage
			for _, step := range suite.Vectors[0].Steps {
				if step.Expect.Schema == "urn:agent-bus:contract:op."+op+".response:1" {
					body = step.Expect.Body
					break
				}
			}
			cmd, _ := commandFor(op)
			if _, err := acceptReply(cmd, transportReply{status: 200, body: body}); err != nil {
				t.Fatalf("vector reply was rejected: %v", err)
			}
			var envelope map[string]any
			if err := json.Unmarshal(body, &envelope); err != nil {
				t.Fatal(err)
			}
			data := envelope["data"].(map[string]any)
			data["future_member"] = true
			if _, err := acceptReply(cmd, transportReply{status: 200, body: jsonValue(envelope)}); err != nil {
				t.Fatalf("extra data member was rejected: %v", err)
			}
			if tc.parent != "" {
				data = data[tc.parent].(map[string]any)
			}
			delete(data, tc.member)
			_, err = acceptReply(cmd, transportReply{status: 200, body: jsonValue(envelope)})
			if refusal, ok := errors.AsType[*contract.Refusal](err); !ok || refusal.Code != contract.CodeResponseInvalid {
				t.Fatalf("missing %s returned %v", tc.member, err)
			}
		})
	}
}

func TestFixtureCertificateTrust(t *testing.T) {
	pem, cert := testCertificates(t)
	leaf, err := x509.ParseCertificate(cert.Certificate[0])
	if err != nil {
		t.Fatal(err)
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(pem) {
		t.Fatal("fixture trust root did not parse")
	}
	options := x509.VerifyOptions{Roots: roots, DNSName: "bus.example.test"}
	chains, err := leaf.Verify(options)
	if err != nil || len(chains[0]) != 2 || leaf.IsCA {
		t.Fatalf("fixture trust shape changed: %v", err)
	}
	if lifetime := leaf.NotAfter.Sub(leaf.NotBefore); lifetime < 119*time.Minute || lifetime > 121*time.Minute {
		t.Fatalf("fixture certificate lifetime = %v", lifetime)
	}
	options.DNSName = "other.example.test"
	if _, err := leaf.Verify(options); !errors.As(err, new(x509.HostnameError)) {
		t.Fatalf("wrong hostname error = %v", err)
	}
}

func testCertificates(t *testing.T) ([]byte, tls.Certificate) {
	t.Helper()
	now := time.Now()
	key := func() *ecdsa.PrivateKey {
		key, err := certs.Key()
		if err != nil {
			t.Fatal(err)
		}
		return key
	}
	caKey, leafKey := key(), key()
	ca := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Example CA"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour), IsCA: true,
		BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign}
	leaf := &x509.Certificate{SerialNumber: big.NewInt(2), DNSNames: []string{"bus.example.test"},
		NotBefore: ca.NotBefore, NotAfter: ca.NotAfter, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth}}
	encode := func(cert, issuer *x509.Certificate, key *ecdsa.PrivateKey) []byte {
		der, err := certs.Issue(cert, issuer, key, caKey)
		if err != nil {
			t.Fatal(err)
		}
		return der
	}
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: encode(ca, ca, caKey)})
	return caPEM, tls.Certificate{Certificate: [][]byte{encode(leaf, ca, leafKey)}, PrivateKey: leafKey}
}

type tlsFixture struct {
	local  *Local
	config Config
	ca     []byte
}

func fileFixture(t *testing.T, cfg Config, ca []byte) tlsFixture {
	t.Helper()
	localFixture(t)
	local, err := DefaultLocal()
	if err != nil {
		t.Fatal(err)
	}
	cfg.TrustRootFile = filepath.Join(t.TempDir(), "trust.crt")
	if err := os.WriteFile(cfg.TrustRootFile, ca, 0600); err != nil {
		t.Fatal(err)
	}
	if err := local.WriteConfig(cfg, ca); err != nil {
		t.Fatal(err)
	}
	if err := local.updateBearers(func(st *bearerStore) error {
		st.Origin, st.Hat, st.TrustRootSHA256 = cfg.Origin, cfg.Hat, sha256Hex(ca)
		st.Operator = &operatorEntry{Bearer: "example-operator"}
		st.Sessions = []sessionEntry{{"example-conversation", "s-" + strings.Repeat("0", 26), "project", "worker", "example-session", ""}}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return tlsFixture{local, cfg, ca}
}

func startTLSFixture(t *testing.T, handler http.Handler) tlsFixture {
	t.Helper()
	listener := listenLoopback(t)
	ca, cert := testCertificates(t)
	server := &httptest.Server{Listener: listener, Config: &http.Server{Handler: handler},
		TLS: &tls.Config{Certificates: []tls.Certificate{cert}}}
	server.StartTLS()
	t.Cleanup(server.Close)
	addr := listener.Addr().String()
	cfg := configFixture()
	cfg.Connect = &addr
	cfg.Origin += fmt.Sprintf(":%d", listener.Addr().(*net.TCPAddr).Port)
	cfg.ResponseTimeoutSeconds = 1
	return fileFixture(t, cfg, ca)
}

func TestNonKeyedCommands(t *testing.T) {
	for _, tc := range []struct {
		name, options, method, query, bearer, data string
	}{
		{"session.status", "--project project --session example --include-departed", get, "include_departed=true&project=project&session=example", "example-operator", `{"sessions":[]}`},
		{"message.read", "--conversation example-conversation --kind question --after 1 --limit 4 --wait 0", get, "after=1&kind=question&limit=4&wait_seconds=0", "example-session", `{"items":[],"cursor":1,"more":false}`},
		{"message.plan", "--conversation example-conversation --intent ask", get, "intent=ask", "example-session", `{"intent":"ask","kind":"question","command":"agent-bus message send","scope_kind":"project"}`},
		{"message.delivery", "--message example", get, "message=example", "example-operator", `{"message":{"id":"example","sequence":1,"conversation":"project","kind":"question","sender":{"kind":"system","component":"manager"},"to":[],"reply_to":null,"outcome":null,"work_ref":null,"alert":null,"created_at":"example"},"deliveries":[]}`},
		{"work.read", "--conversation example-conversation --view assigned", get, "view=assigned", "example-session", `{"obligations":[]}`},
		{"project.roster", "--conversation example-conversation --role worker --machine example --provider example --capability example", get, "capability=example&machine=example&provider=example&role=worker", "example-session", `{"observed_at":"2000-01-01T00:00:00.000Z","revision":1,"role":"worker","eligible":[],"excluded":[],"available":[]}`},
		{"project.roster", "--project target --role worker", get, "project=target&role=worker", "example-operator", `{"observed_at":"2000-01-01T00:00:00.000Z","revision":1,"role":"worker","available":[{"agent":{"id":"a-00000000000000000000000001","machine":"example","provider":"codex","model":"example","capabilities_declared":[],"registered_at":"2000-01-01T00:00:00.000Z"},"waiting_since":"2000-01-01T00:00:00.000Z","selection":"example"}]}`},
		{"governance.plan", "", post, "", "example-operator", `{"project":"project","project_digest":"example","roles":[],"expected_revision":1}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd, _ := commandFor(tc.name)
			result := contract.Result{Code: contract.CodeOK, Data: json.RawMessage(tc.data)}
			if tc.name == "project.roster" {
				result.Scope = &contract.Scope{Origin: "https://bus.example.test", Project: "project"}
				if tc.bearer == "example-operator" {
					cmd.bearer = operatorBearer
					result.Scope.Project = "target"
				} else {
					cmd.bearer = sessionBearer
					result.Scope.Session = "s-" + strings.Repeat("0", 26)
				}
			}
			payload := contract.Envelope(tc.name, result)
			if tc.name == "project.roster" {
				if _, err := acceptReply(cmd, transportReply{status: 200, body: payload}); err != nil {
					t.Fatalf("CLI rejected the roster reply: %v", err)
				}
			}
			path := "/v1/" + strings.ReplaceAll(tc.name, ".", "/")
			startTLSFixture(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tc.method || r.URL.Path != path || r.URL.RawQuery != tc.query || r.Header.Get("Authorization") != "Bearer "+tc.bearer ||
					r.Header.Get("Idempotency-Key") != "" || !r.Close || !strings.HasPrefix(r.Host, "bus.example.test:") {
					t.Error("received unexpected request line or headers")
				}
				if tc.method == post {
					var body struct {
						SchemaVersion int `json:"schema_version"`
						Export        map[string]string
					}
					if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.SchemaVersion != 1 || body.Export["example"] != "fixture" ||
						r.Header.Get("Content-Type") != "application/json" || r.ContentLength <= 0 {
						t.Error("governance plan posted an unexpected body")
					}
				}
				w.Header().Set("Content-Type", "application/json")
				w.Write(append(bytes.Clone(payload), ' ', '\n'))
			}))
			args := append(strings.Split(tc.name, "."), strings.Fields(tc.options)...)
			if tc.method == post {
				file := filepath.Join(t.TempDir(), "export.json")
				if err := os.WriteFile(file, []byte(`{"example":"fixture"}`), 0600); err != nil {
					t.Fatal(err)
				}
				args = append(args, "--export-file", file)
			}
			var stdout bytes.Buffer
			if exit := Main(append(args, "--json"), nil, &stdout, io.Discard); exit != 0 ||
				!bytes.Equal(stdout.Bytes(), append(bytes.Clone(payload), '\n')) {
				t.Fatalf("exit %d: %s", exit, stdout.Bytes())
			}
		})
	}
}

func TestRosterRejectsWrongBearerForm(t *testing.T) {
	for _, tc := range []struct {
		name   string
		bearer bearerKind
		fields string
	}{
		{"session missing excluded", sessionBearer, `,"eligible":[]`},
		{"session missing eligible", sessionBearer, `,"excluded":[]`},
		{"operator with eligible", operatorBearer, `,"eligible":[]`},
		{"operator with excluded", operatorBearer, `,"excluded":[]`},
		{"operator with both", operatorBearer, `,"eligible":[],"excluded":[]`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd, _ := commandFor("project.roster")
			cmd.bearer = tc.bearer
			data := `{"observed_at":"2000-01-01T00:00:00.000Z","revision":1,"role":"worker","available":[]` + tc.fields + "}"
			body := contract.Envelope(cmd.operation, contract.Result{
				Code:  contract.CodeOK,
				Data:  json.RawMessage(data),
				Scope: &contract.Scope{Origin: "https://bus.example.test", Project: "project"},
			})
			_, err := acceptReply(cmd, transportReply{status: 200, body: body})
			wantRefusal(t, err, contract.CodeResponseInvalid, "")
		})
	}
}

// Risk: the operator CLI rejects the away-only projection (D109), or the
// projection lets candidate lists through.
func TestOperatorRosterAwayProjection(t *testing.T) {
	away := `,"away":[{"session":"s-00000000000000000000000001","since":"2000-01-01T00:00:00.000Z","held_until":"2000-01-04T00:00:00.000Z"}]`
	for fields, valid := range map[string]bool{away: true, away + `,"excluded":[]`: false, away + `,"eligible":[]`: false} {
		cmd, _ := commandFor("project.roster")
		cmd.bearer = operatorBearer
		data := `{"observed_at":"2000-01-01T00:00:00.000Z","revision":1,"role":"worker","available":[]` + fields + "}"
		body := contract.Envelope(cmd.operation, contract.Result{
			Code: contract.CodeOK, Data: json.RawMessage(data),
			Scope: &contract.Scope{Origin: "https://bus.example.test", Project: "project"},
		})
		if _, err := acceptReply(cmd, transportReply{status: 200, body: body}); (err == nil) != valid {
			t.Fatalf("operator roster reply %s: err = %v, want valid = %t", fields, err, valid)
		}
	}
}

func TestReplySettlement(t *testing.T) {
	cmd, _ := commandFor("work.read")
	ok := func(operation, data string) []byte {
		return contract.Envelope(operation, contract.Result{Code: contract.CodeOK, Data: json.RawMessage(data)})
	}
	for _, tc := range []struct {
		name   string
		status int
		body   []byte
		valid  bool
	}{
		{"operation mismatch", 200, ok("session.status", `{"obligations":[]}`), false},
		{"invalid body", 403, []byte("not JSON"), false},
		{"missing result member", 200, ok(cmd.operation, `{}`), false},
		{"wrong result type", 200, ok(cmd.operation, `{"obligations":{}}`), false},
		{"wrong nested type", 200, ok(cmd.operation, `{"obligations":[{"request":[]}]}`), false},
		{"wrong success status", 201, ok(cmd.operation, `{"obligations":[]}`), false},
		{"duplicate member", 200, ok(cmd.operation, `{"obligations":[],"obligations":[]}`), false},
		{"trailing data", 200, append(ok(cmd.operation, `{"obligations":[]}`), 'x'), false},
		{"additive members", 200, ok(cmd.operation, `{"obligations":[],"future":true}`), true},
		{"forbidden", 403, contract.RefusalEnvelope(cmd.operation, contract.Refuse(contract.CodeForbidden).WithData(map[string]string{"capability": "work"})), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reply, err := acceptReply(cmd, transportReply{outcome: completeReply, status: tc.status, body: tc.body})
			if !tc.valid {
				wantRefusal(t, err, contract.CodeResponseInvalid, "")
				return
			}
			if err != nil || !bytes.Equal(reply.Raw, tc.body) {
				t.Fatalf("valid reply rejected: %v", err)
			}
			var out bytes.Buffer
			if exit := render(&out, cmd.operation, reply, nil, true); exit != contract.ExitCode(reply.Code) ||
				!bytes.Equal(out.Bytes(), append(bytes.Clone(tc.body), '\n')) {
				t.Fatal("valid envelope changed in rendering")
			}
		})
	}
}

// A client must accept the previous server's warning and preserve what it read
// even when rebuilding a reply. A malformed command or unknown code still fails.
func TestReplyWarnings(t *testing.T) {
	cmd, _ := commandFor("work.read")
	const oldMessage = "Some of your instructions changed. Run agent-bus session status to see which to inspect and acknowledge."
	const inspect = "agent-bus governance inspect --conversation example-conversation"
	stale := contract.WarnAcknowledgementStale
	for _, tc := range []struct {
		name    string
		code    contract.Code
		message string
		command json.RawMessage
		valid   bool
	}{
		{"acknowledgement_stale", stale, contract.Message(stale), jsonValue(inspect), true},
		{"workspace_unverified", contract.WarnWorkspaceUnverified, contract.Message(contract.WarnWorkspaceUnverified), nil, true},
		{"uncatalogued code", "future_warning", oldMessage, nil, false},
		{"changed message", stale, "A changed warning message.", nil, true},
		{"old server", stale, oldMessage, nil, true},
		{"null command", stale, oldMessage, json.RawMessage("null"), false},
		{"empty command", stale, oldMessage, jsonValue(""), false},
		{"overlong command", stale, oldMessage, jsonValue(strings.Repeat("a", 301)), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			warning := map[string]any{"code": tc.code, "message": tc.message}
			if tc.command != nil {
				warning["command"] = tc.command
			}
			body := contract.Envelope(cmd.operation, contract.Result{Code: contract.CodeOK, Data: json.RawMessage(`{"obligations":[]}`)})
			body = bytes.Replace(body, []byte(`"warnings":[]`), append([]byte(`"warnings":`), jsonValue([]any{warning})...), 1)
			reply, err := acceptReply(cmd, transportReply{outcome: completeReply, status: 200, body: body})
			if !tc.valid {
				wantRefusal(t, err, contract.CodeResponseInvalid, "")
				return
			}
			if err != nil {
				t.Fatalf("reply with a catalogued warning rejected: %v", err)
			}
			var out bytes.Buffer
			if render(&out, cmd.operation, reply, nil, true) != 0 || !bytes.Equal(out.Bytes(), append(bytes.Clone(body), '\n')) {
				t.Fatal("--json did not write the envelope as one document")
			}
			want := "agent-bus: " + string(tc.code) + ": " + tc.message + "\n"
			if tc.command != nil {
				want += inspect + "\n"
			}
			// Rebuilding the envelope exercises the client's retained warning.
			reply.Raw = nil
			out.Reset()
			if render(&out, cmd.operation, reply, nil, false) != 0 || !strings.Contains(out.String(), want) {
				t.Errorf("human output lost the received warning: %q", out.String())
			}
		})
	}
}

func TestAcknowledgementRequired(t *testing.T) {
	cmd, _ := commandFor("message.send")
	code := contract.CodeAcknowledgementRequired
	body := contract.RefusalEnvelope(cmd.operation, contract.Refuse(code))
	reply, err := acceptReply(cmd, transportReply{
		outcome: completeReply, status: contract.HTTPStatus(code, cmd.okStatus), body: body,
	})
	if err != nil || reply.Code != code {
		t.Fatalf("reply code = %q, error = %v, want %q", reply.Code, err, code)
	}
	if exit := render(io.Discard, cmd.operation, reply, nil, true); exit != contract.ExitCode(code) {
		t.Errorf("exit = %d, want %d", exit, contract.ExitCode(code))
	}
}

// TestLongPollDeadline guards against the socket closing before a held read can return.
func TestLongPollDeadline(t *testing.T) {
	f := startTLSFixture(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	client := NewClient(f.local, nil)
	for _, tc := range []struct {
		operation string
		query     map[string]string
		min       time.Duration
	}{
		{"message.read", map[string]string{"wait_seconds": "0"}, time.Second},
		{"message.read", map[string]string{"wait_seconds": "2"}, 3 * time.Second},
		{"program.read", map[string]string{"program": "example-program", "wait_seconds": "2"}, 3 * time.Second},
	} {
		t.Run(tc.operation+"/"+tc.query["wait_seconds"], func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			start := time.Now()
			_, err := client.Call(ctx, Request{Operation: tc.operation, Conversation: "example-conversation", Query: tc.query})
			wantRefusal(t, err, contract.CodeBusUnreachable, "")
			if elapsed := time.Since(start); elapsed < tc.min || elapsed > tc.min+time.Second {
				t.Errorf("response took %v, expected about %v", elapsed, tc.min)
			}
		})
	}
}

func TestPrivateHandoverCommands(t *testing.T) {
	for _, suffix := range []string{"claim", "confirm"} {
		operation := "wake.handover_" + suffix
		if cmd, ok := commandFor(operation); !ok || !cmd.keyed || cmd.bearer != sessionBearer || cmd.method != "POST" ||
			cmd.route != "/v1/wake/handover-"+suffix || cmd.okStatus != 200 {
			t.Errorf("%s lacks private keyed session transport: %+v", operation, cmd)
		}
		for _, cmd := range commands {
			if cmd.operation == operation {
				t.Errorf("%s is publicly enumerated", operation)
			}
		}
	}
}

// Risk: the CLI discards a server refusal it does not know, so the operator
// sees response_invalid instead of the members to remove or the condition to
// clear. The two local settings codes and location_not_writable (D136) are
// never sent by the server and stay out of the accepted set.
func TestAcceptReplyKeepsAdminSettingsServerCodes(t *testing.T) {
	for _, tc := range []struct {
		operation string
		status    int
		refusal   *contract.Refusal
	}{
		{"governance.plan", 400, contract.Refuse(contract.CodeAdminSettingInExport).WithData(map[string]any{"members": []string{"/export/expiry"}, "required_version": 3})},
		{"commitment.create", 409, contract.Refuse(contract.CodeRoleOwnerAmbiguous).WithData(map[string]any{"limit_not_one": map[string]int{"limit": 3}})},
		// Risk: a name over 48 characters shows as response_invalid, not the refusal (r1 finding 8).
		{"session.join", 409, contract.Refuse(contract.CodeSeatNameTooLong)},
	} {
		t.Run(string(tc.refusal.Code), func(t *testing.T) {
			cmd, ok := commandFor(tc.operation)
			if !ok {
				t.Fatal("no such command")
			}
			body := contract.RefusalEnvelope(tc.operation, tc.refusal)
			reply, err := acceptReply(cmd, transportReply{outcome: completeReply, status: tc.status, body: body})
			if err != nil || reply.Code != tc.refusal.Code || !bytes.Equal(reply.Raw, body) {
				t.Fatalf("server refusal was not kept: %v", err)
			}
		})
	}
	// Risk: a server that echoes location_not_writable is believed, and the refusal settles a keyed
	// write's attempt, the only handle on its outcome (post-merge r1, 4).
	for _, local := range []contract.Code{contract.CodeAdminSettingsInvalid, contract.CodeAdminSettingsMissing, contract.CodeLocationNotWritable} {
		if slices.Contains(responseCodes, string(local)) {
			t.Errorf("%s is local and must not be an accepted server code", local)
		}
	}
}

// Risk: the admin's `controller snapshot` fails on every cut-over store, or
// reports success for a reply whose manifest breaks the format rule: settings
// from format 7 and none below it, a 64-character lowercase digest, a size
// that is not negative.
func TestSnapshotReplyBindsSettingsFromFormat7(t *testing.T) {
	cmd, _ := commandFor("controller.snapshot")
	digest := strings.Repeat("0a", 32)
	for _, tc := range []struct {
		name     string
		format   int
		settings any
		ok       bool
	}{
		{"format 7 with settings", 7, map[string]any{"sha256": digest, "size": 0}, true},
		{"format 6 without settings", 6, nil, true},
		{"format 7 without settings", 7, nil, false},
		{"format 6 with settings", 6, map[string]any{"sha256": digest, "size": 2}, false},
		{"no size", 7, map[string]any{"sha256": digest}, false},
		{"negative size", 7, map[string]any{"sha256": digest, "size": -1}, false},
		{"short digest", 7, map[string]any{"sha256": digest[:62], "size": 2}, false},
		{"uppercase digest", 7, map[string]any{"sha256": strings.ToUpper(digest), "size": 2}, false},
		{"extra member", 7, map[string]any{"sha256": digest, "size": 2, "path": "x"}, false},
	} {
		manifest := map[string]any{"format_version": tc.format, "generation": 1, "last_sequence": 0, "sha256": strings.Repeat("0", 64),
			"taken_at": "2000-01-01T00:00:00.000Z", "hat": "example-hat", "origin": "https://bus.example.test:8443"}
		if tc.settings != nil {
			manifest["admin_settings"] = tc.settings
		}
		_, err := acceptReply(cmd, transportReply{status: 200, body: jsonValue(map[string]any{
			"schema_version": 1, "operation": "controller.snapshot", "status": "ok", "code": "ok", "message": "The operation completed.",
			"data":      map[string]any{"snapshot": "store-f7-g1-000000000000.db", "manifest": manifest},
			"next_step": nil, "warnings": []any{}, "exclusions": []any{},
		})})
		refusal, refused := errors.AsType[*contract.Refusal](err)
		if tc.ok && err != nil || !tc.ok && (!refused || refusal.Code != contract.CodeResponseInvalid) {
			t.Errorf("%s: acceptReply returned %v", tc.name, err)
		}
	}
}
