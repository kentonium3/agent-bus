package cli

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
)

func TestConfirmRemoveBindsPrintedPreview(t *testing.T) {
	var stderr bytes.Buffer
	run := writeRun{stderr: &stderr}
	effects := []removeEffect{{"session_record", wpSession, "will_apply"}, {"addressed_mail", wpSession, "will_keep"}}
	digest, err := contract.Canonical(effects)
	if err != nil {
		t.Fatal(err)
	}
	body := make(map[string]json.RawMessage)
	view := removeView{Effects: effects, Digest: sha256Hex(digest)}
	view.Session.ID = wpSession
	if err := run.confirmRemove(body, view, true); err != nil {
		t.Fatal(err)
	}
	if fieldString(body, "expected_effects_sha256") != sha256Hex(digest) || string(body["dry_run"]) != "false" ||
		stderr.String() != "agent-bus: session_record "+wpSession+" will_apply\nagent-bus: addressed_mail "+wpSession+" will_keep\n" {
		t.Fatal("confirmation did not bind the preview")
	}
}

func TestRemoveVerificationTLS(t *testing.T) {
	// Risk (K-8): removing a rule-retired session is an effect, so a readback
	// of retired with cause rule does not prove the removal applied.
	for _, state := range []string{"retired", "retired_by_rule", "idle", "failed", "unauthenticated", "approval_stale"} {
		t.Run(state, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			var mu sync.Mutex
			var requests int
			var key string
			session := wpSessionView(wpSession, "idle")
			delivery := "d-" + strings.Repeat("5", 26)
			effects := []removeEffect{
				{"session_record", wpSession, "will_apply"},
				{"access", wpSession, "will_apply"},
				{"addressed_mail", wpSession, "will_keep"},
				{"work_claim", delivery, "will_apply"},
			}
			canonical, err := contract.Canonical(effects)
			if err != nil {
				t.Fatal(err)
			}
			digest := sha256Hex(canonical)
			f := startTLSFixture(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				mu.Lock()
				defer mu.Unlock()
				requests++
				if r.Header.Get("Authorization") != "Bearer example-operator" {
					t.Error("remove request chose wrong bearer")
				}
				switch requests {
				case 1, 2:
					body := wpBody(t, r)
					if r.URL.Path != "/v1/session/remove" || r.Header.Get("Idempotency-Key") != "" ||
						string(body["dry_run"]) != "true" || body["expected_effects_sha256"] != nil {
						t.Error("preview was keyed or bound to a prior preview")
					}
					w.Write(wpOK("session.remove", map[string]any{"session": session, "effects": effects, "effects_sha256": digest}))
				case 3, 5:
					body := wpBody(t, r)
					token := r.Header.Get("Idempotency-Key")
					if fieldString(body, "expected_effects_sha256") != digest || string(body["dry_run"]) != "false" ||
						token == "" || requests == 5 && token != key {
						t.Error("keyed removal did not use retained intent")
					}
					if state == "approval_stale" {
						w.WriteHeader(409)
						w.Write(wpRefused("session.remove", contract.CodeApprovalStale))
						return
					}
					if requests == 5 {
						w.Write(wpOK("session.remove", map[string]any{"session": wpSessionView(wpSession, "retired"), "effects": effects}))
						return
					}
					key = token
					conn, _, err := w.(http.Hijacker).Hijack()
					if err != nil {
						t.Error(err)
					} else {
						conn.Close()
					}
				case 4:
					if r.URL.Path != "/v1/session/status" || r.URL.Query().Get("session") != wpSession ||
						r.URL.Query().Get("include_departed") != "true" || r.URL.Query().Get("project") != "project" {
						t.Error("status request did not verify the exact removal target")
					}
					switch state {
					case "unauthenticated":
						w.WriteHeader(http.StatusUnauthorized)
						_, _ = w.Write(wpRefused("session.status", contract.CodeUnauthenticated))
					case "failed":
						w.WriteHeader(http.StatusInternalServerError)
					default:
						view := wpSessionView(wpSession, state)
						if cause, retired := map[string]string{"retired": "deliberate", "retired_by_rule": "rule"}[state]; retired {
							view.State, view.Retirement = "retired", &core.SessionRetirement{Cause: cause, At: "example"}
						}
						w.Write(wpOK("session.status", map[string]any{"sessions": []core.SessionView{view}}))
					}
				default:
					t.Error("unexpected server request")
				}
			}))
			count := func() int {
				mu.Lock()
				defer mu.Unlock()
				return requests
			}
			args := []string{"session", "remove", "--session", wpSession}
			if exit, _, _ := wpMain(t, "", args...); exit != 2 || count() != 0 {
				t.Fatal("unconfirmed removal used transport")
			}
			if exit, _, stderr := wpMain(t, "", append(args, "--dry-run")...); exit != 0 || count() != 1 || stderr != "" {
				t.Fatal("dry run did not return one unkeyed preview")
			}
			exit, raw, stderr := wpMain(t, "", append(args, "--confirm")...)
			if state == "approval_stale" {
				if exit != 2 || count() != 3 || !bytes.Equal(bytes.TrimSpace(raw), wpRefused("session.remove", contract.CodeApprovalStale)) {
					t.Fatal("approval stale refusal was changed")
				}
				return
			}
			a := wpAttempt(t, f.local, raw)
			wpAssertRedacted(t, raw, stderr, a.Key, "example-operator")
			if exit != 3 || count() != 4 || a.State != "unknown" || strings.Count(stderr, "\n") != len(effects) {
				t.Fatal("lost removal reply did not report effects and retain its attempt")
			}
			var env struct{ Data removeView }
			if err := json.Unmarshal(raw, &env); err != nil || len(env.Data.Effects) != len(effects) {
				t.Fatal("missing removal effects")
			}
			for i, effect := range env.Data.Effects {
				want := "unknown"
				if state == "retired" && i == 0 {
					want = "applied"
				} else if state == "retired" && i == 2 {
					want = "kept"
				}
				if effect.Result != want || effect.Kind != effects[i].Kind || effect.Target != effects[i].Target {
					t.Errorf("unexpected effect at position %d", i)
				}
			}
			if exit, _, _ := wpMain(t, "", "session", "remove", "--attempt", a.Ref); exit != 0 || count() != 5 {
				t.Fatal("replay did not settle without a second preview")
			}
		})
	}
}
