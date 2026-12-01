package install

import (
	"reflect"
	"runtime"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestInstallRestartCommand(t *testing.T) {
	const prefix = "agent-bus controller run --root "
	quoted := "'example root'\\''s'"
	if runtime.GOOS == "windows" {
		quoted = "'example root''s'"
	}
	for root, want := range map[string]string{"example-root": "example-root", "example root's": quoted} {
		if got := restartCommand(root); got != prefix+want {
			t.Errorf("restartCommand(%q) = %q, want %q", root, got, prefix+want)
		}
	}
}

func TestInstallRestartResult(t *testing.T) {
	if code, err := restartResult(""); code != contract.CodeOK || err != nil {
		t.Fatalf("binary-only restart result = %s, %v", code, err)
	}
	const command = "agent-bus controller run --root example-root"
	code, err := restartResult("example-root")
	refusal := assertReleaseRefusal(t, err, contract.CodeRestartRequired)
	want := map[string]any{"restart": map[string]string{"command": command}}
	if code != contract.CodeRestartRequired || !reflect.DeepEqual(refusal.Data, want) ||
		refusal.Command != command {
		t.Fatalf("scoped restart result = %s, %+v", code, refusal)
	}
}
