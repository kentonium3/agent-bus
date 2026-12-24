package messaging

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contract/shapetest"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
	"github.com/santhosh-tekuri/jsonschema/v6"
)

const exampleProject = "example-project"

var (
	leadID      = exampleID('s', 1)
	workerID    = exampleID('s', 2)
	otherID     = exampleID('s', 3)
	foreignID   = exampleID('s', 4)
	departedID  = exampleID('s', 5)
	brokenID    = exampleID('s', 10) // its session record cannot be read
	exampleTime = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
)

func exampleID(prefix byte, number int) string {
	return fmt.Sprintf("%c-%026d", prefix, number)
}

type messagingTest struct {
	t        *testing.T
	store    *storage.Store
	service  *Service
	sessions map[string]core.SessionView
	roles    map[string][]string
}

func newMessagingTest(t *testing.T) *messagingTest {
	f := &messagingTest{
		t: t, store: storagetest.TempStore(t, Families(), nil),
		sessions: map[string]core.SessionView{
			leadID:     {ID: leadID, Agent: exampleID('a', 1), Project: exampleProject, Role: "lead", State: "idle", ConversationRef: "example-conv-lead"},
			workerID:   {ID: workerID, Agent: exampleID('a', 2), Project: exampleProject, Role: "worker", State: "idle", ConversationRef: "example-conv-worker"},
			otherID:    {ID: otherID, Agent: exampleID('a', 3), Project: exampleProject, Role: "worker", State: "idle", ConversationRef: "example-conv-other"},
			foreignID:  {ID: foreignID, Agent: exampleID('a', 4), Project: "example-other", Role: "lead", State: "idle"},
			departedID: {ID: departedID, Agent: exampleID('a', 5), Project: exampleProject, Role: "worker", State: "left"},
		},
		roles: map[string][]string{"worker": {otherID, workerID}, "vacant": {leadID}},
	}
	f.service = New(f.store.Owner("messaging"), nil, Deps{
		Members: &fakeMembers{
			SessionFunc: func(_ *storage.Tx, id string) (core.SessionView, bool, error) {
				if id == brokenID {
					return core.SessionView{}, false, errors.New("example unreadable session")
				}
				session, ok := f.sessions[id]
				return session, ok, nil
			},
			LiveInRoleFunc: func(_ *storage.Tx, project, role string) ([]string, error) {
				if _, known := f.roles[role]; project != exampleProject || !known {
					t.Fatalf("live lookup for unknown project or role %q / %q", project, role)
				}
				return f.roles[role], nil
			},
		},
		Policy: &fakePolicy{RoleFunc: func(_ *storage.Tx, project, role string) (core.RoleEntry, bool, error) {
			_, ok := f.roles[role]
			return core.RoleEntry{}, ok && project == exampleProject, nil
		}},
	})
	return f
}

func stamp(tx *storage.Tx) {
	tx.SetNow(exampleTime)
	tx.Change(storage.Change{By: "command", Name: "message.send", Actor: &leadID})
}

func (f *messagingTest) update(fn func(*storage.Tx) error) {
	f.t.Helper()
	if err := f.store.Update(func(tx *storage.Tx) error {
		stamp(tx)
		return fn(tx)
	}); err != nil {
		f.t.Fatal(err)
	}
}

func (f *messagingTest) view(fn func(*storage.Tx) error) {
	f.t.Helper()
	if err := f.store.View(fn); err != nil {
		f.t.Fatal(err)
	}
}

func (f *messagingTest) generation() uint64 {
	f.t.Helper()
	var generation uint64
	f.view(func(tx *storage.Tx) error {
		generation = tx.Generation()
		return nil
	})
	return generation
}

func principal(id string, grants ...string) op.Principal {
	return op.Principal{Kind: op.Session, SessionID: id, Grants: grants}
}

func (f *messagingTest) operation(name string) op.Op {
	f.t.Helper()
	for _, definition := range f.service.messageOps() {
		if definition.Name == name {
			return definition
		}
	}
	f.t.Fatalf("unknown operation %s", name)
	return op.Op{}
}

func (f *messagingTest) call(name string, p op.Principal, body data, query map[string]string) (contract.Result, error) {
	f.t.Helper()
	definition := f.operation(name)
	var raw json.RawMessage
	if definition.Method == "POST" {
		body["schema_version"] = 1
		var err error
		raw, err = json.Marshal(body)
		if err != nil {
			f.t.Fatal(err)
		}
		if _, refusal := contract.Decode(raw, definition.Shape); refusal != nil {
			f.t.Fatalf("unexpected decoder refusal: %+v", refusal.Data)
		}
	}
	run := f.store.View
	if definition.Method == "POST" {
		run = f.store.Update
	}
	var result contract.Result
	err := run(func(tx *storage.Tx) error {
		if definition.Method == "POST" {
			stamp(tx)
		}
		// The HTTP pipeline enforces the descriptor grant before invoking Handle.
		if definition.Grant != "" && !slices.Contains(p.Grants, definition.Grant) {
			return contract.Refuse(contract.CodeForbidden).WithData(data{"capability": definition.Grant})
		}
		var err error
		result, err = definition.Handle(&op.Call{Tx: tx, Now: tx.Now(), Principal: p, Body: raw, Query: query})
		return err
	})
	return result, err
}

func (f *messagingTest) refused(name string, p op.Principal, body data, query map[string]string, code contract.Code, wantData any, command string) {
	f.t.Helper()
	generation := f.generation()
	_, err := f.call(name, p, body, query)
	var refusal *contract.Refusal
	if !errors.As(err, &refusal) || refusal.Code != code || refusal.Command != command ||
		!reflect.DeepEqual(refusal.Data, wantData) || refusal.Commit {
		f.t.Fatalf("%s = %#v, want %s, data %#v, command %q without commit", name, err, code, wantData, command)
	}
	if after := f.generation(); after != generation {
		f.t.Fatalf("refused %s advanced generation from %d to %d", name, generation, after)
	}
}

func (f *messagingTest) ok(name string, p op.Principal, body data, query map[string]string) contract.Result {
	f.t.Helper()
	result, err := f.call(name, p, body, query)
	if err != nil || result.Code != contract.CodeOK {
		f.t.Fatalf("%s = %+v, %v", name, result, err)
	}
	return result
}

func (f *messagingTest) publish(kind string, recipients ...string) core.Published {
	f.t.Helper()
	var out core.Published
	f.update(func(tx *storage.Tx) error {
		var err error
		out, err = f.service.publish(tx, core.NewMessage{
			Project: exampleProject, Kind: kind, Sender: sessionSender(f.sessions[leadID]),
			To: recipients, Recipients: recipients, Body: "Example message.",
		})
		return err
	})
	return out
}

func TestReplyRetryScopeKeepsProjectReceipts(t *testing.T) {
	f := newMessagingTest(t)
	for _, tc := range []struct {
		conversation string
		want         []any
	}{
		{exampleProject, []any{"session", workerID}},
		{"program:" + exampleProject, []any{"session", workerID, "program", exampleProject}},
	} {
		t.Run(tc.conversation, func(t *testing.T) {
			var parent core.Published
			f.update(func(tx *storage.Tx) error {
				var err error
				parent, err = f.service.publish(tx, core.NewMessage{Project: tc.conversation, Kind: "note",
					Sender: sessionSender(f.sessions[leadID]), Recipients: []string{workerID}, Body: "Example message."})
				return err
			})
			f.view(func(tx *storage.Tx) error {
				got, err := f.service.replyRetryScope(&op.Call{Tx: tx, Principal: principal(workerID),
					Body: fmt.Appendf(nil, `{"reply_to":%q}`, parent.ID)})
				if err == nil && !reflect.DeepEqual(got, tc.want) {
					t.Errorf("retry scope = %v, want %v", got, tc.want)
				}
				return err
			})
		})
	}
}

func TestPublishAndReopen(t *testing.T) {
	root := t.TempDir()
	families := Families()
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, families, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if store != nil {
			store.Close()
		}
	})
	service := New(store.Owner("messaging"), nil, Deps{})
	workRef := "例 📨 {\"status\":\"opaque\"}\n\t e\u0301"
	m := core.NewMessage{Project: exampleProject, Kind: "request", Body: "Example request.",
		Sender: core.MessageSender{Kind: "session", Agent: exampleID('a', 1), Session: leadID, Role: "lead"},
		To:     []string{workerID}, Recipients: []string{workerID, workerID}, WorkRef: &workRef}
	var first core.Published
	err = store.Update(func(tx *storage.Tx) error {
		stamp(tx)
		first, err = service.publish(tx, m)
		return err
	})
	if err != nil || first.Sequence != 1 || len(first.Deliveries) != 1 {
		t.Fatalf("first publish = %+v, %v", first, err)
	}
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = storage.Open(root, families, storage.Options{})
	if err != nil {
		t.Fatal(err)
	}
	service = New(store.Owner("messaging"), nil, Deps{})
	if err := store.Update(func(tx *storage.Tx) error {
		stamp(tx)
		loaded, ok, err := service.loadMessageByID(tx, first.ID)
		if err != nil || !ok || loaded.WorkRef == nil || *messageView(loaded).WorkRef != workRef ||
			!slices.Equal(loaded.Recipients, []string{workerID}) {
			t.Fatalf("reopened message = %+v, %v", loaded, err)
		}
		raw, ok, err := service.owned.In(tx).Get("message_ids", []any{first.ID})
		if err != nil || !ok || string(raw) != `{"schema_version":1,"target":1}` {
			t.Fatalf("message id index = %s, %v", raw, err)
		}
		m.Project = "example-other"
		second, err := service.publish(tx, m)
		if err != nil || second.Sequence != 2 {
			t.Fatalf("second publish = %+v, %v", second, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestPublishAlert(t *testing.T) {
	f := newMessagingTest(t)
	for _, tc := range []struct{ rule, subject, body string }{
		{core.RuleNotBegun, "Work not begun", "Assigned work has not been begun within the stall window."},
		{core.RuleDeliveryStalled, "Stalled delivery", "A work delivery stalled because its holder lost live authority. Let the assignee resume or finish it, reconcile it, or cancel the work."},
	} {
		t.Run(tc.rule, func(t *testing.T) {
			f.update(func(tx *storage.Tx) error {
				before := tx.CurrentChange()
				at := exampleTime.Add(time.Second)
				event := core.AlertEvent{Rule: tc.rule, Delivery: exampleID('d', 1), Episode: 1}
				id, err := f.service.PublishAlert(tx, exampleProject, leadID, event, at)
				if err != nil {
					return err
				}
				if tx.CurrentChange() != before || tx.Now() != exampleTime {
					t.Fatal("alert did not restore transaction context")
				}
				message, ok, err := f.service.loadMessageByID(tx, id)
				change := storage.Change{By: "rule", Name: tc.rule}
				if err != nil || !ok || message.IntentSHA256 != nil || message.Kind != "alert" ||
					message.Subject == nil || *message.Subject != tc.subject || message.Body != tc.body ||
					message.Sender != (core.MessageSender{Kind: "system", Component: "manager"}) ||
					message.Alert == nil || *message.Alert != event || message.LastChange != change ||
					message.CreatedAt != contract.FormatTime(exampleTime) || !slices.Equal(message.To, []string{leadID}) {
					t.Fatalf("alert message = %+v, %v", message, err)
				}
				return f.service.owned.In(tx).Scan("inbox", []any{leadID, message.Sequence}, func(key []any, _ []byte) error {
					d, ok, err := f.service.loadDelivery(tx, key[2].(string))
					if err != nil || !ok || d.LastChange != change || d.UpdatedAt != message.CreatedAt {
						t.Fatalf("alert delivery = %+v, %v", d, err)
					}
					return nil
				})
			})
		})
	}
}

// Risk (FR-002, FR-013): the away note reads as a present-tense alarm, names
// the wrong seat, or gives a command the receiving lead cannot run as printed
// (another conversation, or not alone on the last line).
func TestPublishAwayNote(t *testing.T) {
	f := newMessagingTest(t)
	lead := f.sessions[leadID]
	lead.ConversationRef = "example-conv-lead"
	f.sessions[leadID] = lead
	seat := "example-seat"
	for name, seat := range map[string]*string{"none": nil, seat: &seat} {
		f.update(func(tx *storage.Tx) error {
			event := core.AlertEvent{Rule: "session_away", Episode: 1, Session: workerID, Away: &core.AwayNote{Project: exampleProject, Role: "worker",
				Seat: seat, Since: "2026-01-02T03:04:05.000Z", HeldUntil: "2026-01-05T03:04:05.000Z"}}
			id, err := f.service.PublishAlert(tx, exampleProject, leadID, event, exampleTime)
			if err != nil {
				return err
			}
			message, _, err := f.service.loadMessageByID(tx, id)
			want := "Session " + workerID + " (worker, seat " + name + ") went away at 2026-01-02T03:04:05.000Z; its claims are held until 2026-01-05T03:04:05.000Z.\n" +
				"agent-bus session status --project " + exampleProject + " --conversation example-conv-lead --session " + workerID + " --include-departed"
			if err != nil || message.Subject == nil || *message.Subject != "Session away" || message.Body != want ||
				!reflect.DeepEqual(message.Alert, &event) || message.LastChange != (storage.Change{By: "rule", Name: "session_away"}) {
				t.Fatalf("away note = %+v, %v\nwant body %q", message, err, want)
			}
			return nil
		})
	}
}

const replyCommand = "agent-bus message reply --conversation example-conv-lead --reply-to '<message>' --body-file -"

func assignCommand(assignee string) string {
	return "agent-bus work assign --conversation example-conv-lead --assignee " + assignee + " --subject '<subject>' --body-file -"
}

func sendBody(kind string, to ...string) data {
	return data{"session": leadID, "project": exampleProject, "kind": kind, "to": to, "body": "Example question."}
}

func TestSendRefusals(t *testing.T) {
	f := newMessagingTest(t)
	goneID := exampleID('s', 11)
	f.sessions[goneID] = core.SessionView{ID: goneID, Agent: exampleID('a', 11), Project: exampleProject, Role: "worker", State: "gone"}
	for _, tc := range []struct {
		name    string
		body    data
		grants  []string
		code    contract.Code
		data    any
		command string
	}{
		{"msg-forbidden", sendBody("request", "role:operator"), nil, contract.CodeForbidden, data{"capability": "send"}, ""},
		{"msg-send-membership-switch", data{"session": workerID, "project": "example-other", "kind": "request", "to": []string{"role:operator"}, "body": "Example."}, []string{"send"}, contract.CodeNotMember, data{"reason": "membership_changed"}, ""},
		{"msg-kind-request", sendBody("request", workerID), []string{"send"}, contract.CodeRequestInvalid, kindRefusalData(), assignCommand(workerID)},
		// Every other address gets the placeholder, so an unknown session looks the same as a hidden one.
		{"msg-kind-request-role", sendBody("request", "role:operator"), []string{"send"}, contract.CodeRequestInvalid, kindRefusalData(), assignCommand("'<assignee>'")},
		{"msg-kind-request-two", sendBody("request", workerID, otherID), []string{"send"}, contract.CodeRequestInvalid, kindRefusalData(), assignCommand("'<assignee>'")},
		{"msg-kind-request-unknown", sendBody("request", exampleID('s', 99)), []string{"send"}, contract.CodeRequestInvalid, kindRefusalData(), assignCommand("'<assignee>'")},
		{"msg-kind-request-foreign", sendBody("request", foreignID), []string{"send"}, contract.CodeRequestInvalid, kindRefusalData(), assignCommand("'<assignee>'")},
		{"msg-kind-request-self", sendBody("request", leadID), []string{"send"}, contract.CodeRequestInvalid, kindRefusalData(), assignCommand("'<assignee>'")},
		{"msg-kind-request-departed", sendBody("request", departedID), []string{"send"}, contract.CodeRequestInvalid, kindRefusalData(), assignCommand("'<assignee>'")},
		{"msg-kind-request-gone", sendBody("request", goneID), []string{"send"}, contract.CodeRequestInvalid, kindRefusalData(), assignCommand("'<assignee>'")},
		// A failed lookup must not turn the refusal into an error, which would tell a hidden session from an unknown one.
		{"msg-kind-request-unreadable", sendBody("request", brokenID), []string{"send"}, contract.CodeRequestInvalid, kindRefusalData(), assignCommand("'<assignee>'")},
		{"msg-kind-reply", sendBody("reply", "role:operator"), []string{"send"}, contract.CodeRequestInvalid, kindRefusalData(), replyCommand},
		{"msg-kind-response", sendBody("response", "role:operator"), []string{"send"}, contract.CodeRequestInvalid, kindRefusalData(), replyCommand},
		{"msg-kind-program", sendBody("instruction_changed", "role:operator"), []string{"send"}, contract.CodeRequestInvalid, kindRefusalData(), ""},
		{"msg-recipient-unknown", sendBody("question", workerID, exampleID('s', 99)), []string{"send"}, contract.CodeRecipientUnknown, data{"pointer": "/to/1"}, ""},
		{"msg-unknown-role", sendBody("question", "role:unknown"), []string{"send"}, contract.CodeRecipientUnknown, data{"pointer": "/to/0"}, ""},
		{"msg-role-vacant", sendBody("question", "role:vacant"), []string{"send"}, contract.CodeRoleVacant, nil, ""},
		{"msg-recipient-project-scope", sendBody("question", foreignID), []string{"send"}, contract.CodeRecipientUnknown, data{"pointer": "/to/0"}, ""},
		{"msg-self", sendBody("question", leadID), []string{"send"}, contract.CodeRequestInvalid, data{"pointer": "/to/0", "reason": "self_address"}, ""},
		{"msg-operator-handoff", sendBody("question", workerID, "role:operator"), []string{"send"}, contract.CodeChoiceRequired, data{
			"pointer": "/to/1", "choices": []data{{"number": 1, "label": "Ask the operator directly; the bus has no verified route to a human in slice 1", "command": nil, "approver": "operator"}},
		}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f.refused("message.send", principal(leadID, tc.grants...), tc.body, nil, tc.code, tc.data, tc.command)
		})
	}
}

func kindRefusalData() data {
	return data{"pointer": "/kind", "reason": "kind_not_allowed", "valid_kinds": []string{"question", "progress", "blocker"}}
}

func TestSendRoleSynonymAndIntent(t *testing.T) {
	f := newMessagingTest(t)
	body := sendBody("blocked", "role:worker", workerID)
	result := f.ok("message.send", principal(leadID, "send"), body, nil)
	message := result.Data.(data)["message"].(messageProjection)
	deliveries := result.Data.(data)["deliveries"].([]map[string]string)
	warnings := []contract.Warning{{Code: contract.WarnKindSynonym}}
	if message.Kind != "blocker" || !slices.Equal(message.To, []string{"role:worker", workerID}) ||
		len(deliveries) != 2 || deliveries[0]["recipient"] != workerID || deliveries[1]["recipient"] != otherID ||
		!slices.Equal(result.Warnings, warnings) {
		t.Fatalf("send = %+v", result)
	}
	body["to"] = []string{workerID, "role:worker"}
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	definition := f.operation("message.send")
	if got := definition.Warnings(raw, result.Data); !slices.Equal(got, warnings) {
		t.Fatalf("replay warnings = %v", got)
	}
	digest, err := contract.IntentSHA256(definition.Name, raw)
	if err != nil {
		t.Fatal(err)
	}
	f.view(func(tx *storage.Tx) error {
		loaded, ok, err := f.service.loadMessageByID(tx, message.ID)
		if err != nil || !ok || loaded.IntentSHA256 == nil || *loaded.IntentSHA256 != digest {
			t.Fatalf("stored intent = %v, want %s (%v)", loaded.IntentSHA256, digest, err)
		}
		return nil
	})
}

func TestSendSessionStates(t *testing.T) {
	f := newMessagingTest(t)
	for _, state := range []string{"left", "retired", "gone"} {
		t.Run(state, func(t *testing.T) {
			member := f.sessions[workerID]
			member.State = state
			f.sessions[workerID] = member
			body := sendBody("question", workerID)
			p := principal(leadID, "send")
			if state == "gone" {
				f.ok("message.send", p, body, nil)
			} else {
				f.refused("message.send", p, body, nil, contract.CodeRecipientUnknown, data{"pointer": "/to/0"}, "")
			}
		})
	}
}

func TestReplyTargets(t *testing.T) {
	f := newMessagingTest(t)
	discussion := f.publish("question", workerID)
	request := f.publish("request", workerID)
	alert := f.publish("alert", workerID)
	body := func(id string) data { return data{"reply_to": id, "body": "Example reply."} }
	worker := principal(workerID, "respond")
	f.refused("message.reply", principal(workerID), body(discussion.ID), nil, contract.CodeForbidden, data{"capability": "respond"}, "")
	// A request the caller doesn't hold gets no finish command.
	f.refused("message.reply", principal(otherID, "respond"), body(request.ID), nil, contract.CodeReplyTargetInvalid, nil, "")
	f.refused("message.reply", worker, body(request.ID), nil, contract.CodeReplyTargetInvalid, nil,
		"agent-bus work finish --conversation example-conv-worker --request "+request.ID+" --outcome '<outcome>' --body-file -")
	f.refused("message.reply", worker, body(alert.ID), nil, contract.CodeReplyTargetInvalid, nil, "")
	f.refused("message.reply", worker, body(exampleID('m', 99)), nil, contract.CodeReplyTargetInvalid, nil, "")

	f.ok("message.ack", worker, data{"deliveries": []string{discussion.Deliveries[0].ID}}, nil)
	member := f.sessions[leadID]
	member.State = "left"
	f.sessions[leadID] = member
	result := f.ok("message.reply", worker, body(discussion.ID), nil)
	message := result.Data.(data)["message"].(messageProjection)
	deliveries := result.Data.(data)["deliveries"].([]map[string]string)
	if message.Kind != "reply" || message.Subject != nil || message.ReplyTo == nil || *message.ReplyTo != discussion.ID ||
		len(deliveries) != 1 || deliveries[0]["recipient"] != leadID {
		t.Fatalf("reply = %+v", result)
	}
}

const schemaPrefix = "urn:agent-bus:contract:"

func assertRequestShape(t *testing.T, name string, shape *contract.Shape) {
	t.Helper()
	shapetest.AssertMatches(t, shape, schemaPrefix+"op.message."+name+".request:1")
}

func TestSendAndReplyShapes(t *testing.T) {
	assertRequestShape(t, "send", sendShape)
	assertRequestShape(t, "reply", replyShape)
}

func TestStoreShapes(t *testing.T) {
	// Risk: a slice 3 member is rejected by the strict store or lost on round-trip.
	for _, widened := range []bool{false, true} {
		t.Run(fmt.Sprintf("lifecycle round-trip widened=%t", widened), func(t *testing.T) {
			f := newMessagingTest(t)
			published := f.publish("request", workerID)
			f.update(func(tx *storage.Tx) error {
				d, _, err := f.service.loadDelivery(tx, published.Deliveries[0].ID)
				if err != nil {
					return err
				}
				if d.episode() != 1 {
					t.Fatalf("new request episode = %d", d.episode())
				}
				o := obligationRecord{Request: published.ID, Assignee: workerID, Requester: leadID, State: "open", Delivery: d.ID}
				if widened {
					d.LastActivityAt, d.EpisodeSeq = contract.FormatTime(exampleTime), 3
					d.LastDefer = &deferRecord{At: contract.FormatTime(exampleTime), By: workerID}
					o.CancelRequested, o.CancelRequestedBy, o.CancelRequestedAt, o.CancelReason = true, leadID, contract.FormatTime(exampleTime), "Example reason."
				} else {
					d.EpisodeSeq = 0 // An old record omits the counter.
				}
				if err := f.service.saveDelivery(tx, &d); err != nil {
					return err
				}
				if err := f.service.saveObligation(tx, &o); err != nil {
					return err
				}
				gotD, _, err := f.service.loadDelivery(tx, d.ID)
				if err != nil {
					return err
				}
				gotO, _, err := f.service.loadObligation(tx, published.ID, workerID)
				if err != nil {
					return err
				}
				if gotD.episode() != d.episode() || gotD.LastActivityAt != d.LastActivityAt || !reflect.DeepEqual(gotD.LastDefer, d.LastDefer) || gotO.CancelRequestedBy != o.CancelRequestedBy || gotO.CancelRequestedAt != o.CancelRequestedAt || gotO.CancelReason != o.CancelReason {
					t.Fatalf("lifecycle round-trip lost members: delivery=%+v obligation=%+v", gotD, gotO)
				}
				if !widened && (gotD.episode() != 1 || gotD.LastActivityAt != "") {
					t.Fatal("old delivery defaults changed")
				}
				return nil
			})
		})
	}

	for _, family := range Families() {
		name := strings.TrimPrefix(family.Name, "messaging/")
		id := schemaPrefix + "store.messaging." + name + ":1"
		t.Run(name, func(t *testing.T) {
			switch name {
			case "message_ids":
				assertUnvectoredStoreShape(t, name, id, family.Shape, `{"schema_version":1,"target":1}`, "target")
			case "deadlines":
				assertUnvectoredStoreShape(t, name, id, family.Shape, `{"schema_version":1}`, "schema_version")
			case "capacity":
				// Proposals are added by WP07; guard the optional capacity record shape here.
				raw := fmt.Sprintf(`{"schema_version":1,"id":"cp-00000000000000000000000001","revision":1,"generation":1,
					"created_at":"2000-01-01T00:00:00.000Z","updated_at":"2000-01-01T00:00:00.000Z",
					"last_change":{"by":"command","name":"capacity.request","actor":null},
					"project":"example","role":"worker","proposer":%q,"proposed_capacity":2,"reason":"Example need.","at":"2000-01-01T00:00:00.000Z"}`, workerID)
				assertUnvectoredStoreShape(t, name, id, family.Shape, raw, "proposed_capacity")
			case "obligations":
				raw := fmt.Sprintf(`{"schema_version":1,"id":"example","revision":1,"generation":1,
					"created_at":"2000-01-01T00:00:00.000Z","updated_at":"2000-01-01T00:00:00.000Z",
					"last_change":{"by":"command","name":"work.assign","actor":null},
					"request":%q,"assignee":%q,"requester":%q,"state":"open","delivery":%q,"cancel_requested":false,"reply":null}`,
					exampleID('m', 1), workerID, leadID, exampleID('d', 1))
				assertUnvectoredStoreShape(t, name, id, family.Shape, raw, "state")
			default:
				shapetest.AssertMatches(t, family.Shape, id)
			}
		})
	}
}

// The frozen vectors contain no standalone records for these families.
// Compare local samples directly against their frozen schemas.
func assertUnvectoredStoreShape(t *testing.T, name, id string, shape *contract.Shape, raw, field string) {
	t.Helper()
	compiler := jsonschema.NewCompiler()
	dir := filepath.Join("..", "..", "docs", "design", "slice-1-contracts", "schemas")
	for url, path := range map[string]string{
		schemaPrefix + "common:1": "common.schema.json",
		id:                        filepath.Join("store", "messaging-"+name+".schema.json"),
	} {
		file, err := os.Open(filepath.Join(dir, path))
		if err != nil {
			t.Fatal(err)
		}
		doc, err := jsonschema.UnmarshalJSON(file)
		if closeErr := file.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			t.Fatal(err)
		}
		if err := compiler.AddResource(url, doc); err != nil {
			t.Fatal(err)
		}
	}
	schema, err := compiler.Compile(id)
	if err != nil {
		t.Fatal(err)
	}
	value, err := jsonschema.UnmarshalJSON(strings.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	check := func(want bool) {
		t.Helper()
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		_, refusal := contract.Decode(encoded, shape)
		schemaErr := schema.Validate(value)
		if (refusal == nil) != want || (schemaErr == nil) != want {
			t.Fatalf("shape = %v, schema = %v, want valid=%v for %s", refusal, schemaErr, want, encoded)
		}
	}
	check(true)
	member := value.(map[string]any)
	old := member[field]
	member[field] = false
	check(false)
	delete(member, field)
	check(false)
	member[field], member["unknown"] = old, true
	check(false)
}

func TestPublishSequenceAllocationsDoNotScaleWithHistory(t *testing.T) {
	f := newMessagingTest(t)
	m := core.NewMessage{Project: exampleProject, Kind: "question", Body: strings.Repeat("x", 1024),
		Sender:     core.MessageSender{Kind: "session", Agent: exampleID('a', 1), Session: leadID, Role: "lead"},
		Recipients: []string{workerID}, To: []string{workerID}}
	rollback := errors.New("discard measurement")
	allocations := func(want uint64) float64 {
		return testing.AllocsPerRun(5, func() {
			err := f.store.Update(func(tx *storage.Tx) error {
				stamp(tx)
				message, err := f.service.publish(tx, m)
				if err != nil || message.Sequence != want {
					t.Fatalf("sequence = %d, err = %v, want %d", message.Sequence, err, want)
				}
				return rollback
			})
			if err != rollback {
				t.Fatal(err)
			}
		})
	}
	f.update(func(tx *storage.Tx) error {
		_, err := f.service.publish(tx, m)
		return err
	})
	before := allocations(2)
	const history = 128
	f.update(func(tx *storage.Tx) error {
		for i := 1; i < history; i++ {
			if _, err := f.service.publish(tx, m); err != nil {
				return err
			}
		}
		return nil
	})
	if after := allocations(history + 1); after > before+64 {
		t.Fatalf("publish allocated %.0f objects with one message and %.0f with %d", before, after, history)
	}
}

// signalBodies reads the fixed wording from the Messages table of the
// external signals section in the slice-1 surfaces contract.
func signalBodies(t *testing.T) (bodies map[string]string, passOn string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "..", "docs", "design", "slice-1-contracts", "surfaces.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, section, found := strings.Cut(string(raw), "## External signals (D128)")
	_, section, table := strings.Cut(section, "| Message | Body |")
	bodies = make(map[string]string)
	for _, line := range strings.Split(section, "\n")[2:] { // after the header and its rule
		cells := strings.Split(line, " | ")
		if len(cells) != 2 {
			break
		}
		bodies[strings.TrimPrefix(cells[0], "| ")] = strings.Trim(cells[1], "`| ")
	}
	_, after, sentence := strings.Cut(strings.Join(strings.Fields(section), " "), "ends with one more sentence after a space: `")
	passOn, _, _ = strings.Cut(after, "`")
	if !found || !table || len(bodies) != 5 || !sentence || passOn == "" {
		t.Fatalf("the contract's wording table was not found: %d rows, sentence %q", len(bodies), passOn)
	}
	return bodies, passOn
}

// Risk (FR-004, C-006): a signal message says something the contract's table
// does not, a lead is told to direct seats without its lead step, the end of
// an episode does not tell a lead to pass it on, or a recipient is left out
// of `to` and never woken.
func TestPublishSignalWording(t *testing.T) {
	f := newMessagingTest(t)
	bodies, passOn := signalBodies(t)
	const raised, deadline, expires, acknowledge = "2026-01-02T03:04:05.000Z", "2026-01-02T03:14:05.000Z", "2026-01-02T03:29:05.000Z", "2026-01-02T03:06:05.000Z"
	urgent := strings.NewReplacer("<deadline>", deadline, "<acknowledge_by>", acknowledge)
	if len(passOn) < 10 || strings.Contains(bodies["`urgent`, to everyone else"], "<acknowledge_by>") {
		t.Fatalf("contract wording = %q, %v", passOn, bodies)
	}
	for _, tc := range []struct {
		name   string
		signal core.AlertSignal
		passOn bool
		body   string
	}{
		{"notice", core.AlertSignal{Level: core.SignalNotice, ExpiresAt: expires}, false, bodies["`notice`"]},
		{"urgent in a lead step", core.AlertSignal{Level: core.SignalUrgent, Deadline: deadline, ExpiresAt: expires, AcknowledgeBy: acknowledge}, false,
			urgent.Replace(bodies["`urgent`, to a lead with a lead step"])},
		{"urgent", core.AlertSignal{Level: core.SignalUrgent, Deadline: deadline, ExpiresAt: expires}, false, urgent.Replace(bodies["`urgent`, to everyone else"])},
		{"clear", core.AlertSignal{Level: core.SignalClear}, false, bodies["`clear`"]},
		{"unknown", core.AlertSignal{Level: core.SignalUnknown}, false, bodies["`unknown`"]},
		{"clear to pass on", core.AlertSignal{Level: core.SignalClear}, true, bodies["`clear`"] + " " + passOn},
		{"unknown to pass on", core.AlertSignal{Level: core.SignalUnknown}, true, bodies["`unknown`"] + " " + passOn},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.signal.Type, tc.signal.RaisedAt = "power", raised
			event := core.AlertEvent{Rule: core.RuleExternalSignal, Episode: 3, Signal: &tc.signal}
			f.update(func(tx *storage.Tx) error {
				change := tx.CurrentChange()
				published, err := f.service.PublishSignal(tx, exampleProject, []string{leadID}, event, tc.passOn)
				if err != nil {
					return err
				}
				message, ok, err := f.service.loadMessageByID(tx, published.ID)
				if err != nil || !ok || tc.body == "" || message.Body != tc.body || message.Subject == nil || *message.Subject != "Power signal: "+tc.signal.Level ||
					message.Kind != "alert" || message.Sender != (core.MessageSender{Kind: "system", Component: "manager"}) ||
					!reflect.DeepEqual(message.Alert, &event) || message.Conversation != exampleProject || !slices.Equal(message.To, []string{leadID}) {
					t.Fatalf("signal message = %+v, %v\nwant body %q", message, err, tc.body)
				}
				// The caller's operation or rule is the change: the record and its
				// messages are one write (invariant 3).
				if got := message.LastChange; got.By != change.By || got.Name != change.Name || got.Actor == nil || *got.Actor != *change.Actor || tx.CurrentChange() != change {
					t.Fatalf("change = %+v, want the caller's %+v", got, change)
				}
				return nil
			})
		})
	}
}

// Risk: one of several recipients gets no delivery, `to` is not in role then
// session-id order, or a repeat is silently dropped although preventing
// repeats is the caller's job.
func TestPublishSignalToSeveralSessions(t *testing.T) {
	f := newMessagingTest(t)
	analystID := exampleID('s', 9)
	f.sessions[analystID] = core.SessionView{ID: analystID, Project: exampleProject, Role: "analyst", State: "idle"}
	event := core.AlertEvent{Rule: core.RuleExternalSignal, Episode: 1, Signal: &core.AlertSignal{Type: "power", Level: core.SignalClear, RaisedAt: "2026-01-02T03:04:05.000Z"}}
	want := []string{analystID, workerID, otherID}
	var first, second core.Published
	f.update(func(tx *storage.Tx) (err error) {
		if first, err = f.service.PublishSignal(tx, exampleProject, []string{otherID, analystID, workerID, otherID}, event, false); err != nil {
			return err
		}
		second, err = f.service.PublishSignal(tx, exampleProject, []string{otherID, analystID, workerID, otherID}, event, false)
		return err
	})
	if first.ID == second.ID || second.Sequence != first.Sequence+1 {
		t.Fatalf("a second identical call published %+v after %+v", second, first)
	}
	f.view(func(tx *storage.Tx) error {
		for _, published := range []core.Published{first, second} {
			message, ok, err := f.service.loadMessageByID(tx, published.ID)
			if err != nil || !ok || !slices.Equal(message.To, want) || !slices.Equal(message.Recipients, want) || len(published.Deliveries) != len(want) {
				t.Fatalf("message = %+v, deliveries %+v, %v; want to %v", message, published.Deliveries, err, want)
			}
			for i, ref := range published.Deliveries {
				d, ok, err := f.service.loadDelivery(tx, ref.ID)
				inbox, _, inboxErr := f.service.owned.In(tx).Get("inbox", []any{want[i], message.Sequence, ref.ID})
				if err != nil || !ok || ref.Recipient != want[i] || d.Recipient != want[i] || d.Consumption != "pending" || ref.MessageID != published.ID || inboxErr != nil || inbox == nil {
					t.Fatalf("delivery %d = %+v, ref %+v, inbox %s, %v, %v", i, d, ref, inbox, err, inboxErr)
				}
			}
		}
		return nil
	})
}

// Risk: text or a shape the contract does not define reaches a conversation
// through the signal path: another rule, an unknown level, a level with the
// wrong times, or a recipient that is no session.
func TestPublishSignalRefusals(t *testing.T) {
	f := newMessagingTest(t)
	const at = "2026-01-02T03:04:05.000Z"
	request := exampleID('m', 1)
	signal := func(level string, change func(*core.AlertSignal)) core.AlertEvent {
		s := &core.AlertSignal{Type: "power", Level: level, RaisedAt: at}
		if change != nil {
			change(s)
		}
		return core.AlertEvent{Rule: core.RuleExternalSignal, Episode: 1, Signal: s}
	}
	for name, tc := range map[string]struct {
		event      core.AlertEvent
		recipients []string
	}{
		"another rule":              {core.AlertEvent{Rule: core.RuleLeadAbsent, Episode: 1, Project: exampleProject, Signal: signal(core.SignalClear, nil).Signal}, []string{leadID}},
		"no signal":                 {core.AlertEvent{Rule: core.RuleExternalSignal, Episode: 1}, []string{leadID}},
		"unknown level":             {signal("warning", nil), []string{leadID}},
		"urgent with no deadline":   {signal(core.SignalUrgent, func(s *core.AlertSignal) { s.ExpiresAt = at }), []string{leadID}},
		"notice with a lead step":   {signal(core.SignalNotice, func(s *core.AlertSignal) { s.ExpiresAt, s.AcknowledgeBy = at, at }), []string{leadID}},
		"clear with an expiry":      {signal(core.SignalClear, func(s *core.AlertSignal) { s.ExpiresAt = at }), []string{leadID}},
		"another type":              {signal(core.SignalClear, func(s *core.AlertSignal) { s.Type = "network" }), []string{leadID}},
		"a request":                 {func() core.AlertEvent { e := signal(core.SignalClear, nil); e.Request = &request; return e }(), []string{leadID}},
		"a project":                 {func() core.AlertEvent { e := signal(core.SignalClear, nil); e.Project = exampleProject; return e }(), []string{leadID}},
		"no recipient":              {signal(core.SignalClear, nil), nil},
		"a recipient not a session": {signal(core.SignalClear, nil), []string{leadID, exampleID('s', 77)}},
	} {
		generation := f.generation()
		err := f.store.Update(func(tx *storage.Tx) error {
			stamp(tx)
			_, err := f.service.PublishSignal(tx, exampleProject, tc.recipients, tc.event, false)
			return err
		})
		if err == nil || f.generation() != generation {
			t.Errorf("%s: err = %v, generation moved = %t", name, err, f.generation() != generation)
		}
	}
}
