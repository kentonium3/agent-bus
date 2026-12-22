---
work_package_id: WP02
title: Recover past an ended session
dependencies: []
requirement_refs:
- FR-011
- FR-012
- FR-013
- NFR-001
- NFR-003
- NFR-004
- C-001
- C-006
- C-007
- SC-005
planning_base_branch: fix/304-launch-cancelled-credential
merge_target_branch: fix/304-launch-cancelled-credential
branch_strategy: Planning artifacts for this mission were generated on fix/304-launch-cancelled-credential. During /spec-kitty.implement this WP may branch from a dependency-specific base, but completed changes must merge back into fix/304-launch-cancelled-credential unless the human explicitly redirects the landing branch.
subtasks:
- T008
- T009
- T010
- T011
- T012
history: []
agent_profile: implementer-ivan
authoritative_surface: internal/cli/
create_intent:
- internal/cli/ended_session_test.go
- internal/api/ended_session_acceptance_test.go
execution_mode: code_change
model: claude-fable-5-2
owned_files:
- internal/cli/enroll.go
- internal/cli/enroll_recover.go
- internal/cli/secrets.go
- internal/cli/attempts.go
- internal/cli/recovery.go
- internal/cli/ended_session_test.go
- internal/api/ended_session_acceptance_test.go
role: implementer
tags: []
tracker_refs: []
---

# Work Package Prompt: WP02 - Recover past an ended session

## ⚡ Do This First: Load Agent Profile

Use the `/spk-charter-profile-load` skill to load the agent profile named in the frontmatter, and follow its guidance before reading the rest of this prompt.

- **Profile**: `implementer-ivan`
- **Role**: `implementer`
- **Agent/tool**: `claude`

---

## Objective

agent-bus#305: a session that the bus has retired, but that is still saved on the client, blocks the recovery of a newer join. After this package, one `enroll advance` recovers the newer join's session. Freeze row: **D119**. WP01 writes the contract text.

**The security property.** A saved session that is live, or that can still resume, is never replaced. No step costs another join its only recovery record or credential.

The design follows from it: the ended session stays saved until the newer one takes its place in the same store change. Nothing is ever removed first.

## Context

Read `plan.md` section 6 with its test table, `contracts/ended-saved-session.md`, the last table of `data-model.md`, and `research.md` R11 and R12.

Names and line numbers are from agent-bus#273 at `2b41c3d8`. Find the code by name.

## Branch strategy

- Planning branch and merge target: `fix/304-launch-cancelled-credential`.
- `spec-kitty` allocates the workspace from `lanes.json`. Work only in the workspace that the implement command prints.
- Start: `spec-kitty agent action implement WP02 --agent claude --mission launch-cancelled-credential-01MAF71H`

## Rules for this work package

- The plan and the contract text are ruled. Don't redesign. If something can't be built as written, stop and report it.
- No server change. No new flag, code, schema, stored field or dependency.
- Don't change `staleJoin` in `internal/cli/join.go`, the clean-up in `internal/cli/join_over.go`, or the discard rule `unfinishedJoin` and its test `TestDiscardThatCanLoseASessionIsRefused`.
- Don't edit the contract files. WP01 owns them.
- Test first. Show each new test failing for the intended reason before the change, and quote that failure. Tests marked **guard** pass before and after.
- Order tests by events, not sleeps. The published points (`published(...)`) and `enrollDispatchGate` give the places to stop.
- On Windows a test must create client state folders with `platform.CreateOwnerOnlyDir`, not `os.MkdirAll`.
- Size: run `go test ./internal/buildgate/ -count=1` and set the `cli` row in `internal/buildgate/gates_test.go` to the measured number, with a short note. That file isn't in `owned_files`, so give the reason in the commit body. Change no other row.
- Load on this machine: `export GOMAXPROCS=8`, and prefix every suite with `nice -n 19`. Don't repeat a run without a reason.
- Read the exit code and the result line of every package before you call a run green.
- Don't edit `kitty-specs/` or `.kittify/`. Never touch the live bus, its files or any credential file.

---

## Subtask T008: The failing tests for an ended session

**Purpose**: prove the defect with the real client and server code.

**Steps**:

1. Check that `docs/design/slice-1-contracts/freeze.md` has the row `| D117 |`. If not, stop (C-001).
2. Create `internal/api/ended_session_acceptance_test.go` from this sketch. It was run: it fails on `main` and on `2b41c3d8` with `not_member`.

```go
package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestEnrollAdvanceRecoversPastARetiredSession(t *testing.T) {
	f := newAttachAcceptance(t)
	publishEnrollRoles(t, f, true)
	lose := "" // the bus handles the next request to this path, and its reply is lost
	enrollDispatchGate(t, f, func(w http.ResponseWriter, r *http.Request) {
		if lose == r.URL.Path {
			lose = ""
			f.record(httptest.NewRecorder(), r)
			_, _ = w.Write([]byte("{"))
			return
		}
		f.record(w, r)
	})
	type answer struct {
		Code    contract.Code
		Attempt string
		Data    struct {
			Intent struct{ ID string }
			Policy struct{ Digest string }
		}
	}
	run := func(args ...string) (a answer) {
		t.Helper()
		var out, errs bytes.Buffer
		cli.MainWithHandlers(append(args, "--json"), nil, &out, &errs, cli.LocalHandlers(nil, nil, nil, nil, nil, nil))
		attachMust(t, json.Unmarshal(out.Bytes(), &a))
		return a
	}
	// lostSession acknowledges a join. The bus creates the session, and the reply is lost.
	lostSession := func(joined answer) (session, attempt string) {
		t.Helper()
		lose = "/v1/governance/acknowledge"
		a := run("governance", "acknowledge", "--conversation", attachConversation,
			"--intent", joined.Data.Intent.ID, "--digest", joined.Data.Policy.Digest)
		all := requestWindow(f, 0)
		if session = all[len(all)-1].data.Session.ID; a.Code != contract.CodeOutcomeUnknown || session == "" {
			t.Fatalf("setup: the acknowledgement returned %s", a.Code)
		}
		return session, a.Attempt
	}
	join := func(role string) answer {
		return run("session", "join", "--conversation", attachConversation, "--project", wiringProject, "--role", role)
	}

	_, recordX := lostSession(join("worker"))
	f.clock.step.Add(int64(attachExpiry.SessionLeaseSeconds + attachExpiry.RetirementSeconds + 1))
	for range 2 { // X's session lapses, and then retires
		attachMust(t, f.h.app.Sweeper.Sweep(f.clock.Now()))
	}
	lose = "/v1/session/join"
	y, _ := lostSession(run("session", "join", "--attempt", join("lead").Attempt))
	if a := run("governance", "acknowledge", "--attempt", recordX); a.Code != contract.CodeOK {
		t.Fatalf("setup: X's session was not saved: %s", a.Code)
	}

	got := runEnrollAdvance(t, f, attachConversation)
	if got.Code != contract.CodeOK || got.Data.Session == nil || *got.Data.Session != y {
		t.Fatalf("enroll advance did not recover the newer join's session: %s", got.Code)
	}
}
```

3. Also assert that no acknowledgement record and no pending entry is left, and that the run sent no `session.join`.
4. Add these cases on the same fixture. Move the sequence into a helper:

   | # | Case | Expected |
   |---|---|---|
   | a | X has only lapsed (step the clock past the lease, not past the retirement) (**guard**) | `session_expired`; X stays saved |
   | b | X is live (**guard**) | `ok` with X |
   | c | X retired, no record of another join (**guard**) | `not_member`; the store is unchanged |
   | d | X retired; the replay of Y's record is refused with `choice_required`, and with `state_conflict` | the first `not_member`; X stays; 0 joins sent |
   | e | as d, with a pending entry that replaces X | the same |
   | f | X retired; the reply to the replay is lost | X and the record stay; a second run recovers Y |
   | g | Y is retired too | Y replaces X once; the run ends with `not_member` |
   | h | `--role` doesn't fit the record's join | `state_conflict` with the command without the scope; nothing sent |

   `publishText`, `publishRoles` and `heldAcknowledgement` in `internal/api/enroll_recover_acceptance_test.go` show how to get the refusals of case d.

**Validation**:
- [ ] The main test, f and g fail before the change.
- [ ] Cases a to e are compared by the whole saved store, not only by the session's ID.

---

## Subtask T009: The bound read and the replay

**Purpose**: ask the bus about exactly the saved session, then recover while it is still saved.

**Steps**, in `internal/cli/enroll.go` and `internal/cli/enroll_recover.go`:

1. Leave the first call of `enrollSession` as it is. It recovers a lost rotation, and that must stay.
2. If its result is a `not_member` that came from the bus, read the store once. Take the saved entry and the tuple from that read, bind the context to the session with `BindSession`, and repeat `wake.status` with it. Go on only if the bus answers `not_member` again. In every other case, end with the first refusal.
3. Move the record filter of `enrollRecover` into one function, so that this path, `enrollRecover` and `session leave` (T011) share it. If there is no record, end with the first refusal.
4. Take the record that `enrollRecover` would take first. If `--project` or `--role` is given and differs from the scope of that record's own pending entry, end with `state_conflict` and the command without the scope. If the entry has no scope and a flag is given, do the same.
5. Run `enrollRecover` with the ended session: its replays use the bound context and carry the ended entry and tuple to `promote`. After an `ok`, its `enrollSession` must use the context from **before** the binding, and must not start this path again.
6. If `enrollRecover` doesn't handle the run (every replay was refused), end with the first `not_member`. Don't go on to the pending-join path.

**Edge cases**:
- `errAttemptGone` keeps its meaning: `busy` with the same command.
- A record of the ended session itself returns that session. The saved entry stays, the record is settled, and the run ends with `not_member`.

**Validation**:
- [ ] A run without a saved session takes exactly the path it takes today.
- [ ] At most one replacement per run.

---

## Subtask T010: The replacement in promote

**Purpose**: the swap is one store change, and only for the session that the bus said has ended.

**Steps**, in `internal/cli/secrets.go`:

1. Carry the ended entry and tuple in the run, in a field of their own. Don't use `run.session`: `selectAcknowledgementBearer` clears it.
2. For such a run and `governance.acknowledge`, compare them **first** inside `mutateBearers`: the saved entry must exist and equal the ended entry in every field, and `st.tuple()` must equal the tuple. Otherwise return the existing `invalid`, so that the record stays. This comes before the branches for the same session, for no saved session and for a replacement.
3. If the reply's session has the ended session's ID, change no session. Drop the record's own pending entry and return without an error, so that `finish` settles the record. The ended session's credential may have been renewed since, and the old one must not come back.
4. Otherwise let the reply's session replace the ended entry with `replaceSessionIf`, with all the checks that are there today: the agent, the scope, the intent and the pending entry's own checks.
5. A run without an ended session behaves exactly as before.

`finish` then calls `dropFirstJoins` with the join's ID. It removes only that join's other records, so it needs no change. Prove it with test 3 below.

**Tests** in `internal/cli/ended_session_test.go`:

1. The saved entry is removed, or changed, while the replay is on its way: no session is added or replaced, and the record stays.
2. The record returns the ended session, with its first credential and after a renewal: the saved entry is unchanged, and the record is settled.
3. As 2, and also when the recovered session has ended too, with a record and credential of a third join: both stay.
4. The record is discarded, or the base registers again, before the replay: the saved entry stays.
5. `unauthenticated` to the first read, with a lost rotation: the rotation is recovered as today (**guard**).
6. A store of another bus, hat or trust root: nothing is replaced.

**Validation**:
- [ ] Each comparison has a test that fails when that comparison is taken out. Try it, and say so in the report.

---

## Subtask T011: The next command of session leave

**Purpose**: the refusal of `session leave` for an ended session says what helps.

**Steps**:

1. Where `finish` calls `refusedCancel`, add the same kind of function for `session.leave`. Conditions: the code is `not_member`, the data is null, the reply came from the bus, the saved entry is still the one that sent the request, and the shared filter finds a record. Then the next command is `agent-bus enroll advance --conversation <C>`.
2. It applies to a first send only. A replay returns earlier with its own `--attempt` command, and that stays.
3. Remove nothing from the store.

**Tests** in `internal/api/ended_session_acceptance_test.go`, for text and `--json`: with a record; without one (no command); a refused replay (its own command); a refusal by the client (unchanged). Then run the command that was shown, and see that it recovers Y.

---

## Subtask T012: Races, secrets and the full checks

**Steps**:

1. Scan every output of the new tests for the fixture's secrets with the existing helpers (`assertEnrollSecrets`).
2. Run once at the end: `internal/cli`, `internal/api`, `internal/wake`, `internal/buildgate`; `go vet` for Linux, Windows and macOS; `gofmt -l`; and `-race` for `internal/cli` and the new `internal/api` tests.
3. Restore the product files from the base and show that the [build] tests fail.

---

## Definition of Done

- [ ] All subtasks are done, and each is recorded with `spec-kitty agent tasks mark-status <ID> --status done --mission launch-cancelled-credential-01MAF71H`.
- [ ] Every row of the last table in `data-model.md` has a test.
- [ ] Only the five product files changed, apart from tests and the `cli` size row.
- [ ] The report lists each test with its failure before the change, or says that it is a guard.
- [ ] The report says what wasn't tested.

## Risks

- **Whose `not_member`.** Only the bus's answer to the bound read counts. A client-made refusal has the same code.
- **The order in `promote`.** If the comparison comes after the existing branches, a session can be added after another process removed the saved one.
- **The end of a refused run.** If it goes on to the pending-join path, it can open or replace a join.

## Reviewer guidance

Two reviewers: Codex and reviewer-renata on Opus. Neither may be the model that built it. Name the security property in both briefs.

Check first the three points that no plan reviewer has seen:

1. The second, bound read decides, and the first read keeps its recovery of a lost rotation.
2. `promote` compares the ended entry and tuple before every other branch.
3. The status read after the replacement uses the context from before the binding, and the path can't start again in the same run.

Then try to find a sequence in which a live or lapsed session is replaced, or a join loses its only record or credential.
