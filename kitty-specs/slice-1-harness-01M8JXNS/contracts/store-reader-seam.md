# Contract: stopped-store reader seam

**Owner:** mission A (`slice-1-walking-skeleton`, worker B). **Consumer:** this mission's
store-access harness part (WP06). Agreed between the two workers on 2026-11-29 and
amended the same day; merged to `main` at 94392db (PR #9). This file restates the merged
exported API. This mission never edits either package.

## Packages

- `internal/storage/keylayout`: the production key codec for the slice-1 store families.
  It owns `PartKind` and `ErrUnknownFamily`.
- `internal/storage/stoppedstore`: raw access to a stopped server's `store.db`. It
  imports only bbolt and `keylayout`. The product binary (`cmd/agent-bus`) never imports
  it. The caller is responsible for RFC 8785 canonicalisation of `store_write` records.

```go
// package keylayout
type PartKind int
const (
	PartString PartKind = iota // non-empty UTF-8 string without NUL
	PartUint64                 // eight-byte big-endian unsigned integer
)
var ErrUnknownFamily error

func Layout(bucket, family string) ([]PartKind, error)        // independent copy
func Encode(bucket, family string, key []any) ([]byte, error) // parts joined by NUL
func Decode(bucket, family string, raw []byte) ([]any, error)

// package stoppedstore
type Mode int
const (
	ReadOnly Mode = iota // shared lock, scans only
	ReadWrite            // exclusive lock, scans and writes
)
var (
	ErrServerRunning error // lock not acquired within the timeout
	ErrNoStore       error // store.db missing or zero length
	ErrUnknownFamily = keylayout.ErrUnknownFamily
	ErrReadOnly      error // Put on a ReadOnly store
)

type Store struct{ /* unexported */ }
type Record struct {
	Key []any  // string or uint64 per the layout
	Raw []byte // an owned copy of the stored value, verbatim
}

func KeyLayout(bucket, family string) ([]keylayout.PartKind, error)
func EncodeKey(bucket, family string, key []any) ([]byte, error)
func DecodeKey(bucket, family string, raw []byte) ([]any, error)

func Open(root string, mode Mode) (*Store, error)
func (s *Store) Close() error
func (s *Store) Scan(bucket, family string) ([]Record, error)
func (s *Store) Put(bucket, family string, key []any, value []byte) error
```

Sentinel errors are matched with `errors.Is`.

## Behaviour the harness relies on

- **Open** opens `<root>/store.db`. It returns `ErrNoStore` for a missing or zero-length
  file (checked before and after bbolt opens it; the file is never created), and
  `ErrServerRunning` when the lock is not acquired within 250 ms. It never migrates or
  stamps a generation. The caller must not truncate or reset the file concurrently with
  `Open`; the harness serialises those operations with it.
- **Scan** returns the family's records in encoded key order. A missing top-level or
  nested bucket gives an empty slice; nested-bucket entries are skipped; an undecodable
  key fails the scan.
- **Put** stores the value verbatim, creating the top-level and nested buckets, and
  replaces an existing record with the same key. No canonicalising, validation or
  generation stamping.

## Key parts

- `Encode` accepts `string`, `uint64`, non-negative `int`/`int64`, a `json.Number` that
  is a plain decimal integer (digits only), or an integral `float64` below 2^53, so
  JSON-decoded vector key parts work directly. `Decode` (and so `Scan`) returns `string`
  or `uint64`.
- String parts must be non-empty, valid UTF-8 and free of NUL: `Encode` refuses `""`,
  and `Decode` refuses an empty segment.
- Error messages name the bucket, family and key (decoded parts, or the raw key bytes in
  hex), never value bytes.

## What the harness keeps

- `where` and `key_parts` matching, where `null` means any part. The harness matches
  `null` itself and never passes `null` or `""` to `EncodeKey`. Before comparing, it
  reads the family's `KeyLayout` and converts each non-null vector part of kind
  `PartUint64` (a JSON integer, or the `json.Number` that `unix_ms:` produces) to
  `uint64`, so it compares with what `Scan` returns.
- `unix_ms:` substitution of deadline key parts.
- Family-schema checks on `Raw` for `store` steps. A `store_write` `raw_text` is written
  verbatim and never schema-checked (the older- and newer-format vectors write records
  the current schema rejects).
- RFC 8785 canonicalisation of a `store_write` `record`.
- The README's record comparison rules.
- Waiting for the server process to exit after `server_stop` before `Open`. A lock
  still held after the wait (`ErrServerRunning`) fails the step.
- The store root must resolve inside the vector workspace; anything else fails the step.

## What each vector family needs

| Vectors | Needs |
|---|---|
| `store.json` (`st-*`), `join-approval-kept-on-slot-failure`, `attach-wrong-nonce`, `attach-readiness-timing`, `attach-last-notified` | `Open(ReadOnly)`, `Scan`, `KeyLayout` (for `key_parts`) |
| `store-reopen.json` `st-corrupt` | `Open(ReadWrite)`, `Put` of a canonical record with an extra member |
| `store-reopen.json` `st-older-format`, `st-newer-format` | `Open(ReadWrite)`, `Put` of `raw_text` under `storage/meta` key `meta` (sets `format_version`), surviving byte for byte to `controller run` |
