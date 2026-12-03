---
affected_files: []
cycle_number: 1
mission_slug: slice-6c-machine-01M8TQB2
reproduction_command:
reviewed_at: '2026-12-02T09:49:42Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP03
---

**Blocking findings**

1. **Likely — closed-journal recovery fails the frozen contract.** [journal.go, line 156](internal/install/journal.go#L156) writes only the JSON record. [journal_history.go, line 36](internal/install/journal_history.go#L36) skips `.closed` files and relies on a surviving byte prefix inside the damaged JSON. If the JSON becomes unreadable from its first byte, status loses the real open operation’s resume command even with a valid matching marker. The new test truncates the fixture precisely where the implementation needs it to survive. Publish the private marker after durable JSON closure, verify its identity and ownership during the shared scan, and distinguish paired from orphan markers. Test fully destroyed JSON with a valid marker and the same bytes without one.
2. **Likely — the shared writer cannot represent machine replay or removal.** [journal.go, line 22](internal/install/journal.go#L22) gives service steps no bus root or prior-run evidence, so two stopped suites cannot be distinguished on replay. [journal.go, line 79](internal/install/journal.go#L79) rejects every `install.remove` journal and requires a populated resume command even for whole removal. Implement T010’s keyed service steps, unkeyed final decision, typed removal targets and scope-specific resume rules. Exercise two suites and both removal scopes through the writer and strict reader.
3. **Likely — machine compensation refuses an intact scoped predecessor.** [rollback.go, line 151](internal/install/rollback.go#L151) rejects a previous release with a recorded bus root whenever the current operation has an empty bus root. A machine update following a scoped install therefore returns before verifying or restoring the prior binary. Add the machine-apply compensation path under verified quiescence, retain the requested and scoped rollback guards, and test that compensation restores the exact prior pointer metadata while leaving the store and counters untouched.

**Notes**

- The implementer’s round-two instructions explicitly preferred record-internal closure evidence and deferred machine and removal step types. That explains the first two discrepancies. The WP prompt, plan, and data model designated for this review still require the marker and assign the shared writer to WP03. WP04–06 need one consistent contract before integration.
- **Plausible — a repeatable failed health check can remain open indefinitely.** [rollback.go, line 275](internal/install/rollback.go#L275) recognizes only positive child exit codes as candidates for deterministic failure. A prior executable that consistently exits zero with an invalid health response takes the resumable path on every attempt. Add a fixture for this case and distinguish a repeatable invalid response from a timeout or store contention.
- The implementation commit changed only owned files. The other paths in the range came from workflow and dependency commits. I found no new real-service registration, environment dump, raw manager-output disclosure, or private identifier in the implementation diff.
- The supplied checks record 5,887 install lines against the current 5,800 gate, so `go test ./...` is red. WP08 owns the planned gate adjustment. Slice 1, 5 and 6 validation reported zero errors. The log does not establish execution of the three WP03 vectors, and I did not rerun them in this read-only review.

REJECT
