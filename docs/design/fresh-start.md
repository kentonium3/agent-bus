# Fresh-start cutover to the Go bus

> **History.** This runbook moved one installation from an earlier system to this one. That move is done. To set up a new bus, read [deployment](../deployment.md).

## Freeze and archive

1. **Use a fresh start.** The Go bus starts empty. History, bindings, credentials,
   cursors, obligations and receiver journals stay with the old bus. There is no
   import, reverse export, carry-back or cutover journal engine. Recreate approved
   configuration explicitly and track the cutover in the private checklist.

2. **Freeze and drain the old bus.** Pause new work and automatic launches. Have
   participants finish or hand off open work, including any uncertain external
   effects. Record the disposition and evidence outside the bus. Once drained,
   stop the old participants and keep the old bus quiescent.

3. **Archive the old state.** Take a read-only snapshot for the record. Keep it
   access-restricted and separate from the live roots. The Go bus never reads it.
   Keep the old root and client configuration intact until the return window closes.

## Set up the Go bus

4. **Create a fresh root on the bus host.** Substitute approved values for the
   placeholders. Before starting the controller, check that `install verify`
   succeeds and that `data.current.manifest_sha256` matches the approved release
   digest.

   ```text
   agent-bus controller configure --root <go-root> --hat <hat> --origin <origin> --listen <listen-address>
   agent-bus install verify --install-root <install-root> --json
   ```

   After verification, use the same `--install-root` to start the controller and
   confirm readiness.

   ```text
   agent-bus controller start --root <go-root> --install-root <install-root>
   ```

   Set up a fresh operator client with `agent-bus install configure`, using the new
   trust root and operator credential file from bootstrap. Use
   `agent-bus controller status --root <go-root>` to check the operator connection.
   Before the first provisioning write after bootstrap, take
   `agent-bus controller snapshot --root <go-root>` and record the returned name.

5. **Register fresh identities.** In the operator context, use the operator
   bearer to issue a short-lived registration for each participant. Transfer only
   the registration secret from the operator context to the participant context.

   ```text
   agent-bus identity issue --max-registrations 1 --expires-in-seconds <lifetime> --secret-out <registration-file>
   ```

   In a fresh participant context, use `agent-bus install configure` with the new
   endpoint and trust root, then register using the transferred secret. Keep the
   new credentials private and leave old credentials with the old bus.

   ```text
   agent-bus identity register --registration-secret-file <registration-file> --provider <provider> --model <model>
   ```

6. **Publish governance.** Create each approved project, plan its export and
   publish using the approved digest and expected revision from the plan.
   Configure each program separately with its projects and directives. Include
   `role_filter` in the program export where only selected roles should be admitted.

   ```text
   agent-bus project configure --project <project> --create
   agent-bus governance plan --export-file <project-export>
   agent-bus governance publish --export-file <project-export> --digest <digest> --expected-revision <revision>
   agent-bus program configure --export-file <program-export>
   ```

## Install, enrol and verify

7. Install the agent-bus skill files (an `install skill` command follows in a later release).

8. **Re-enrol each session through the installed skill.** Use a fresh
   conversation and wake configuration. Run enrolment from the participant's
   intended workspace, the same one used for launch. For a participant using the
   attended launcher, the first `agent-bus launch print --wake-config <wake-file> --workspace <workspace> --json`
   prepares the wake file and returns the conversation reference.

   Every participant passes `--project` with its assigned project
   (agent-bus#303): without it, enrolment can pick the only open project when
   the assigned one is full. A lead passes `--role lead` on its first `enroll advance`. A role named with
   `--role` is remembered for the conversation, also when the call returns
   only choices. A first call without `--role` defaults to worker when it
   selects an open worker slot. Once a conversation is enrolled as a worker, it
   cannot change role (agent-bus#186).

   Start a lead with this command.

   ```text
   agent-bus enroll advance --conversation <conversation> --project <project> --role lead
   ```

   Start a worker with this command.

   ```text
   agent-bus enroll advance --conversation <conversation> --project <project>
   ```

   Follow the scope or approval steps the skill presents. Each participant
   then reads the instructions shown and runs the acknowledgement command the
   bus returned for its own conversation, unchanged. That command carries the
   participant's own role, so never copy another participant's command. Before
   acknowledging, each participant checks the shown project and role against
   its assignment and stops on a mismatch.

9. **Restart participants against Go.** For attended launch, use
   `agent-bus launch print --wake-config <wake-file> --workspace <workspace>`
   and run the printed line in the participant's shell. Add `--resume` only
   when resuming a conversation already started on Go. Confirm the wake channel
   when prompted. Keep automatic launches pointed at a single bus.

10. **Verify before admitting live work.** Check sessions with
    `agent-bus session status --project <project>`. For Claude attach, check
    `agent-bus wake status --conversation <conversation>` and confirm receipt of a
    test wake notification. For a manual Codex participant, send a test message
    and confirm the participant retrieves it with
    `agent-bus message read --conversation <conversation> --wait <seconds>`
    using a wait of 1–60 seconds.
    Run one disposable work round trip from assignment through
    begin and finish, and confirm the requester sees the result. In a program,
    have eligible participants acknowledge its directive and verify one test
    send, read and correlated reply. Record the results in the private checklist.

## Recover or retire

11. **Recover if acceptance fails before admitting live work.** Stop the Go
    participants and their automatic launches. To retry from the clean Go
    baseline, run
    `agent-bus controller stop --root <go-root> --install-root <install-root>` and
    restore the pre-write snapshot with
    `agent-bus controller restore --root <go-root> --snapshot <name>`. Review
    the returned digest, then repeat the restore with `--confirm <digest>`.
    Restart Go and provision fresh credentials again. See the
    [post-restore runbook](slice-5-contracts/surfaces.md#post-restore-runbook-fr-014).

    While the old bus is intact and Go has only setup and disposable checks,
    the operator can instead restore the old client configuration and resume the
    old bus on its existing state. The first live work accepted on Go or any live
    external effect from Go closes that option, as does retirement of the old
    bus. After that point, fix forward on Go and preserve its live work.

12. **Retire the old bus after acceptance.** Disable its launch paths and service,
    retire its credentials under the retention policy and retain the restricted
    archive for the record.

The machine-specific runbook lives in the private operations repository.
