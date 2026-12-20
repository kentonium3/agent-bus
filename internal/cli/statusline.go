package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

// The status line (agent-bus#223) prints one line for the provider's status
// bar. It never fails, never writes to stderr, sends at most one wake.self
// request and gives up within its deadline. Its only writes are the back-off
// marker and the per-conversation lock file beside it.
const (
	statuslineInputLimit = 64 << 10
	statuslineDeadline   = 2 * time.Second
	statuslineBackoff    = 5 * time.Minute
	statuslineWidth      = 80
	statuslinePrefix     = "agent-bus: "
	statuslineNotJoined  = statuslinePrefix + "not joined"
)

var statuslineNow = time.Now

type statusLineData struct {
	Line string `json:"line"`
}

func (d statusLineData) TextOutput() string { return d.Line }

func statusLine(ctx context.Context, _ map[string]string, stdin io.Reader) (contract.Result, error) {
	ctx, cancel := context.WithTimeout(ctx, statuslineDeadline)
	defer cancel()
	return contract.Result{Code: contract.CodeOK, Data: statusLineData{renderStatusLine(ctx, stdin)}}, nil
}

func renderStatusLine(ctx context.Context, stdin io.Reader) string {
	ref, ok := readStatuslineInput(ctx, stdin)
	if !ok {
		return statuslineNotJoined
	}
	local, err := DefaultLocal()
	if err != nil || local.CheckProvisioningLocations() != nil {
		return statuslineNotJoined
	}
	st, err := local.loadBearers()
	if err != nil {
		return statuslineNotJoined
	}
	entry, found := st.sessionFor(ref)
	if !found {
		// A scoped selection is appended while the earlier menu entry is kept
		// until it commits, so prefer the newest scoped entry.
		line := statuslineNotJoined
		for _, pending := range slices.Backward(st.Pending) {
			if pending.Kind != "session" || pending.ConversationRef == nil || *pending.ConversationRef != ref {
				continue
			}
			if pending.Scope != nil {
				head := statuslinePrefix + "joining "
				return head + shorten(pending.Scope.Project, statuslineWidth-utf8.RuneCountInString(head))
			}
			line = statuslinePrefix + "joining"
		}
		return line
	}
	return fitStatusLine(entry.Project, entry.Role, " · "+local.statuslineStanding(ctx, st, ref, entry))
}

// readStatuslineInput decodes exactly one JSON object from at most 64 KiB of
// interruptible input and returns its session_id when it is a valid
// conversation reference.
func readStatuslineInput(ctx context.Context, stdin io.Reader) (string, bool) {
	if stdin == nil {
		return "", false
	}
	data, err := io.ReadAll(io.LimitReader(interruptibleReader{ctx, stdin}, statuslineInputLimit+1))
	if err != nil || len(data) > statuslineInputLimit {
		return "", false
	}
	data = bytes.TrimPrefix(data, []byte("\uFEFF"))
	decoder := json.NewDecoder(bytes.NewReader(data))
	// A map keeps the exact key; struct decoding would match SESSION_ID too.
	var input map[string]json.RawMessage
	var id string
	if !bytes.HasPrefix(bytes.TrimSpace(data), []byte("{")) || decoder.Decode(&input) != nil ||
		json.Unmarshal(input["session_id"], &id) != nil {
		return "", false
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return "", false
	}
	return id, conversationRef.Pattern.MatchString(id)
}

func (l *Local) statuslineStanding(ctx context.Context, st bearerStore, ref string, entry sessionEntry) string {
	const notLive, unreachable = "not live", "bus unreachable"
	// Overlapping runs for one conversation take turns, so a later run sees
	// the marker an earlier run wrote and adds no second lockout failure.
	// A spent budget must not reach LockWithin, which blocks on a negative wait.
	deadline, _ := ctx.Deadline()
	budget := time.Until(deadline)
	if budget <= 0 {
		return unreachable
	}
	// Locks live in their own directory, so no conversation's lock can share
	// a path with another conversation's marker.
	lock, err := l.stateFile("statusline-lock", ref, ".lock", true)
	if err != nil {
		return unreachable
	}
	unlock, err := platform.LockWithin(lock, false, budget)
	if err != nil {
		return unreachable
	}
	defer unlock()
	if l.statuslineBackedOff(ref, entry) {
		return notLive
	}
	cfg, err := l.ReadConfig()
	if err != nil {
		return unreachable
	}
	cfg.ResponseTimeoutSeconds = int(statuslineDeadline / time.Second)
	tuple := st.tuple()
	destination, err := connectTarget(cfg, nil, &tuple)
	if err != nil {
		return unreachable
	}
	cmd, _ := commandFor("wake.self")
	reply, err := callTarget(ctx, cmd, Request{Operation: cmd.operation}, destination, entry.Bearer)
	if err != nil {
		return unreachable
	}
	switch reply.Code {
	case contract.CodeOK:
	case contract.CodeUnauthenticated:
		l.statuslineBackOff(ref, entry)
		return notLive
	case contract.CodeSessionExpired, contract.CodeNotMember:
		return notLive
	default:
		return unreachable
	}
	var data struct {
		Presence  string `json:"presence"`
		Readiness *struct {
			Value string `json:"value"`
			Fresh bool   `json:"fresh"`
		} `json:"readiness"`
	}
	if json.Unmarshal(reply.Data, &data) != nil || data.Presence != "idle" && data.Presence != "working" {
		return unreachable
	}
	if data.Readiness != nil && data.Readiness.Value == "ready" && data.Readiness.Fresh {
		return data.Presence + " · wake ready"
	}
	return data.Presence + " · wake not ready"
}

// The marker names the refused bearer by its SHA-256 digest, the identifier the
// bus itself stores, never by the bearer. A renewal or rejoin stores a new
// bearer, which the marker then no longer matches.
type statuslineMarker struct {
	Session      string `json:"session"`
	BearerSHA256 string `json:"bearer_sha256"`
	At           string `json:"at"`
}

// statuslineBackedOff reports a marker younger than the back-off for this
// session and bearer, and clears any other marker.
func (l *Local) statuslineBackedOff(ref string, entry sessionEntry) bool {
	path, err := l.stateFile("statusline", ref, "", false)
	if err != nil {
		return false
	}
	data, err := platform.ReadOwnerFile(path)
	if err != nil {
		return false
	}
	var marker statuslineMarker
	if json.Unmarshal(data, &marker) == nil && marker.Session == entry.Session &&
		marker.BearerSHA256 == sha256Hex([]byte(entry.Bearer)) {
		if at, err := time.Parse(time.RFC3339Nano, marker.At); err == nil {
			if age := statuslineNow().Sub(at); age >= 0 && age < statuslineBackoff {
				return true
			}
		}
	}
	_ = os.Remove(path)
	return false
}

func (l *Local) statuslineBackOff(ref string, entry sessionEntry) {
	path, err := l.stateFile("statusline", ref, "", true)
	if err != nil {
		return
	}
	data, err := json.Marshal(statuslineMarker{entry.Session, sha256Hex([]byte(entry.Bearer)),
		statuslineNow().UTC().Format(time.RFC3339Nano)})
	if err == nil {
		_ = platform.WriteAtomic(path, data, 0600)
	}
}

// fitStatusLine keeps the status suffix whole and shortens the project, then
// the role, so the line stays within the width. The project keeps at least
// half of the room so both labels stay readable.
func fitStatusLine(project, role, suffix string) string {
	room := statuslineWidth - utf8.RuneCountInString(statuslinePrefix+" "+suffix)
	if over := utf8.RuneCountInString(project+role) - room; over > 0 {
		length := utf8.RuneCountInString(project)
		project = shorten(project, max(length-over, min(length, (room+1)/2)))
		role = shorten(role, room-utf8.RuneCountInString(project))
	}
	return statuslinePrefix + project + " " + role + suffix
}

// shorten cuts value to at most width runes, ending a cut value with "…".
func shorten(value string, width int) string {
	runes := []rune(value)
	if len(runes) <= width {
		return value
	}
	if width < 1 {
		return ""
	}
	return string(runes[:width-1]) + "…"
}
