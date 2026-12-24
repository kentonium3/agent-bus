# Research and decisions

The two studies behind this mission are [heartbeats](research/heartbeats.md) (`claude-fable-5-2`) and [sleeps](research/sleeps.md) (`claude-opus-5-6`), both on `f9d9cb07`. Where they differ from this file, this file is right. Paths in them point to a prototype outside the repository.

## Decisions

| # | Decision | Why | Rejected |
|---|---|---|---|
| R1 | A long jump is one request. The controller replays each beat through its ordinary handler at that beat's time. | Same records by construction. 0.46 ms per beat instead of 4.6 ms (Linux). | **Merging beats:** the lease is checked when the request arrives, so one late beat finds it lapsed. It would also change receipts and counters. **Faster clock file only:** saves at most 40%. **Fewer, larger steps:** saves about 5%. |
| R2 | Writes inside a jump are flushed to disk once, at the end, before the route answers. | Without it a beat costs 1.07 ms on Linux and probably far more on Windows. No vector can see the unflushed state: only a power loss could. | Flushing every beat. Kept as the fallback if Windows shows a problem. |
| R3 | Only jumps of 1,000 beats or more. | These 22 jumps in 20 vectors hold 94.7% of all beats. Shorter ones keep testing the old path on every run. | Batching everything. It passed in the prototype, but leaves no control group. |
| R4 | A wait sleeps according to what is alive, and unknown means sleep. | A new vector is protected without anybody remembering it. | **A list of vectors:** the known list of four misses at least 14 vectors that would silently lose a check. **A property in the vector files:** changes frozen files. **Waiting for the asserted event:** impossible for "does not happen". |
| R5 | The controller reports its first clean-up pass with a marker. | A fixed margin of 5.25 s passes on a fast machine and skips the check silently on a slow one. | The margin. Driving the clean-up from the simulated clock: changes what is tested. |
| R6 | The reference for the proof is a fixed commit: today's harness plus the recorder. | Comparing the new harness only with its own "old mode" would hide a mistake that both share. | Old mode as the only reference. |
| R7 | Rerunning the full comparison after a change to its parts is a review rule in the README, not a pinned digest. | One more pin in the build gate has to be maintained by everybody. The small permanent comparison runs on every PR anyway. | Digest pin. |

R1 to R3 and the nightly run with old sleeps were confirmed by the project lead (`m-7gevili567fkrq5pkezpsg10xx`).

## Found while planning, on `main` at `19dcf94e`

These are not in the two studies.

1. **The controller's clock would jump backwards after a batch.** The prototype drops its own time at the end of the batch, while the clock file still holds the time before the jump. Until the harness writes the target, a timer in the controller would see a time up to 72 hours too early. The clock must never go back: it is the later of the file and the last beat.
2. **The server cancels a request 30 seconds after it starts.** `ReadTimeout` in `internal/api/server.go` also ends the background read of a running request, which cancels its context. A long batch on slow Windows could hit it. The route must lift the read deadline once it has read the body.
3. **An empty clean-up pass leaves no trace.** `runRetention` skips empty commits, and counters are flushed only with another write. So the time of the pass matters to the comparison only when it deletes something.
4. **Slice 5 also has the 15-minute limit,** because of `ret-protected` (6,482 beats). FR-017 covers it.
5. **The marker of an earlier start stays in the directory.** The harness must remove it before each start of the controller, as it already does with `controller`.

## Still unknown

| Question | When it is answered |
|---|---|
| Cost per beat on Windows and macOS | First hosted measurement, before the batch is switched on |
| How stable two runs of today's harness are in slices 4, 4a and 5 and for full response bodies | First work package. If too many vectors turn out undecidable, stop and report |
| Whether the faults of the sleep study give the same result in repeated runs (each ran once) | Final proof, three runs |
