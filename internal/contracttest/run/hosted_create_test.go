//go:build linux || darwin

package run

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/model"
)

func TestHostedCreateDispatch(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	const id, parent = "hc-launch-lost-reply", "TestHostedCreateVector/hc-launch-lost-reply"
	const fakeGo = `#!/bin/sh
[ "$*" = "tool test2json -p github.com/kentonium3/agent-bus/cmd/agent-bus $AGENT_BUS_4D_PRODUCT_BIN -test.v=test2json -test.timeout=4m -test.run=^TestHostedCreateVector$/^hc-launch-lost-reply$" ] || exit 1
for name in TestHostedCreateVector/hc-launch-lost-reply ${AGENT_BUS_4D_CANDIDATE_BIN}; do
	for action in run pass; do printf '{"Action":"%s","Test":"%s","Package":"github.com/kentonium3/agent-bus/cmd/agent-bus"}\n' "$action" "$name"; done
done
printf '{"Action":"pass","Package":"github.com/kentonium3/agent-bus/cmd/agent-bus"}\n'
`
	bin := filepath.Join(dir, "go")
	if err := os.WriteFile(bin, []byte(fakeGo), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("AGENT_BUS_4D_PRODUCT_BIN", bin)
	for _, row := range []struct{ id, args, helper, evidence, want string }{
		{id, `{"extra":true}`, "", "", "invalid hosted_create_check arguments"},
		{"unknown", `{}`, "", "", "unsupported hosted_create_check vector"},
		{id, `{}`, "", "", "hosted create requires absolute helper paths"},
		{id, `{}`, bin, parent + "/claude", "hosted test driver did not run and pass " + parent + "/codex"},
		{id, `{}`, bin, parent + "/claude " + parent + "/codex", ""},
	} {
		t.Setenv("AGENT_BUS_4D_TEST_BIN", row.helper)
		step := model.Step{Harness: &model.HarnessStep{Args: []byte(row.args)}}
		registered, _ := defaultRegistry().lookup("hosted_create_check")
		if err := registered.handler(t.Context(), &executor{vectorID: row.id, cli: row.evidence, tmp: dir}, step, nil, ""); (err == nil) != (row.want == "") || err != nil && err.Error() != row.want {
			t.Fatalf("dispatch %s: %v", row.id, err)
		}
	}
}
