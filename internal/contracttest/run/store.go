package run

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode/utf16"

	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage/keylayout"
)

func init() {
	register(registration{storeKey, handleStore, managedOnly})
	register(registration{storeWriteKey, handleStoreWrite, managedOnly})
}

func handleStore(ctx context.Context, x *executor, step model.Step, _ []byte, _ string) error {
	s := step.Store
	key, err := storeKeyParts(x.storeAccess(), s.Bucket, s.Family, s.KeyParts, false)
	if err != nil {
		return err
	}
	where := make(map[string]any, len(s.Where))
	for pointer, raw := range s.Where {
		value, err := match.Decode(raw)
		if err != nil {
			return matcherError(err)
		}
		where[pointer] = value
	}

	var records []storedRecord
	err = x.withStore(ctx, false, func(h storeHandle) error {
		var err error
		records, err = h.scan(s.Bucket, s.Family)
		if errors.Is(err, errUnknownFamily) {
			return fmt.Errorf("%w %s/%s", errUnknownFamily, s.Bucket, s.Family)
		}
		return err
	})
	if err != nil {
		return err
	}
	matched := records[:0]
	for _, record := range records {
		if len(key) > 0 && !slices.EqualFunc(key, record.key, func(want, got any) bool {
			return want == nil || want == got
		}) {
			continue
		}
		ok, err := storeMatchesWhere(record.raw, where)
		if err != nil {
			return err
		}
		if ok {
			matched = append(matched, record)
		}
	}
	if len(matched) != s.Count {
		return fmt.Errorf("expected %d records, found %d", s.Count, len(matched))
	}
	if len(s.Records) != len(matched) {
		return errors.New("records length does not match count")
	}

	id := storeSchema(s.Bucket, s.Family)
	opts := x.matchOptions(platform.ToContractPath)
	for i, record := range matched {
		if err := x.schemas(id, record.raw); err != nil {
			return err
		}
		expect := s.Records[i]
		exp := match.Expectation{
			Schema: expect.Schema, Body: expect.Body, Bind: expect.Bind, Vars: expect.Vars,
			Templates: expect.Templates, Differs: expect.Differs, Ignore: expect.Ignore,
		}
		bindings := &stepBindings{vars: &x.vars}
		result, err := match.MatchBody(exp, record.raw, bindings, opts)
		if err != nil {
			return bindings.matcherError(err)
		}
		if err := x.vars.commit(result.Bound); err != nil {
			return err
		}
	}
	return nil
}

func storeMatchesWhere(raw []byte, where map[string]any) (bool, error) {
	if len(where) == 0 {
		return true, nil
	}
	doc, err := match.Decode(raw)
	if err != nil {
		return false, matcherError(err)
	}
	for pointer, want := range where {
		got, err := match.Get(doc, pointer)
		equal, _ := match.Equal(want, got)
		if err != nil || !equal {
			return false, nil
		}
	}
	return true, nil
}

func handleStoreWrite(ctx context.Context, x *executor, step model.Step, _ []byte, _ string) error {
	s := step.StoreWrite
	if (len(s.Record) != 0) == (s.RawText != nil) {
		return errors.New("exactly one of record and raw_text is required")
	}
	key, err := storeKeyParts(x.storeAccess(), s.Bucket, s.Family, s.Key, true)
	if err != nil {
		return err
	}
	var raw []byte
	if s.RawText != nil {
		raw = []byte(*s.RawText)
	} else {
		raw, err = canonicalStoreRecord(s.Record)
		if err != nil {
			return err
		}
		if s.SchemaValid == nil || *s.SchemaValid {
			if err := x.schemas(storeSchema(s.Bucket, s.Family), raw); err != nil {
				return err
			}
		}
	}
	return x.withStore(ctx, true, func(h storeHandle) error {
		return h.put(s.Bucket, s.Family, key, raw)
	})
}

func storeSchema(bucket, family string) string {
	return "urn:agent-bus:contract:store." + bucket + "." + family + ":1"
}

func storeKeyParts(access storeAccess, bucket, family string, raw []json.RawMessage, write bool) ([]any, error) {
	layout, err := access.layout(bucket, family)
	if errors.Is(err, errUnknownFamily) {
		return nil, fmt.Errorf("%w %s/%s", errUnknownFamily, bucket, family)
	}
	if err != nil || (len(raw) == 0 && !write) {
		return nil, err
	}
	if len(raw) != len(layout) {
		return nil, errors.New("key_parts length does not match the family layout")
	}
	key := make([]any, len(raw))
	for i, part := range raw {
		value, err := match.Decode(part)
		if err != nil {
			return nil, matcherError(err)
		}
		if value == nil && !write {
			continue
		}
		if layout[i] == keylayout.PartUint64 {
			n, ok := value.(json.Number)
			u, err := strconv.ParseUint(n.String(), 10, 64)
			if !ok || err != nil {
				return nil, fmt.Errorf("key part %d must be an unsigned 64-bit integer", i)
			}
			key[i] = u
		} else {
			s, ok := value.(string)
			if !ok || s == "" || strings.ContainsRune(s, 0) {
				return nil, fmt.Errorf("key part %d must be a non-empty string without NUL", i)
			}
			key[i] = s
		}
	}
	return key, nil
}

func (x *executor) withStore(ctx context.Context, write bool, act func(storeHandle) error) error {
	mu := x.state("store.lock", func() any { return new(sync.Mutex) }).(*sync.Mutex)
	mu.Lock()
	defer mu.Unlock()
	// Keep server_start from racing the stopped check and the database close.
	x.serverMu.Lock()
	defer x.serverMu.Unlock()
	if x.serverRunningLocked() {
		return errors.New("server is running")
	}
	// Trust boundary: the harness opens a store.db only under a temp root it
	// created itself (x.tmp), never one named by the target or the vector.
	// storeRoot refuses any root outside that area (including symlink and ..
	// escapes) and any store.db that is not a regular file. Within that area
	// we assume nothing else is racing the path swap, so the open is by name.
	root, err := x.storeRoot()
	if err != nil {
		return err
	}
	for range 4 {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		h, err := x.storeAccess().open(root, write)
		if errors.Is(err, errStoreRunning) {
			continue
		}
		if err != nil {
			return err
		}
		return useStore(h, act)
	}
	return errStoreRunning
}

func (x *executor) serverRunningLocked() bool {
	if x.server == nil {
		return false
	}
	select {
	case <-x.server.done:
		return false
	default:
		return true
	}
}

func useStore(h storeHandle, act func(storeHandle) error) (err error) {
	defer func() {
		if closeErr := h.close(); err == nil {
			err = closeErr
		}
	}()
	return act(h)
}

func (x *executor) storeRoot() (string, error) {
	outside := errors.New("store root is outside the vector workspace")
	tmp, err := filepath.EvalSymlinks(x.tmp)
	if err != nil {
		return "", outside
	}
	root, err := filepath.EvalSymlinks(x.vars.storedString("root"))
	if err != nil {
		return "", outside
	}
	rel, err := filepath.Rel(tmp, root)
	if err != nil || !filepath.IsLocal(rel) {
		return "", outside
	}
	info, err := os.Lstat(filepath.Join(root, "store.db"))
	if errors.Is(err, os.ErrNotExist) {
		return "", errNoStore
	}
	if err != nil {
		return "", errors.New("cannot inspect store.db")
	}
	if !info.Mode().IsRegular() {
		return "", errors.New("store.db is not a regular file")
	}
	if info.Size() == 0 {
		return "", errNoStore
	}
	return root, nil
}

func canonicalStoreRecord(raw []byte) ([]byte, error) {
	value, err := match.Decode(raw) // Retains json.Number via UseNumber.
	if err != nil {
		return nil, matcherError(err)
	}
	var out bytes.Buffer
	if err := appendStoreJSON(&out, value); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func appendStoreJSON(out *bytes.Buffer, value any) error {
	switch v := value.(type) {
	case map[string]any:
		keys := make([]string, 0, len(v))
		for key := range v {
			keys = append(keys, key)
		}
		slices.SortFunc(keys, func(a, b string) int {
			return slices.Compare(utf16.Encode([]rune(a)), utf16.Encode([]rune(b)))
		})
		out.WriteByte('{')
		for i, key := range keys {
			if i > 0 {
				out.WriteByte(',')
			}
			appendStoreString(out, key)
			out.WriteByte(':')
			if err := appendStoreJSON(out, v[key]); err != nil {
				return err
			}
		}
		out.WriteByte('}')
	case []any:
		out.WriteByte('[')
		for i, item := range v {
			if i > 0 {
				out.WriteByte(',')
			}
			if err := appendStoreJSON(out, item); err != nil {
				return err
			}
		}
		out.WriteByte(']')
	case string:
		appendStoreString(out, v)
	case json.Number:
		n := v.String()
		if strings.ContainsAny(n, ".eE") {
			return errors.New("store record numbers must be plain integers")
		}
		if n == "-0" {
			n = "0"
		}
		out.WriteString(n)
	case bool:
		out.WriteString(strconv.FormatBool(v))
	case nil:
		out.WriteString("null")
	}
	return nil
}

func appendStoreString(out *bytes.Buffer, s string) {
	const hex = "0123456789abcdef"
	const controls = "\b\t\n\f\r"
	const escapes = "btnfr"
	out.WriteByte('"')
	for _, r := range s {
		switch {
		case r == '"' || r == '\\':
			out.WriteByte('\\')
			out.WriteRune(r)
		case r >= '\b' && r <= '\r' && r != '\v':
			out.WriteByte('\\')
			out.WriteByte(escapes[strings.IndexRune(controls, r)])
		case r < ' ':
			out.WriteString(`\u00`)
			out.WriteByte(hex[r>>4])
			out.WriteByte(hex[r&15])
		default:
			out.WriteRune(r)
		}
	}
	out.WriteByte('"')
}
