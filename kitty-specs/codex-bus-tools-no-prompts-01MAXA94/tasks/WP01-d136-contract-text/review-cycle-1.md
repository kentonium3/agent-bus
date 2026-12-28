---
affected_files: []
cycle_number: 1
mission_slug: codex-bus-tools-no-prompts-01MAXA94
reproduction_command:
reviewed_at: '2026-12-28T04:29:36Z'
reviewer_agent: claude::reviewer-renata
wp_id: WP01
---

# WP01 review, round 1 (reviewer-renata, Claude Opus 5.5; implementer Claude Fable 5.2)

D136, the D134 marker, the two installer sections of surfaces.md and the new location_not_writable paragraph are correct: they match plan.md (r1 folds, orchestrator rulings, r2 folds N1-N7), data-model.md and contracts/catalogue-entry.json, item by item. The 23-name list matches the descriptor order in internal/wake/tools.go, and the 24 tools served are accounted for. No store file name or token path appears. freeze-rows.txt matches a fresh TestFreezeRows run, and the resolution merge has an empty remerge-diff. The contract test gates pass with -tags hostedintegration,contractclock.

**Issue 1 (likely, one-line wording, must fix): surfaces.md still says every bound Codex tool prompts.**
docs/design/slice-1-contracts/surfaces.md, Codex attach section, "No join at start." bullet (about line 3523): "...and then serves the existing tools, each with Codex's normal approval." D136 now pre-approves 21 of those tools and holds out only `wake_configure`. D136 also uses "Codex's normal approval" to mean prompting, so this sentence contradicts D136. tasks.md *Ownership* gives surfaces.md to WP01 alone, so no later WP can correct it. Suggested text: "...and then serves the existing tools; their approval is set by the entry's `tools.<t>` subtables (D136: the 21 listed tools are pre-approved, `wake_configure` keeps Codex's normal approval)." Any wording works if it refers to D136 and does not widen the list.

**Issue 2 (plausible, optional, D136 wording): name the bearer-store lock.**
D136 item 7 says "...at the bearer store, the create of its client config directory included, or at the attempt store". plan.md r1 fold 2 and r2 N3 name three bearer-store sites: the config-dir mkdir, `platform.Lock` and `saveBearerStore`. "Open for write or create ... at the bearer store" already covers the lock open on a natural reading. Because D136 is written only once, consider "at the bearer store (its lock, its write, and the create of its client config directory)". Do not name the lock file.

Not findings: the case-3 table cell change is consistent with D136's replaced_legacy fold. The **Vector.** part states test scope only, not mechanism or results. That is acceptable.
