// Command stubtarget exercises the managed contract-test path in tests.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"
)

func main() {
	if _, known := modes[stubMode]; stubMode != "" && !known {
		fmt.Fprintln(os.Stderr, "unknown stub mode")
		os.Exit(98)
	}
	args := os.Args[1:]
	var matched commandFunc
	var length int
	for path, fn := range commands {
		words := strings.Split(path, " ")
		if n := len(words); n > length && n <= len(args) && slices.Equal(args[:n], words) {
			matched, length = fn, len(words)
		}
	}
	if matched != nil {
		os.Exit(matched(&invocation{args[length:], os.Stdin, os.Stdout, os.Stderr}))
	}
	os.Exit(reply(os.Stdout, 2, refused("cli.unresolved", "usage_invalid")))
}

type envelope struct {
	SchemaVersion     int    `json:"schema_version"`
	Operation         string `json:"operation"`
	Status            string `json:"status"`
	Code              string `json:"code"`
	Message           string `json:"message"`
	Data              any    `json:"data"`
	NextStep          any    `json:"next_step"`
	Warnings          []any  `json:"warnings"`
	Exclusions        []any  `json:"exclusions"`
	Scope             any    `json:"scope,omitempty"`
	RetryAfterSeconds int    `json:"retry_after_seconds,omitempty"`
}

func writeEnvelope(w io.Writer, e envelope) error { return json.NewEncoder(w).Encode(e) }

func reply(w io.Writer, exit int, e envelope) int {
	if writeEnvelope(w, e) != nil {
		return 1
	}
	return exit
}

func ok(op string, data any) envelope {
	return envelope{SchemaVersion: 1, Operation: op, Status: "ok", Code: "ok",
		Message: "The operation completed.", Data: data, Warnings: []any{}, Exclusions: []any{}}
}

func refused(op, code string) envelope {
	e := ok(op, nil)
	e.Status, e.Code, e.Message = "refused", code, "The operation was refused."
	var text string
	var command any
	switch code {
	case "usage_invalid":
		e.Message = "The command line is not valid for this command."
		text = "agent-bus <command> --help for a resolved command path; agent-bus --help when the command is unresolved."
		if op != "cli.unresolved" {
			command = "agent-bus " + strings.ReplaceAll(op, ".", " ") + " --help"
		}
	case "state_conflict":
		e.Message = "The object's current state does not allow this change."
		text = "Read the current state, decide, and send a new request."
	case "busy":
		e.Message = "Another operation holds this resource."
		text = "Retry after retry_after_seconds."
		e.RetryAfterSeconds = 1
	case "root_not_found":
		e.Message = "No bus root exists at the path examined."
		text = "Check --root against scope.root_sha256, the SHA-256 of the path given; initialise a new root with setup."
	case "not_found":
		e.Message = "The named object does not exist in the scope examined."
		text = "List the scope with the matching read command and check the id."
	case "internal_error":
		e.Status = "uncertain"
		e.Message = "An internal fault interrupted the operation; its outcome is unverified."
		text = "Inspect state before retrying any write; report with the operation."
	}
	if text != "" {
		e.NextStep = map[string]any{"text": text, "command": command}
	}
	return e
}

func options(inv *invocation, required []string, optional ...string) (map[string]string, bool) {
	flags := flag.NewFlagSet("stub", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Bool("json", false, "")
	values := make(map[string]string)
	for _, name := range append(required, optional...) {
		flags.String(name, "", "")
	}
	if flags.Parse(inv.Args) != nil || flags.NArg() != 0 {
		return nil, false
	}
	flags.Visit(func(f *flag.Flag) { values[f.Name] = f.Value.String() })
	for _, name := range required {
		if values[name] == "" {
			return nil, false
		}
	}
	return values, true
}

func hash(data []byte) string {
	digest := sha256.Sum256(data)
	return hex.EncodeToString(digest[:])
}

func writeAtomic(path string, data []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".stub-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// Windows refuses to replace or open a file that another stub process holds
// open without delete sharing. The product reads its store with delete sharing
// and retries a refused replace for 2 s; the stub copies only the retry half,
// for its store read and its store replace.
func retryBriefly(op func() error) error {
	deadline := time.Now().Add(2 * time.Second)
	for {
		err := op()
		if err == nil || !heldElsewhere(err) || !time.Now().Before(deadline) {
			return err
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// ERROR_SHARING_VIOLATION is 32 on Windows; keep this shared file portable.
func heldElsewhere(err error) bool {
	return runtime.GOOS == "windows" && (errors.Is(err, os.ErrPermission) || errors.Is(err, syscall.Errno(32)))
}

// The test-only stub uses a bounded exclusive-create lock among its own
// processes. The product takes an OS lock on a stable file instead. Windows
// refuses the create while a removed lock file is still open elsewhere.
func lockFileExclusive(path string) (func(), error) {
	deadline := time.Now().Add(5 * time.Second)
	for {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err == nil {
			_ = f.Close()
			return func() { _ = os.Remove(path) }, nil
		}
		if !(errors.Is(err, os.ErrExist) || heldElsewhere(err)) || !time.Now().Before(deadline) {
			return nil, err
		}
		time.Sleep(10 * time.Millisecond)
	}
}
