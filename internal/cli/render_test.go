package cli

import (
	"bytes"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func TestUnwritableStdout(t *testing.T) {
	reader, writer := io.Pipe()
	reader.Close()
	defer writer.Close()
	for _, args := range [][]string{{"--help"}, {"unknown", "--json"}, {"unknown"}} {
		if exit := Main(args, nil, writer, io.Discard); exit != 1 {
			t.Errorf("exit = %d, want 1", exit)
		}
	}
}

func TestMissingInputFileIsUsageWithoutPath(t *testing.T) {
	path := filepath.Join(t.TempDir(), "unverified-path")
	var stdout, stderr bytes.Buffer
	args := []string{"governance", "plan", "--export-file", path, "--json"}
	if exit := Main(args, nil, &stdout, &stderr); exit != 2 ||
		!strings.Contains(stdout.String(), "agent-bus governance plan --help") ||
		strings.Contains(stdout.String()+stderr.String(), "unverified-path") {
		t.Fatal("missing file did not return a safe usage refusal")
	}
}

func TestKeyedStubUsesInternalError(t *testing.T) {
	var stdout bytes.Buffer
	if exit := render(&stdout, "session.refresh", Reply{}, contract.ErrNotBuilt, true); exit != 3 ||
		!bytes.Contains(stdout.Bytes(), []byte(`"code":"internal_error"`)) {
		t.Fatal("stub failure was not rendered as internal_error")
	}
}
