# Research: Lean cleanup after slices 4c, 4d, and 4f.1

The specification and the lead ruling govern scope. Issue #143 and the Codex and Sonnet sweep reports suggested cuts and verification targets at `c6253109`. The decisions below use the current call sites, build constraints and file counts.

## FR-001 — Launch-account resolver

**Decision.** Prefer the launcher package beside `CheckHostedTarget` for the OS account selection, within the +12 production-line allowance in the 14:52Z lead ruling. The resolver consumes already eligible config input and an explicit numeric or named mode. It can return a UID with an optional username. Install retains path decoding, the UID override, the non-POSIX early return and path ownership checks, and invokes the launcher resolver directly. Remove `cli.HostedTargetUID`. Keep endpoint/config reads and trust verification in the layer owning those inputs. Where install needs existing CLI primitives, use account-agnostic operations for validated endpoint/config and trust evidence, with matching hat/origin, credential-missing fallback and eligibility determined by the hosted check. Check the size of any bridge and preserve `HostedTargetAccess.Check` without a `LaunchUID` override.

**Rationale.** The install default accepts numeric EUID without NSS lookup. Only a matching config with a non-nil launch account selects a named user, after `connectTarget` accepts its TLS origin and trust bytes. A different tuple falls back to EUID. The existing refusal on endpoint or config failures, except missing config, precedes path observation. Tagged create makes an effective-user lookup and then replaces it with a configured lookup when present. It fingerprints the selected username and UID. Preserve these selections, the initial lookup where applicable and the tagged refusal mapping. The harness's child monitor requires a named effective user and retains its own error. The endpoint read precedes the effective-UID refusal in the existing resolver. A pure resolver keeps CLI loading and platform operations outside the launcher import boundary. Launcher currently counts 785 lines with a cap of 809. The resolver is estimated to add 12 lines, for 797 and an exact final cap of 797. Contract/core projects 1,327 against the baseline and old cap of 1,321. IC-01 records the old-cap failure if it takes contract/core over that cap, then applies the exact measured cap before integration. The sum of the 18 baseline gate rows is 40,826 and the corresponding projected sum is 40,752. Require the measured sum and each other touched production component to shrink at closeout. See the [cap procedure](plan.md#cap-procedure).

**Independent pins.** At `hosted_create_integration.go:105,138,159`, the journal fingerprint is the lowercase hexadecimal SHA-256 of compact JSON with capitalized keys in order, `{"Account":"…","UID":"…"}`. Seed a pending journal with an expected fingerprint built independently from the fixture's known username and UID using the pre-change representation. Keep that expectation independent of the resolver and production fingerprint helper, so omitting the username fails even when both production validation passes drift together. Separately, let preflight complete with the original account, change the configured account before the authenticated socket preparation callback, and require `state_conflict` with a launch-write count of zero. The matching account control must launch. A configuration change before preflight only tests the first resolution point.

**Alternatives.**

- **Contract/core.** Contract is reachable from launcher, CLI and install, while install has no direct core edge. Putting OS user lookup in contract broadens its responsibilities. Contract and core share a 1,321-line cap and already project growth under FR-002, FR-004 and FR-019 after the approved catalogue cuts.
- **CLI.** Fits the existing tagged-create code, but leaves install calling CLI for resolution. Launcher cannot call CLI under the allowed-edge table, and CLI already imports launcher. Install still uses CLI for separate handlers and decode primitives, so moving the resolver alone does not erase the repository-wide edge.
- **Install.** CLI cannot import install. A tagged injection via the existing TestMain hook and a test double can avoid that reverse edge, but changes integration wiring and needs a bridge for the CLI trust primitives and the harness's named check. Its accounts and trust preparation have no demonstrated formatted reduction after the scoped install cuts. The placement would also put the rule away from the launcher check named in FR-001.
- **Launcher with an offset.** The approved cuts yielded no launcher offset. Measure the chosen resolver against the lead's allowance and refer an overage under C-004.

## FR-002 — Effect key and independent vector

**Decision.** Put `HandoverEffectKey` in contract and reuse its private SHA-256 lowercase-hex `digest`. Build the exact JSON bytes for a valid minted ID. Preserve the claim request's existing invalid-ID refusal and keep invalid input from producing an accepted wake claim. Keep wake semantic checks and provider acceptance before confirmation. Use a single test-support leaf with these fixed literals.

| Item | Literal |
|---|---|
| Input | `d-abcdefghijklmnopqrstuvwxyz` |
| UTF-8 preimage | `["handover","d-abcdefghijklmnopqrstuvwxyz"]` (43 bytes, no newline) |
| Lowercase hex | `4fc9fbf881d84394422bdc082eafe6a27830661bf4414f71953d29600f6c35a9` |

**Rationale.** The actual mint uses the digits/lowercase alphabet. Its bytes require no JSON escaping. The lead's mint survey found agreement, and the literal length and digest were independently checked during planning. Capture exact messaging creation with a serial test around the real mint: Go 1.27.4 `crypto/rand.Read` honors a test-scoped `rand.Reader`. Feed bytes 10–35 followed by padding to the requested length, restore the reader immediately, and isolate the test if the fixture uses concurrent randomness. A messaging creation test can isolate that draw. An HTTP test can use separately scripted message/delivery draws or claim the persisted fixed-ID fixture with the independently pinned key. Test both recipients of the same literal and each wrong field separately. An invalid-ID refusal fixture should exercise the actual claim validation.

**Alternatives.** Re-deriving the expected digest in a test permits common drift. A production random-ID hook would expand the interface. Persisting a golden key without exercising creation would leave the writer unpinned. Retain the existing mint and the shared literal vector without editing frozen vector files.

## FR-003 — Wake confirmation recovery

**Decision.** Extend the private `attachClient` interface with `RecoverHandoverConfirms(context.Context) error`. Wire the existing real client method and update existing fakes deliberately. Keep the diagnostic and continuation on error. Use a real retained attempt for characterization before adding an explicit fake-seam pin. For the logged-error case, make the recovery-only fixture path `attempts/candidate.json` a directory. Its regular-file check fails while normal generated attempt paths and startup can continue. Noncancelled replay errors are swallowed and do not exercise that diagnostic.

**Rationale.** The current concrete assertion is after the initial successful startup check and before starting the inbox poll worker. The same bound session context is required. Other startup work such as heartbeat and readiness may occur earlier, so assert this ordering against inbox polling specifically.

**Alternatives.** An injected function could preserve behavior, but would add a field and caller plumbing. An optional secondary assertion could silently skip the very dependency this cut makes explicit.

## FR-004 — Policy expiry defaults

**Decision.** Put a small value/default selector beside `core.Expiry`. Pass the selected field, the old default and an explicit enable condition. Leave error handling and deadline construction in each caller.

**Rationale.** Messaging uses 900 seconds for missing stall policy and 300 for missing handover policy, both with a found-zero override. Membership's 1800-second join default is overridden only by a nonzero value in a scoped intent. No storage dependency or policy read is needed in core. In each caller retain the original base clock and propagate the original read errors.

**Alternatives.** A shared storage lookup would introduce an edge and blur membership's already-loaded view. A generic zero-means-default rule would change both messaging cases. A field enum or new policy representation would add code and scope.

## FR-005–008 — Delivery writes, deadline keys and lookups

**Decision.** Factor save then response stamp with a pointer to the delivery. Share the delivery projection and OK construction across matching reconcile and handover results with explicit party visibility. Retain specialized work tails and handover claim lease/effect data. Share the deadline-key constructor with an explicit rule, and adopt the three FR-007 lookup helpers if their independent formatted deltas confirm savings. Omit FR-008.

**Rationale.** Evidence is appended before saving. `saveDelivery` owns persistence, while the in-memory result receives the timestamp after save. Work begin then deletes stored deadlines and updates activity, and closeWork saves the obligation before delivery and deletes the inbox afterward. Reconcile and successor-lead redaction depend on the same party flag. For each shared response tail, seed the loaded delivery at T1 and advance the transaction clock to a distinct T2 before the mutation. Inspect the returned `delivery.updated_at` for T2. A store readback alone exercises the separate durable stamp. Assert both field presence and value: non-party reconciliation omits evidence, and non-party cancellation emits an empty array. The existing deadline tuple has an unsigned millisecond first component and storage sorts the encoded tuple. Keep stale-row scanning and handover lease revalidation. FR-007's repeated sequences share errors and order within each lookup family, while the callers retain the stored-ID, grant, receipt and proof guards. FR-008's predicate shortens on its existing source line and contributes no counted savings. Keep acknowledged and withdrawn ahead of the live-lease branch under #142.

**Alternatives.** A general delivery commit routine would mix work-specific side effects with response shaping. Recomputing NotBegun keys on deletion would lose stale rows after policy drift. Moving replay or proof checks into generic lookup helpers would conflate independent rules.

## FR-009 and FR-017–019 — CLI and contract consolidation

**Decision.** Put unkeyed rotation retry onto `writeRun`, keep the existing binding guard and retry target, and use the existing CLI decoder for install with a state-conflict binding. Register the tagged catalogue row directly in its initialized map. For FR-019 use a single contract struct and core/install aliases, and remove the command's per-row conversion.

**Rationale.** The two rotation callers already hold a run. CLI and install use the same shape-then-unmarshal sequence. The compiled file condition already controls catalogue availability. Using core's existing snapshot field names preserves private JSON and lets existing API and membership types resolve through the alias. Cmd keeps its context check, explicit nil result on API error (even after rows and a failing close) and non-nil empty success. The snapshot consolidation is a standalone saving and still incurs a receiver cost.

**Independent pins.**

- **FR-017.** The shape and typed failures both map to `state_conflict`. For the shape case, use a prefilled destination and shape-invalid JSON with an otherwise decodable field that would change it. Prove plain Go unmarshal accepts the input and changes a copy. Require the production decode to refuse with the original destination intact. Separately pin typed failure with valid-shaped JSON and retain a successful control.
- **FR-018.** The current `TestCatalogueCodes` enumerates the base map while the tagged row lives in a separate map. Use the existing fixed base list as the test-owned expectation and select the additional literal `re_pair_required` only with `hostedintegration` on Linux/macOS. Compare against the effective keys before consolidation and all surviving map keys afterward. Verify tagged presence and row fields on Linux/macOS and tagged absence on native Windows, along with the ordinary base and the unknown-code panic. Keep the embedded base catalogue frozen.
- **FR-019.** A typed round trip can hide a writer/reader key rename. Assert the exact five keys from an emitted row: `ID`, `Backend`, `Live`, `Outstanding`, and `Unresolved`. Feed independently authored old-format JSON to the running reader, with each blocker true by itself in a separate case, and assert the corresponding decoded flags. For the stopped-store close failure, exercise the command adapter with populated rows plus a close error. Require it to return the error with nil rows, alongside successful nonempty and non-nil empty controls.

**Alternatives.** Moving the decoder into contract consumes receiver space and is unnecessary under the existing install-to-CLI edge. Directly switching API and membership sites to the contract type would create avoidable production changes, including a possible size-neutral API edit. For the catalogue, consider compacting the now-single lookup and using the Go 1.27 value form of `new` for the tagged row's next-step pointer within FR-018. Count the actual formatted result before relying on those savings.

## FR-020 — Store fixtures and gate isolation

**Decision.** Extend existing `internal/storage/storagetest` with a `testing.TB` helper. Delete four unused copies and replace eight active ones. Keep storage's in-package fixture.

**Rationale.** The live helpers agree on metadata, callbacks and close-error reporting. `internal/buildgate` already excludes `storagetest` from production counts and forbids it as a linked product dependency. Tests already import it. Existing hygiene still scans the source and PR range. Report its additions under test support and retain `t.Helper` attribution.

**Alternatives.** A production storage API would add a product surface for a fixture. Importing `storagetest` from same-package storage tests creates a cycle. Changing the current gate or hygiene rules is outside the cut.

## FR-021 — TLS certificate fixture leaf

**Decision.** Put reusable P-256 key/DER issuance in a standard-library-only leaf such as `internal/contracttest/certs`. Keep templates and caller-specific error and cleanup handling where they encode a test's intent. The run test continues to invoke the fake CLI and load its outputs. Reuse the leaf in the fake CLI's actual issuer.

**Rationale.** CLI uses a separate CA and server leaf. API uses a self-signed server certificate with no CA role, and wake uses a self-signed CA-capable server certificate. Fake CLI writes a separate CA, leaf and key for the fixed host and verifies process output. Keep subject, DNS, time window, DER/PEM artifacts and cleanup. A helper can share key and issuance primitives and share chained setup where it genuinely matches, while the callers retain their different trust cases.

**Alternatives.** `contracttest/fixture` imports CLI and would cycle when CLI's same-package tests import it. A single certificate template changes trust semantics. Production install issuance has its own behavior and is outside FR-021.

## FR-022 — Managed 4d fixture reuse

**Decision.** Extend `fixture.HostedClient` or its transport constructor to support the fence dial override and 10-second client timeout while keeping the default five-second behavior. Factor the common readiness wait machinery with an explicit TCP probe for the two hosted command tests. Use shared file reads and free-address reservation with an explicit release that reports close errors.

**Rationale.** Fence dials the endpoint's listen address with a one-second dial timeout and a 20-second parent deadline. Ownership uses a 100ms TCP dial timeout and a 15-second parent deadline. Both retry after 10ms, treat close and server exit distinctly and retain server shutdown/error observation. In ownership, consuming the buffered exit result sets the guard that prevents cleanup from receiving it twice. Existing HTTP readiness independently checks `/v1/health/ready`, has a 10-second bound and a 50ms cadence. Preserve those HTTP semantics. Fence reads bearer then trust, ownership and create read trust then bearer, and create holds its socket until clock/setup validation before release. Keep read and trim order, no secret output, pinned TLS, host choice, cleanup and all reply and leak assertions.

**Alternatives.** Directly replacing the TCP probes with the existing HTTP readiness call changes the accepted server state and timings. An address-only helper that always closes immediately changes the create fixture's setup order. A single combined file read imposes an unnecessary shared error order. Keep the existing vectors: fence and ownership are currently untagged tests driven by managed harness subprocesses, while the managed create helper is built with both tags. Supply separate tagged and provisioned evidence for the spec's tagged fence/ownership check.

## FR-023 — Windows swap fixtures

**Decision.** Omit item 19 on current evidence.

**Rationale.** Hosted inspects security through an independently opened file and asserts pending identity. Stage and service use named security plus their own no-follow IDs. Repair uses a no-follow handle to capture owner, raw DACL and content and widens security via that handle. Scaffold differences carry #125 race and failure assertions. No demonstrated common replacement meets all former sites, net savings and native Windows verification.

**Alternatives.** A shared set of named and handle observers would need to retain both paths and still demonstrate savings after adapters. A cross-compile proves only source selection. Retain all current observers, hooks and stubs.

## Out of scope

- #143 item 10 (install hosted feature and T3 pairing reader consolidation), items 16 and 18 (module-root and smaller test cleanups, including the separate `hostedCaptureLazy` removal), and items 21 and 22 (private row fixture builders and E2E pinned clients).
- #143 item 14 and item 19 as decided above. If measured implementation disproves a condition for item 4 or 13, record the evidence and omit the item with zero implementation changes.
- The 4e.1-side suite construction, discovery base, provider list, evidence scanner and related TTY helper comparison, owned by worker B on that side.
- Distinct owner-only readers, the deadline-expiry prologue, wake's semantic claim revalidation, `requireRefusal` variants, and small two-copy helpers outside the approved groups.
- Frozen wire, store, envelope and vector changes, broader cleanups, and offsets outside the ruling without a C-004 decision.
