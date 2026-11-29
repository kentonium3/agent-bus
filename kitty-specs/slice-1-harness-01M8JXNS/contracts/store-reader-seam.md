# Contract: stopped-store reader seam

**Owner:** mission A (`slice-1-walking-skeleton`, worker B). **Consumer:** this mission's
store-access harness part. Agreed between the two workers on 2026-11-29 and amended the
same day. This mission never edits the package; it codes against these signatures.

## Package

`internal/storage/stoppedstore`. It imports only bbolt and `internal/storage/keylayout`
(the production key codec it delegates to). The product binary (`cmd/agent-bus`) never
imports `stoppedstore`; worker B checks that with a dependency-list test. It is sized as
test tooling.

```go
type Mode int     // ReadOnly, ReadWrite
type PartKind int // PartString, PartUint64

func KeyLayout(bucket, family string) ([]PartKind, error) // ErrUnknownFamily

// Open opens <root>/store.db with a short lock timeout. It never creates,
// migrates or stamps a generation.
func Open(root string, mode Mode) (*Store, error)
func (s *Store) Close() error

type Record struct {
	Key []any  // string or uint64 per KeyLayout
	Raw []byte // the stored value, verbatim
}

// Scan returns the family's records in key order; a missing nested bucket
// gives an empty slice. Nested-bucket entries are skipped.
func (s *Store) Scan(bucket, family string) ([]Record, error)

// Put writes value verbatim under key, creating the nested bucket. ReadWrite
// only. No canonicalising, validation or generation stamping.
func (s *Store) Put(bucket, family string, key []any, value []byte) error

func EncodeKey(bucket, family string, key []any) ([]byte, error)
func DecodeKey(bucket, family string, raw []byte) ([]any, error)
```

Sentinel errors, matched with `errors.Is`: `ErrServerRunning` (lock held),
`ErrNoStore` (file missing or zero length), `ErrUnknownFamily`, `ErrReadOnly` (`Put` on a
`ReadOnly` store).

## Key parts

- `EncodeKey` accepts `string`, `uint64`, non-negative `int`/`int64`, an integer
  `json.Number`, or an integral `float64` below 2^53, so JSON-decoded vector key parts
  work directly. `DecodeKey` returns `string` or `uint64`.
- String parts must be non-empty: `EncodeKey` refuses `""` and `DecodeKey` refuses an
  empty segment.
- Error messages name the bucket, family and key, never value bytes.

## What the harness keeps

- `where` and `key_parts` matching, where `null` means any part. The harness matches
  `null` itself and never passes `null` or `""` to `EncodeKey`.
- `unix_ms:` substitution of deadline key parts.
- Family-schema checks on `Raw`.
- RFC 8785 canonicalisation of a `store_write` `record`; `raw_text` is passed through
  verbatim.
- The README's record comparison rules.
- Waiting for the server process to exit after `server_stop` before `Open`. A lock
  still held after the wait (`ErrServerRunning`) fails the step.

## What each vector family needs

| Vectors | Needs |
|---|---|
| `store.json` (`st-*`), `join-approval-kept-on-slot-failure`, `attach-wrong-nonce`, `attach-readiness-timing`, `attach-last-notified` | `Open(ReadOnly)`, `Scan`, `DecodeKey` (for `key_parts`) |
| `store-reopen.json` `st-corrupt` | `Open(ReadWrite)`, `Put` of a canonical record with an extra member |
| `store-reopen.json` `st-older-format`, `st-newer-format` | `Open(ReadWrite)`, `Put` of `raw_text` under `storage/meta` key `meta` (sets `format_version`) |
