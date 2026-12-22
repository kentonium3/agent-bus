package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// enrollRetained lists the acknowledgement attempts in the fixture's journal.
func enrollRetained(t *testing.T) []string {
	t.Helper()
	dir := filepath.Join(os.Getenv("XDG_STATE_HOME"), "agent-bus", "attempts")
	entries, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	var refs []string
	for _, entry := range entries {
		raw, err := os.ReadFile(filepath.Join(dir, entry.Name()))
		attachMust(t, err)
		var a struct{ Operation string }
		attachMust(t, json.Unmarshal(raw, &a))
		if a.Operation == "governance.acknowledge" {
			refs = append(refs, strings.TrimSuffix(entry.Name(), ".json"))
		}
	}
	return refs
}

// Risk (agent-bus#270): a refused replay that says nothing about the original
// request deletes the only record that recovers a committed session.
func TestEnrollAdvanceKeepsRecoveryRecord(t *testing.T) {
	// The first bare call defaulted to worker in the only project; D107 names that
	// default on every command it hands back.
	rerun := "agent-bus enroll advance --conversation " + attachConversation + " --project example-project --role worker"
	refuse := func(w http.ResponseWriter, refusal *contract.Refusal) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(contract.HTTPStatus(refusal.Code, 0))
		_, _ = w.Write(contract.RefusalEnvelope("governance.acknowledge", refusal))
	}
	// The next acknowledgement reply is replaced once; later ones pass.
	once := func(f *attachAcceptance, replace func(http.ResponseWriter)) {
		done := false
		f.intercept = func(w http.ResponseWriter, _ *http.Request, record attachRequest) bool {
			if record.path != acknowledgePath || done {
				return false
			}
			done = true
			replace(w)
			return true
		}
	}
	setBase := func(t *testing.T, f *attachAcceptance, base map[string]string) {
		t.Helper()
		path := filepath.Join(filepath.Dir(f.local.ConfigFile()), "bearers.json")
		raw, err := os.ReadFile(path)
		attachMust(t, err)
		var store map[string]json.RawMessage
		attachMust(t, json.Unmarshal(raw, &store))
		store["base"], err = json.Marshal(base)
		attachMust(t, err)
		raw, err = json.Marshal(store)
		attachMust(t, err)
		attachMust(t, platform.WriteAtomic(path, raw, 0600))
	}

	for _, tc := range []struct {
		name string
		code contract.Code
		// command is the exact next command; empty leaves it to the replay.
		command string
		disturb func(*testing.T, *attachAcceptance) (contract.Code, string)
		restore func(*testing.T, *attachAcceptance)
	}{
		{name: "busy", code: contract.CodeBusy, command: rerun, disturb: func(t *testing.T, f *attachAcceptance) (contract.Code, string) {
			// A busy reply without a retry delay is malformed and reads as outcome_unknown.
			once(f, func(w http.ResponseWriter) {
				w.Header().Set("Retry-After", "1")
				refuse(w, &contract.Refusal{Code: contract.CodeBusy, RetryAfter: 1})
			})
			got := runEnrollAdvance(t, f, attachConversation)
			if got.NextStep == nil {
				t.Fatalf("busy replay carried no next step: %s", got)
			}
			return got.Code, got.NextStep.Command
		}},
		{name: "interrupted_before_first_byte", code: contract.CodeInterrupted, command: rerun, disturb: func(t *testing.T, f *attachAcceptance) (contract.Code, string) {
			before := requestCount(f)
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			_, err := cli.NewClient(f.local, f.clock).EnrollAdvance(ctx, map[string]string{"conversation": attachConversation}, nil)
			refusal, ok := errors.AsType[*contract.Refusal](err)
			if !ok || requestCount(f) != before {
				t.Fatalf("interrupted run sent %d requests: %v", requestCount(f)-before, err)
			}
			return refusal.Code, refusal.Command
		}},
		{name: "unauthenticated", code: contract.CodeUnauthenticated, disturb: func(t *testing.T, f *attachAcceptance) (contract.Code, string) {
			once(f, func(w http.ResponseWriter) { refuse(w, contract.Refuse(contract.CodeUnauthenticated)) })
			return runEnrollAdvance(t, f, attachConversation).Code, ""
		}},
		{name: "another_agents_credential", code: contract.CodeNotFound, disturb: func(t *testing.T, f *attachAcceptance) (contract.Code, string) {
			const registration, other = "example-other-registration", "example-other-base"
			f.ok(f.post("identity/issue", wiringOperator, "issue-other", map[string]any{
				"bearer_sha256": wiringHash(registration), "max_registrations": 1, "expires_in_seconds": 600,
			}), 201, nil)
			f.ok(f.post("identity/register", registration, "register-other", map[string]any{
				"bearer_sha256": wiringHash(other), "machine": "example-workstation",
				"provider": "claude_code", "model": "example-model", "capabilities_declared": []string{},
			}), 201, nil)
			var base op.Principal
			attachMust(t, f.store.View(func(tx *storage.Tx) error {
				var err error
				base, err = f.h.app.Authenticator.Lookup(tx, op.Base, other)
				return err
			}))
			setBase(t, f, map[string]string{"id": base.CredentialID, "agent": base.AgentID, "bearer": other})
			return runEnrollAdvance(t, f, attachConversation).Code, ""
		}, restore: func(t *testing.T, f *attachAcceptance) {
			setBase(t, f, f.storeSeed["base"].(map[string]string))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newAttachAcceptance(t)
			f.publishRole(1, 4, false)
			shown := runEnrollAdvance(t, f, attachConversation)
			requireEnrollBoundary(t, shown, "acknowledgement")
			session := ""
			once(f, func(w http.ResponseWriter) {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte("{"))
			})
			lost := runEnrollAdvance(t, f, attachConversation, "--digest", shown.Data.Instructions.Digest)
			for _, r := range requestWindow(f, 0) {
				if r.path == acknowledgePath && r.code == contract.CodeOK {
					session = r.data.Session.ID
				}
			}
			retained := enrollRetained(t)
			if lost.Code != contract.CodeOutcomeUnknown || session == "" || len(retained) != 1 {
				t.Fatalf("acknowledgement was not committed then lost with one record (%d): %s", len(retained), lost)
			}

			before := requestCount(f)
			code, command := tc.disturb(t, f)
			if got := enrollRetained(t); len(got) != 1 || got[0] != retained[0] {
				t.Fatalf("the %s replay deleted the only record that recovers the committed session (the run returned %s)", tc.code, code)
			}
			if code != tc.code {
				t.Fatalf("disturbed replay returned %s, want %s", code, tc.code)
			}
			if tc.command != "" && command != tc.command {
				t.Fatalf("next command %q, want %q", command, tc.command)
			}
			for _, r := range requestWindow(f, before) {
				if r.path == "/v1/session/join" {
					t.Fatalf("a join was sent after the %s replay", tc.code)
				}
			}
			state, err := f.local.ReadConversation(attachConversation)
			attachMust(t, err)
			if state.Session != "" || !state.Pending || state.Intent == "" {
				t.Fatalf("the %s replay did not keep the pending bearer", tc.code)
			}
			if tc.restore != nil {
				tc.restore(t, f)
			}

			before = requestCount(f)
			recovered := runEnrollAdvance(t, f, attachConversation)
			requireEnrollBoundary(t, recovered, "channel")
			if recovered.Data.Session == nil || *recovered.Data.Session != session {
				t.Fatal("the later run did not recover the committed session")
			}
			for _, r := range requestWindow(f, before) {
				if r.path == "/v1/session/join" {
					t.Fatal("recovery sent a join")
				}
			}
			enrollAssertOne(t, f)
			if enrollSessionHash(t, f, attachConversation) != enrollJoinHash(t, f) || len(enrollRetained(t)) != 0 {
				t.Fatal("recovered session has a different bearer, or its record was not settled")
			}
		})
	}

	// Guard: a conclusive refusal still settles the attempt, and the run goes on to show the new instructions.
	t.Run("conclusive_refusal_settles_and_shows_new_instructions", func(t *testing.T) {
		f := newAttachAcceptance(t)
		f.publishRole(1, 4, false)
		shown := runEnrollAdvance(t, f, attachConversation)
		requireEnrollBoundary(t, shown, "acknowledgement")
		// The policy changes after the read, so the acknowledgement mints no session; its refusal is lost.
		// That refusal presented the new digest, so the replay of the old one gets state_conflict.
		changed, lost, newDigest := false, false, ""
		f.intercept = func(w http.ResponseWriter, _ *http.Request, record attachRequest) bool {
			if record.path == "/v1/session/join" && record.data.Intent.State == "awaiting_acknowledgement" && !changed {
				changed = true
				newDigest = f.publishRole(2, 4, false)
			}
			if record.path != acknowledgePath || lost {
				return false
			}
			lost = true
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("{"))
			return true
		}
		unknown := runEnrollAdvance(t, f, attachConversation, "--digest", shown.Data.Instructions.Digest)
		if unknown.Code != contract.CodeOutcomeUnknown || !lost || len(enrollRetained(t)) != 1 {
			t.Fatalf("uncommitted acknowledgement was not left uncertain: %s", unknown)
		}
		before := requestCount(f)
		got := runEnrollAdvance(t, f, attachConversation)
		requireEnrollBoundary(t, got, "acknowledgement")
		window := requestWindow(f, before)
		if len(window) != 2 || window[0].path != acknowledgePath || window[0].code != contract.CodeStateConflict || window[0].replay ||
			window[1].path != "/v1/session/join" || window[1].body.Pin == "" {
			t.Fatalf("run did not replay, then reread the pinned intent: %d requests", len(window))
		}
		if got.Data.Instructions == nil || got.Data.Instructions.Digest != newDigest || newDigest == shown.Data.Instructions.Digest {
			t.Fatalf("the same run did not show the new instructions: %s", got)
		}
		if len(enrollRetained(t)) != 0 {
			t.Fatal("a conclusive refusal did not settle the attempt")
		}
		requireEnrollBoundary(t, runEnrollAdvance(t, f, attachConversation, "--digest", newDigest), "channel")
	})
}
