package main

import (
	"bytes"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/kentonium3/agent-bus/internal/contracttest/run/testdata/bearerpkg/processlog"
	"github.com/kentonium3/agent-bus/internal/contracttest/run/testdata/bearerpkg/stubseed"
)

const (
	bearerConversationA = "example-conv-worker"
	bearerConversationB = "example-conv-worker-b"
	bearerJoinOp        = "session.join"
	bearerReadOp        = "message.read"
	bearerJoinRoute     = "/v1/session/join"
	bearerReadRoute     = "/v1/message/read"
	bearerReplacement   = "X-Stub-Session-Replacement"
)

var bearerControlDir string // Set at build time, empty for other stub tests.

type bearerSession struct {
	id          string
	incarnation int
	bearer      string
}

var bearerState = struct {
	sync.Mutex
	sessions map[string]bearerSession
}{sessions: make(map[string]bearerSession)}

func init() {
	registerCommand("session join", bearerCommand(bearerJoinOp, true))
	registerCommand("message read", bearerCommand(bearerReadOp, false))
	registerRoute("POST "+bearerJoinRoute, bearerJoin)
	registerRoute("GET "+bearerReadRoute, bearerRead)
	registerMode("lost-update")
	registerMode("memory-only")
	registerMode("pending-promote")
	if modeIs("lost-update") {
		lockBearerStore = func(string) (func(), error) { return func() {}, nil }
	}
}

func bearerMint(prefix string, size int) string {
	raw := make([]byte, size)
	rand.Read(raw)
	return prefix + hex.EncodeToString(raw)
}

func bearerUnauthenticated(op string) envelope {
	e := refused(op, "unauthenticated")
	e.Message = "The credential is not valid for this bus."
	e.NextStep = map[string]any{"text": "Ask the operator for a current credential.", "command": nil}
	return e
}

func bearerJoin(_ *stubServer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Conversation string `json:"conversation_ref"`
			Project      string `json:"project"`
			Role         string `json:"role"`
		}
		if json.NewDecoder(r.Body).Decode(&request) != nil ||
			(request.Conversation != bearerConversationA && request.Conversation != bearerConversationB) ||
			request.Project != "example-project" || request.Role != "worker" {
			writeHTTP(w, http.StatusBadRequest, refused(bearerJoinOp, "request_invalid"))
			return
		}
		bearerState.Lock()
		defer bearerState.Unlock()
		session, found := bearerState.sessions[request.Conversation]
		expected := session.bearer
		if !found {
			expected = stubseed.Base
		}
		if r.Header.Get("Authorization") != "Bearer "+expected {
			writeHTTP(w, http.StatusUnauthorized, bearerUnauthenticated(bearerJoinOp))
			return
		}
		if !found {
			session.id = bearerMint("s-", 13)
		}
		session.incarnation++
		session.bearer = stubseed.Session(session.id, session.incarnation)
		bearerState.sessions[request.Conversation] = session
		deadline := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
		data := map[string]any{
			"intent": map[string]any{
				"id": bearerMint("j-", 13), "state": "joined", "deadline": deadline, "launch_id": nil,
				"scope": map[string]string{"project": request.Project, "role": request.Role},
			},
			"choices": []any{}, "policy": nil,
			"session": map[string]any{
				"id": session.id, "agent": stubseed.AgentID, "conversation_ref": request.Conversation,
				"project": request.Project, "role": request.Role, "state": "idle", "presence": "idle",
				"lease_deadline": deadline, "retire_deadline": nil, "incarnation": session.incarnation,
				"seat": nil, "last_notified_at": nil,
			},
			// D103: a joined session carries the project's expiry.
			"expiry": map[string]int{"session_lease_seconds": 90, "heartbeat_seconds": 2, "retirement_seconds": 300,
				"observation_interval_seconds": 2, "handover_lease_seconds": 30, "join_intent_seconds": 90,
				"launch_join_seconds": 90, "stall_not_begun_seconds": 180},
		}
		// The stub conveys the minted value over its TLS connection only.
		w.Header().Set(bearerReplacement, session.bearer)
		writeHTTP(w, http.StatusOK, ok(bearerJoinOp, data))
	}
}

func bearerRead(s *stubServer) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		bearerState.Lock()
		defer bearerState.Unlock()
		session, found := bearerState.sessions[r.URL.Query().Get("conversation_ref")]
		if !found || r.Header.Get("Authorization") != "Bearer "+session.bearer {
			writeHTTP(w, http.StatusUnauthorized, bearerUnauthenticated(bearerReadOp))
			return
		}
		e := ok(bearerReadOp, map[string]any{"cursor": 0, "items": []any{}, "more": false})
		e.Scope = map[string]string{"origin": s.origin, "project": "example-project", "session": session.id}
		writeHTTP(w, http.StatusOK, e)
	}
}

func bearerCommand(op string, join bool) commandFunc {
	return func(inv *invocation) (exit int) {
		required := []string{"conversation"}
		if join {
			required = append(required, "project", "role")
		}
		args, valid := options(inv, required)
		if !valid {
			return reply(inv.Stdout, 2, refused(op, "usage_invalid"))
		}
		failure := func() int { return reply(inv.Stdout, 1, refused(op, "internal_error")) }
		conversation := args["conversation"]
		dir := processlog.BesideExecutable(bearerControlDir)
		armed := processlog.Armed(dir)
		if dir != "" {
			kind := "read"
			if join {
				kind = "join"
			}
			start := time.Now().UnixNano()
			defer func() {
				record := processlog.Record{
					Kind: kind, Conversation: conversation, PID: os.Getpid(), Start: start, Exit: time.Now().UnixNano(),
				}
				if processlog.Append(dir, armed, record) != nil {
					exit = 1
				}
			}()
		}
		// TEMPORARY (#151): force the Windows replace refusal. B holds the store
		// open, as its unlocked read does, until A has reached its persist.
		var held *os.File
		if armed && join && conversation == bearerConversationB {
			held, _ = os.Open(filepath.Join(configDir(), "bearers.json"))
		}
		if armed && join && processlog.Barrier(dir, conversation) != nil {
			return failure()
		}
		if held != nil {
			// A timed-out wait is not a failure; the hold just ends, like Barrier.
			bearerWaitFor(processlog.Marker(dir, "replacement", bearerConversationA))
			time.Sleep(500 * time.Millisecond)
			_ = held.Close()
		}
		if !join && modeIs("pending-promote") && promotePendingBearer(conversation) != nil {
			return failure()
		}
		store, exists, err := readBearerStore(configDir())
		if err != nil || !exists || store.Base == nil || store.Base.ID != stubseed.BaseID || store.Base.Agent != stubseed.AgentID {
			return failure()
		}
		index := bearerSessionIndex(&store, conversation)
		current := store.Base.Bearer
		if index >= 0 {
			current = store.Sessions[index].Bearer
		}
		e, status, replacement, err := bearerRequest(args, current, join)
		if err != nil {
			return failure()
		}
		if status == http.StatusUnauthorized {
			return reply(inv.Stdout, 2, e)
		}
		if status != http.StatusOK {
			return failure()
		}
		if join {
			var result struct {
				Session struct{ ID string }
			}
			if json.Unmarshal(e.Data.(json.RawMessage), &result) != nil || result.Session.ID == "" || replacement == "" {
				return failure()
			}
			rejoin := index >= 0
			if rejoin && dir != "" {
				marker := processlog.Marker(dir, "replacement", conversation)
				if os.WriteFile(marker, []byte(stubseed.Fingerprint(replacement)), 0600) != nil {
					return failure()
				}
			}
			if !(rejoin && modeIs("memory-only")) {
				session := sessionBearer{conversation, result.Session.ID, args["project"], args["role"], replacement}
				if persistBearerSession(dir, session, rejoin) != nil {
					return failure()
				}
			}
		}
		return reply(inv.Stdout, 0, e)
	}
}

func bearerSessionIndex(store *bearerStore, conversation string) int {
	for i, entry := range store.Sessions {
		if entry.ConversationRef == conversation {
			return i
		}
	}
	return -1
}

func persistBearerSession(dir string, session sessionBearer, rejoin bool) error {
	controlled := modeIs("lost-update") && rejoin && dir != ""
	conversation := session.ConversationRef
	published := processlog.Marker(dir, "published", bearerConversationB)
	err := updateBearerStore(configDir(), func(store *bearerStore) error {
		if rejoin && modeIs("pending-promote") {
			pending, err := json.Marshal(session)
			if err != nil {
				return err
			}
			store.Pending = append(store.Pending, pending)
			return nil
		}
		if i := bearerSessionIndex(store, conversation); i >= 0 {
			store.Sessions[i] = session
		} else {
			store.Sessions = append(store.Sessions, session)
		}
		if !controlled {
			return nil
		}
		other := bearerConversationA
		if conversation == bearerConversationA {
			other = bearerConversationB
		}
		if err := os.WriteFile(processlog.Marker(dir, "read", conversation), nil, 0600); err != nil {
			return err
		}
		if !bearerWaitFor(processlog.Marker(dir, "read", other)) ||
			(conversation == bearerConversationA && !bearerWaitFor(published)) {
			return errors.New("lost-update control did not reach its barrier")
		}
		return nil
	})
	if err == nil && controlled && conversation == bearerConversationB {
		return os.WriteFile(published, nil, 0600)
	}
	return err
}

func promotePendingBearer(conversation string) error {
	return updateBearerStore(configDir(), func(store *bearerStore) error {
		for i, raw := range store.Pending {
			var pending sessionBearer
			if err := json.Unmarshal(raw, &pending); err != nil {
				return err
			}
			if pending.ConversationRef == conversation {
				index := bearerSessionIndex(store, conversation)
				if index < 0 {
					return errors.New("pending replacement has no session")
				}
				store.Sessions[index] = pending
				store.Pending = append(store.Pending[:i], store.Pending[i+1:]...)
				break
			}
		}
		return nil
	})
}

func bearerWaitFor(path string) bool {
	return processlog.Wait(func() bool {
		_, err := os.Stat(path)
		return err == nil
	})
}

func bearerRequest(args map[string]string, bearer string, join bool) (envelope, int, string, error) {
	var cfg struct {
		Connect string
		Trust   string `json:"trust_root_file"`
	}
	var e envelope
	failure := errors.New("stub bearer request failed")
	raw, err := os.ReadFile(filepath.Join(configDir(), "client.json"))
	if err != nil || json.Unmarshal(raw, &cfg) != nil || !loopbackListen(cfg.Connect) {
		return e, 0, "", failure
	}
	pem, err := os.ReadFile(cfg.Trust)
	roots := x509.NewCertPool()
	if err != nil || !roots.AppendCertsFromPEM(pem) {
		return e, 0, "", failure
	}
	transport := &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots, ServerName: serverName, MinVersion: tls.VersionTLS12}}
	defer transport.CloseIdleConnections()
	client := &http.Client{
		Transport: transport, Timeout: 5 * time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	method := http.MethodGet
	path := bearerReadRoute + "?conversation_ref=" + url.QueryEscape(args["conversation"])
	var body []byte
	if join {
		method, path = http.MethodPost, bearerJoinRoute
		body, _ = json.Marshal(map[string]string{
			"conversation_ref": args["conversation"], "project": args["project"], "role": args["role"],
		})
	}
	req, err := http.NewRequest(method, "https://"+cfg.Connect+path, bytes.NewReader(body))
	if err != nil {
		return e, 0, "", failure
	}
	req.Host = serverHost
	req.Header.Set("Authorization", "Bearer "+bearer)
	if join {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return e, 0, "", failure
	}
	defer resp.Body.Close()
	var wire json.RawMessage
	e.Data = &wire
	if json.NewDecoder(resp.Body).Decode(&e) != nil {
		return e, 0, "", failure
	}
	e.Data = wire
	return e, resp.StatusCode, resp.Header.Get(bearerReplacement), nil
}
