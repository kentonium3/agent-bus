package contract

import "testing"

func TestRefusalBuilder(t *testing.T) {
	r := Refuse(CodeChoiceRequired)
	if r.Commit || r.Error() != Message(r.Code) || r.WithData("data").WithCommand("command") != r || r.Data != "data" || r.Command != "command" {
		t.Fatalf("invalid refusal: %+v", r)
	}
}
