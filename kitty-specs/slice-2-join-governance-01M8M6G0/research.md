# Research: Slice 2 join and governance complete

Sources: phase-5 brief; program charter §3, §5, §6, §8; `docs/design/slice-plan.md` (Slice 2,
Sequence, Slice 5); `docs/design/target-design.md` (components, command catalogue, size
estimate); `docs/design/state-machines.md` (Join flow, Session); `docs/design/data-model.md`
(Store layout, Record families, Durability, M12); `docs/design/contract-standard.md`
(Versioning); the slice-1 contract package on `main` and in mission A's lane-o (CR-1 to CR-7,
214 vectors); agent-bus#12 (see #6 and #8 for context).

## R1. Where the slice-2 contracts live

- **Decision**: extend `docs/design/slice-1-contracts` in place.
- **Rationale**: the runner, `validate`, the gates (frozen ids, freeze, links, scope) and the
  CI vector job all name that package; slice 2 supersedes vectors inside it.
- **Alternatives**: a `slice-2-contracts` package like slice 4's. Rejected: slice 4's is a
  full snapshot of every shared schema and fixture, and would need new gates, CI steps and a
  `TestRealPackages` entry.

## R2. Superseded vectors

- **Decision**: retire `gov-publish-second`, `gov-publish-key-reuse` and `st-newer-format`;
  add positive replacements under new ids; record each in `freeze.md`; edit the frozen-id
  list in the same WP.
- **Rationale**: `gov-publish-second` is the package's only `SLICE-LIMIT` vector;
  `gov-publish-key-reuse` step 0 expects `unsupported` and relies on it reserving no key, so
  it must be rewritten (XV-27); `st-newer-format` uses format 2, which becomes current.
  Retiring rather than editing in place keeps "still passing" countable.
- **Kept**: `msg-operator-handoff` (already the D6-L-10 handoff; its label text names slice 1
  and stays as frozen text), `join-bad-params` (`scope_not_found` fallback),
  `st-older-format` (format 0 stays unmigratable).
- **Alternatives**: edit vectors in place under their old ids. Rejected: a changed
  expectation under an unchanged id hides the supersession from the frozen-id gate.

## R3. Store format 2 belongs to slice 2

- **Decision**: slice 2 ships format 2 and the minimal offline migrator with the
  pre-migration snapshot.
- **Rationale**: binding ARCH-12 (slice plan, Sequence): whichever slice first changes a
  persisted format ships it. Slice 2 adds intent states, acknowledgement scopes and three
  families. The slice-5 section's "first store migration, format 2" is plan level and
  predates the ordering; the lead orders slice 2 first.
- **Consequence**: slice 5 uses format 3 for its own change; the lead tells worker B.
- **Alternatives**: avoid a format bump by only adding families. Rejected: strict reopen and
  closed record schemas mean an older binary would misread a newer store; the contract
  standard requires every persisted change to ship with a migration.

## R4. Republication and the acknowledgement gate

- **Decision**: one transaction writes the revision, marks affected acknowledgements stale
  (membership) and commits one `instruction_changed` system message per affected live session
  (messaging). Gated writes: `message send`, `message reply`, `work assign`, `work begin`,
  `work finish`. Code `acknowledgement_required`: refused, exit 2, HTTP 409, owner
  `membership`, next step "Inspect the current instructions, then acknowledge them with
  `agent-bus governance acknowledge`" (target design, codes).
- **Rationale**: state machines, Session (project acknowledgement); agent-bus#12 item 6.
- **Alternatives**: mark stale lazily at the next request. Rejected: the system message must
  be sent at publish, and lazy marking splits the policy change from its effect.

## R5. Join flow additions

- **Decision**: `offered` and `choosing_workspace` as in the state machines; `session cancel`
  from every non-terminal state, `offered` included (decision `offered_cancel`); workspace
  approval recorded by `governance` as an approval of kind workspace mapping bound to one
  intent (no separate mapping record, as in the data model).
- **Open detail for WP01**: how a workspace is identified in the request (a clone path is
  local; the contract carries an opaque workspace reference minted by the client, never a
  machine path in public vectors).

## R6. Lockouts

- **Decision (provisional, deferred to the lead)**: per subject hash, 5 failures within 15
  minutes lock for 15 minutes; checked before credential verification; `busy` with
  `retry_after_seconds`, identical for known and unknown credentials (contract standard,
  credentials).
- **Rationale**: no input states values; the lean default lets WP01 draft the contract.

## R7. Size

- **Finding**: on mission A's lane-o, `storage` is 1,151 of its 1,160 high estimate and `cli`
  3,026 of 3,200. Slice 2's migrator and nine commands push both over (plan, Size budget).
- **Disposition**: reported to the lead before WP06 and WP11 (phase-5 brief: "If one won't
  fit, stop and report it").

## R8. Harness

- **Finding**: the runner takes the package as an argument; existing actions (`store_write`
  with `raw_text`, `set_time`, `read_file`, CLI steps) cover the planned vectors.
- **Decision**: no harness WP unless a vector WP finds a gap.

## Supply-chain check

No dependency is added, upgraded or removed (NFR-005), so DIRECTIVE_051 has no control to
apply and no adversarial-squad pass is required.
