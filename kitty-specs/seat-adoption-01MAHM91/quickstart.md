# Quickstart: adoption acceptance on Office4 (scratch bus)

Run on a scratch bus root with its own hat and ports (never the live bus), terminal backend, one HOME. Revised 2026-12-23 after post-plan round 1, finding 11.

1. **Hand join.** From the default client profile, join conversation C as worker of project P with `join`, start a provider on it, and let it acknowledge. Record its **session id** (`s-…`) and conversation C.
2. **Live adoption (US2).** Run `agent-bus seat add --project P --role R --conversation C --workspace <its repo>`.
   - Expect: the seat is recorded, `adoption.credential: pending`, reason `session_live`, and one launch line.
   - Record the returned `seat` **slug** (by default `P-R-<machine>`, `internal/install/seatadd.go:92-94`). Every later `--seat` uses that slug, never the session id.
   - The provider keeps answering bus work.
   - `agent-bus start --seat <slug>` refuses `session_live`.
3. **Stop and finish.** Stop the provider, then **wait until the session is observed away** (`session list` or `seat status --seat <slug>`). Stopping a hand provider does not end its lease; it lapses at its deadline (`internal/membership/expiry.go:153`). Then run `agent-bus start --seat <slug> --provider-exited`.
   - Expect: the same session id, the seat enrolled, and the old profile's bearer refused with the credential-recovery step.
   - (revised 2026-12-24 against slice 2 as built, PR #376) Before this, `start --seat <slug>` **without** the flag refuses `could_not_check` with reason `provider_exit_unconfirmed`, naming `--provider-exited`. It reserves nothing. Check that, then run the flagged command.
   - (revised 2026-12-24 against slice 2 as built, PR #376) The run uses the operator's own account as the launch account. A seat whose launch account doesn't hold the hand session's agent is refused at `seat add` (`state_conflict`), before anything is staged.
4. **Stopped adoption (US1).** Repeat steps 1 and 2 on a second conversation, stopping the provider and waiting for the observed lapse first, and run `seat add … --seat P-R-stopped --provider-exited`. Step 2's default slug is already taken, so this case and step 5 each name their own slug (revised 2026-12-23 after post-plan round 2, PARTLY 11).
   - Expect: `adoption.credential: moved`.
   - **Before the first start, check credentials without an ordinary authenticated probe:** presenting the seat profile's new bearer to an ordinary command would bring the away session back (`internal/membership/sessions.go:246-250`), and start would then refuse `session_live`. Present only the old copy (expect `unauthenticated`), and confirm the move from `seat status` (`adoption.credential: seat`). The side-effect-free check of the new copy is the test build's `Lookup` probe (plan IC-06).
   - Then `start --seat P-R-stopped` resumes with the same session id.
5. **Lost reply (US3).** On a third conversation, interrupt `seat add … --seat P-R-lost --provider-exited` after the server commits (fault injection in the test build), then rerun the same command.
   - Expect: the same seat, no second credential, and the seat profile holding the one usable bearer.
6. **Secret scan (NFR-001, NFR-002).** Grep every response, CLI attempt file, `provision.json`, server journal and log, and both renderings, for each bearer used: the source bearer, the replacement, and the bearer after the first launch-bound join rotated it (`internal/membership/join.go:621`). Expect 0 hits.
   - (analyze fold, 2026-12-24) On the release build, the live form of this step is WP10 step 6. It opens no credential file, so it checks every 64-hex string against the digests the CLI prints. The bearer-value scan listed above is `TestAdoptionSecretScan` (WP09).
   - (analyze fold, 2026-12-24) The live run uses a release build, which has no publication hook. Attempt files at publication (settlement removes them, `internal/cli/attempts.go:195-197`) are covered by the Go tests: `TestAdoptionSecretScan` (WP09) through the test build's hook (`attempts.go:78`). The live check is WP10 step 6.
   - After the first start, present each profile's copy: exactly 1 is accepted.
   - The launch proof and readiness challenge are out of this scan under the C-003 scope Kent decided on 2026-12-23 (research R-2). (analyze fold, 2026-12-24) Hardening them is parked in kentonium3/agent-bus#352.
