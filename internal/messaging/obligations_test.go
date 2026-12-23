package messaging

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

func assertWorkResponse(t *testing.T, operation string, result contract.Result) {
	t.Helper()
	compiler := jsonschema.NewCompiler()
	dir := filepath.Join("..", "..", "docs", "design", "slice-1-contracts", "schemas")
	id := schemaPrefix + "op." + operation + ".response:1"
	for resource, path := range map[string]string{
		schemaPrefix + "common:1":      "common.schema.json",
		schemaPrefix + "envelope:1":    "envelope.schema.json",
		schemaPrefix + "event.alert:1": "events/alert.schema.json",
		id:                             filepath.Join("http", operation+".response.schema.json"),
	} {
		raw, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil {
			t.Fatal(err)
		}
		value, err := jsonschema.UnmarshalJSON(bytes.NewReader(raw))
		if err != nil {
			t.Fatal(err)
		}
		if err := compiler.AddResource(resource, value); err != nil {
			t.Fatal(err)
		}
	}
	schema, err := compiler.Compile(id)
	if err != nil {
		t.Fatal(err)
	}
	if result.Scope != nil {
		scope := *result.Scope
		scope.Origin = "https://bus.example.test"
		result.Scope = &scope
	}
	envelope, err := jsonschema.UnmarshalJSON(bytes.NewReader(contract.Envelope(operation, result)))
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.Validate(envelope); err != nil {
		t.Fatal(err)
	}
}

func TestWorkTwoOpen(t *testing.T) {
	f := newWorkTest(t)
	first, firstDelivery := f.assign(nil)
	second, secondDelivery := f.assign(nil)
	checkLoad := func(want int) {
		t.Helper()
		generation := f.generation()
		f.view(func(tx *storage.Tx) error {
			count, err := f.service.OpenObligations(tx, workerID)
			if err != nil || count != want {
				t.Fatalf("open obligations = %d, %v, want %d", count, err, want)
			}
			return nil
		})
		if f.generation() != generation {
			t.Fatal("counting open obligations advanced generation")
		}
	}
	checkLoad(2)
	f.begin(firstDelivery)
	f.begin(secondDelivery)
	finished := f.finish(first.ID)
	reply := finished.Data.(data)["reply"].(messageProjection)
	if len(f.activities) != 3 || f.activities[0] == nil || *f.activities[0] != "working" ||
		f.activities[1] == nil || *f.activities[1] != "working" || f.activities[2] != nil {
		t.Fatalf("expected two working transitions and a renewal preserving presence, got %v", f.activities)
	}
	checkLoad(1)

	want := []data{
		{"request": first.ID, "assignee": workerID, "requester": leadID, "state": "completed",
			"reply": &reply.ID, "delivery": deliveryProjection{ID: firstDelivery, Consumption: "acknowledged", Handover: "not_handed"}},
		{"request": second.ID, "assignee": workerID, "requester": leadID, "state": "open",
			"reply": (*string)(nil), "delivery": deliveryProjection{ID: secondDelivery, Consumption: "leased", Handover: "not_handed"}},
	}
	for actor, view := range map[string]string{workerID: "assigned", leadID: "requested"} {
		generation := f.generation()
		result, err := f.call("work.read", actor, nil, map[string]string{"view": view})
		scope := &contract.Scope{Project: exampleProject, Session: actor}
		if err != nil || result.Code != contract.CodeOK || !reflect.DeepEqual(result.Scope, scope) ||
			!reflect.DeepEqual(result.Data, data{"obligations": want}) {
			t.Fatalf("work.read %s = %+v, %v, want %+v", view, result, err, want)
		}
		if f.generation() != generation {
			t.Fatalf("work.read %s advanced generation", view)
		}
		assertWorkResponse(t, "work.read", result)
	}
}

func TestWorkReadSuccessorLead(t *testing.T) {
	f := newMessagingTest(t)
	successorID := exampleID('s', 5)
	f.sessions[successorID] = core.SessionView{
		ID: successorID, Agent: exampleID('a', 5), Project: exampleProject, Role: "lead", State: "idle",
	}
	put := func(requester string) core.Published {
		t.Helper()
		var request core.Published
		f.update(func(tx *storage.Tx) error {
			member := f.sessions[requester]
			var err error
			request, err = f.service.publish(tx, core.NewMessage{
				Project: member.Project, Kind: "request", Sender: sessionSender(member),
				To: []string{workerID}, Recipients: []string{workerID}, Body: "Example request.",
			})
			if err != nil {
				return err
			}
			return f.service.saveObligation(tx, &obligationRecord{
				Request: request.ID, Assignee: workerID, Requester: requester,
				State: "open", Delivery: request.Deliveries[0].ID,
			})
		})
		return request
	}
	predecessor := put(leadID)
	put(otherID)
	own := put(successorID)
	put(foreignID)
	// Risk: an away requester's work is hidden from its successor (D109): like
	// a gone one, it is not live, so the successor lead sees the work it requested.
	for id, state := range map[string]string{leadID: "away", foreignID: "gone"} {
		member := f.sessions[id]
		member.State = state
		f.sessions[id] = member
	}

	read := func(actor string) []data {
		t.Helper()
		var views []data
		f.view(func(tx *storage.Tx) error {
			result, err := f.service.readWork(&op.Call{
				Tx: tx, Principal: principal(actor), Query: map[string]string{"view": "requested"},
			})
			if err == nil {
				views = result.Data.(data)["obligations"].([]data)
			}
			return err
		})
		return views
	}
	views := read(successorID)
	if len(views) != 2 || views[0]["request"] != predecessor.ID || views[0]["requester"] != leadID ||
		views[1]["request"] != own.ID || views[1]["requester"] != successorID {
		t.Fatalf("successor's requested view = %+v", views)
	}
	if views := read(workerID); views == nil || len(views) != 0 {
		t.Fatalf("worker's requested view = %+v, want empty array", views)
	}

	calls := 0
	f.service.deps.Members.(*fakeMembers).CurrentLeadFunc = func(_ *storage.Tx, id, project string, _ time.Time) (bool, error) {
		if id != successorID || project != exampleProject {
			t.Fatalf("current lead checked for %s / %s", id, project)
		}
		calls++
		return false, nil
	}
	if views := read(successorID); len(views) != 1 || views[0]["request"] != own.ID || calls != 1 {
		t.Fatalf("removed lead's requested view = %+v, current-lead checks = %d", views, calls)
	}
}

func TestWorkObligationKeys(t *testing.T) {
	f := newMessagingTest(t)
	request := f.publish("request", workerID, otherID)
	f.update(func(tx *storage.Tx) error {
		for i, assignee := range []string{workerID, otherID} {
			if err := f.service.saveObligation(tx, &obligationRecord{
				Request: request.ID, Assignee: assignee, Requester: leadID,
				State: "open", Delivery: request.Deliveries[i].ID,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	f.view(func(tx *storage.Tx) error {
		for i, assignee := range []string{workerID, otherID} {
			o, ok, err := f.service.loadObligation(tx, request.ID, assignee)
			if err != nil || !ok || o.ID != request.ID+"/"+assignee ||
				o.Assignee != assignee || o.Delivery != request.Deliveries[i].ID ||
				o.State != "open" || o.CancelRequested || o.Reply != nil || o.SchemaVersion != 1 {
				t.Fatalf("obligation %d = %+v, %t, %v", i, o, ok, err)
			}
		}
		return nil
	})
}

// Post-merge round 2: a wait refused because its awaited request has ended
// names the work.read view that shows that request to the caller.
func TestRequestEndedView(t *testing.T) {
	f := newMessagingTest(t)
	request := f.publish("request", workerID, otherID)
	save := func(states ...string) {
		f.update(func(tx *storage.Tx) error {
			for i, assignee := range []string{workerID, otherID} {
				if err := f.service.saveObligation(tx, &obligationRecord{
					Request: request.ID, Assignee: assignee, Requester: leadID,
					State: states[i], Delivery: request.Deliveries[i].ID,
				}); err != nil {
					return err
				}
			}
			return nil
		})
	}
	check := func(session string, wantEnded bool, wantView string) {
		t.Helper()
		f.update(func(tx *storage.Tx) error {
			ended, view, err := f.service.RequestEnded(tx, request.ID, session)
			if err != nil || ended != wantEnded || view != wantView {
				t.Errorf("RequestEnded(%q) = %v, %q, %v; want %v, %q", session, ended, view, err, wantEnded, wantView)
			}
			return nil
		})
	}
	save("completed", "open")
	check(workerID, false, "assigned")
	save("completed", "failed")
	check(leadID, true, "requested")
	check(workerID, true, "assigned")
	check(otherID, true, "assigned")
	check("s-example0000000000000000099", true, "")
	check("", true, "")
}
