# Quickstart: adoption acceptance on Office4 (scratch bus)

Run on a scratch bus root with its own hat and ports (never the live bus), terminal backend, one HOME.

1. **Hand join.** From the default client profile, join conversation C as worker of project P with `join`, start a provider on it, and let it acknowledge. Record its session id S.
2. **Live adoption (US2).** Run `agent-bus seat add --project P --role R --conversation C --workspace <its repo>`.
   - Expect: the seat is recorded, `adoption.credential: pending`, reason `session_live`, and one launch line.
   - The provider keeps answering bus work.
   - `agent-bus start --seat S` refuses `session_live`.
3. **Stop and finish.** Stop the provider, then run `agent-bus start --seat S --provider-exited`.
   - Expect: the same session id S, the seat enrolled, and the old profile's bearer refused with the credential-recovery step.
4. **Stopped adoption (US1).** Repeat steps 1 and 2 on a second conversation with the provider stopped first, and run `seat add … --provider-exited`.
   - Expect: `adoption.credential: moved`. Then `start --seat` resumes with the same session id.
5. **Lost reply (US3).** Interrupt `seat add` after the server commits (fault injection in the test build), then rerun the same command.
   - Expect: the same seat, no second credential, and the seat profile holding the one usable bearer.
6. **Secret scan (NFR-001, NFR-002).** Grep every response, CLI attempt file, `provision.json`, server journal and log, and both renderings, for each bearer used: expect 0 hits. Present each profile's copy: exactly 1 is accepted.
