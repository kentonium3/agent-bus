package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/status"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

const exampleOperator = "example-operator"

func statusRouteFixture(t *testing.T, logger *platform.Logger) (*storage.Store, *components, string) {
	t.Helper()
	root := physicalTempDir(t)
	store := storagetest.TempStore(t, Families(), nil)
	_, auth := fixture(t)
	app := wire(store, store.Owner("membership"), platform.SystemClock{}, testOrigin, "example", logger, root, Config{settings: settingsWith(t, nil)})
	app.Authenticator, app.SessionGate = auth.Authenticator, auth.SessionGate
	return store, app, root
}

func checkControllerSchema(t *testing.T, id string, raw []byte) {
	t.Helper()
	pkg, findings := load.Load("../../docs/design/slice-5-contracts")
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	schema, err := load.NewCompiler(pkg).Compile("urn:agent-bus:contract:" + id)
	if err != nil {
		t.Fatal(err)
	}
	var value any
	if err := json.Unmarshal(raw, &value); err != nil {
		t.Fatal(err)
	}
	if err := schema.Validate(value); err != nil {
		t.Fatal(err)
	}
}

func TestControllerStatusAndPage(t *testing.T) {
	store, app, root := statusRouteFixture(t, nil)
	if err := store.Update(func(tx *storage.Tx) error {
		tx.SetNow(platform.SystemClock{}.Now())
		_, err := app.Messaging.PublishAlert(tx, "example", "s-"+strings.Repeat("0", 26), core.AlertEvent{
			Rule: core.RuleNotBegun, Delivery: "d-" + strings.Repeat("0", 26), Episode: 1,
		}, tx.Now())
		return err
	}); err != nil {
		t.Fatal(err)
	}

	var authTx *storage.Tx
	auth := app.Authenticator
	app.Authenticator = &fakeAuthenticator{LookupFunc: func(tx *storage.Tx, kind op.BearerKind, bearer string) (op.Principal, error) {
		authTx = tx
		return auth.Lookup(tx, kind, bearer)
	}}
	h := testHandler(store, app)
	snapshotBytes := func() []byte {
		t.Helper()
		var out bytes.Buffer
		if err := store.WithSnapshot(func(_ storage.Meta, _ uint64, write func(io.Writer) error) error {
			return write(&out)
		}); err != nil {
			t.Fatal(err)
		}
		return out.Bytes()
	}
	for _, path := range []string{"/", "/v1/controller/status"} {
		read := func(delta uint64) *httptest.ResponseRecorder {
			t.Helper()
			before := generation(t, store)
			raw := snapshotBytes()
			w := respond(h, request("GET", path, "", exampleOperator))
			if w.Code != 200 || authTx.Wrote() {
				t.Fatalf("%s: read failed or the authorizing transaction wrote: HTTP %d", path, w.Code)
			}
			if got := generation(t, store); got != before+delta {
				t.Fatalf("%s: generation after success = %d, want %d", path, got, before+delta)
			}
			if delta == 0 && !bytes.Equal(raw, snapshotBytes()) {
				t.Fatalf("%s: clean read changed snapshot bytes", path)
			}
			return w
		}
		fail := func(bearer string) {
			t.Helper()
			before := generation(t, store)
			assertRefusal(t, respond(h, request("GET", path, "", bearer)), status.StatusOperation, contract.Refuse(contract.CodeUnauthenticated))
			if got := generation(t, store); got != before+1 {
				t.Fatalf("%s: generation after failure = %d, want %d", path, got, before+1)
			}
		}
		read(0)
		for _, bearer := range []string{"example-base", "example-session", "example-registration"} {
			assertRefusal(t, respond(h, request("GET", path, "", bearer)), status.StatusOperation, forbidden("operator"))
		}
		fail("")
		fail("example-invalid")
		read(1)
		read(0)
		for range 4 {
			fail("example-invalid")
		}
		read(1)
		w := read(0)
		if path == "/" {
			if w.Header().Get("Content-Type") != "text/html; charset=utf-8" {
				t.Fatal("page lacks HTML content type")
			}
			for _, heading := range []string{"Server", "Store", "Sessions", "Components", "Counters", "Families", "Retention", "Migrations", "Stalled pending"} {
				if !strings.Contains(w.Body.String(), "<h2>"+heading+"</h2>") {
					t.Errorf("missing heading %q", heading)
				}
			}
			for _, value := range []string{root, exampleOperator, "Assigned work has not been begun within the stall window."} {
				if strings.Contains(w.Body.String(), value) {
					t.Error("page contains private data")
				}
			}
			continue
		}
		checkControllerSchema(t, "op.controller.status.response:1", w.Body.Bytes())
		checkControllerSchema(t, "cli.controller.status.response:1", w.Body.Bytes())
		var reply struct{ Data status.StatusData }
		if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil {
			t.Fatal(err)
		}
		got := make(map[string]int)
		for _, family := range reply.Data.Families {
			got[family.Name]++
		}
		for _, family := range Families() {
			if got[family.Name] != 1 {
				t.Errorf("family %q occurs %d times", family.Name, got[family.Name])
			}
		}
	}
	w := respond(h, request("POST", "/", "", exampleOperator))
	assertRefusal(t, w, status.StatusOperation, contract.Refuse(contract.CodeMethodNotAllowed))
	if w.Header().Get("Allow") != "GET" {
		t.Fatal("missing Allow header")
	}
}

func TestControllerStatusSchemasPinRegisteredFamilies(t *testing.T) {
	store, app, _ := statusRouteFixture(t, nil)
	w := respond(testHandler(store, app), request("GET", "/v1/controller/status", "", exampleOperator))
	if w.Code != 200 {
		t.Fatalf("controller.status: HTTP %d", w.Code)
	}
	var reply struct{ Data status.StatusData }
	if err := json.Unmarshal(w.Body.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	registered := store.Registered()
	if len(reply.Data.Families) != len(registered) {
		t.Fatalf("status reports %d families, registry has %d", len(reply.Data.Families), len(registered))
	}
	pkg, findings := load.Load("../../docs/design/slice-5-contracts")
	if len(findings) != 0 {
		t.Fatal(findings)
	}
	compiler := load.NewCompiler(pkg)
	for _, surface := range []string{"op", "cli"} {
		t.Run(surface, func(t *testing.T) {
			id := "urn:agent-bus:contract:" + surface + ".controller.status.response:1#/$defs/families"
			schema, err := compiler.Compile(id)
			if err != nil {
				t.Fatal(err)
			}
			if len(schema.PrefixItems) != len(registered) || schema.MinItems == nil || *schema.MinItems != len(registered) {
				t.Fatalf("schema has %d prefix items, want %d prefix items and the same minItems", len(schema.PrefixItems), len(registered))
			}
			if schema.Items2020 == nil || schema.Items2020.Bool == nil || *schema.Items2020.Bool {
				t.Fatal("schema must reject items after prefixItems")
			}
			for i, family := range registered {
				prefix := schema.PrefixItems[i]
				if len(prefix.AllOf) != 2 || reply.Data.Families[i].Name != family.Name {
					t.Fatalf("unexpected schema or status item %d for %s", i, family.Name)
				}
				owner, _, _ := strings.Cut(family.Name, "/")
				kind := "record"
				if family.Kind == storage.Index {
					kind = "index"
				}
				for field, want := range map[string]string{
					"name": family.Name, "owner": owner, "kind": kind, "read": reply.Data.Families[i].Read,
				} {
					property := prefix.AllOf[1].Properties[field]
					if property == nil || property.Const == nil || *property.Const != want {
						t.Errorf("prefixItems[%d] %s must pin %q", i, field, want)
					}
				}
			}
		})
	}
}

func TestStatusQueryValidation(t *testing.T) {
	store, app, _ := statusRouteFixture(t, nil)
	h := testHandler(store, app)
	for _, query := range []string{"limit=1", "after=example"} {
		w := respond(h, request("GET", "/v1/controller/status?"+query, "", exampleOperator))
		assertRefusal(t, w, status.StatusOperation, invalid("pointer", "/family", "missing"))
	}
	for _, query := range []string{"family=status/counters&limit=0", "family=", "family=status/counters&limit=101", "unknown=example"} {
		w := respond(h, request("GET", "/v1/controller/status?"+query, "", exampleOperator))
		if w.Code != 400 || !strings.Contains(w.Body.String(), `"code":"request_invalid"`) {
			t.Errorf("query %q returned HTTP %d: %s", query, w.Code, w.Body)
		}
	}
	for _, query := range []string{"family=status/counters", "family=status/counters&limit=%2B0001"} {
		w := respond(h, request("GET", "/v1/controller/status?"+query, "", exampleOperator))
		if w.Code != 200 {
			t.Errorf("query %q returned HTTP %d: %s", query, w.Code, w.Body)
		}
	}
}
