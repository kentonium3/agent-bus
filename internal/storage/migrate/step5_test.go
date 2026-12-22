package migrate

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/stoppedstore"
)

// Format-5 sequence (contract-tests.md D109, K-2). The st-migrate-format-5
// vectors own the roster through the product and the pinned format-4 binary.
const (
	goneSession        = "s-00000000000000000000000003"
	leftSession        = "s-00000000000000000000000004"
	ruleRetiredSession = "s-00000000000000000000000005"
	oldRetiredSession  = "s-00000000000000000000000006"
	leaseDeadline      = "2000-01-01T01:00:00.000Z"
	retireDeadline     = "2000-01-08T00:00:00.000Z"
	// The rule-retired row is written a day after the others, so its
	// updated_at differs from every deadline in the fixture.
	ruleRetiredAt = "2000-01-02T00:00:00.000Z"
)

func format4SessionFixture(t *testing.T, extra func(*storage.Bucket) error) string {
	t.Helper()
	root := fixtureWithFamilies(t, frozenFamilies[4], func(s *storage.Store, tx *storage.Tx) error {
		at, err := contract.ParseTime(fixtureTime)
		if err != nil {
			return err
		}
		tx.SetNow(at)
		if err := seedPending(s, tx); err != nil {
			return err
		}
		b := s.Owner("membership").In(tx)
		for _, row := range []struct {
			id, state string
			deadline  any
			rule      bool
		}{
			{assignee, "idle", nil, false},
			{requester, "working", nil, false},
			{goneSession, "gone", retireDeadline, false},
			{leftSession, "left", nil, false},
			{oldRetiredSession, "retired", nil, false},
			// A recent rule retirement with a valid deadline: still deliberate (A-5).
			{ruleRetiredSession, "retired", retireDeadline, true},
		} {
			if row.rule {
				tx.SetNow(at.Add(24 * time.Hour))
				tx.Change(storage.Change{By: "rule", Name: "retirement"})
			}
			if err := b.PutRecord("sessions", []any{row.id}, map[string]any{
				"id": row.id, "agent": agent, "conversation_ref": "conversation-" + row.id[len(row.id)-1:], "project": "example", "role": "worker",
				"state": row.state, "presence": "idle", "restriction": "none", "lease_deadline": leaseDeadline,
				"retire_deadline": row.deadline, "incarnation": 1, "seat": nil,
			}); err != nil {
				return err
			}
		}
		if extra != nil {
			return extra(b)
		}
		return nil
	})
	rewriteFormat(t, root, 4)
	return root
}

// storeRows reads every family row of a stopped store, including the
// outstanding delivery and its open obligation, keyed by family and raw key.
func storeRows(t *testing.T, root string) map[string][]byte {
	t.Helper()
	db, err := stoppedstore.Open(root, stoppedstore.ReadOnly)
	must(t, err)
	defer func() { must(t, db.Close()) }()
	rows := map[string][]byte{}
	for _, family := range frozenFamilies[4] {
		owner, name, _ := strings.Cut(family.Name, "/")
		scanned, err := db.Scan(owner, name)
		must(t, err)
		for _, row := range scanned {
			key, err := stoppedstore.EncodeKey(owner, name, row.Key)
			must(t, err)
			rows[family.Name+"/"+string(key)] = row.Raw
		}
	}
	return rows
}

// strictFormat4Reader stands in for the format-4 binary: the frozen format-4
// registry is the shape set that binary read. The pinned binary itself runs in
// the st-migrate-format-5-rollback vector.
func strictFormat4Reader(root string) error {
	return storage.WithMigrationStore(root, Families(), false, func(m *storage.MigrationStore, _ int) error {
		return m.StrictReopen(4, nil)
	})
}

// Risk: the cutover loses session data, lets a format-4 retired session
// resume by inferring a rule cause from its last change or a timestamp (A-5),
// leaves away_episode null, touches another family or outstanding work, cannot
// be rerun, or cannot be rolled back to the format-4 store.
func TestFormat5CutoverAddsSessionFieldsAndRollsBack(t *testing.T) {
	root := format4SessionFixture(t, nil)
	storePath := filepath.Join(root, "store.db")
	before := storeRows(t, root)
	sourceGeneration := migrationMeta(t, root).Generation

	result, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	must(t, err)
	if result.FromVersion != 4 || result.ToVersion != 5 || len(result.Steps) != 1 || result.Steps[0].Name != "format-5" {
		t.Fatalf("migration = %+v", result)
	}
	if manifest := assertMigrationSnapshot(t, result, 4); manifest.Generation != sourceGeneration {
		t.Fatalf("rollback snapshot generation = %d, want source %d", manifest.Generation, sourceGeneration)
	}

	// 1. Each session gains the four members and keeps everything else,
	// including revision, timestamps and last_change. Every retired row is
	// deliberate. Other families keep their bytes.
	retirements := map[string]any{
		// A valid deadline dates the retirement; the rule change is not read as a cause.
		ruleRetiredSession: map[string]any{"cause": "deliberate", "at": retireDeadline},
		// Without a deadline the record's last change time dates it.
		oldRetiredSession: map[string]any{"cause": "deliberate", "at": fixtureTime},
	}
	after := storeRows(t, root)
	sessions := 0
	for name, raw := range before {
		if !strings.HasPrefix(name, "membership/sessions/") {
			if !bytes.Equal(after[name], raw) {
				t.Errorf("%s changed: %s", name, after[name])
			}
			continue
		}
		sessions++
		var want, got map[string]any
		must(t, json.Unmarshal(raw, &want))
		must(t, json.Unmarshal(after[name], &got))
		want["away_since"], want["away_episode"], want["returned_at"] = nil, float64(0), nil
		want["retirement"] = retirements[want["id"].(string)]
		if !reflect.DeepEqual(got, want) {
			t.Errorf("session %s = %s", name, after[name])
		}
	}
	if sessions != 6 || len(after) != len(before) {
		t.Fatalf("migrated %d sessions; %d rows before, %d after", sessions, len(before), len(after))
	}
	var ruleRow struct {
		UpdatedAt  string         `json:"updated_at"`
		LastChange storage.Change `json:"last_change"`
	}
	must(t, json.Unmarshal(after["membership/sessions/"+sessionKey(t, ruleRetiredSession)], &ruleRow))
	if ruleRow.LastChange.By != "rule" || ruleRow.LastChange.Name != "retirement" || ruleRow.UpdatedAt != ruleRetiredAt {
		t.Fatalf("the rule-retired fixture row = %+v", ruleRow)
	}

	// 2. The upgraded store reopens strictly through the live reader.
	store, err := storage.Open(root, Families(), storage.Options{ReadOnly: true})
	must(t, err)
	must(t, store.Close())

	// 3. Rerunning is a no-op.
	upgraded := read(t, storePath)
	rerun, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	must(t, err)
	if rerun.FromVersion != 5 || len(rerun.Steps) != 0 || rerun.Snapshot != nil || !bytes.Equal(read(t, storePath), upgraded) {
		t.Fatalf("rerun = %+v", rerun)
	}
	refusal(t, strictFormat4Reader(root), contract.CodeMigrationRequired)

	// 4. Restoring the pre-upgrade snapshot gives the format-4 reader its
	// store back, with the outstanding delivery and obligation intact (P15).
	copySnapshot(t, *result.Snapshot, storePath)
	assertFormat(t, root, 4)
	must(t, strictFormat4Reader(root))
	journal(t, root, 0)
	if !reflect.DeepEqual(storeRows(t, root), before) {
		t.Fatal("format-4 restore changed sessions or outstanding work")
	}
}

func sessionKey(t *testing.T, id string) string {
	t.Helper()
	key, err := stoppedstore.EncodeKey("membership", "sessions", []any{id})
	must(t, err)
	return string(key)
}

// Risk: a corrupt session is skipped or half-migrated, leaving a partially
// upgraded store.
func TestFormat5CorruptSessionLeavesFormat4Store(t *testing.T) {
	root := format4SessionFixture(t, func(b *storage.Bucket) error {
		// Sorts after the valid sessions, so a rewrite precedes it.
		return b.Put("sessions", []any{"s-99999999999999999999999999"}, []byte(`{"schema_version":1}`))
	})
	storePath := filepath.Join(root, "store.db")
	source := read(t, storePath)

	result, err := Migrate(root, storage.CurrentFormat, filepath.Join(root, "snapshots"))
	got := refusal(t, err, contract.CodeRecordCorrupt)
	if want := map[string]any{"bucket": "membership", "family": "sessions"}; !reflect.DeepEqual(got.Data, want) {
		t.Fatalf("refusal data = %v, want %v", got.Data, want)
	}
	// The snapshot shows the 4 -> 5 step ran and refused, not an earlier check.
	if result.Snapshot == nil || result.ToVersion != 4 || len(result.Steps) != 0 || !bytes.Equal(read(t, storePath), source) {
		t.Fatalf("corrupt session changed the store: %+v", result)
	}
	assertFormat(t, root, 4)
	journal(t, root, 0)
}

// Risk: a format-5 session with a null away_episode or an unknown retirement
// cause is accepted, so a later reader cannot tell which episode or cause it has.
func TestFormat5SessionShapeRefusesNullEpisodeAndUnknownCause(t *testing.T) {
	shape := frozenShape(t, 5, "membership/sessions")
	base := func(state, episode, retirement string) []byte {
		return exampleRecord(`"agent":"` + agent + `","conversation_ref":"example","project":"example","role":"worker","state":"` + state +
			`","presence":"idle","restriction":"none","lease_deadline":"` + fixtureTime + `","retire_deadline":null,"incarnation":1,"seat":null,` +
			`"away_since":null,"away_episode":` + episode + `,"retirement":` + retirement + `,"returned_at":null`)
	}
	for _, state := range []string{"idle", "working", "away", "gone", "left", "retired"} {
		if _, refused := contract.Decode(base(state, "0", "null"), shape); refused != nil {
			t.Errorf("state %s refused: %v", state, refused)
		}
	}
	for name, raw := range map[string][]byte{
		"null episode":  base("idle", "null", "null"),
		"unknown cause": base("retired", "0", `{"cause":"expired","at":"`+fixtureTime+`"}`),
	} {
		// Strict reopen reports a shape refusal as record_corrupt.
		if _, refused := contract.Decode(raw, shape); refused == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

// Risk: a stored session_away message passes strict reopen without naming the
// session or its hold, or another rule carries them; the live and the frozen
// format-5 event must both enforce the events/alert.schema.json branch.
func TestFormat5AlertEventEnforcesSessionAwayBranch(t *testing.T) {
	const away = `"session":"` + assignee + `","away":{"project":"example","role":"worker","seat":null,"since":"` + fixtureTime + `","held_until":"` + fixtureTime + `"}`
	const base = `{"rule":"session_away","request":null,"episode":1,` + away + `}`
	shapes := map[string]*contract.Shape{"frozen": memberShape(frozenShape(t, 5, "messaging/messages"), "alert")}
	for _, family := range Families() {
		if family.Name == "messaging/messages" {
			shapes["live"] = memberShape(family.Shape, "alert")
		}
	}
	for _, tc := range []struct {
		name, raw string
		valid     bool
	}{
		{"session_away", base, true},
		{"no session", strings.Replace(base, `"session":"`+assignee+`",`, "", 1), false},
		{"no away", `{"rule":"session_away","request":null,"episode":1,"session":"` + assignee + `"}`, false},
		{"request set", strings.Replace(base, `"request":null`, `"request":"`+requestID+`"`, 1), false},
		{"delivery", strings.Replace(base, `"episode":1`, `"episode":1,"delivery":"`+deliveryID+`"`, 1), false},
		{"commitment", strings.Replace(base, `"episode":1`, `"episode":1,"commitment":"cm-00000000000000000000000001"`, 1), false},
		{"project", strings.Replace(base, `"episode":1`, `"episode":1,"project":"example"`, 1), false},
		{"owner_unreachable", strings.Replace(base, `"episode":1`, `"episode":1,"owner_unreachable":true`, 1), false},
		{"delivery rule", `{"rule":"not_begun","delivery":"` + deliveryID + `","request":"` + requestID + `","episode":1}`, true},
		{"delivery rule with session", `{"rule":"not_begun","delivery":"` + deliveryID + `","request":null,"episode":1,"session":"` + assignee + `"}`, false},
		{"lead_absent with away", `{"rule":"lead_absent","project":"example","request":null,"episode":1,` + away[strings.Index(away, `"away"`):] + `}`, false},
		{"lead_absent", `{"rule":"lead_absent","project":"example","request":null,"episode":1}`, true},
	} {
		for name, shape := range shapes {
			if _, refused := contract.Decode([]byte(tc.raw), shape); (refused == nil) != tc.valid {
				t.Errorf("%s, %s shape: refusal = %v, want valid = %t", tc.name, name, refused, tc.valid)
			}
		}
	}
	if len(shapes) != 2 {
		t.Fatal("no live messaging/messages family")
	}
}
