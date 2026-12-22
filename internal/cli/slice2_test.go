package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

type slice2Case struct {
	operation, args, method, path string
	conversation, body, query     string
	bearer                        bearerKind
	authorization, helpOption     string
	result                        string
	export                        string
}

func (tc slice2Case) arguments(t *testing.T) []string {
	t.Helper()
	args := strings.Fields(tc.args)
	if tc.export != "" {
		path := filepath.Join(t.TempDir(), "program export.json")
		if err := os.WriteFile(path, []byte(tc.export), 0600); err != nil {
			t.Fatal(err)
		}
		args = append(args, "--export-file", path)
	}
	return args
}

func slice2Cases() []slice2Case {
	intent := `{"id":"` + wpIntent + `","scope":null,"deadline":"2026-11-30T00:00:00.000Z","launch_id":null,`
	digest := strings.Repeat("0", 64)
	program := `{"id":"example","projects":["project"],"directives":["Example instruction."],"digest":"` + digest + `","revision":1}`
	export := `{"directives":["Example instruction."],"program":"example","projects":["project"],"schema_version":1}`
	return []slice2Case{
		{
			operation: "session.offer", method: post, path: "/v1/session/offer",
			args:   "session offer --conversation " + wpConversation + " --selection handle_A-1 --project project --role worker",
			body:   `{"project":"project","role":"worker","schema_version":1,"selection":"handle_A-1"}`,
			bearer: sessionOrOperatorBearer, authorization: "Bearer example-session", conversation: wpConversation,
			helpOption: "--selection HANDLE (required)",
			result:     `{"intent":` + intent + `"state":"offered"},"choices":[]}`,
		},
		{
			operation: "session.cancel", method: post, path: "/v1/session/cancel",
			args:   "session cancel --intent " + wpIntent,
			body:   `{"intent":"` + wpIntent + `","schema_version":1}`,
			bearer: baseBearer, authorization: "Bearer example-base",
			helpOption: "--intent J (required)",
			result:     `{"intent":` + intent + `"state":"cancelled"}}`,
		},
		{
			operation: "governance.inspect", method: get, path: "/v1/governance/inspect",
			args:   "governance inspect --project project --role worker --scope program:example --base " + wpBase,
			query:  "base=" + wpBase + "&project=project&role=worker&scope=program%3Aexample",
			bearer: sessionOrOperatorBearer, authorization: "Bearer example-operator",
			helpOption: "--base C",
			result:     `{"project":"project","role":"worker","scope":"program:example","digest":"` + digest + `","directives":[],"grants":[]}`,
		},
		{
			operation: "governance.status", method: get, path: "/v1/governance/status",
			args: "governance status --conversation " + wpConversation + " --project project", query: "project=project",
			bearer: sessionOrOperatorBearer, authorization: "Bearer example-session", conversation: wpConversation,
			helpOption: "--project P",
			result:     `{"project":"project","revision":1,"project_digest":"` + digest + `","sessions":[]}`,
		},
		{
			operation: "program.configure", method: post, path: "/v1/program/configure",
			args: "program configure", export: export, body: export,
			bearer: operatorBearer, authorization: "Bearer example-operator",
			helpOption: "--export-file F (required)",
			result:     `{"program":` + program + `}`,
		},
		{
			operation: "program.status", method: get, path: "/v1/program/status",
			args: "program status --conversation " + wpConversation + " --program example", query: "program=example",
			bearer: sessionOrOperatorBearer, authorization: "Bearer example-session", conversation: wpConversation,
			helpOption: "--program P (required)",
			result:     `{"program":` + program + `,"sessions":[]}`,
		},
		{
			operation: "identity.list", method: get, path: "/v1/identity/list",
			args: "identity list", bearer: operatorBearer, authorization: "Bearer example-operator",
			helpOption: "--root P",
			result:     `{"credentials":[]}`,
		},
	}
}

func TestSlice2Commands(t *testing.T) {
	for _, tc := range slice2Cases() {
		t.Run(tc.operation, func(t *testing.T) {
			var requests int
			result := contract.Result{Code: contract.CodeOK, Data: json.RawMessage(tc.result)}
			if tc.method == get {
				result.Scope = &contract.Scope{Origin: configFixture().Origin}
				if strings.HasPrefix(tc.operation, "governance.") {
					result.Scope.Project = "project"
				}
			}
			success := contract.Envelope(tc.operation, result)
			const key = "example-key-for-retry"
			fixture := wpFake(t, func(r *http.Request) (int, []byte) {
				requests++
				body, err := io.ReadAll(r.Body)
				if err != nil {
					t.Fatal(err)
				}
				if r.Method != tc.method || r.URL.Path != tc.path || r.URL.RawQuery != tc.query || string(body) != tc.body {
					t.Errorf("unexpected request: %s %s, body %s", r.Method, r.URL, body)
				}
				if r.Header.Get("Authorization") != tc.authorization {
					t.Error("unexpected bearer")
				}
				if tc.method == post {
					if r.Header.Get("Idempotency-Key") != key {
						t.Error("write did not use the supplied retry key")
					}
					if requests == 1 {
						return 0, nil // The write arrived, but the reply was lost.
					}
				} else if r.Header.Get("Idempotency-Key") != "" {
					t.Error("read sent a retry key")
				}
				return 200, success
			})
			previousReadDial := readDial
			readDial = writeDial
			t.Cleanup(func() { readDial = previousReadDial })
			if tc.bearer == baseBearer {
				if err := fixture.local.updateBearers(func(st *bearerStore) error {
					st.Base = &baseEntry{ID: wpBase, Agent: wpAgent, Bearer: "example-base"}
					return nil
				}); err != nil {
					t.Fatal(err)
				}
			}

			command := strings.Split(tc.operation, ".")
			var help bytes.Buffer
			if exit := Main(append(command, "--help"), nil, &help, io.Discard); exit != 0 ||
				!strings.Contains(help.String(), "Usage: agent-bus "+strings.Join(command, " ")) ||
				!strings.Contains(help.String(), tc.helpOption) {
				t.Fatalf("help exit %d, output %q", exit, help.String())
			}
			args := tc.arguments(t)
			wantRequests := 1
			var exit int
			var raw []byte
			if tc.method == post || tc.operation == "program.status" {
				missingOption := slices.Clone(args[:len(args)-2])
				if exit, raw, _ := wpMain(t, "", missingOption...); exit != 2 ||
					!bytes.Contains(raw, []byte(`"code":"usage_invalid"`)) || requests != 0 {
					t.Fatalf("missing required option: exit %d, requests %d, reply %s", exit, requests, raw)
				}
			}
			if tc.method == post {
				exit, raw, _ = wpMain(t, key+"\n", append(args, "--retry-key-file", "-")...)
				if exit != 3 || !bytes.Contains(raw, []byte(`"code":"outcome_unknown"`)) || requests != 1 {
					t.Fatalf("lost reply: exit %d, requests %d, reply %s", exit, requests, raw)
				}
				attempt := wpAttempt(t, fixture.local, raw)
				exit, raw, _ = wpMain(t, "", append(command, "--attempt", attempt.Ref)...)
				wantRequests = 2
			} else {
				exit, raw, _ = wpMain(t, "", args...)
			}
			if exit != 0 || !bytes.Equal(bytes.TrimSpace(raw), success) || requests != wantRequests {
				t.Fatalf("exit %d, requests %d, reply %s", exit, requests, raw)
			}
		})
	}
}

func TestSlice2MessageSendAcknowledgementRequired(t *testing.T) {
	var requests int
	refusal := wpRefused("message.send", contract.CodeAcknowledgementRequired)
	wpFake(t, func(r *http.Request) (int, []byte) {
		requests++
		if r.Method != post || r.URL.Path != "/v1/message/send" || r.Header.Get("Idempotency-Key") == "" {
			t.Error("expected a keyed message send")
		}
		return http.StatusConflict, refusal
	})
	exit, raw, stderr := wpMain(t, "example message", "message", "send", "--conversation", wpConversation,
		"--kind", "question", "--to", wpSession, "--body-file", "-")
	if exit != 2 || requests != 1 || !bytes.Equal(bytes.TrimSpace(raw), refusal) || stderr != "" {
		t.Fatalf("exit %d, requests %d, reply %s, stderr %s", exit, requests, raw, stderr)
	}
}

func TestDisplayedMembershipCommands(t *testing.T) {
	for _, tc := range []struct {
		args, operation, bearer, member, value string
	}{
		{"agent-bus session join --conversation " + wpConversation + " --project project --role worker --from-intent " + wpIntent + " --choice accept_offer",
			"session.join", "example-base", "choice", "accept_offer"},
		{"agent-bus session join --conversation " + wpConversation + " --project project --role worker --from-intent " + wpIntent + " --choice decline_offer",
			"session.join", "example-base", "choice", "decline_offer"},
		{"agent-bus project configure --project project --approve-workspace " + wpIntent,
			"project.configure", "example-operator", "action", "approve_workspace"},
	} {
		t.Run(tc.value, func(t *testing.T) {
			var requests int
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				requests++
				body := wpBody(t, r)
				if r.Method != post || r.URL.Path != "/v1/"+strings.ReplaceAll(tc.operation, ".", "/") ||
					r.Header.Get("Authorization") != "Bearer "+tc.bearer || fieldString(body, tc.member) != tc.value {
					t.Error("displayed command sent the wrong request")
				}
				if tc.operation == "session.join" {
					if fieldString(body, "from_intent") != wpIntent || fieldString(body, "conversation_ref") != wpConversation ||
						fieldString(body, "workspace_ref") == "" || fieldString(body, "project") != "project" || fieldString(body, "role") != "worker" {
						t.Error("offer answer lost its intent, conversation, workspace or offered scope")
					}
				} else if fieldString(body, "intent") != wpIntent || fieldString(body, "project") != "project" {
					t.Error("workspace approval lost its intent or project")
				}
				return 409, wpRefused(tc.operation, contract.CodeStateConflict)
			})
			wpSetBase(t, f.local, false)
			exit, raw, _ := wpMain(t, "", strings.Fields(tc.args)[1:]...)
			if exit != 2 || requests != 1 || !bytes.Contains(raw, []byte(`"code":"state_conflict"`)) {
				t.Fatalf("exit %d, requests %d, reply %s", exit, requests, raw)
			}
		})
	}
}

func TestLiveSessionAcknowledgesRepublishedGovernance(t *testing.T) {
	for _, scope := range []string{"project", "program:example"} {
		t.Run(scope, func(t *testing.T) {
			digest := strings.Repeat("a", 64)
			program := scope != "project"
			standing := "stale"
			var ackKey string
			f := wpFake(t, func(r *http.Request) (int, []byte) {
				if r.Header.Get("Authorization") != "Bearer example-session" {
					t.Error("live operation used the wrong bearer")
				}
				switch r.URL.Path {
				case "/v1/governance/inspect":
					if r.URL.Query().Get("scope") != scope {
						t.Error("inspect selected the wrong scope")
					}
					return 200, wpOK("governance.inspect", map[string]any{"project": "project", "role": "worker",
						"scope": scope, "digest": digest, "directives": []string{"Republished instructions."}, "grants": []string{}})
				case "/v1/governance/acknowledge":
					body := wpBody(t, r)
					if body["intent"] != nil || fieldString(body, "digest") != digest ||
						program && fieldString(body, "scope") != scope || !program && body["scope"] != nil {
						t.Error("unexpected live acknowledgement body")
					}
					key := r.Header.Get("Idempotency-Key")
					if key == "" || ackKey != "" && ackKey != key {
						t.Error("acknowledgement lost its retry key")
					}
					standing = "current"
					if program && ackKey == "" {
						ackKey = key
						return 0, nil
					}
					return 200, wpOK("governance.acknowledge", map[string]string{"scope": scope, "digest": digest,
						"state": standing, "acknowledged_at": "2026-11-30T00:00:00.000Z"})
				case "/v1/message/send":
					if standing == "stale" {
						return 409, wpRefused("message.send", contract.CodeAcknowledgementRequired)
					}
					return 201, wpOK("message.send", map[string]any{
						"message": map[string]any{"id": "m-" + strings.Repeat("0", 26), "sequence": 1,
							"conversation": wpConversation, "kind": "question", "to": []string{wpSession},
							"sender":  map[string]string{"kind": "session", "agent": wpAgent, "session": wpSession, "role": "worker"},
							"subject": nil, "body": "example message", "reply_to": nil, "outcome": nil, "work_ref": nil, "alert": nil,
							"created_at": "2026-11-30T00:00:00.000Z"},
						"deliveries": []any{},
					})
				}
				t.Error("unexpected operation")
				return 500, nil
			})
			previousReadDial := readDial
			readDial = writeDial
			t.Cleanup(func() { readDial = previousReadDial })
			if program {
				wpSetBase(t, f.local, true)
				if err := f.local.updateBearers(func(st *bearerStore) error {
					st.Pending = []pendingEntry{{Attempt: "unusedjoin", Kind: "session", Intent: &wpIntent,
						ConversationRef: optionalString(wpConversation), Bearer: "example-pending"}}
					return nil
				}); err != nil {
					t.Fatal(err)
				}
			}
			before, err := f.local.loadBearers()
			if err != nil {
				t.Fatal(err)
			}
			send := []string{"message", "send", "--conversation", wpConversation, "--kind", "question", "--to", wpSession, "--body-file", "-"}
			if exit, raw, _ := wpMain(t, "example message", send...); exit != 2 ||
				!bytes.Contains(raw, []byte(`"code":"acknowledgement_required"`)) {
				t.Fatalf("stale send: exit %d, reply %s", exit, raw)
			}
			exit, raw, _ := wpMain(t, "", "governance", "inspect", "--conversation", wpConversation, "--scope", scope)
			var inspected struct{ Data struct{ Digest string } }
			if exit != 0 || json.Unmarshal(raw, &inspected) != nil || inspected.Data.Digest != digest {
				t.Fatalf("inspect: exit %d, reply %s", exit, raw)
			}
			args := []string{"governance", "acknowledge", "--conversation", wpConversation, "--digest", inspected.Data.Digest}
			if program {
				args = append(args, "--scope", scope, "--channel-nonce", strings.Repeat("N", 43))
			}
			exit, raw, _ = wpMain(t, "", args...)
			if program {
				if exit != 3 || !bytes.Contains(raw, []byte(`"code":"outcome_unknown"`)) {
					t.Fatalf("lost acknowledgement: exit %d, reply %s", exit, raw)
				}
				attempt := wpAttempt(t, f.local, raw)
				if attempt.Scope.Session == nil || *attempt.Scope.Session != before.Sessions[0].Session {
					t.Fatal("live attempt did not retain the session binding")
				}
				exit, raw, _ = wpMain(t, "", "governance", "acknowledge", "--attempt", attempt.Ref)
			}
			if exit != 0 || !bytes.Contains(raw, []byte(`"state":"current"`)) {
				t.Fatalf("acknowledge: exit %d, reply %s", exit, raw)
			}
			if exit, raw, _ := wpMain(t, "example message", send...); exit != 0 {
				t.Fatalf("send with current standing: exit %d, reply %s", exit, raw)
			}
			after, err := f.local.loadBearers()
			if err != nil || !bytes.Equal(jsonValue(before), jsonValue(after)) {
				t.Fatal("live acknowledgement changed stored bearers")
			}
			found := false
			err = f.local.CompareNonce(wpConversation, func(string) string { found = true; return "stale" })
			if found || err != nil {
				t.Fatalf("live acknowledgement published a join nonce: found %v, error %v", found, err)
			}
		})
	}
}
