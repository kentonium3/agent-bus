package fakeprovider

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type consentKeys struct {
	keys  []string
	check func()
}

func (k *consentKeys) Read(p []byte) (int, error) {
	k.check()
	if len(k.keys) == 0 {
		return 0, io.EOF
	}
	n := copy(p, k.keys[0])
	k.keys = k.keys[1:]
	return n, nil
}

// Risk: a fake that becomes ready without the pinned key would let the
// consent vectors pass with a detector that never confirms anything.
func TestFakeProviderConsentScreen(t *testing.T) {
	ready := filepath.Join(t.TempDir(), "ready")
	var screen bytes.Buffer
	reads := 0
	input := &consentKeys{keys: []string{"x", "\n", "2\r", "\r"}}
	input.check = func() {
		reads++
		_, err := os.Stat(ready)
		if len(input.keys) != 0 && (err == nil || strings.Contains(screen.String(), consentReady)) {
			t.Fatalf("ready with %q still unread", input.keys)
		}
	}
	if code := Main([]string{"--fake-consent", "visible", ready}, input, &screen, io.Discard); code != 0 {
		t.Fatalf("exit %d", code)
	}
	if _, err := os.Stat(ready); err != nil || reads != 5 ||
		!strings.HasPrefix(screen.String(), ConsentScreen) || !strings.HasSuffix(screen.String(), consentReady+"\n") {
		t.Fatalf("after Enter: ready=%v reads=%d screen=%q", err, reads, screen.String())
	}
	for _, mode := range []string{"none", "scrollback"} {
		ready := filepath.Join(t.TempDir(), "ready")
		if code := Main([]string{"--fake-consent", mode, ready}, strings.NewReader(""), io.Discard, io.Discard); code != 0 {
			t.Fatalf("%s exit %d", mode, code)
		}
		if _, err := os.Stat(ready); err != nil {
			t.Fatalf("%s: %v", mode, err)
		}
	}
}
