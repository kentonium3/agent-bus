package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/storage/keylayout"
	bolt "go.etcd.io/bbolt"
)

const (
	joinPath   = "/v1/session/join"
	ackPath    = "/v1/governance/acknowledge"
	ackOp      = "governance.acknowledge"
	wakeNonce  = "synthetic-notification-nonceAAAAAAAAAAAAAAA"
	wakeIntent = "j-synthetic00000000000000001"
	attemptRef = "acklost001"
	stubTime   = "2000-01-01T00:00:00.000Z"
)

func init() {
	registerCommand("install configure --wake-config", configureWake)
	registerCommand("attach", attach)
	registerCommand("governance acknowledge", acknowledge)
	registerRoute("POST "+serverName+joinPath, rotationJoin)
	registerRoute("GET /v1/test/rotation", func(*stubServer) http.HandlerFunc { return readRotation })
	registerRoute("POST "+ackPath, acknowledgeWake)
	registerRoute("/v1/test/relay-response", relayResponse)
}

type attachScript struct {
	Mode, Nonce string
}

func wakeScript() attachScript {
	script := attachScript{Nonce: wakeNonce}
	raw, _ := os.ReadFile(filepath.Join(os.Getenv("HOME"), "attach-script.json"))
	_ = json.Unmarshal(raw, &script)
	// Scripts may supply a short marker for the report redaction controls.
	// Keep it visible within a canonical 32-byte nonce.
	if size := base64.RawURLEncoding.EncodedLen(32); len(script.Nonce) < size {
		script.Nonce += strings.Repeat("A", size-len(script.Nonce))
	}
	return script
}

func configureWake(inv *invocation) int {
	args := append([]string{"--wake-config"}, inv.Args...)
	opts, valid := options(&invocation{Args: args}, []string{"wake-config", "conversation"})
	executable, err := os.Executable()
	if !valid || err != nil {
		return 2
	}
	config := map[string]any{"mcpServers": map[string]any{"agent-bus": map[string]any{
		"command": executable, "args": []string{"attach", "--conversation", opts["conversation"]},
		"env": map[string]any{},
	}}}
	if writeJSON(opts["wake-config"], config) != nil {
		return 1
	}
	return reply(inv.Stdout, 0, ok(installOp, nil))
}

func attach(inv *invocation) int {
	opts, valid := options(inv, []string{"conversation"})
	if !valid {
		return 2
	}
	conversation, script := opts["conversation"], wakeScript()
	pidFile, _ := os.ReadFile(filepath.Join(os.Getenv("HOME"), "attach-pid-path"))
	if len(pidFile) != 0 {
		f, err := os.OpenFile(string(pidFile), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			return 1
		}
		_, err = fmt.Fprintf(f, "{\"pid\":%d,\"ppid\":%d}\n", os.Getpid(), os.Getppid())
		if errors.Join(err, f.Close()) != nil {
			return 1
		}
	}
	if script.Mode == "rotation" && joinForRotation(conversation) != nil {
		return 1
	}
	reader, writer := json.NewDecoder(inv.Stdin), json.NewEncoder(inv.Stdout)
	var message struct {
		ID     int
		Method string
	}
	if reader.Decode(&message) != nil || message.Method != "initialize" {
		return 1
	}
	result := map[string]any{
		"protocolVersion": "2025-06-18",
		"capabilities":    map[string]any{"experimental": map[string]any{"claude/channel": map[string]any{}}},
		"serverInfo":      map[string]string{"name": "agent-bus", "version": "1.0.0"},
	}
	if writer.Encode(map[string]any{"jsonrpc": "2.0", "id": message.ID, "result": result}) != nil ||
		reader.Decode(&message) != nil || message.Method != "notifications/initialized" {
		return 1
	}
	notify := func(content string, meta map[string]any) {
		_ = writer.Encode(map[string]any{"jsonrpc": "2.0", "method": "notifications/claude/channel",
			"params": map[string]any{"content": content, "meta": meta}})
	}
	notify("agent-bus session join --conversation "+conversation+" --project fixture --role worker --from-intent "+wakeIntent,
		map[string]any{"intent": wakeIntent})
	notify("A delivery arrived.", map[string]any{"deliveries": strings.Join([]string{"d-synthetic00000000000000001"}, ",")})
	digest := hash([]byte("instructions"))
	content := "Acknowledge the instructions:\nagent-bus governance acknowledge --conversation " +
		conversation + " --intent " + wakeIntent + " --digest " + digest + " --channel-nonce " + script.Nonce
	if script.Mode == "malformed" {
		content += " extra"
	}
	notify(content, map[string]any{"intent": wakeIntent, "digest": digest, "channel_nonce": script.Nonce})
	_, _ = io.Copy(io.Discard, inv.Stdin)
	if len(pidFile) != 0 {
		// Simulate an attach that takes time to shut down after provider EOF.
		time.Sleep(250 * time.Millisecond)
	}
	return 0
}

func postWake(path, key string, data any, replay bool) (int, error) {
	var config struct {
		Origin, Connect string
		Trust           string `json:"trust_root_file"`
	}
	raw, err := os.ReadFile(filepath.Join(configDir(), "client.json"))
	if err != nil || json.Unmarshal(raw, &config) != nil || config.Origin != "https://"+serverHost {
		return 0, errors.New("invalid wake client config")
	}
	client, err := wakeClient(config.Connect, config.Trust)
	if err != nil {
		return 0, err
	}
	defer client.CloseIdleConnections()
	body, err := json.Marshal(data)
	if err != nil {
		return 0, err
	}
	req, err := http.NewRequest(http.MethodPost, config.Origin+path, bytes.NewReader(body))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	if path == joinPath {
		req.Header.Set("X-Stub-Rotation", "1")
	}
	if replay {
		req.Header.Set("X-Stub-Replay", "1")
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	_, err = io.Copy(io.Discard, resp.Body)
	return resp.StatusCode, err
}

func wakeClient(connect, trustFile string) (*http.Client, error) {
	if !loopbackListen(connect) {
		return nil, errors.New("invalid wake relay address")
	}
	pem, err := os.ReadFile(trustFile)
	roots := x509.NewCertPool()
	if err != nil || !roots.AppendCertsFromPEM(pem) {
		return nil, errors.New("invalid wake trust root")
	}
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12},
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return (&net.Dialer{}).DialContext(ctx, "tcp", connect)
		}}
	return &http.Client{Transport: transport, Timeout: 3 * time.Second}, nil
}

// HTTP vector steps dial the server directly. Bridge only this fixed test path
// through the relay so the ordinary HTTP matcher grades the relay's response.
func relayResponse(s *stubServer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fail := func() { writeHTTP(w, 502, refused("stub.relay", "internal_error")) }
		client, err := wakeClient(r.URL.Query().Get("connect"), filepath.Join(s.root, "trust-root.crt"))
		if err != nil {
			fail()
			return
		}
		defer client.CloseIdleConnections()
		req, err := http.NewRequestWithContext(r.Context(), r.Method, s.origin+"/v1/test/relay-wired", r.Body)
		if err != nil {
			fail()
			return
		}
		req.Header = r.Header.Clone()
		resp, err := client.Do(req)
		if err != nil {
			fail()
			return
		}
		defer resp.Body.Close()
		w.Header().Set("Content-Type", resp.Header.Get("Content-Type"))
		w.WriteHeader(resp.StatusCode)
		_, _ = io.Copy(w, resp.Body)
	}
}

type rotationEvidence struct {
	Committed   int `json:"joins_committed"`
	Lost        int `json:"replies_lost"`
	Incarnation int `json:"incarnation"`
}

func joinForRotation(conversation string) error {
	path := filepath.Join(os.Getenv("XDG_STATE_HOME"), "rotation.json")
	var evidence rotationEvidence
	if raw, err := os.ReadFile(path); err == nil {
		if err := json.Unmarshal(raw, &evidence); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	status, err := postWake(joinPath, "", rotationRequest{conversation, evidence}, false)
	switch {
	case status == 0 && errors.Is(err, io.EOF):
		evidence.Lost++
	case err != nil || status != http.StatusOK:
		return errors.New("stub join did not complete")
	}
	evidence.Incarnation++
	return writeJSON(path, evidence)
}

type rotationRequest struct {
	Conversation string
	rotationEvidence
}

var rotation = struct {
	sync.Mutex
	byConversation map[string]rotationEvidence
}{byConversation: make(map[string]rotationEvidence)}

func readRotation(w http.ResponseWriter, r *http.Request) {
	rotation.Lock()
	evidence := rotation.byConversation[r.URL.Query().Get("conversation")]
	rotation.Unlock()
	writeHTTP(w, 200, ok("stub.rotation", evidence))
}

func rotationJoin(s *stubServer) http.HandlerFunc {
	// The host-qualified route shares the endpoint with the bearer-store extension.
	var ordinary http.HandlerFunc
	if factory := routes["POST "+joinPath]; factory != nil {
		ordinary = factory(s)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Stub-Rotation") != "1" {
			if ordinary != nil {
				ordinary(w, r)
			} else {
				writeHTTP(w, 404, refused("http.unresolved", "not_found"))
			}
			return
		}
		var join rotationRequest
		if json.NewDecoder(r.Body).Decode(&join) != nil || join.Conversation == "" {
			writeHTTP(w, 400, refused("stub.rotation", "usage_invalid"))
			return
		}
		rotation.Lock()
		join.Committed = rotation.byConversation[join.Conversation].Committed + 1
		rotation.byConversation[join.Conversation] = join.rotationEvidence
		rotation.Unlock()
		writeHTTP(w, 200, ok(bearerJoinOp, map[string]any{
			"intent":  map[string]string{"state": "joined"},
			"session": map[string]int{"incarnation": join.Incarnation + 1},
		}))
	}
}

type wakeAck struct {
	Intent, Digest, NonceHash, Mode string
}

func acknowledgeWake(s *stubServer) http.HandlerFunc {
	var mu sync.Mutex
	committed := make(map[string]wakeAck)
	return func(w http.ResponseWriter, r *http.Request) {
		var ack wakeAck
		if json.NewDecoder(r.Body).Decode(&ack) != nil || ack.Intent != wakeIntent || ack.Digest != hash([]byte("instructions")) {
			writeHTTP(w, 400, refused(ackOp, "usage_invalid"))
			return
		}
		mu.Lock()
		defer mu.Unlock()
		key := r.Header.Get("Idempotency-Key")
		prior, replay := committed[key]
		if key == "" || (replay && prior != ack) || (r.Header.Get("X-Stub-Replay") == "1" && !replay) {
			writeHTTP(w, 409, refused(ackOp, "state_conflict"))
			return
		}
		if replay {
			writeHTTP(w, 200, ok(ackOp, nil))
			return
		}
		if ack.Mode != "skip-observation" && (ack.NonceHash == hash([]byte(wakeNonce)) || ack.Mode == "accept-any") {
			subject, value := "wake_readiness", "ready"
			if ack.Mode == "delivery" {
				subject, value = "wake_notification", "notified"
			}
			if err := writeObservation(s, subject, value); err != nil {
				writeHTTP(w, 500, refused(ackOp, "internal_error"))
				return
			}
		}
		committed[key] = ack
		writeHTTP(w, 200, ok(ackOp, nil))
	}
}

func writeObservation(s *stubServer, subject, value string) error {
	const source, observation = "s-synthetic00000000000000001", "o-synthetic00000000000000001"
	key, err := keylayout.Encode("status", "observations", []any{source, subject})
	if err != nil {
		return err
	}
	raw, err := json.Marshal(map[string]any{
		"schema_version": 1, "id": observation, "revision": 1, "generation": 1,
		"created_at": stubTime, "updated_at": stubTime, "observed_at": stubTime, "received_at": stubTime,
		"last_change": map[string]any{"by": "command", "name": "observation.report", "actor": source},
		"source":      source, "subject": subject, "observation_id": observation, "interval_seconds": 2,
		"value": value, "content_sha256": hash([]byte(value)),
	})
	if err != nil {
		return err
	}
	return s.update(func(tx *bolt.Tx) error {
		bucket, err := tx.CreateBucketIfNotExists([]byte("status"))
		if err != nil {
			return err
		}
		family, err := bucket.CreateBucketIfNotExists([]byte("observations"))
		if err != nil {
			return err
		}
		return family.Put(key, raw)
	})
}

type retainedAck struct {
	RetryKey string `json:"retry_key"`
	Scope    struct {
		Conversation string `json:"conversation_ref"`
	}
	Intent struct{ Body wakeAck }
	Local  struct {
		Nonce string `json:"channel_nonce"`
	}
}

func writeAckAttempt(path string, ack retainedAck, state string) error {
	intent := map[string]any{"method": http.MethodPost, "path": ackPath, "body": ack.Intent.Body}
	body, _ := json.Marshal([]any{ackOp, ack.Intent.Body})
	return writeJSON(path, map[string]any{
		"schema_version": 1, "attempt": attemptRef, "operation": ackOp, "state": state, "retry_key": ack.RetryKey,
		"intent": intent, "intent_sha256": hash(body),
		"scope":      map[string]any{"origin": "https://" + serverHost, "conversation_ref": ack.Scope.Conversation, "project": nil, "session": nil},
		"local":      map[string]any{"channel_nonce": ack.Local.Nonce, "secret_out": nil, "registration_secret_file": nil, "registration_secret_sha256": nil},
		"created_at": stubTime, "updated_at": stubTime,
	})
}

func acknowledge(inv *invocation) int {
	opts, valid := options(inv, nil, "conversation", "intent", "digest", "channel-nonce", "attempt")
	if !valid {
		return 2
	}
	state := filepath.Join(os.Getenv("XDG_STATE_HOME"), "agent-bus")
	attemptPath := filepath.Join(state, "attempts", attemptRef+".json")
	var retained retainedAck
	replay := opts["attempt"] != ""
	if replay {
		raw, err := os.ReadFile(attemptPath)
		if opts["attempt"] != attemptRef || err != nil || json.Unmarshal(raw, &retained) != nil {
			return 2
		}
	} else {
		retained.RetryKey = "synthetic-" + attemptRef
		retained.Scope.Conversation, retained.Local.Nonce = opts["conversation"], opts["channel-nonce"]
		retained.Intent.Body = wakeAck{opts["intent"], opts["digest"], hash([]byte(retained.Local.Nonce)), wakeScript().Mode}
		if os.MkdirAll(filepath.Dir(attemptPath), 0700) != nil || writeAckAttempt(attemptPath, retained, "recorded") != nil {
			return 1
		}
	}
	result := struct {
		envelope
		Attempt  string `json:"attempt,omitempty"`
		Replayed bool   `json:"replayed,omitempty"`
	}{envelope: ok(ackOp, nil), Replayed: replay}
	exit := 0
	status, err := postWake(ackPath, retained.RetryKey, retained.Intent.Body, replay)
	switch {
	case status == 0 && errors.Is(err, io.EOF):
		if writeAckAttempt(attemptPath, retained, "unknown") != nil {
			return 1
		}
		exit, result.Attempt, result.Replayed = 3, attemptRef, false
		result.Status, result.Code, result.Message = "uncertain", "outcome_unknown", "The request was sent and its outcome is not known."
		result.NextStep = map[string]string{"text": "Re-run the same command with --attempt <attempt>.",
			"command": "agent-bus governance acknowledge --attempt " + attemptRef}
	case err != nil || status != http.StatusOK:
		return 1
	default:
		nonce := retained.Local.Nonce
		if retained.Intent.Body.Mode == "wrong-candidate" {
			nonce = strings.Repeat("x", len(nonce))
		}
		path := filepath.Join(state, "channel", retained.Scope.Conversation+".nonce")
		if os.MkdirAll(filepath.Dir(path), 0700) != nil || writeAtomic(path, []byte(nonce+"\n")) != nil ||
			os.Remove(attemptPath) != nil {
			return 1
		}
	}
	if json.NewEncoder(inv.Stdout).Encode(result) != nil {
		return 1
	}
	return exit
}
