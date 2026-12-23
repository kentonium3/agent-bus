# Deferred from seat-restart-01MAGJTN: adoption (agent-bus#338)

Moved here on 2026-12-23 by lead rulings m-kb1rtrgku9000s60w5rmab65w9 and m-4wcjfn96twgy11yjp8mem6ksw7: adoption is its own slice, agent-bus#338. The text is unchanged. This mission's acceptance does not require these, and C-005 is met by the split.

This file holds them, unchanged and outside spec.md, by lead ruling m-wh8mrvm5r9ki7xrzyxe47ta6f1 (2026-12-23).

### Deferred functional requirements

| ID | Title | User Story | Priority | Status | Delivery | No-op passable? |
|----|-------|------------|----------|--------|----------|-----------------|
| FR-004 | Adopt an existing conversation (mission seat-entry-point-01MACZKV#FR-013) | As the operator, I want `seat add --project P --role R --conversation C [--workspace W]` to make an existing unseated conversation of that project and role a terminal seat with the same session identity, writing its wake configuration and workspace approval and rotating its credential into the seat's launch profile, so that today's hand-started seats can restart through the same command. A live session is recorded and left running, and start refuses `session_live` until it stops. | Medium | Open | [build] | no — the check compares the session identity before adoption and after the first restart, and requires the old profile's credential to be refused |

FR-004 amendments of 2026-12-23 (post-plan round 1), moved here unchanged:

- **FR-004, workspace.** Adoption needs `--workspace W`, which is checked against the conversation's recorded workspace reference. A hand join records only that reference, not the path.
- **FR-004, credential (S1).** Adoption rotates the session's credential on the server in the same transaction that records the adoption. The call is operator-authenticated and proves possession of the old session credential. The new credential is returned once, marked secret in the schema, never logged and never shown in text output, and written only to the seat's launch profile. For a live adopted session, the rotation waits for the first start after its provider stops. Until then the old provider keeps access (known limit).
- **FR-004, exit proof (D2 (a)).** An adopted seat with no launch record starts only when its session is gone or retired. An away or live session refuses, with the next step `start --seat S --provider-exited`. The flag only declares that the provider has exited. It never bypasses the gone or retired check on a seat that has a launch record.

### Deferred constraints

| ID | Title | Constraint | Category | Priority | Status |
|----|-------|------------|----------|----------|--------|
| C-003 | One usable credential after adoption | After adoption, only the seat's launch profile holds a usable credential for the adopted session. The credential is moved by file and never printed. This is new security design, so a named security review checks it at the post-plan and pre-merge reviews. | Security | High | Open |

### Deferred success criteria

- **SC-003**: In the same run, a hand-joined conversation adopted with 1 command restarts with the same session identity, and its old profile's credential is refused. — [build] · no-op passable: no

### User Story 3 and adoption edge cases (moved from spec.md 2026-12-23, (amended 2026-12-23, lead m-gx98fuwuvmnb9n8vhszmrqnm8j; analysis I4))

#### User Story 3 - Adopt an existing conversation as a seat (Priority: P2)

On the seat's machine, the operator runs `agent-bus seat add --project P --role R --conversation C` for a conversation that joined by hand and has no seat. It becomes a terminal seat with the same session identity. Its credential is rotated once into the seat's launch profile, so the old profile's copy stops working. From then on `start --seat S` restarts it like any other seat.

**Why this priority**: adoption is how the hand-started seats on Office4 become real seats at the Stage B rollout. It is built after restart, so restart can ship even if adoption hits trouble.

**Independent Test**: on a scratch bus, enrol a session by hand in a conversation, stop its provider, then adopt it with `seat add --conversation C`. Run `start --seat S` and check that the session id is unchanged, that the old profile's credential is refused, and that the seat reaches enrolled.

**Acceptance Scenarios**:

1. **Given** an unseated conversation of project P and role R whose provider has stopped, **When** the operator runs `seat add --project P --role R --conversation C`, **Then** a terminal seat exists on conversation C with its workspace approved, its wake configuration written and the session bound to it. Only the seat's launch profile holds a usable credential for that session, and exactly one launch line is printed.
2. **Given** that adopted seat, **When** the operator runs `start --seat S`, **Then** it resumes with the same session id.
3. **Given** an unseated conversation whose session is live (idle or working), **When** the operator adopts it, **Then** the seat is recorded and the running provider is left alone. `start --seat S` refuses with `session_live` and names the step to take, until that provider stops.
4. **Given** a conversation of another project or role, or one already bound to a seat, **When** the operator adopts it, **Then** the command refuses with a catalogued code and changes nothing.
5. **Given** an interrupted adoption, **When** the operator runs the same command again, **Then** it completes the same seat and does not create a second one.

#### Adoption edge cases

- **Adoption of a conversation whose workspace no longer exists.** The command refuses and names the `--workspace` flag.
- **Adoption with a `--workspace` that differs from the session's approved workspace.** The command refuses with `workspace_mismatch`.
- **The old profile uses its copy after a rotate-on-adopt.** It is refused and gets the next step for credential recovery. It never gets a second live credential.
