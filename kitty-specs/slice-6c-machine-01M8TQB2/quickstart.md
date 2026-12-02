# Quickstart: Register, update, remove and repair

Use a shell outside the install tree. Replace `INSTALL`, `BUS`, `RELEASE_DIR` and `MANIFEST_SHA256` with the actual absolute paths and the independently verified release manifest hash. The examples use an `agent-bus` copy outside `INSTALL`. On Windows it is `agent-bus.exe`. The suite at `BUS` must already be configured.

## Register and preview a machine update

```sh
agent-bus install register --install-root INSTALL --root BUS --json
agent-bus install plan --install-root INSTALL --source RELEASE_DIR --sha256 MANIFEST_SHA256 --json
```

A suite started with `controller start --install-root INSTALL --root BUS` already has a managed registration. A direct controller must be stopped where it was launched before a machine update can proceed. Review `data.plan.suites` and any `store_action`, then run the selected `data.choices[].command`:

```sh
agent-bus install apply --install-root INSTALL --source RELEASE_DIR --sha256 MANIFEST_SHA256 --approve UPDATE_DIGEST --yes --json
agent-bus install status --install-root INSTALL --json
```

Rootless apply stops running owned units, switches once and restarts those units with readiness checks. Initially inactive units stay inactive. If store evidence changes after a stop, apply keeps the pointer unchanged and reports each stopped suite’s restart outcome. Run any listed store follow-up separately using its preview or confirmation. If a restarted suite is unverified, use its reported start command after resolving the cause. For an interrupted operation run `data.resume.command` from status.

## Remove a suite or the whole install

Preview each operation and use its own digest. The examples below are independent.

```sh
agent-bus install remove --install-root INSTALL --root BUS --json
agent-bus install remove --install-root INSTALL --root BUS --approve SUITE_DIGEST --yes --json

agent-bus install remove --install-root INSTALL --json
agent-bus install remove --install-root INSTALL --approve WHOLE_DIGEST --yes --json
```

For interrupted scoped removal, run `agent-bus install status --install-root INSTALL --json` and execute `data.resume.command` verbatim.

For whole removal, keep the approved command and finish removal before making other changes to the install. On Windows you can preview from `INSTALL/current/agent-bus.exe`. Run the approved arguments from a separate copy outside `INSTALL`, such as the pinned release binary in `RELEASE_DIR`, so the installed image can be deleted. If removal is interrupted, re-run the approved arguments. If approval is stale after journal cleanup, preview again and approve the remaining cleanup. An absent install root means removal is complete.

Store, credentials, endpoint and caller-owned provider outputs outside the install remain in place. If a selected provider file changes or a selected directory gains an unknown child, removal stops and preserves the changed or unknown file.

## Repair permissions and reclaim history

```sh
agent-bus install repair --install-root INSTALL --json
```

Repair checks the install root tree and credential store. Check `data.permissions` and `data.pruned`. Repair retains the pointer-linked apply journal while a previous release exists. Closed audit history can outlive its old resume executable. For `protected_path_unsafe`, review the changes already made in `data.permissions`, correct the named path and repeat repair. Pruning starts only after the permission checks pass. Tightening permissions can also affect an outside hard-link alias owned by the same user. Re-run repair if it is interrupted.
