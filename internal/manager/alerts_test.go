package manager

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

var testTime = time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

const (
	delivery = "d-00000000000000000000000001"
	message  = "m-00000000000000000000000001"
)

type fixedClock struct{ at time.Time }

func (c fixedClock) Now() time.Time { return c.at }

func managerStore(t *testing.T, publisher Publisher, leads Leads) (*storage.Store, *Service) {
	t.Helper()
	store := storagetest.TempStore(t, Families(), nil)
	return store, New(store.Owner("manager"), fixedClock{testTime.Add(time.Minute)}, Deps{Publisher: publisher, Leads: leads})
}

func readAlerts(t *testing.T, store *storage.Store, service *Service) []alertRecord {
	t.Helper()
	var records []alertRecord
	err := store.View(func(tx *storage.Tx) error {
		return service.owned.In(tx).Scan(alertsFamily, nil, func(_ []any, raw []byte) error {
			var record alertRecord
			if err := json.Unmarshal(raw, &record); err != nil {
				return err
			}
			records = append(records, record)
			return nil
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	return records
}

func TestAlertShape(t *testing.T) {
	const schemaID = "urn:agent-bus:contract:store.manager.alerts:1"
	compiler := jsonschema.NewCompiler()
	for id, path := range map[string]string{
		schemaID:                          "store/manager-alerts.schema.json",
		"urn:agent-bus:contract:common:1": "common.schema.json",
	} {
		loadManagerSchema(t, compiler, id, path)
	}
	schema, err := compiler.Compile(schemaID)
	if err != nil {
		t.Fatal(err)
	}
	const base = `{"schema_version":1,"id":"example","revision":1,"generation":1,"created_at":"2026-01-01T00:00:00.000Z","updated_at":"2026-01-01T00:00:00.000Z","last_change":{"by":"rule","name":"not_begun","actor":null},"rule":"not_begun","subject":"` + delivery + `","episode":1,"raised_at":"2026-01-01T00:00:00.000Z","message":null}`
	away := strings.NewReplacer(`"rule":"not_begun"`, `"rule":"session_away"`, delivery, "s-00000000000000000000000001").Replace(base[:len(base)-1]) +
		`,"away":{"project":"example","role":"worker","seat":null,"since":"2026-01-01T00:00:00.000Z","held_until":"2026-01-04T00:00:00.000Z"}}`
	for _, tc := range []struct {
		raw   string
		valid bool
	}{
		{base, true},
		{strings.Replace(base, `"message":null`, `"message":"`+message+`"`, 1), true},
		{strings.Replace(base, `"episode":1`, `"episode":0`, 1), false},
		{strings.Replace(base, `"message":null`, `"message":"invalid"`, 1), false},
		{strings.Replace(base, `,"message":null`, "", 1), false},
		// Risk: the session_away record (D109) drifts from its schema: it names
		// the session and carries away; a delivery rule carries neither.
		{strings.Replace(away, `}}`, `},"extra":1}`, 1), false},
		{away, true},
		{strings.Replace(away, `"seat":null`, `"seat":"example-seat"`, 1), true},
		{strings.Replace(away, `"subject":"s-`, `"subject":"d-`, 1), false},
		{away[:strings.Index(away, `,"away"`)] + "}", false},
		{strings.Replace(away, `"rule":"session_away"`, `"rule":"not_begun"`, 1), false},
		{strings.Replace(away, `,"held_until":"2026-01-04T00:00:00.000Z"`, "", 1), false},
	} {
		value, err := jsonschema.UnmarshalJSON(strings.NewReader(tc.raw))
		if err != nil {
			t.Fatal(err)
		}
		_, refusal := contract.Decode([]byte(tc.raw), alertShape)
		if err := schema.Validate(value); (err == nil) != tc.valid || (refusal == nil) != tc.valid {
			t.Errorf("valid=%v, JSON Schema error=%v, decoder error=%v", tc.valid, err, refusal)
		}
	}
}

func loadManagerSchema(t *testing.T, compiler *jsonschema.Compiler, id, path string) {
	t.Helper()
	file, err := os.Open("../../docs/design/slice-1-contracts/schemas/" + path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	value, err := jsonschema.UnmarshalJSON(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := compiler.AddResource(id, value); err != nil {
		t.Fatal(err)
	}
}

func TestStalledCommittingRefusalAndRollback(t *testing.T) {
	var published int
	publisher := &fakePublisher{
		DeliveryStateFunc: func(*storage.Tx, string) (core.DeliveryState, error) {
			return core.DeliveryState{Episode: 1}, nil
		},
		PublishAlertFunc: func(_ *storage.Tx, project, to string, event core.AlertEvent, at time.Time) (string, error) {
			published++
			// Risk: the alert queued at commit names another request, or none.
			request := event.Request
			event.Request = nil
			want := core.AlertEvent{Rule: core.RuleDeliveryStalled, Delivery: delivery, Episode: 1}
			if event != want || request == nil || *request != message || project != "example" || to != "lead" || !at.Equal(testTime) {
				t.Errorf("unexpected alert publication: %s %s %+v %s", project, to, event, at)
			}
			return message, nil
		},
	}
	leads := &fakeLeads{LiveLeadAtFunc: func(*storage.Tx, string, time.Time) (string, bool, error) {
		return "lead", true, nil
	}}
	store, service := managerStore(t, publisher, leads)
	for _, failure := range []*contract.Refusal{
		contract.Refuse(contract.CodeSessionExpired),
		contract.Refuse(contract.CodeSessionExpired).Committing(),
	} {
		err := store.Update(func(tx *storage.Tx) error {
			tx.SetNow(testTime.Add(time.Minute))
			change := storage.Change{By: "command", Name: "example"}
			tx.Change(change)
			request := message
			ref := core.DeliveryRef{ID: delivery, Project: "example", Request: &request}
			for range 2 {
				if err := service.Stalled(tx, ref, core.RuleDeliveryStalled, testTime); err != nil {
					return err
				}
			}
			if tx.CurrentChange() != change || published != 0 {
				t.Error("Stalled changed the caller stamp or published before commit")
			}
			return failure
		})
		if !errors.Is(err, failure) {
			t.Fatalf("Update error = %v", err)
		}
		records := readAlerts(t, store, service)
		if !failure.Commit {
			if len(records) != 0 || published != 0 {
				t.Fatal("rolled-back request left an alert")
			}
			continue
		}
		if published != 1 || len(records) != 1 || records[0].Message == nil || *records[0].Message != message ||
			records[0].RaisedAt != contract.FormatTime(testTime) {
			t.Fatalf("committing refusal: published=%d, records=%+v", published, records)
		}
	}
}

func TestRestoreStalledAlertAttribution(t *testing.T) {
	for _, name := range []string{"raise", "rearm"} {
		t.Run(name, func(t *testing.T) {
			store, service := managerStore(t, &fakePublisher{
				DeliveryStateFunc: func(*storage.Tx, string) (core.DeliveryState, error) {
					return core.DeliveryState{Episode: 1}, nil
				},
			}, &fakeLeads{LiveLeadAtFunc: func(*storage.Tx, string, time.Time) (string, bool, error) {
				return "", false, nil
			}})
			ref := core.DeliveryRef{ID: delivery}
			key := []any{core.RuleDeliveryStalled, delivery, uint64(1)}
			err := store.Update(func(tx *storage.Tx) error {
				tx.SetNow(testTime.Add(time.Minute))
				bucket := service.owned.In(tx)
				if name == "rearm" {
					tx.Change(storage.Change{By: "rule", Name: core.RuleDeliveryStalled})
					id := message
					seed := alertRecord{ID: core.RuleDeliveryStalled + "/" + delivery + "/1",
						Rule: core.RuleDeliveryStalled, Subject: delivery, Episode: 1,
						RaisedAt: contract.FormatTime(testTime), Message: &id}
					if err := bucket.PutRecord(alertsFamily, key, seed); err != nil {
						return err
					}
				}
				restore := storage.Change{By: "rule", Name: "restore"}
				tx.Change(restore)
				if err := service.RestoreStalled(tx, ref, testTime.Add(time.Minute)); err != nil {
					return err
				}
				raw, _, err := bucket.Get(alertsFamily, key)
				if err != nil {
					return err
				}
				var alert struct {
					LastChange storage.Change `json:"last_change"`
					Rule       string         `json:"rule"`
					Message    *string        `json:"message"`
				}
				if err := json.Unmarshal(raw, &alert); err != nil {
					return err
				}
				if alert.Rule != core.RuleDeliveryStalled || alert.LastChange != restore || alert.Message != nil {
					t.Errorf("alert rule = %q, last change = %+v, pending = %t", alert.Rule, alert.LastChange, alert.Message == nil)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

const awaySession = "s-00000000000000000000000001"

func awayView(project, role string) core.SessionView {
	return core.SessionView{ID: awaySession, Project: project, Role: role, State: "away"}
}

func openAwayNote(t *testing.T, store *storage.Store, service *Service, view core.SessionView, episode uint64, since time.Time) {
	t.Helper()
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(since.Add(time.Hour)) // a lazy lapse: the record is dated from since, not the clock
		tx.Change(storage.Change{By: "rule", Name: core.RuleSessionLease})
		return service.OpenAwayNote(tx, view, episode, since, since.Add(72*time.Hour))
	}); err != nil {
		t.Fatal(err)
	}
}

// Risk (NFR-005): a repeated lapse call duplicates or rewrites the away note,
// or a later episode reuses the first record.
func TestOpenAwayNoteOnePerEpisode(t *testing.T) {
	store, service := managerStore(t, &fakePublisher{}, &fakeLeads{LiveLeadAtFunc: func(*storage.Tx, string, time.Time) (string, bool, error) {
		return "", false, nil
	}})
	seat := "example-seat"
	view := awayView("example", "worker")
	openAwayNote(t, store, service, view, 1, testTime)
	view.Seat = &seat
	openAwayNote(t, store, service, view, 1, testTime.Add(time.Minute)) // the repeat changes nothing
	openAwayNote(t, store, service, view, 2, testTime.Add(time.Hour))
	at := contract.FormatTime
	want := []alertRecord{
		{ID: "session_away/" + awaySession + "/1", Rule: "session_away", Subject: awaySession, Episode: 1, RaisedAt: at(testTime),
			Away: &core.AwayNote{Project: "example", Role: "worker", Since: at(testTime), HeldUntil: at(testTime.Add(72 * time.Hour))}},
		{ID: "session_away/" + awaySession + "/2", Rule: "session_away", Subject: awaySession, Episode: 2, RaisedAt: at(testTime.Add(time.Hour)),
			Away: &core.AwayNote{Project: "example", Role: "worker", Seat: &seat, Since: at(testTime.Add(time.Hour)), HeldUntil: at(testTime.Add(73 * time.Hour))}},
	}
	if got := readAlerts(t, store, service); !reflect.DeepEqual(got, want) {
		t.Fatalf("away notes = %+v, want %+v", got, want)
	}
}
