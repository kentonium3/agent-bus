---
affected_files: []
cycle_number: 2
mission_slug: slice-6c-machine-01M8TQB2
reproduction_command:
reviewed_at: '2026-12-02T10:53:40Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP06
---

## Blocking findings

- **Plausible · security defect** — `internal/service/record.go:274` and `:291` still let a writable registration control which paths repair skips. On Unix, a `0666` record can retain the correct owner while another user changes its contents before repair. The owner check then passes. A record naming a strict descendant such as `releases`, with a matching unit filename in the previously writable `units` directory, passes the new descendant check. Repair can report success while leaving that subtree’s unsafe permissions intact. The equivalent risk exists with a Windows DACL granting another principal write access. Before honoring an exclusion, verify on the open handle that other principals could not write the record. If its integrity cannot be established, return `protected_path_unsafe` for the record before walking or pruning. Add a regression using an owner-matching, writable record naming a strict descendant. The new fixtures use `0600` records and miss this case.

## Notes

- **Plausible · fixed** — The cycle-one install-root exclusion is closed, and registration-read refusals now identify the offending entry. The new root and ancestor fixtures exercise the strict-descendant rule. They do not exercise the requested foreign-owner refusal before pruning.
- **Rare · fixed** — `internal/install/prune.go:159` strips exactly one prefix. The regression checks both that the double-prefixed directory retains its file contents and that an ordinary staging candidate is pruned.
- **Plausible · outstanding** — `internal/install/repair.go:69` still grants execute permission to a file named `agent-bus` at any depth below `releases` or `installer`. Share the recognized-layout check with pruning and restrict `0700` to the immediate installed binary.
- **Likely · size** — The supplied full test run remains red on the size gate. Install measures 6,789/5,800 lines, platform 1,809/1,750, and service 2,020/1,700. The carry ruling makes size advisory for WP06. Sharing layout classification could save about 8–12 lines. Sharing record decoding and legacy Windows path normalization with `readRecord` could save about 6–10 and eliminate the current discrepancy over unknown JSON fields.
- The only out-of-map production edit was the sanctioned `internal/service/record.go` change. The three remaining non-owned paths are workflow status and review artifacts. I found no changed test that touches a real OS service, no route from raw manager output or environment values to output in this diff, and no public-hygiene violation. The supplied log records cross-builds and schema validation. Native Windows execution and direct results for `in6c-repair-prune` and `in6c-repair-unsafe` remain unverified here. WP08 owns the integrated scoped-removal replay and rollback.

REJECT
