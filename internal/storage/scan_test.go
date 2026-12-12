package storage

import (
	"errors"
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestCompositeScanBoundaries(t *testing.T) {
	twoStrings := [][]any{{"a", "x"}, {"a", "y"}, {"ab", "x"}}
	deadlines := [][]any{{uint64(2), "s-1", "lease"}, {uint64(10), "s-1", "lease"}, {uint64(10), "s-2", "lease"}, {uint64(11), "s-1", "lease"}}
	for _, tc := range []struct {
		family        string
		keys          [][]any // expected storage order
		prefix        []any
		from, through int // matching range for Scan, and inclusive bound for ScanTo
	}{
		{"governance/roles", twoStrings, []any{"a"}, 0, 2},
		{"governance/policies", [][]any{{"s-a", uint64(2)}, {"s-a", uint64(10)}, {"s-ab", uint64(2)}}, []any{"s-a"}, 0, 2},
		{"messaging/inbox", [][]any{{"s-a", uint64(2), "m-1"}, {"s-a", uint64(10), "m-2"}, {"s-ab", uint64(2), "m-3"}}, []any{"s-a"}, 0, 2},
		{"membership/session_by_conversation", [][]any{
			{"a", "b", "c", "d"}, {"a", "b", "c", "e"}, {"a", "b", "cd", "d"}, {"a", "bc", "c", "d"}, {"ab", "b", "c", "d"},
		}, []any{"a", "b", "c"}, 0, 2},
		{"membership/deadlines", deadlines, []any{uint64(10)}, 1, 3},
		{"messaging/deadlines", deadlines, []any{uint64(10)}, 1, 3},
		{"manager/alerts", [][]any{{"a", "b", uint64(2)}, {"a", "b", uint64(10)}, {"a", "bc", uint64(2)}}, []any{"a", "b"}, 0, 2},
		{"messaging/obligations", twoStrings, []any{"a"}, 0, 2},
		{"status/observations", twoStrings, []any{"a"}, 0, 2},
		{"membership/acknowledgements", twoStrings, []any{"a"}, 0, 2},
	} {
		t.Run(tc.family, func(t *testing.T) {
			ownerName, family, _ := strings.Cut(tc.family, "/")
			s := tempStore(t, []Family{{tc.family, Index, indexShape(nil), false}}, nil)
			owner := s.Owner(ownerName)
			mustOK(t, s.Update(func(tx *Tx) error {
				stampTestTx(tx)
				b := owner.In(tx)
				for i := len(tc.keys) - 1; i >= 0; i-- {
					mustOK(t, b.PutIndex(family, tc.keys[i], nil))
				}
				return nil
			}))
			mustOK(t, s.View(func(tx *Tx) error {
				b := owner.In(tx)
				checkScan(t, b.Scan, family, nil, tc.keys)
				checkScan(t, b.Scan, family, tc.prefix, tc.keys[tc.from:tc.through])
				checkScan(t, b.ScanTo, family, tc.prefix, tc.keys[:tc.through])
				checkScan(t, b.ScanTo, family, tc.keys[0], tc.keys[:1])
				return nil
			}))
		})
	}
}

func TestScanFromIncludesBoundaryInSequenceOrder(t *testing.T) {
	const family = "messages"
	s := tempStore(t, []Family{{Name: "messaging/messages", Kind: Index, Shape: indexShape(nil)}}, nil)
	owner := s.Owner("messaging")
	mustOK(t, s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		for seq := uint64(5); seq > 0; seq-- {
			mustOK(t, owner.In(tx).PutIndex(family, []any{seq}, nil))
		}
		return nil
	}))
	mustOK(t, s.View(func(tx *Tx) error {
		b := owner.In(tx)
		bound := []any{uint64(3)}
		checkScan(t, b.ScanFrom, family, bound, [][]any{{uint64(3)}, {uint64(4)}, {uint64(5)}})

		stop := errors.New("history page full")
		var visited [][]any
		err := b.ScanFrom(family, bound, func(key []any, _ []byte) error {
			visited = append(visited, key)
			return stop
		})
		if err != stop || !reflect.DeepEqual(visited, [][]any{bound}) {
			t.Errorf("stopped scan visited %v and returned %v, want [%v] and %v", visited, err, bound, stop)
		}
		return nil
	}))
}

type scanMethod func(string, []any, func([]any, []byte) error) error

func checkScan(t *testing.T, scan scanMethod, family string, bound []any, want [][]any) {
	t.Helper()
	var got [][]any
	mustOK(t, scan(family, bound, func(key []any, raw []byte) error {
		if string(raw) != `{"schema_version":1}` {
			t.Errorf("scan returned unexpected value %s", raw)
		}
		got = append(got, key)
		return nil
	}))
	if !reflect.DeepEqual(got, want) {
		t.Errorf("scan bound %v returned %v, want %v", bound, got, want)
	}
}

func TestSessionScanPrefixLengthsAndInvalidKeys(t *testing.T) {
	s := tempStore(t, []Family{
		{"membership/session_by_conversation", Index, indexShape(nil), false},
		{"membership/sessions", Index, indexShape(nil), false},
	}, nil)
	owner := s.Owner("membership")
	const family = "session_by_conversation"
	keys := [][]any{{"a", "b", "c", "1"}, {"a", "b", "cd", "2"}, {"a", "bc", "c", "3"}, {"ab", "b", "c", "4"}}
	mustOK(t, s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		b := owner.In(tx)
		for _, key := range keys {
			mustOK(t, b.PutIndex(family, key, nil))
			mustOK(t, b.PutIndex("sessions", key[3:], nil))
		}
		for _, key := range [][]any{{"a"}, {"a", "b", "c", 1}} {
			if _, _, err := b.Get(family, key); err == nil {
				t.Errorf("Get accepted invalid key %v", key)
			}
			if err := b.Put(family, key, []byte("{}")); err == nil {
				t.Errorf("Put accepted invalid key %v", key)
			}
			if err := b.Delete(family, key); err == nil {
				t.Errorf("Delete accepted invalid key %v", key)
			}
		}
		return nil
	}))
	mustOK(t, s.View(func(tx *Tx) error {
		b := owner.In(tx)
		for n := 1; n <= 3; n++ {
			checkScan(t, b.Scan, family, keys[0][:n], keys[:4-n])
			checkScan(t, b.ScanTo, family, keys[0][:n], keys[:4-n])
		}
		checkScan(t, b.Scan, "sessions", nil, [][]any{{"1"}, {"2"}, {"3"}, {"4"}})
		checkScan(t, b.Scan, family, []any{"missing"}, nil)
		callback := func([]any, []byte) error {
			t.Error("invalid scan invoked callback")
			return nil
		}
		for _, err := range []error{
			b.Scan(family, keys[0], callback),
			b.Scan(family, []any{42}, callback),
			b.ScanTo(family, nil, callback),
			b.ScanTo(family, []any{"a", "b", "c", "d", "e"}, callback),
		} {
			if err == nil {
				t.Error("accepted invalid scan bound")
			}
		}
		stop := errors.New("stop scanning")
		for _, scan := range []scanMethod{b.Scan, b.ScanTo} {
			calls := 0
			err := scan(family, []any{"a"}, func([]any, []byte) error {
				calls++
				return stop
			})
			if err != stop || calls != 1 {
				t.Errorf("stopped scan returned %v after %d calls", err, calls)
			}
		}
		return nil
	}))
}

func TestScanMixedKeyExtremesAndInvalidBounds(t *testing.T) {
	const family = "policies"
	s := tempStore(t, []Family{{"governance/policies", Index, indexShape(nil), false}}, nil)
	owner := s.Owner("governance")
	keys := [][]any{{"a", uint64(0)}, {"a", uint64(math.MaxUint64)}, {"ab", uint64(0)}}
	mustOK(t, s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		for _, key := range keys {
			mustOK(t, owner.In(tx).PutIndex(family, key, nil))
		}
		return nil
	}))
	mustOK(t, s.View(func(tx *Tx) error {
		b := owner.In(tx)
		checkScan(t, b.Scan, family, []any{"a"}, keys[:2])
		checkScan(t, b.ScanTo, family, []any{"a"}, keys[:2])
		checkScan(t, b.ScanTo, family, keys[0], keys[:1])
		checkScan(t, b.ScanTo, family, keys[1], keys[:2])

		callback := func([]any, []byte) error {
			t.Fatal("invalid bound invoked callback")
			return nil
		}
		for _, tc := range []struct {
			scan   scanMethod
			family string
			bound  []any
			want   string
		}{
			{b.Scan, family, []any{""}, "governance/policies key [ 0]: part 1 must be a non-empty UTF-8 string without NUL"},
			{b.ScanTo, family, []any{"a", -1}, "governance/policies key [a -1]: part 2 is not an accepted uint64"},
			{b.ScanTo, family, []any{42, -1}, "governance/policies key [42 -1]: part 1 must be a non-empty UTF-8 string without NUL"},
			{b.Scan, family, []any{42, -1}, "invalid storage scan key length"},
			{b.ScanTo, family, nil, "invalid storage scan key length"},
			{b.ScanTo, family, []any{"a", 0, "extra"}, "invalid storage scan key length"},
			{b.ScanTo, "roles", nil, "unknown storage family governance/roles"},
		} {
			if err := tc.scan(tc.family, tc.bound, callback); err == nil || err.Error() != tc.want {
				t.Errorf("scan %s bound %v returned %v, want %q", tc.family, tc.bound, err, tc.want)
			}
		}
		return nil
	}))
}

func TestScanToReportsMalformedKeyAfterInclusiveBound(t *testing.T) {
	const family = "policies"
	s := tempStore(t, []Family{{"governance/policies", Index, indexShape(nil), false}}, nil)
	owner := s.Owner("governance")
	valid := []any{"a", uint64(0)}
	mustOK(t, s.Update(func(tx *Tx) error {
		stampTestTx(tx)
		mustOK(t, owner.In(tx).PutIndex(family, valid, nil))
		return tx.engine.Put("governance", family, []byte{'b', 0}, []byte(`{"schema_version":1}`))
	}))
	mustOK(t, s.View(func(tx *Tx) error {
		var got [][]any
		err := owner.In(tx).ScanTo(family, []any{"a"}, func(key []any, _ []byte) error {
			got = append(got, key)
			return nil
		})
		if !reflect.DeepEqual(got, [][]any{valid}) {
			t.Errorf("callbacks before corrupt key = %v, want %v", got, [][]any{valid})
		}
		const want = "governance/policies key 6200: truncated uint64 in part 2"
		if err == nil || err.Error() != want {
			t.Errorf("scan error = %v, want %q", err, want)
		}
		return nil
	}))
}
