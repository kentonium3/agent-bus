# Contract delta: `install skill` (FR-002, tranche 1)

Correction 2026-12-12 (evening), per the lead's ruling 19:04Z (WP06 deferred): Contract-first: implemented by the follow-on mission (FR-02); not in this mission's binary.

Status: planned for tranche 1 (2026-12-17). It is a local CLI command in the install family, with
no HTTP surface and no bearer. Its freeze row is provisionally **D89** and is renumbered after
`main`'s last row at merge time. The contract lives in slice 6: `docs/design/slice-6-contracts/surfaces.md`
("Commands") and `schemas/cli/install.skill.response.schema.json`.

Revised 2026-12-12 for Codex post-plan finding 4. Local dispatch passes only the first value of
each option (`internal/cli/render.go:38-40`), so the check roots arrive as one list option.
Replacement is staged, and the old tree is restored if publication fails.

## Command

```
agent-bus install skill --provider claude|codex --hat <H> --target <DIR>
    [--check-roots <LIST>] [--replace <SHA256>] [--executable <PATH>] [--yes] --json
```

Grammar: `define("install.skill", "", noBearer, 0, false, "provider:claude|codex hat:H target:P [check-roots:LIST] [replace:SHA256] [executable:P] [yes]", "")`.

| Option | Meaning |
|---|---|
| `provider` | which embedded variant to render |
| `hat` | the hat name written into the rendered header, for display and verification only |
| `target` | the discovery root to install into, such as a provider's per-hat skills directory |
| `check-roots` | the other discovery roots of the same effective context (global, project), in the operating system's path-list form (`filepath.SplitList`: `:` on Unix, `;` on Windows). None of them may hold an `agent-bus` skill |
| `replace` | the SHA-256 of the existing `<target>/agent-bus/SKILL.md` that the operator agrees to replace |
| `executable` | the absolute path written into the header; by default, the running binary's absolute path |
| `yes` | apply. Without it, the command only previews |

## Rendered skill

`<target>/agent-bus/SKILL.md` is made of, in order:
1. the provider frontmatter;
2. a rendered header naming the hat and the absolute executable;
3. `shared.md`;
4. the provider section.

Rendering is deterministic: the same binary and options give the same bytes.

## Result `data`

```json
{
  "provider": "claude",
  "hat": "<H>",
  "applied": false,
  "skill_sha256": "<hex>",
  "targets": [
    {"path": "<target>/agent-bus/SKILL.md", "role": "target", "action": "create", "existing_sha256": null},
    {"path": "<check-root>/agent-bus/SKILL.md", "role": "check", "action": "absent", "existing_sha256": null}
  ],
  "backup": null
}
```

- The target's `action` is `create`, `unchanged` or `replace`. A check root's `action` is `absent`.
- `backup` is the backup directory after a replace, otherwise `null`.
- `applied` is true only when `yes` was given and the command wrote or confirmed the target.

## Refusals

| Condition | Code | `data` |
|---|---|---|
| The target holds different content, and `replace` is absent or does not equal its SHA-256 | `state_conflict` | `{path, existing_sha256}` |
| A check root holds `agent-bus/SKILL.md`, identical or not | `state_conflict` | `{path, existing_sha256}` |
| The target, its `agent-bus/` directory or `SKILL.md` is a symlink, or the target is not a directory | `unsafe_location` | `{path, role}` |
| An unknown provider, an empty hat or a relative path | `usage_invalid` | the existing usage data |
| Publication failed after staging, and the old tree was restored | `internal_error` | null; the target is unchanged |

No new catalogue codes. The preview refuses in the same cases as apply, so the operator sees every
conflict before anything is written.

## Effects (staged publication)

All work happens beside the target, on the same filesystem, in an owner-only directory:
`B = <target>/../agent-bus-skill-backups/`. No provider scans it.

1. Write the new tree to `B/staging-<random>/agent-bus/SKILL.md`.
2. On a replace, rename `<target>/agent-bus` to `B/<UTC>-<sha12>/agent-bus`. This is the backup.
3. Rename the staged tree to `<target>/agent-bus`.
4. If step 3 fails, rename the backup back to `<target>/agent-bus`, remove the staging directory
   and refuse with `internal_error`.

Further guarantees:
- **Identical content:** no write, no staging, no backup and no change to the modification time.
- **Reads:** nothing outside `<target>/agent-bus/` and each `<check-root>/agent-bus/SKILL.md`.
  The command never reads or writes provider authentication or settings files.
- **Output:** no secret, bearer or credential path (NFR-001).

## Owning check

`TestInstallSkill` in `internal/install` drives the command through CLI dispatch
(`cli.MainWithHandlers` with `install.Handlers()`), with `--json`. Its fixture has:
- a global root, a hat root and a project root;
- a shadow skill in the **second** entry of `--check-roots`;
- a foreign skill in the target;
- a symlinked target;
- a provider credential file beside the target;
- an injected failure of the step-3 rename.

It asserts:
- the preview;
- each refusal;
- a replace with its backup;
- restoration after the injected failure;
- a byte-identical second run with no new files;
- the untouched credential file;
- a schema-valid JSON result.
