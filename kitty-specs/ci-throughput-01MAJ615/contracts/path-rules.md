# PR selection contract

> **2026-12-24: the job skipping described here was dropped.** Only the shards and the nightly and manual runs are on `main`. See [what was delivered](../delivery.md).

From the tested merge checkout run `ciselect --base B --head H --merge M` (development entry point `go run ./internal/buildgate/ciselect`). The three arguments are full lowercase Git SHAs. Emit [a decision](selector.schema.json) on stdout and the classification reason on stderr. A computed full decision exits 0. Execution failure exits 1 and bad arguments exit 2 (compiled CLI).

**Eligibility and self-edits.** The inline workflow preflight is the sole owner of the protected path list. Only a `pull_request` whose event base ref equals the single permitted literal `main` may reduce. Compare the event ref case-sensitively in Bash against that one configured literal. All other targets and events run full, even for identical content. This keeps a result made on another base safe if the PR is subsequently retargeted without a new run. For hosted reduction evidence only, branch from the delivered tree and change that one permitted-base literal on the **probe base**. The final PR uses the original delivered tree.

Before executing PR code, check HEAD=M, M's ordered parents B,H and the unique merge base A of B,H. Inspect both paths of every A→H and B→M change with NUL-safe Git output. A missing ref, unsupported comparison or protected path selects full without invoking the selector. Protect `.github/workflows/**`, the selector and its policy under `internal/buildgate/ciselect/**`, the root table `internal/buildgate/ciroots.json`, top-level `internal/buildgate/*_test.go`, `internal/buildgate/civerify/**`, `internal/buildgate/slice1policy/**`, `internal/buildgate/vectorgate/**` and module/workspace manifests. Protect any policy source moved outside these locations in the same edit. An ordinary Go test asserts that all imports of the selector program resolve to standard-library packages. Keep self-edit policy out of its classifier.

**Base commit, amended 2026-12-24** (ruling of the project lead, `m-jce0h1yg5yg9dci3soxrkbn8pd`). B is the first parent of `GITHUB_SHA`, not the event's base commit. Evidence: in PR 370, run 51492762181, the event still named base 2169d42a after the base branch had moved, while the tested merge was built on 2e94be00. A PR may reduce only if all four hold; otherwise everything runs:

1. the event's base branch is the permitted base;
2. the tested merge has exactly two parents and the second is the event's head commit;
3. B is on the permitted base's remote branch (`origin/main`) in the full checkout;
4. the event's base commit is an ancestor of B, or B itself.

Preflight and selector use the same derived B. Each of the four fallbacks has its own test, shown red first.

**Base mechanism (C).** Classify the union of both diffs. Use regular files and their Git modes in the relevant trees; inspect both sides of a rename or deletion. An empty or unreadable diff, unknown path, file type or status, cross-class or cross-package move, copy, unresolved owner, or a new/deleted package means full. Permit same-class renames within one owner when both paths qualify. A deleted prose file goes full. Newly added/deleted test files qualify only when the package remains identifiable on both sides.

| Changed inputs in precedence order | Action |
|---|---|
| Frozen contracts under `docs/design/*-contracts/**`, fixtures/testdata, embed inputs or directives, installed skills, build/release controls or any ambiguous reader | Full, regardless of filename. |
| Prose only | Run the complete Ubuntu test row including hygiene, plus the independent PR companion. Omit native macOS/Windows tests and all six vector/tmux families. Prose is ordinary Markdown in root README.md, AGENTS.md or docs/, and regular mission records anywhere under kitty-specs/ ending in `.md`, `.json`, `.jsonl`, `.yaml`, `.yml`, `.txt` or `.gitkeep` (including the file .gitkeep). A mission's own contracts/ records qualify. Executable files, scripts including shebang files, and other suffixes there go full. |
| Only ordinary `*_test.go` in established Go packages, optionally mixed with prose | Run all three complete test jobs. For each changed directory add every family that directly tests it or has an explicit source-reader edge covering the changed file. Take the union, running each family across all its OSes. Use [these tested roots](family-roots.md), including subprocesses and the tree-derived seat-entry join. |
| All other inputs, including production Go | Full. C computes no dependency closure. |

A new OS/tag-specific or vector-only reader must make its affected prose a full trigger. A file in a fixture or embed set stays a data input even if it ends in .md or _test.go. Do not infer imports from test names.

**Tightened 2026-12-24** after the final Codex review (ruling of the project lead, `m-9l0lfatdeb286k88d1iwphczx0`: fix, red first). An omitted family does more than run tests: it checks out the tree and builds with tags that no test row uses. So these also run full:

- **A name that not every system can store.** It applies to every added, renamed or copied path. Allowed are ASCII letters, digits, `.`, `_` and `-` in each part, no trailing dot, no Windows device name, at most 200 characters, and no other file or directory whose name differs only in case. Example: `docs/how-to?.md`.
- **A test file that not every build treats alike.** On either side of the change: a build constraint, a system or architecture in the file name, a file that does not parse, or a package name that differs from the rest of its directory. Example: a test file with `//go:build install_acl_rehearsal`, which only the Windows installer build compiles.
- **Any copy,** also of an unchanged file (`--find-copies-harder`).

**Production edits.** They run full. Kent dropped F on 2026-12-23 (relayed by the project lead), so no selection by dependency closure exists.

**Publication.** On an eligible PR, the inline Ubuntu Bash step captures the selector's exit status and stdout. On exit 0 it uses the existing runner program `jq -e` with `GITHUB_SHA` supplied via `--arg` to check SHA equality and all seven string values against their own exact pairs. Only after all checks pass does Bash append the seven outputs to `GITHUB_OUTPUT` together. Otherwise run full. A job may omit work only on successful eligible selection and an exact `omit:<its family>`. A crossed, missing or malformed value grants no omission. Every native job resolves its own guard once; Ubuntu's test workload always runs. A full record has seven `run:<family>` values. The prose record has seven `omit:<family>` values. See [job guards and verdicts](jobs.md).
