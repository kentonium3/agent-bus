# Data model · Slice 4e.1

*Post-plan revision under the lead re-scope ruling 2026-12-04. The harness uses transient test records and private symbolic evidence. Slice 4e.2 owns the journal-first created-thread ledger and commit barrier.*

| Entity | Fields | Rules |
|---|---|---|
| Live run parameters | dedicated T3 base and machine context; disposable T3 project; provider set (default `claude_code`, `codex`); per-provider account, expected instance and model; private evidence path | The harness creates the dedicated base. The operator supplies the project and provider settings at run time. Model, project and expected instance drive selection and launch. The evidence path is outside the repository. |
| Setup witness | harness-created base directory identity and nonce marker; runtime-record owner, mode and loopback origin; setup `environmentId` | Apply WP02's D1 marker and resolved-path guard and the 4d runtime-record checks before credential use. Refuse a witness mismatch. |
| Provider row | provider; one attempt and its thread identity; create reply and exact Lookup projection; changed-payload refusal and trip count | Transient comparison data. Lookup matches the created thread with zero messages and runs. Check the real reply shapes against the double. Retry the same attempt with only its payload changed and require `retry_key_reused` with zero trips. |
| Evidence record | provider; symbolic operation in the existing checkpoint field; outcome code; match/dedup booleans; counts; teardown booleans | Use WP02's fixed fields. Canary-scan every required capture and the serialized evidence before the exclusive write within the harness-created `0700` directory. Evidence omits identifiers, paths, hosts and secrets. |
| Teardown verification | grant disposition; rejection of any issued bearer by the reachable witnessed server; dedicated base absence | Covers interruption from grant issuance onward. Kent revokes any unused grant and issued session, stops T3 and removes the base. The harness verifies rejection before shutdown and then base absence. It deletes nothing. |

## Run state transitions

```mermaid
stateDiagram-v2
    [*] --> Guarded: exact selector, opt-in, CI refusal and private TTY confirmation
    Guarded --> Refused: base or D1 witness check fails
    Guarded --> Pairing: arm teardown before grant issuance
    Pairing --> Rows: Kent pairs once at the no-echo prompt
    Pairing --> Teardown: interrupted or failed pairing
    Rows --> Teardown: provider sequences complete or fail
    Teardown --> [*]: verify grant disposition, credential rejection and base absence
```

The whole-run signal context and internal deadline reserve time for verification before the outer test timeout. Bound waits and reap every child. An incomplete teardown leaves the live criterion pending.
