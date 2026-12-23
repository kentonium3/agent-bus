---
affected_files: []
cycle_number: 1
mission_slug: keep-join-recovery-01MAEFH1
reproduction_command:
reviewed_at: '2026-12-22T16:15:13Z'
reviewer_agent: codex:gpt-6.2-astra:reviewer-renata
wp_id: WP05
---

# WP05 review, the only round

Codex gpt-6.2-astra, high: REJECT. It found no fault in the product code; the tests can miss some losses. The lean rule applies: fix what is cheap and could hide a real loss, and leave the rest.

## Fix

1. **Expected acknowledgements come only from records that survived.** If the client deletes the record in the same command that sent it, `k.unknown` never learns of it. Register the retry key and the intent when the fixture holds the request or drops its reply, not from the journal. A `ReadDir` error other than "not found" fails the test.
2. **A wrong credential passes.** `copies[ref]` only says that a bearer is there. Compare its hash with the hash that the bus has for that join, or with the hash in the request that was sent, whichever is shorter. Do the same for a saved session if it takes a line or two. A failure says only that they differ.
3. **Stop table.** The cancel row doesn't stop before the request is sent: use the existing `recorded` point, and check that the acknowledgement and its copy survive. In the row with two records, check the second record and its copy too: never the record without its copy.
4. **The output scan knows only retry keys that are still in the journal.** Take the keys from the headers of the requests that the fixture saw, held ones included.
5. **Comments.** "Nothing reaches the disk" becomes what the hook really protects. Name the lost-rejoins case by its new issue number (see the message). Say that the two skips at the end are counted and printed.

After the fixes, show for 1, 2 and 3 one deliberate fault that failed to show before and shows now.

## Not to change

- **The two skips at the end** stay as they are. In 1,000 sequences one was never used and the other once, and the log prints both counts.
- **`--digest` in a failure message**: it is the digest of the project instructions, not a secret.
- **The nonce, the live clean-up after `wake.status`, more stop names, two commands that really overlap**: covered by the tests of WP02 to WP04, or not worth the lines.
- **FR-014's record check**: the test with a waiting attach, after `main` is merged, covers it.
