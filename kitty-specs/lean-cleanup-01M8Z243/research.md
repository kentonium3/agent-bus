# Research: Lean cleanup after the 125 sweep

The decisions use the lead-approved scope in [spec.md](spec.md), the two issue #136 lenses, and the current mission source. The mission branch has the same production tree as the sweep baseline `7b623ecc`.

## FR-007 · Shape constructors

**Decision** — Place the patterned-string and required-member constructors beside `Shape` and `Member` in `internal/contract/api.go`. Replace each of the nine local copies, including storage's `member` and manager's `textPattern`.

**Rationale** — All nine packages already import contract. Each patterned-string invocation constructs a fresh `Shape` and compiles the caller's regexp. The member constructor copies the name and pointer with `Required: true`. Call-site order, versions, and mutating callers retain their existing semantics. The contract gate has 11 measured lines available before these changes and the estimate allocates eight. WP1 adds zero contract headroom. Measure the formatted WP2 constructors with the existing contract cap in force. Update the direct storage test callers with the constructors as listed in [IC-02](plan.md#ic-02--contract-constructors-and-wake-schema-definitions).

**Alternatives** — A separate shapes package adds dependency edges and puts constructors away from their types. Caching shape values would introduce shared mutable objects. Reuse at the constructor boundary has the smallest effect on callers.

## FR-008 · Wake common schema definitions

**Decision** — Add a narrowly scoped raw-definition reader in `cli/shapes.go` using the existing `readSchema` path and `map[string]json.RawMessage`. Wake uses this reader for the common URN prefix and keeps its local non-common entries. Preserve the original definition names, raw numeric literals, and independent traversal and bundling for each descriptor.

**Rationale** — The common document is already embedded. Keeping raw messages avoids the CLI's lossy result-shape projection and lets wake's existing decoder use `UseNumber`. The wake package already imports CLI. The product import gate currently permits the embedded schema import from CLI and contract, while wake's allowlist is CLI, launcher and contract. Retain the resource comparison against the contract in `TestToolSchemaDefinitionsMatchContracts`, adapting the test to the resolved common definitions if lookup is split across maps. Keep `TestToolDescriptors` as the standalone consumer check. The embed has 63 definitions and wake currently copies 50. A resource comparison or standalone compilation can pass even with extra bundled definitions. Capture both bundled schemas for every descriptor before the move and compare the reachable definitions, numeric values and rewritten references after it. Update `TestToolSchemaDefinitionsMatchContracts` with the lookup change.

**Alternatives** — A direct wake import of the embed would need an import gate change. Putting the reader in contract uses the same narrow headroom as the shape constructors. Shipping another generated literal or using an on-disk checkout would add a second copy or a runtime filesystem dependency.

## FR-009 · Membership lease renewal

**Decision** — Use one internal renewal sequence for live lookup, lease window, optional presence change, prewrite idle timestamp, deadline assignment, save, deadline-index replacement and post-commit idle tracking. Select the existing read-preserving writer and indexed activity writer explicitly by renewal mode. Preserve the original setter and return ordering.

**Rationale** — `RenewRead` and `Activity` already share part of the logic. The original `UpdatedAt` supplies the timestamp when remaining idle. Entering idle uses the activity time, leaving idle clears bookkeeping, and `OnCommitted` waits for durable commit. Activity can have nil presence and still uses its normal indexed save, so mode cannot be inferred from a nil presence operand.

**Alternatives** — Sharing only deadline formatting leaves the duplicated idle and post-commit paths. One common save would change read attribution or the activity path's index behavior.

## FR-010 · Membership record reads

**Decision** — Keep a private typed point-read function over the existing membership bucket. Return the decoded value, original found flag, and error. Decode only on a found lookup without error.

**Rationale** — `json.Unmarshal` can populate fields before reporting a type error. The shared sequence preserves that value and lets each consumer handle absence and errors as it does now. Pin all three results on the baseline with a found session row that returns a partially populated record and a decode error. A scan has different key/body checks and retains its own implementation.

**Alternatives** — A storage-wide abstraction would broaden the API for a membership-only change. A two-result API or uniform missing-row error would collapse states that current callers distinguish.

## FR-012 · Bounded manifest loading

**Decision** — Share the capped reader and the manifest decode/host-artifact selection stage inside install. Keep raw pin comparison between these stages in the source path. Keep repair's physical pointer resolution and evidence checks around the same primitives.

**Rationale** — `loadRelease` rejects an absent or malformed pin before constructing/opening a source and checks the original bytes before decode. A read error maps to source unreachable and overflow maps to release invalid. Repair uses the confined, verified file open, derives a release ID from the raw digest, and verifies the staged files. It reports failure through its existing evidence boolean. Both defer close and ignore close errors at this call site. The existing evidence fixtures fail before reaching the release-ID or staged-byte comparisons. Use the physical current pointer as the sole evidence, verify acceptance first and vary the derived ID and staged bytes independently.

**Alternatives** — Routing repair through `loadRelease` would mix pin/refusal policy with local install evidence. Combining bounded read and decode in one unconditional step would move source's trust check after decoding.

## FR-013 through FR-015 · Lock wrappers, owner reads and store probes

**Decision** — Place the common lock wrappers in platform under `unix || windows`, and use a platform-owned whole-file reader built on `OpenOwnerOnly`. Place the nonwaiting acquire-and-release store probe beside `storage.LockRoot`.

**Rationale** — The mechanical wrappers are identical across the two target files. Their OS-specific implementations retain Unix EINTR retry and close-based unlock, Windows lock/unlock and joined release errors, and read-only shared opens. The owner reader keeps deferred-close handling. At call sites, service readiness requires contention after correlated readiness evidence, quiescence requires a successful probe, and install interprets contention and file existence in context. The shared probe returns the complete error, including release errors. Exercise the public `LockWithin` shared-reader path and run the existing migration-report shared-reader case. WP1 adds zero platform headroom beyond the baseline 19 lines. Land FR-013 before FR-014 and measure both formatted results against the existing cap. Move the direct CLI and install test readers with FR-014.

**Alternatives** — An untagged wrapper would widen the build surface. A shared native locking implementation would combine distinct OS primitives. Putting lock-file existence policy or result/refusal mapping inside the storage probe would merge caller rules.

## Other install consolidations

- **FR-011** — Extend the existing initial start/register check to return the checked pointer and record for verify. This preserves the existing refusal parameter and verify's distinct post-probe rereads. Change the journal and pointer record independently during the live probe and check that each post-probe refusal wins over a deferred live error. Repeating the full initial verification after probing would alter its observation sequence.
- **FR-018** — Keep the canonical digest helper in install and accept the caller's original typed plan, constructed map or raw JSON. Moving it to contract would consume scarce contract headroom and generalize a helper used only by install. Re-encoding parsed removal replay data could change the approval input. The existing rollback and removal round trips can accept a digest change on both sides. Fix the expected rollback digests for `install_root` and both controller variants, and replay the baseline removal journal with its original raw plan and recorded digest.
- **FR-023** — Share the decoded ID-and-validity predicate only. A shared decode-and-recover function would obscure the difference between history's decode recovery, its fatal invalid-record path, and repair's skip. Characterize both a strictly decodable, valid journal under the wrong filename and a strictly decodable journal that fails `valid()`. History returns `os.ErrInvalid` and repair continues scanning for valid evidence.
- **FR-016** — Characterize both production dispatch keys via `install.Handlers()`. The direct controller test cannot detect a missing or misbound entry.
- **FR-020–022** — Pin the literal relative operand's digest, the original live inspection error when fallback hashing fails, and rollback's interruption on each pointer/record read failure. Those cases complement the existing absolute-root, successful-hash and pointer-swap tests.

## Post-plan evidence and size limits

The review against `c25d7df` was static and confirmed the 39,166-line baseline and the allowed wake → CLI → embedded schema dependency. WP1's snapshot and bearer pins need failing operations at the actual write and mutation boundaries. A later checkpoint failure or a successful callback cannot demonstrate preservation of the writer error with metadata and sequence, or of stored bearer bytes after a callback error. Use the [per-WP cases](plan.md#implementation-concern-map) on the baseline and commit them green before the associated refactor.

Use `min(old limit, round(measured × 1.03))` for every final component. A rounded count at or above the old limit retains that limit without escalation. Compare the configured caps to the calculation separately from the size gate pass.

## Out of scope

- Summary item (8) / A1, restore's attempt-file cleanup ownership across `install/issuance_cleanup.go` and `cli/attempts.go`, remains on issue #136.
- Other plausible architecture findings A7, A9, A10, A11 and A14. Summary item (6) does not bring approved-journal initialization A7 into scope.
- S3 as a separate change. FR-010 covers the overlapping duplication as approved A13. All rare findings are excluded. The supplied lenses have no numbered rare findings.
- Other likely findings S7, S10, S12, S13, S20–S22, S28–S30, A4, A12, A15–A17, A20, A21, A23, A24 and A27. Keep `service.Manager.Remove` for E2E teardown.
- Interface, wire, schema, fixture, vectorgate and persistence-format changes.
