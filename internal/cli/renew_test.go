package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const renewOp = "identity.renew"

func renewOK(kind, id string) []byte {
	return wpOK(renewOp, map[string]any{"credential": map[string]string{
		"kind": kind, "id": id, "renewed_at": "2026-11-30T00:00:00.000Z",
	}})
}

func TestRenewReplay(t *testing.T) {
	for _, tc := range []struct {
		name, kind, stage string
		fallback          bool
	}{
		{name: "base lost reply", kind: "base"},
		{name: "session lost reply", kind: "session"},
		{name: "base never committed", kind: "base", fallback: true},
		{name: "session never committed", kind: "session", fallback: true},
		{name: "pending before send", kind: "base", stage: "pending", fallback: true},
		{name: "sent before reply", kind: "session", stage: "sent"},
		{name: "promoted before settlement", kind: "base", stage: "promoted"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			args := []string{"identity", "renew"}
			old, credential := "example-base", wpBase
			if tc.kind == "session" {
				args = append(args, "--conversation", wpConversation)
				old, credential = "example-session", "c-"+strings.Repeat("5", 26)
			}
			const key = "example-renew-retry-key"
			var local *Local
			var candidate string
			var firstBody []byte
			var requests int
			var replayRequests int
			replaying := false
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				requests++
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Fatal(err)
				}
				a := wpSingleAttempt(t, local)
				if r.Method != post || r.URL.Path != "/v1/identity/renew" || r.URL.RawQuery != "" ||
					r.Header.Get("Idempotency-Key") != key || key != a.Key || !bytes.Equal(a.Intent.Body, body) {
					t.Fatal("renewal did not use the durable wire request")
				}
				if firstBody == nil {
					firstBody = body
				} else if !bytes.Equal(firstBody, body) {
					t.Fatal("replay changed the original body")
				}
				st, err := local.loadBearers()
				if err != nil {
					t.Fatal(err)
				}
				if p := st.pending(a.Ref); p != nil {
					if candidate != "" && candidate != p.Bearer {
						t.Fatal("replay changed the pending bearer")
					}
					candidate = p.Bearer
				}
				wantBody := jsonValue(map[string]any{"schema_version": 1, "bearer_sha256": sha256Hex([]byte(candidate))})
				if candidate == "" || !bytes.Equal(wantBody, body) {
					t.Fatal("renewal did not durably stage the hash before sending")
				}
				auth := r.Header.Get("Authorization")
				if !replaying {
					if auth != "Bearer "+old || a.State != "recorded" {
						t.Fatal("initial write did not use the current bearer and a recorded attempt")
					}
					if tc.stage != "promoted" {
						return 0, nil
					}
					return http.StatusOK, renewOK(tc.kind, credential)
				}
				replayRequests++
				if replayRequests == 1 {
					if auth != "Bearer "+candidate {
						t.Fatal("replay did not try the pending bearer first")
					}
					if tc.fallback {
						return http.StatusUnauthorized, wpRefused(renewOp, contract.CodeUnauthenticated)
					}
				} else if !tc.fallback || auth != "Bearer "+old {
					t.Fatal("unexpected fallback request")
				}
				return http.StatusOK, renewOK(tc.kind, credential)
			})
			local = f.local
			wpSetBase(t, local, true)
			start := func() {
				exit, raw, stderr := wpMain(t, key, append(args, "--retry-key-file", "-")...)
				wpAssertRedacted(t, raw, stderr, old, candidate, key)
				if exit != 3 || !bytes.Contains(raw, []byte(`"code":"outcome_unknown"`)) {
					t.Fatalf("lost reply exit = %d", exit)
				}
			}
			if tc.stage == "" {
				start()
			} else {
				crashWP12At(t, tc.stage, start)
			}
			restart := NewLocal(local.configDir, local.stateDir)
			a := wpSingleAttempt(t, restart)
			if _, err := restart.InstallOperator(ProvisioningTuple{f.config.Origin, f.config.Hat, sha256Hex(f.ca)}, "example-operator"); err != nil {
				t.Fatal(err)
			}
			st, err := restart.loadBearers()
			if err != nil || (st.pending(a.Ref) == nil) != (tc.stage == "promoted") {
				t.Fatal("sweep removed pending state or restored a promoted candidate")
			}
			replaying = true
			before := requests
			exit, raw, stderr := wpMain(t, "", "identity", "renew", "--attempt", a.Ref)
			wpAssertRedacted(t, raw, stderr, old, candidate, key)
			wantRequests := 1
			if tc.fallback {
				wantRequests++
			}
			if exit != 0 || !bytes.Contains(raw, []byte(`"code":"ok"`)) || requests-before != wantRequests {
				t.Fatalf("replay exit = %d, sent %d requests", exit, requests-before)
			}
			st, err = restart.loadBearers()
			if err != nil || st.Base == nil || len(st.Pending) != 0 {
				t.Fatal("replay did not settle the pending entry")
			}
			if tc.kind == "base" {
				if *st.Base != (baseEntry{wpBase, wpAgent, candidate}) {
					t.Fatal("base promotion changed the wrong fields")
				}
			} else {
				session, found := st.sessionFor(wpConversation)
				if !found || session != (sessionEntry{wpConversation, "s-" + strings.Repeat("0", 26), "project", "worker", candidate, ""}) ||
					st.Base.Bearer != "example-base" {
					t.Fatal("session promotion changed the wrong fields")
				}
			}
			if _, err := os.Stat(restart.attemptFile(a.Ref)); !os.IsNotExist(err) {
				t.Fatal("successful replay left its attempt")
			}
		})
	}
}

// Risk: registering the base again deletes the pending secret of a session
// renewal whose reply was lost, so the renewed session can't be recovered.
func TestRegisterKeepsPendingSessionRenewal(t *testing.T) {
	var renewed string
	f := wpFake(t, func(r *http.Request) (int, []byte) {
		if r.URL.Path == "/v1/identity/register" {
			return http.StatusCreated, wpOK("identity.register", map[string]any{
				"agent": core.AgentView{ID: wpAgent, CapabilitiesDeclared: []string{}},
				"base":  map[string]any{"id": "c-" + strings.Repeat("6", 26), "audience": map[string]string{"origin": "example", "hat": "example"}},
			})
		}
		if renewed == "" {
			renewed = fieldString(wpBody(t, r), "bearer_sha256")
			return 0, nil
		}
		return http.StatusOK, renewOK("session", "c-"+strings.Repeat("5", 26))
	})
	wpSetBase(t, f.local, true)
	exit, raw, _ := wpMain(t, "", "identity", "renew", "--conversation", wpConversation)
	if exit != 3 {
		t.Fatalf("renewal with a lost reply returned exit %d", exit)
	}
	a := wpAttempt(t, f.local, raw)
	path := filepath.Join(t.TempDir(), "registration")
	if err := platform.WriteAtomic(path, []byte(strings.Repeat("R", 43)+"\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if exit, _, _ := wpMain(t, "", "identity", "register", "--registration-secret-file", path, "--provider", "example", "--model", "example"); exit != 0 {
		t.Fatalf("registration returned exit %d", exit)
	}
	exit, raw, stderr := wpMain(t, "", "identity", "renew", "--attempt", a.Ref)
	st, err := f.local.loadBearers()
	session, _ := st.sessionFor(wpConversation)
	if exit != 0 || err != nil || sha256Hex([]byte(session.Bearer)) != renewed {
		t.Fatalf("the renewal's new credential was lost: exit %d, load error %v", exit, err)
	}
	wpAssertRedacted(t, raw, stderr, session.Bearer, renewed)
}

func TestRenewRejectsMismatchedReply(t *testing.T) {
	for _, tc := range []struct{ name, kind, id, conversation string }{
		{name: "session gets base kind", kind: "base", id: wpBase, conversation: wpConversation},
		{name: "base gets another id", kind: "base", id: "c-" + strings.Repeat("5", 26)},
		{name: "base gets session kind", kind: "session", id: wpBase},
	} {
		t.Run(tc.name, func(t *testing.T) {
			requests := 0
			f := wpFake(t, func(*http.Request) (int, []byte) {
				requests++
				return http.StatusOK, renewOK(tc.kind, tc.id)
			})
			wpSetBase(t, f.local, true)
			before, err := f.local.loadBearers()
			if err != nil {
				t.Fatal(err)
			}
			args := []string{"identity", "renew"}
			if tc.conversation != "" {
				args = append(args, "--conversation", tc.conversation)
			}
			exit, raw, stderr := wpMain(t, "", args...)
			a := wpAttempt(t, f.local, raw)
			for i := range 2 {
				if i == 1 {
					exit, raw, stderr = wpMain(t, "", "identity", "renew", "--attempt", a.Ref)
				}
				st, err := f.local.loadBearers()
				if err != nil {
					t.Fatal(err)
				}
				oldSession, _ := before.sessionFor(wpConversation)
				session, _ := st.sessionFor(wpConversation)
				p := st.pending(a.Ref)
				if exit != 3 || requests != i+1 || !bytes.Contains(raw, []byte(`"code":"outcome_unknown"`)) ||
					st.Base == nil || *before.Base != *st.Base || oldSession != session || p == nil {
					t.Fatal("mismatched renewal was promoted or lost its pending entry")
				}
				wpAssertRedacted(t, raw, stderr, st.Base.Bearer, session.Bearer, p.Bearer, a.Key)
			}
		})
	}
}

func TestRenewMatchesExactMembers(t *testing.T) {
	other := "c-" + strings.Repeat("5", 26)
	base := &baseEntry{ID: wpBase}
	for _, tc := range []struct {
		name, data string
		session    bool
		want       bool
	}{
		{"base ID accepts", fmt.Sprintf(`{"credential":{"kind":"base","id":%q,"ID":%q}}`, wpBase, other), false, true},
		{"base ID rejects", fmt.Sprintf(`{"credential":{"kind":"base","id":%q,"ID":%q}}`, other, wpBase), false, false},
		{"session Kind accepts", `{"credential":{"kind":"session","Kind":"base"}}`, true, true},
		{"session Kind rejects", `{"credential":{"kind":"base","Kind":"session"}}`, true, false},
		{"base Credential accepts", fmt.Sprintf(`{"credential":{"kind":"base","id":%q},"Credential":{"kind":"base","id":%q}}`, wpBase, other), false, true},
		{"base Credential rejects", fmt.Sprintf(`{"credential":{"kind":"base","id":%q},"Credential":{"kind":"base","id":%q}}`, other, wpBase), false, false},
		{"session Credential accepts", `{"credential":{"kind":"session"},"Credential":{"kind":"base"}}`, true, true},
		{"session Credential rejects", `{"credential":{"kind":"base"},"Credential":{"kind":"session"}}`, true, false},
		{"missing credential", `{"Credential":{"kind":"session"}}`, true, false},
		{"non-object credential", `{"credential":[]}`, true, false},
		{"missing kind", `{"credential":{"Kind":"session"}}`, true, false},
		{"non-string kind", `{"credential":{"kind":1}}`, true, false},
		{"missing id", fmt.Sprintf(`{"credential":{"kind":"base","ID":%q}}`, wpBase), false, false},
		{"non-string id", `{"credential":{"kind":"base","id":null}}`, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			run := writeRun{store: bearerStore{Base: base}}
			if tc.session {
				run.attempt.Scope.Conversation = optionalString(wpConversation)
			}
			if got := run.matchesRenewal(Reply{Data: json.RawMessage(tc.data)}); got != tc.want {
				t.Errorf("matchesRenewal = %t, want %t", got, tc.want)
			}
		})
	}
}

func TestRenewOperatorOnlyIsForbidden(t *testing.T) {
	const key = "example-renew-retry-key"
	requests := 0
	f := wpFake(t, func(r *http.Request) (int, []byte) {
		requests++
		if r.Header.Get("Authorization") != "Bearer example-operator" {
			t.Fatal("operator-only caller did not reach the server with its bearer")
		}
		return http.StatusForbidden, wpRefused(renewOp, contract.CodeForbidden)
	})
	var stdout, stderr bytes.Buffer
	exit := Main([]string{"identity", "renew", "--retry-key-file", "-"}, strings.NewReader(key), &stdout, &stderr)
	st, err := f.local.loadBearers()
	if exit != 2 || requests != 1 || err != nil || st.Base != nil || len(st.Pending) != 0 ||
		!strings.Contains(stdout.String(), "forbidden") {
		t.Fatalf("operator renewal exit = %d, sent %d requests", exit, requests)
	}
	wpAssertRedacted(t, stdout.Bytes(), stderr.String(), "example-operator", key)
}

func TestRenewReplayStopsWithoutFallback(t *testing.T) {
	for _, changed := range []bool{false, true} {
		name := "pending bearer refused with busy"
		if changed {
			name = "stored base replaced"
		}
		t.Run(name, func(t *testing.T) {
			requests := 0
			f := wpFake(t, func(*http.Request) (int, []byte) {
				requests++
				if requests == 1 {
					return 0, nil
				}
				return http.StatusServiceUnavailable, wpRefused(renewOp, contract.CodeBusy)
			})
			wpSetBase(t, f.local, true)
			_, raw, _ := wpMain(t, "", "identity", "renew")
			a := wpAttempt(t, f.local, raw)
			wantCode, wantRequests, wantBearer := contract.CodeBusy, 2, "example-base"
			if changed {
				wantCode, wantRequests, wantBearer = contract.CodeOutcomeUnknown, 1, "example-replacement"
				if err := f.local.updateBearers(func(st *bearerStore) error {
					st.Base = &baseEntry{ID: "c-" + strings.Repeat("5", 26), Agent: wpAgent, Bearer: wantBearer}
					return nil
				}); err != nil {
					t.Fatal(err)
				}
			}
			reply, err := NewClient(f.local, nil).ReplayAttempt(t.Context(), a.Ref)
			st, loadErr := f.local.loadBearers()
			if err != nil || loadErr != nil || reply.Code != wantCode || requests != wantRequests ||
				st.Base == nil || st.Base.Bearer != wantBearer || st.pending(a.Ref) == nil {
				t.Fatalf("unexpected replay result %s after %d total requests", reply.Code, requests)
			}
		})
	}
}

func TestRenewRejectsSecretEcho(t *testing.T) {
	for _, mode := range []string{"text", "json"} {
		t.Run(mode, func(t *testing.T) {
			const key = "example-renew-retry-key"
			var local *Local
			var candidate string
			f := wpFake(t, func(*http.Request) (int, []byte) {
				a := wpSingleAttempt(t, local)
				st, err := local.loadBearers()
				if err != nil || st.pending(a.Ref) == nil {
					t.Fatal("renewal has no pending candidate before transmission")
				}
				candidate = st.pending(a.Ref).Bearer
				raw := wpOK(renewOp, map[string]any{
					"credential": map[string]string{"id": wpBase, "kind": "base", "renewed_at": "2026-11-30T00:00:00.000Z"},
					"extra":      map[string]string{"example-base": candidate + " " + key},
				})
				return http.StatusOK, bytes.ReplaceAll(raw, []byte("example-"), []byte(`\u0065xample-`))
			})
			local = f.local
			wpSetBase(t, local, true)
			args := []string{"identity", "renew", "--retry-key-file", "-"}
			if mode == "json" {
				args = append(args, "--json")
			}
			var stdout, stderr bytes.Buffer
			exit := Main(args, strings.NewReader(key), &stdout, &stderr)
			if exit != 3 || !strings.Contains(stdout.String(), "outcome_unknown") {
				t.Fatalf("renewal with a sensitive response returned %d", exit)
			}
			wpAssertRedacted(t, stdout.Bytes(), stderr.String(), "example-base", candidate, key, `\u0065xample-`)
		})
	}
}

func TestRenewRejectsSingleSecretEcho(t *testing.T) {
	const key = "123456789012345678901234567891"
	const rawOnly = "raw-only session hash"
	sessionHash := sha256Hex([]byte("example-session"))
	for _, tc := range []struct {
		name, secret string
		echo         func(string) string
	}{
		{"submitted hash", "", func(s string) string { return fmt.Sprintf("%q", s) }},
		{"held session hash", sessionHash, func(s string) string { return fmt.Sprintf("%q", s) }},
		{"hash in object key", sessionHash, func(s string) string { return fmt.Sprintf(`{"prefix-%s":true}`, s) }},
		{"escaped hash", sessionHash, func(s string) string { return fmt.Sprintf(`"\u%04x%s"`, s[0], s[1:]) }},
		// The escape consumes the hash's first digit while the raw bytes retain the full hash.
		{rawOnly, sessionHash, func(s string) string { return fmt.Sprintf(`"\u000%s"`, s) }},
		{"numeric retry key", key, func(s string) string { return s }},
		{"raw operator bearer", "example-operator", func(s string) string { return fmt.Sprintf("%q", s) }},
	} {
		for _, mode := range []string{"text", "json"} {
			t.Run(tc.name+"/"+mode, func(t *testing.T) {
				var local *Local
				var a attemptRecord
				var candidate, submittedHash, secret, echo string
				f := wpFake(t, func(r *http.Request) (int, []byte) {
					a = wpSingleAttempt(t, local)
					st, err := local.loadBearers()
					if err != nil || st.pending(a.Ref) == nil {
						t.Fatal("renewal has no pending candidate before transmission")
					}
					candidate = st.pending(a.Ref).Bearer
					submittedHash = fieldString(wpBody(t, r), "bearer_sha256")
					if submittedHash != sha256Hex([]byte(candidate)) {
						t.Fatal("request omitted the pending bearer's hash")
					}
					secret = tc.secret
					if secret == "" {
						secret = submittedHash
					}
					echo = tc.echo(secret)
					raw := wpOK(renewOp, map[string]any{
						"credential": map[string]string{"id": wpBase, "kind": "base", "renewed_at": "2026-11-30T00:00:00.000Z"},
						"extra":      json.RawMessage(echo),
					})
					if tc.name == rawOnly {
						if !bytes.Contains(raw, []byte(secret)) {
							t.Fatal("fixture omits the literal hash from the raw reply")
						}
						decoder := json.NewDecoder(bytes.NewReader(raw))
						decoder.UseNumber()
						for {
							token, err := decoder.Token()
							if err == io.EOF {
								break
							}
							if err != nil {
								t.Fatal(err)
							}
							if strings.Contains(fmt.Sprint(token), secret) {
								t.Fatal("fixture exposes the hash in a decoded token")
							}
						}
					}
					return http.StatusOK, raw
				})
				local = f.local
				wpSetBase(t, local, true)
				args := []string{"identity", "renew", "--retry-key-file", "-"}
				if mode == "json" {
					args = append(args, "--json")
				}
				var stdout, stderr bytes.Buffer
				exit := Main(args, strings.NewReader(key), &stdout, &stderr)
				if exit != 3 || !strings.Contains(stdout.String(), "outcome_unknown") {
					t.Errorf("renewal with a sensitive response returned %d", exit)
				}
				wpAssertRedacted(t, stdout.Bytes(), stderr.String(), secret, echo, candidate, submittedHash, key)
				retained, err := local.readAttempt(a.Ref)
				if err != nil || retained.State != "unknown" || retained.Key != key {
					t.Error("renewal did not retain the unknown attempt")
				}
				st, err := local.loadBearers()
				if err != nil || st.pending(a.Ref) == nil || st.pending(a.Ref).Bearer != candidate {
					t.Error("renewal did not retain the pending bearer")
				}
			})
		}
	}
}
