# Fresh-start cutover to the Go bus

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
   placeholders. Start the controller and confirm readiness before continuing.

   ```text
   agent-bus controller configure --root <go-root> --hat <hat> --origin <origin> --listen <listen-address>
   agent-bus controller start --root <go-root>
   ```

   Set up a fresh operator client with `agent-bus install configure`, using the new
   trust root and operator credential file from bootstrap. Use
   `agent-bus controller status --root <go-root>` to check the operator connection.
   Before the first provisioning write after bootstrap, take
   `agent-bus controller snapshot --root <go-root>` and record the returned name.

5. **Register fresh identities.** On each participant machine, use
   `agent-bus install configure` in a fresh client context for the new endpoint
   and trust root. Issue new, short-lived registrations and register each agent.
   Keep the new credentials private and leave old credentials with the old bus.

   ```text
   agent-bus identity issue --max-registrations 1 --expires-in-seconds <lifetime> --secret-out <registration-file>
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
   conversation and wake configuration. For a participant using the attended
   launcher, the first `agent-bus launch print --wake-config <wake-file> --json`
   prepares the wake file and returns the conversation reference. Advance
   enrolment, follow any scope or approval steps the skill presents, then read
   the instructions and acknowledge their displayed digest.

   ```text
   agent-bus enroll advance --conversation <conversation>
   agent-bus enroll advance --conversation <conversation> --digest <digest>
   ```

9. **Restart participants against Go.** For attended launch, use
   `agent-bus launch print --wake-config <wake-file> --workspace <workspace>`
   and run the printed line in the participant's shell. Add `--resume` only
   when resuming a conversation already started on Go. Confirm the wake channel
   when prompted. Keep automatic launches pointed at a single bus.

10. **Verify before admitting live work.** Check sessions with
    `agent-bus session status --project <project>` and verify wake readiness
    with `agent-bus wake status --conversation <conversation>` and a test
    notification. Run one disposable work round trip from assignment through
    begin and finish, and confirm the requester sees the result. In a program,
    have eligible participants acknowledge its directive and verify one test
    send, read and correlated reply. Record the results in the private checklist.

## Recover or retire

11. **Recover if acceptance fails before admitting live work.** Stop the Go
    participants and their automatic launches. To retry from the clean Go
    baseline, run
    `agent-bus controller stop --root <go-root>` and restore the pre-write snapshot
    with `agent-bus controller restore --root <go-root> --snapshot <name>`. Review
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
