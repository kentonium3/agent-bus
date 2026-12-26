package cli

import (
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

// Risk: the client mis-decodes the pairs the join form is built from, so the
// operator is offered a pair in another order, loses the reason a pair is not
// accepting, or sees a refused read as an empty list; or the read goes out
// with another credential than the base one a conversation with no session has.
func TestJoinChoicesClient(t *testing.T) {
	base := strings.Repeat("B", 43)
	payload := contract.Envelope("join.choices", contract.Result{Code: contract.CodeOK, Data: map[string]any{"pairs": []map[string]any{
		{"project": "example-harbor", "role": "lead", "accepting": true},
		{"project": "example-meadow", "role": "lead", "accepting": false, "reason": "lead_taken"},
	}}})
	f := startTLSFixture(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != get || r.URL.Path != "/v1/join/choices" || r.URL.RawQuery != "" || r.Header.Get("Authorization") != "Bearer "+base {
			t.Errorf("request = %s %s, wrong line or credential", r.Method, r.URL)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write(payload)
	}))
	if err := f.local.updateBearers(func(st *bearerStore) error {
		st.Base = &baseEntry{wpBase, wpAgent, base}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	client := NewClient(f.local, nil)

	got, err := client.JoinChoices(t.Context(), "example-new-conversation")
	want := []JoinChoice{
		{Project: "example-harbor", Role: "lead", Accepting: true},
		{Project: "example-meadow", Role: "lead", Reason: "lead_taken"},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("JoinChoices = %+v, %v\nwant %+v", got, err, want)
	}

	refusal := contract.Refuse(contract.CodeBusy)
	refusal.RetryAfter = 900
	payload = contract.RefusalEnvelope("join.choices", refusal)
	got, err = client.JoinChoices(t.Context(), "example-new-conversation")
	if r := wantRefusal(t, err, contract.CodeBusy, ""); got != nil || r.RetryAfter != 900 {
		t.Fatalf("refused read = %+v, %+v", got, r)
	}
}
