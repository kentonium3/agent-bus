//go:build hostedintegration && (linux || darwin)

package contract

import (
	"reflect"
	"testing"
)

var integrationCodes = []Code{"re_pair_required"}

func TestHostedIntegrationCatalogueRow(t *testing.T) {
	want := entry{
		Code: "re_pair_required", Status: "refused", Exit: 2,
		Message: "The T3 pairing is missing or no longer valid.", NextStep: new("Re-pair with T3."),
	}
	if got := lookup(want.Code); !reflect.DeepEqual(got, want) {
		t.Errorf("unexpected integration catalogue row: %+v", got)
	}
}
