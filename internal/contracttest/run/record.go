package run

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
	"github.com/kentonium3/agent-bus/internal/contracttest/model"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// What a recording cannot show, so that nobody reads silence as proof.
var (
	notRecorded = []string{"A clean-up pass that removed nothing. The product writes and logs nothing for it. Only controller status shows it."}
	recordLimit = []string{
		"Requests that the harness sends on its own, such as heartbeats, have no step. They appear only in the controller log.",
		"Real pauses outside a wait step, such as the delay of a background group, are not listed as waits.",
		"A harness step shows its arguments and whether it passed, not what it saw. This includes the output of a hosted Go test.",
	}
)

// Recorder writes one file for each vector: everything the run showed.
// A nil Recorder records nothing.
type Recorder struct {
	dir string
	ids []string

	mu       sync.Mutex
	complete map[string]bool
}

// NewRecorder prepares dir, which must be missing or empty, for these vectors.
func NewRecorder(dir string, ids []string) (*Recorder, error) {
	for _, id := range ids {
		if !filepath.IsLocal(id) || filepath.Base(id) != id || strings.ContainsAny(id, `/\:`) {
			return nil, fmt.Errorf("vector id %q cannot name a recording", id)
		}
	}
	entries, err := os.ReadDir(dir)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		err = platform.CreateOwnerOnlyDir(dir)
	case err == nil && len(entries) != 0:
		err = errors.New("the directory is not empty")
	case err == nil:
		err = platform.CheckOwnerOnly(dir)
	}
	if err != nil {
		return nil, fmt.Errorf("recording directory: %w", err)
	}
	r := &Recorder{dir: dir, ids: slices.Clone(ids), complete: make(map[string]bool)}
	return r, r.inventory(false, nil)
}

// inventory names the expected vectors. It says complete only after Close.
func (r *Recorder) inventory(complete bool, incomplete []string) error {
	return r.write("run.json", []any{map[string]any{
		"kind": "run", "schema_version": 1, "os": runtime.GOOS, "vectors": r.ids, "complete": complete, "incomplete": incomplete,
	}})
}

func (r *Recorder) write(name string, lines []any) error {
	data, err := encodeLines(lines)
	if err == nil {
		err = platform.WriteAtomic(filepath.Join(r.dir, name), data, 0o600)
	}
	return err
}

func encodeLines(lines []any) ([]byte, error) {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	for _, line := range lines {
		if err := encoder.Encode(line); err != nil {
			return nil, err
		}
	}
	return out.Bytes(), nil
}

// Close fails if a vector has no complete recording.
func (r *Recorder) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	var incomplete []string
	for _, id := range r.ids {
		if !r.complete[id] {
			incomplete = append(incomplete, id)
		}
	}
	err := r.inventory(len(incomplete) == 0, incomplete)
	if len(incomplete) != 0 {
		err = errors.Join(err, fmt.Errorf("incomplete recordings: %s", strings.Join(incomplete, ", ")))
	}
	return err
}

func (r *Recorder) vector(id, file string) *vectorRecord {
	if r == nil {
		return nil
	}
	return &vectorRecord{recorder: r, id: id, file: file, origin: time.Now()}
}

// vectorRecord collects raw facts while the vector runs. It is named and
// written afterwards, so recording costs the vector almost no time. All
// methods accept a nil receiver.
type vectorRecord struct {
	recorder *Recorder
	id, file string

	mu          sync.Mutex
	origin      time.Time
	logical     bool
	began       bool // The vector got a workspace, so it must leave a store or say why not.
	steps       []*stepRecord
	failed      *stepRecord // The first step that ended in failure.
	controllers []*controllerRecord
	moves       []func(*namer) map[string]any // Jumps and waits.
	final       *storeCopy
	secrets     []namedValue
	places      []namedValue // Paths and addresses of this run.
	fixtures    [][]byte     // Store fixtures, whose old times and IDs are constants.
	problems    []string
}

type stepRecord struct {
	record  *vectorRecord
	pointer string
	step    model.Step
	source  []byte // As the vector file states it.
	began   time.Time
	wall    bool

	substituted bool
	query       string
	bearer      string
	http        *match.HTTPResponse
	cli         *match.CLIResult
	minimum     *float64
	from, to    int64
	ended       bool
	err         error
}

type controllerRecord struct {
	start           int
	binary, pointer string
	from, to        int64
	stopped, itself bool
	exit            int
	stopErr         error
	stdout, stderr  []byte
	store           *storeCopy
}

// storeCopy holds the files as they were. They are read after the vector, so
// no lock on the vector's store can hinder the next controller.
type storeCopy struct {
	absent    bool
	db, carry []byte
	hasCarry  bool
	err       error
}

func (r *vectorRecord) begin(x *executor) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.began, r.logical = true, x.clock.isLogical()
	r.origin = x.clock.now()
	if !r.logical {
		r.origin = r.origin.UTC().Truncate(time.Millisecond)
	}
	r.places = append(r.places, namedValue{x.tmp, "<path:workspace>"}, namedValue{x.cli, "<path:candidate>"})
}

func (r *vectorRecord) problem(format string, args ...any) {
	r.problems = append(r.problems, fmt.Sprintf(format, args...))
}

func (r *vectorRecord) since(at time.Time) int64 { return at.Sub(r.origin).Milliseconds() }

type recordStepKey struct{}

func recordedPointer(ctx context.Context) string {
	pointer, _ := ctx.Value(recordStepKey{}).(string)
	return pointer
}

func (r *vectorRecord) step(_ context.Context, x *executor, step model.Step, source []byte, pointer string) *stepRecord {
	if r == nil {
		return nil
	}
	s := &stepRecord{record: r, pointer: pointer, step: step, source: source, began: time.Now(), wall: !x.clock.isLogical()}
	at := x.clock.now()
	r.mu.Lock()
	defer r.mu.Unlock()
	s.from = r.since(at)
	r.steps = append(r.steps, s)
	if step.Harness != nil && step.Harness.Action == "load_store_fixture" {
		var args storeFixtureArgs
		if json.Unmarshal(step.Harness.Args, &args) == nil {
			// The step itself reports a fixture that cannot be read.
			if data, err := readPackageStoreFixture(x.pkgRoot, args.Fixture); err == nil {
				r.fixtures = append(r.fixtures, data)
			}
		}
	}
	return s
}

func (s *stepRecord) context(ctx context.Context) context.Context {
	return context.WithValue(ctx, recordStepKey{}, s.pointer)
}

func (s *stepRecord) request(step model.Step, minimum *float64) {
	if s == nil {
		return
	}
	s.record.mu.Lock()
	defer s.record.mu.Unlock()
	s.step, s.substituted, s.minimum = step, true, minimum
}

func (s *stepRecord) answerHTTP(x *executor, query string, response match.HTTPResponse, err error) {
	if s == nil {
		return
	}
	var auth struct{ Bearer string }
	_ = json.Unmarshal(s.step.HTTP.Auth, &auth)
	bearer := x.vars.storedString(auth.Bearer)
	s.record.mu.Lock()
	defer s.record.mu.Unlock()
	s.query, s.bearer = query, bearer
	if err == nil {
		s.http = &response
	}
}

func (s *stepRecord) answerCLI(result match.CLIResult) {
	if s == nil {
		return
	}
	s.record.mu.Lock()
	defer s.record.mu.Unlock()
	s.cli = &result
}

func (s *stepRecord) end(x *executor, err error) {
	at, took := x.clock.now(), time.Since(s.began)
	r := s.record
	r.mu.Lock()
	defer r.mu.Unlock()
	s.to, s.ended, s.err = r.since(at), true, err
	if err != nil && r.failed == nil {
		r.failed = s
	}
	r.variables(x)
	if h := s.step.Harness; s.wall && h != nil && h.Action == "wait" {
		var args harnessArgs
		_ = json.Unmarshal(h.Args, &args)
		asked, _ := seconds(args.Seconds)
		r.addWait(s.pointer, asked, took)
	}
}

// variables remembers credentials and addresses. It runs after every step,
// because a step can bind a name again.
func (r *vectorRecord) variables(x *executor) {
	x.vars.mu.Lock()
	defer x.vars.mu.Unlock()
	values := make(map[string]match.Value, len(x.vars.values))
	for name, value := range x.vars.values {
		values[name] = value
	}
	for name, capture := range x.vars.instructions {
		select {
		case <-capture.ready:
			if value, ok := capture.values[name]; ok {
				values[name] = value
			}
		default: // Its values are still being written.
		}
	}
	names := make([]string, 0, len(values))
	for name := range values {
		names = append(names, name)
	}
	slices.Sort(names)
	for _, name := range names {
		text, _ := values[name].V.(string)
		switch {
		case text == "":
		case values[name].Secret, strings.HasSuffix(name, ".retry_key"):
			r.secret(name, text)
		case name == "provider.program":
			r.place(text, "<path:"+name+">")
		case name == "server.listen", name == "relay.connect", name == "other.listen", name == "closed.addr":
			r.place(text, "<address:"+name+">")
		}
	}
}

func (r *vectorRecord) place(value, name string) {
	if !slices.ContainsFunc(r.places, func(known namedValue) bool { return known.value == value }) {
		r.places = append(r.places, namedValue{value, uniqueName(r.places, strings.Trim(name, "<>"))})
	}
}

// uniqueName adds a number when another value already has the name.
func uniqueName(taken []namedValue, name string) string {
	unique := "<" + name + ">"
	for n := 2; slices.ContainsFunc(taken, func(known namedValue) bool { return known.name == unique }); n++ {
		unique = fmt.Sprintf("<%s#%d>", name, n)
	}
	return unique
}

var secretVariable = regexp.MustCompile(`^(?:(.+)_)?(bearer|proof|nonce)([0-9]*)$`)

// secret names a credential after its variable: lead.session_bearer becomes
// bearer:lead. A second value under the same name gets a number.
func (r *vectorRecord) secret(variable, value string) {
	if slices.ContainsFunc(r.secrets, func(known namedValue) bool { return known.value == value }) {
		return
	}
	if len(value) < 8 {
		if text := "credential " + variable + " is too short to be replaced"; !slices.Contains(r.problems, text) {
			r.problem("%s", text)
		}
		return
	}
	if strings.HasSuffix(variable, ".retry_key") {
		r.secrets = append(r.secrets, namedValue{value, numberedRetry})
		return
	}
	dot := strings.LastIndexByte(variable, '.')
	name := "secret:" + variable
	if parts := secretVariable.FindStringSubmatch(variable[dot+1:]); parts != nil && dot > 0 {
		name = parts[2] + ":" + variable[:dot]
		if parts[1] != "" && parts[1] != "session" {
			name += "." + parts[1]
		}
		if parts[3] != "" {
			name += "-" + parts[3]
		}
	}
	r.secrets = append(r.secrets, namedValue{value, uniqueName(r.secrets, nameText(name))})
}

// beatRecord is one heartbeat of a jump, as the harness is about to send it.
type beatRecord struct {
	Actor     string  `json:"actor"`
	At        int64   `json:"at_ms"`
	Refresh   bool    `json:"refresh"`
	Read      bool    `json:"read"`
	Readiness *string `json:"readiness"`
}

func (r *vectorRecord) beat(x *executor, beats []beatRecord, args heartbeatArgs) []beatRecord {
	if r == nil {
		return nil
	}
	return append(beats, beatRecord{args.Actor, r.since(x.clock.now()), args.Refresh, args.Read, args.Readiness})
}

// jump lists its beats. If the jump has an error, the last beat may have failed.
func (r *vectorRecord) jump(ctx context.Context, from, to time.Time, beats []beatRecord, err error) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	start, target := r.since(from), r.since(to)
	if beats == nil {
		beats = []beatRecord{}
	}
	r.moves = append(r.moves, func(n *namer) map[string]any {
		return map[string]any{"kind": "jump", "pointer": recordedPointer(ctx), "from_ms": start, "to_ms": target,
			"beats": beats, "path": "replay", "reason": "this harness has no other path", "error": n.err(err)}
	})
}

func (r *vectorRecord) wait(ctx context.Context, asked, slept time.Duration) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.addWait(recordedPointer(ctx), asked, slept)
}

// timedPause gives the pause for a wait and the time that it slept.
// Without a recorder it is the plain pause, which reads no clock.
func (r *vectorRecord) timedPause() (timed func(context.Context, time.Duration) error, slept *time.Duration) {
	slept = new(time.Duration)
	if r == nil {
		return pause, slept
	}
	return func(ctx context.Context, delay time.Duration) error {
		started := time.Now()
		defer func() { *slept += time.Since(started) }()
		return pause(ctx, delay)
	}, slept
}

func (r *vectorRecord) addWait(pointer string, asked, slept time.Duration) {
	r.moves = append(r.moves, func(*namer) map[string]any {
		return map[string]any{"kind": "wait", "pointer": pointer, "asked_ms": millis(asked), "slept_ms": millis(slept)}
	})
}

func millis(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }

func (r *vectorRecord) controllerStarted(ctx context.Context, x *executor, server *serverProcess, candidate bool) {
	if r == nil {
		return
	}
	at := x.clock.now()
	r.mu.Lock()
	defer r.mu.Unlock()
	c := &controllerRecord{start: len(r.controllers) + 1, binary: "historical", pointer: recordedPointer(ctx), from: r.since(at)}
	if candidate {
		c.binary = "candidate"
	}
	server.record = c
	r.controllers = append(r.controllers, c)
}

// controllerStopped runs after the process has ended and before another one
// can start, because the caller holds the server lock.
func (r *vectorRecord) controllerStopped(x *executor, server *serverProcess, itself bool) {
	if r == nil || server.record == nil {
		return
	}
	at, c := x.clock.now(), server.record
	var store *storeCopy
	ended := processEnded(server)
	if ended {
		store = x.copyStore()
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if !ended {
		r.problem("controller %d was still running after its stop", c.start)
	} else {
		c.exit = server.child.ProcessState.ExitCode()
	}
	c.stopped, c.itself, c.to, c.stopErr, c.store = true, itself, r.since(at), server.stopErr, store
	c.stdout, c.stderr = server.stdout.snapshot(), server.stderr.snapshot()
	r.variables(x)
}

func processEnded(server *serverProcess) bool {
	select {
	case <-server.done:
		return true
	default:
		return false
	}
}

// atEnd copies the store after the last controller and all steps are done.
// Offline commands can have changed it since the last stop.
func (r *vectorRecord) atEnd(x *executor) {
	if r == nil {
		return
	}
	store := x.copyStore()
	_, err := os.Lstat(x.vars.storedString("root"))
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.controllers) == 0 && errors.Is(err, fs.ErrNotExist) {
		store = &storeCopy{absent: true} // Nothing ever made a bus root.
	}
	r.final = store
	r.variables(x)
}

func (x *executor) copyStore() *storeCopy {
	if x.service != nil {
		return &storeCopy{err: errors.New("a service controller may still use the store")}
	}
	root, err := x.storeRoot()
	if errors.Is(err, errNoStore) {
		return &storeCopy{absent: true}
	}
	if err != nil {
		return &storeCopy{err: err}
	}
	var store storeCopy
	if store.db, err = os.ReadFile(filepath.Join(root, "store.db")); err != nil {
		return &storeCopy{err: errors.New("cannot copy store.db")}
	}
	store.carry, err = os.ReadFile(filepath.Join(root, "counters.carry.json"))
	store.hasCarry = err == nil
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		store.err = errors.New("cannot copy counters.carry.json")
	}
	return &store
}

// storeFamilies lists every bucket and family. A test compares it with the
// key layouts, without which the product cannot store a record.
var storeFamilies = []string{
	"governance/approvals", "governance/policies", "governance/policy_current", "governance/programs",
	"governance/projects", "governance/roles",
	"identity/credential_by_hash", "identity/credentials", "identity/lockouts", "identity/registration_keys",
	"manager/alerts", "manager/commitments", "manager/lead_absence", "manager/operator_steps", "manager/waits",
	"membership/acknowledgements", "membership/agents", "membership/deadlines", "membership/join_intents",
	"membership/seats", "membership/session_by_conversation", "membership/sessions",
	"messaging/capacity", "messaging/cursors", "messaging/deadlines", "messaging/deliveries", "messaging/inbox",
	"messaging/message_ids", "messaging/messages", "messaging/obligations",
	"status/counters", "status/observations",
	"storage/meta", "storage/migrations", "storage/retry_keys",
}

type familyRecord struct {
	family     string
	generation uint64
	storedRecord
}

// records reads the copy through the harness's own store access.
func (s *storeCopy) records() (records []familyRecord, err error) {
	dir, err := os.MkdirTemp("", "contract-record-")
	if err != nil {
		return nil, errors.New("cannot create a directory for the store copy")
	}
	defer func() {
		if os.RemoveAll(dir) != nil && err == nil {
			err = errors.New("cannot remove the store copy")
		}
	}()
	for name, data := range map[string][]byte{"store.db": s.db, platform.StoreLockFile: nil} {
		file, err := platform.CreateOwnerOnly(filepath.Join(dir, name))
		if err != nil {
			return nil, errors.New("cannot write the store copy")
		}
		_, err = file.Write(data)
		if errors.Join(err, file.Close()) != nil {
			return nil, errors.New("cannot write the store copy")
		}
	}
	handle, err := bboltStore{}.open(dir, false)
	if err != nil {
		return nil, err
	}
	err = useStore(handle, func(h storeHandle) error {
		for _, name := range storeFamilies {
			bucket, family, _ := strings.Cut(name, "/")
			found, err := h.scan(bucket, family)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			for _, record := range found {
				var stamp struct{ Generation *uint64 }
				generation := uint64(math.MaxUint64) // Index entries have none.
				if json.Unmarshal(record.raw, &stamp) == nil && stamp.Generation != nil {
					generation = *stamp.Generation
				}
				records = append(records, familyRecord{name, generation, record})
			}
		}
		return nil
	})
	return records, err
}

// numberStore names the IDs of a store. Keys are often random, but the order of
// the commits is not. Records of one commit are ordered by all that is known
// about them, such as the names of the records they refer to.
func (n *namer) numberStore(records []familyRecord) {
	order := func(a, b familyRecord) int {
		return cmp.Or(cmp.Compare(a.generation, b.generation), strings.Compare(a.family, b.family))
	}
	slices.SortStableFunc(records, order)
	type peeked struct {
		record  familyRecord
		known   string
		unnamed []string
	}
	for len(records) != 0 {
		size := 1
		for size < len(records) && order(records[0], records[size]) == 0 {
			size++
		}
		group := make([]peeked, size)
		for i, record := range records[:size] {
			key, value, unnamed := n.peek(record)
			group[i] = peeked{record, key + value, unnamed}
		}
		slices.SortStableFunc(group, func(a, b peeked) int {
			return cmp.Or(strings.Compare(timeless(a.known), timeless(b.known)), strings.Compare(a.known, b.known))
		})
		for i, item := range group {
			records[i] = item.record
			n.key(item.record)
			n.text(string(item.record.raw))
		}
		for i := 0; i < size; {
			next, tied := i+1, []string{}
			for ; next < size && group[next].known == group[i].known; next++ {
				if !slices.Equal(group[next].unnamed, group[i].unnamed) {
					for _, value := range slices.Concat(group[i].unnamed, group[next].unnamed) {
						tied = appendNew(tied, n.assigned[value])
					}
				}
			}
			n.tie(group[i].record.family, tied)
			i = next
		}
		records = records[size:]
	}
}

func (n *namer) tie(family string, values []string) {
	if len(values) != 0 {
		n.ties = append(n.ties, tiedRecords{n.place, family, values})
	}
}

var peekedTime = regexp.MustCompile(`<at:[^>]*>`)

// timeless hides the times of a peeked text. Small shifts must not order
// records that something else tells apart.
func timeless(text string) string { return peekedTime.ReplaceAllString(text, "<at>") }

// peek shows a record without random values. Its times sort as text.
func (n *namer) peek(record familyRecord) (key, value string, unnamed []string) {
	n.peeking, n.unnamed = true, nil
	defer func() { n.peeking, n.unnamed = false, nil }()
	parts, _ := encodeLines([]any{n.key(record)}) // Keeps < as it is, for timeless.
	return string(parts), n.text(string(record.raw)), n.unnamed
}

func (n *namer) key(record familyRecord) []any {
	key := make([]any, len(record.key))
	for i, part := range record.key {
		switch part := part.(type) {
		case string:
			key[i] = n.text(part)
		case uint64:
			key[i] = part
			if i == 0 && strings.HasSuffix(record.family, "/deadlines") {
				// Deadline keys hold the time in milliseconds.
				key[i] = n.instant(time.UnixMilli(int64(part)), 3, strconv.FormatUint(part, 10))
			}
		default:
			key[i] = "unexpected key part" // keyProblem reports it.
		}
	}
	return key
}

// firstText is the first part of a key, for the families that start with one.
func (f familyRecord) firstText() string {
	if len(f.key) == 0 {
		return ""
	}
	text, _ := f.key[0].(string)
	return text
}

// textKeyed are the families whose first key part the recorder uses.
var textKeyed = []string{"storage/retry_keys", "membership/seats", "governance/programs"}

func (f familyRecord) keyProblem() bool {
	return len(f.key) == 0 || slices.Contains(textKeyed, f.family) && f.firstText() == "" || slices.ContainsFunc(f.key, func(part any) bool {
		_, text := part.(string)
		_, number := part.(uint64)
		return !text && !number
	})
}

// orderedSteps follows the documents, not the clock, so that a background
// step always has the same place.
func (r *vectorRecord) orderedSteps() []*stepRecord {
	groups := map[string]int{}
	group := func(pointer string) (int, []string) {
		name, path := "", pointer
		if at := strings.LastIndexByte(pointer, ' '); at >= 0 {
			name, path = pointer[:at], pointer[at+1:]
		}
		if _, known := groups[name]; !known {
			groups[name] = len(groups)
		}
		return groups[name], strings.Split(path, "/")
	}
	for _, step := range r.steps {
		group(step.pointer)
	}
	ordered := slices.Clone(r.steps)
	slices.SortStableFunc(ordered, func(a, b *stepRecord) int {
		groupA, pathA := group(a.pointer)
		groupB, pathB := group(b.pointer)
		return cmp.Or(cmp.Compare(groupA, groupB), slices.CompareFunc(pathA, pathB, func(a, b string) int {
			numberA, errA := strconv.Atoi(a)
			numberB, errB := strconv.Atoi(b)
			if errA == nil && errB == nil {
				return cmp.Compare(numberA, numberB)
			}
			return strings.Compare(a, b)
		}))
	})
	return ordered
}

// finish names all values and writes the file. A recording with a gap says so
// itself, and Close reports it.
func (r *vectorRecord) finish(outcome, reason string) {
	if r == nil {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	// The stores are read once. Both passes below use the same records.
	stores := map[*storeCopy][]familyRecord{}
	read := func(where string, store *storeCopy) {
		if store == nil {
			r.problem("%s: the store was not copied", where)
			return
		}
		if store.db != nil && store.err == nil {
			stores[store], store.err = store.records()
		}
		if store.err != nil {
			r.problem("%s: %v", where, store.err)
		}
	}
	for _, c := range r.controllers {
		if !c.stopped {
			r.problem("controller %d has no recorded stop", c.start)
			continue
		}
		read(fmt.Sprintf("controller %d", c.start), c.store)
	}
	if !r.began && (outcome == "passed" || outcome == "failed") {
		r.problem("the vector ended before it had a workspace")
	}
	if r.began {
		read("end", r.final)
	}

	n := r.namer(stores)
	lines := r.lines(n, stores)
	end := r.end(n, outcome, reason)
	end["lines"] = len(lines) + 1
	complete := len(r.problems) == 0
	lines = append(lines, end)

	data, err := encodeLines(lines)
	if err == nil && slices.ContainsFunc(r.secrets, func(secret namedValue) bool { return bytes.Contains(data, []byte(secret.value)) }) {
		// Never write a credential, not even to report it.
		err = errors.New("a credential was left in the recording")
	}
	if err != nil {
		complete = false
		data, _ = encodeLines([]any{map[string]any{"kind": "end", "id": r.id, "complete": false, "problems": []string{err.Error()}, "lines": 1}})
	}
	if platform.WriteAtomic(filepath.Join(r.recorder.dir, r.id+".jsonl"), data, 0o600) != nil {
		complete = false
	}
	r.recorder.mu.Lock()
	defer r.recorder.mu.Unlock()
	r.recorder.complete[r.id] = complete
}

// end is the last line. It says whether the recording is complete.
func (r *vectorRecord) end(n *namer, outcome, reason string) map[string]any {
	limits := recordLimit
	if r.began && len(r.controllers) == 0 {
		limits = append(slices.Clone(limits), "This vector started no controller through the harness. Its evidence is only what its steps show.")
	}
	end := map[string]any{"kind": "end", "outcome": outcome, "reason": n.text(reason), "not_recorded": notRecorded, "limits": limits,
		"unresolved": n.unresolved, "ties": n.ties}
	if r.failed != nil && outcome == "failed" {
		end["failing_step"] = r.failed.pointer
	} else if pointer, _, found := strings.Cut(reason, ": "); found && outcome == "failed" && strings.Contains(pointer, "/steps/") {
		end["failing_step"] = pointer
	}
	if n.lookalike {
		r.problem("a recorded text already looks like a name of the recorder")
	}
	end["problems"], end["complete"] = n.texts(r.problems), len(r.problems) == 0
	return end
}

// namer goes through the whole recording once, so that every ID has its number
// before a hash that depends on it is named.
func (r *vectorRecord) namer(stores map[*storeCopy][]familyRecord) *namer {
	n := newNamer(r.origin, slices.Concat(r.secrets, r.places))
	for _, fixture := range r.fixtures {
		n.keep(fixture)
	}
	for _, step := range r.steps {
		n.keep(step.source)
	}
	for _, step := range r.orderedSteps() {
		if h := step.step.HTTP; h != nil && h.IdempotencyKey != nil && *h.IdempotencyKey != "" {
			n.retryKeys[*h.IdempotencyKey] = true
			if !n.literal[*h.IdempotencyKey] && !bytes.Contains(step.source, []byte(*h.IdempotencyKey)) {
				n.explicit(namedValue{*h.IdempotencyKey, numberedRetry})
			}
		}
	}
	for _, secret := range r.secrets {
		if secret.name == numberedRetry {
			n.retryKeys[secret.value] = true
		}
	}
	for _, step := range r.orderedSteps() {
		if step.cli != nil {
			n.marked(attemptPattern, step.cli.Stdout, "attempt")
			n.marked(attemptPattern, step.cli.Stderr, "attempt")
		}
	}
	for _, store := range r.storesInOrder() {
		if store != nil {
			n.marked(batchPattern, store.carry, "batch")
		}
	}
	for _, store := range r.storesInOrder() {
		for _, record := range stores[store] {
			if text := "the recorder does not know the key layout of " + record.family; record.keyProblem() && !slices.Contains(r.problems, text) {
				r.problem("%s", text)
			}
		}
	}
	n.naming = true
	r.lines(n, stores)
	n.naming = false

	for _, step := range r.orderedSteps() {
		n.intent(step)
		n.scopes(step.part())
	}
	var receipts []string
	for _, store := range r.storesInOrder() {
		for _, record := range stores[store] {
			n.scopes(record.raw)
			if record.family == "storage/retry_keys" {
				receipts = append(receipts, record.firstText())
			}
			if record.family == "membership/seats" {
				n.scope["seat"] = appendNew(n.scope["seat"], record.firstText())
			}
			if record.family == "governance/programs" {
				n.scope["program"] = appendNew(n.scope["program"], record.firstText())
			}
		}
	}
	n.unresolved, n.reported = []unresolvedValue{}, map[string]bool{}
	n.receipts(receipts)
	return n
}

func (r *vectorRecord) storesInOrder() []*storeCopy {
	var stores []*storeCopy
	for _, c := range r.controllers {
		stores = append(stores, c.store)
	}
	return append(stores, r.final)
}

func (r *vectorRecord) lines(n *namer, stores map[*storeCopy][]familyRecord) []any {
	clock := "wall"
	if r.logical {
		clock = "logical"
	}
	lines := []any{map[string]any{"kind": "vector", "schema_version": 1, "id": r.id, "file": r.file, "clock": clock}}
	for _, step := range r.orderedSteps() {
		n.place = "step " + step.pointer
		lines = append(lines, step.line(n))
	}
	for _, c := range r.controllers {
		n.place = fmt.Sprintf("controller %d", c.start)
		log, whole := []any{}, true
		for line := range bytes.Lines(c.stderr) {
			line, whole = bytes.CutSuffix(line, []byte("\n"))
			log = append(log, n.line(line))
		}
		lines = append(lines, map[string]any{"kind": "controller", "start": c.start, "binary": c.binary, "pointer": c.pointer,
			"from_ms": c.from, "to_ms": c.to, "stopped": c.stopped, "ended_by_itself": c.itself, "exit": c.exit, "stop_error": n.err(c.stopErr),
			"log": log, "log_ends_with_newline": whole, "stdout": n.content(c.stdout), "store": c.store.lines(n, stores)})
	}
	if r.final != nil {
		n.place = "store at the end"
		lines = append(lines, map[string]any{"kind": "store_at_end", "store": r.final.lines(n, stores)})
	}
	for _, move := range r.moves {
		lines = append(lines, move(n))
	}
	return lines
}

func (s *storeCopy) lines(n *namer, stores map[*storeCopy][]familyRecord) map[string]any {
	switch {
	case s == nil:
		return map[string]any{"error": "not copied"}
	case s.absent:
		return map[string]any{"absent": true}
	}
	out := map[string]any{"error": n.err(s.err), "counters_carry": "absent"}
	if s.hasCarry {
		out["counters_carry"] = n.content(s.carry)
	}
	if n.naming {
		n.numberStore(stores[s])
		return out
	}
	out["records"] = n.storeLines(stores[s])
	return out
}

// storeLines orders the records by their names, by the commit order and last by
// time. A random value never decides, except where a tie is reported.
func (n *namer) storeLines(records []familyRecord) []any {
	type rendered struct {
		familyRecord
		peekKey, peekValue string
	}
	ordered := make([]rendered, len(records))
	for i, record := range records {
		key, value, _ := n.peek(record)
		ordered[i] = rendered{record, key, value}
	}
	compare := func(a, b rendered) int {
		return cmp.Or(strings.Compare(a.family, b.family), strings.Compare(timeless(a.peekKey), timeless(b.peekKey)), cmp.Compare(a.generation, b.generation),
			strings.Compare(timeless(a.peekValue), timeless(b.peekValue)), strings.Compare(a.peekKey, b.peekKey), strings.Compare(a.peekValue, b.peekValue))
	}
	slices.SortStableFunc(ordered, compare)
	n.messageTies(records)
	list, tied := make([]any, len(ordered)), []string{}
	for i, record := range ordered {
		key := n.key(record.familyRecord)
		list[i] = map[string]any{"family": record.family, "key": key, "value": n.content(record.raw)}
		before, after := i > 0 && compare(ordered[i-1], record) == 0, i+1 < len(ordered) && compare(record, ordered[i+1]) == 0
		if before || after {
			tied = append(tied, fmt.Sprint(key))
		}
		if !after {
			n.tie(record.family, tied)
			tied = nil
		}
	}
	return list
}

var sequencePattern = regexp.MustCompile(`"sequence":\d+`)

// messageTies reports alerts of one commit that differ only in IDs and in their
// sequence number. The product orders alerts by time and rule. Chance decides
// only between alerts that agree in both.
func (n *namer) messageTies(records []familyRecord) {
	groups, order := map[string][]string{}, []string{}
	for _, record := range records {
		var message struct {
			ID    string
			Alert *struct{}
		}
		if record.family != "messaging/messages" || json.Unmarshal(record.raw, &message) != nil || message.Alert == nil {
			continue
		}
		_, value, _ := n.peek(record)
		value = namePattern.ReplaceAllString(sequencePattern.ReplaceAllString(value, "?"), "?")
		group := strconv.FormatUint(record.generation, 10) + " " + value
		if groups[group] == nil {
			order = append(order, group)
		}
		groups[group] = append(groups[group], n.text(message.ID))
	}
	for _, group := range order {
		if len(groups[group]) > 1 {
			slices.Sort(groups[group])
			n.tie("messaging/messages", groups[group])
		}
	}
}

// part is the action of the step without its expectation.
func (s *stepRecord) part() json.RawMessage {
	raw := s.source
	if s.substituted {
		raw = s.step.Raw
	}
	var members map[string]json.RawMessage
	_ = json.Unmarshal(raw, &members)
	return members[s.step.Kind]
}

func (s *stepRecord) line(n *namer) map[string]any {
	line := map[string]any{"kind": "step", "pointer": s.pointer, "type": s.step.Kind, "request": n.json(s.part()),
		"substituted": s.substituted, "at_ms": s.from, "to_ms": s.to, "outcome": "passed", "error": n.err(s.err)}
	if s.step.OmitContentType {
		line["omit_content_type"] = true
	}
	switch {
	case !s.ended:
		line["outcome"] = "unfinished"
	case s.err != nil:
		line["outcome"] = "failed"
	}
	matcher := map[string]any{}
	if s.minimum != nil {
		matcher["elapsed_min_seconds"] = *s.minimum
	}
	if s.step.HTTP != nil {
		line["query"], line["bearer"] = n.text(s.query), n.text(s.bearer)
	}
	if s.http != nil {
		headers := map[string][]string{}
		for _, name := range sortedHeaders(s.http.Header) {
			headers[name] = n.texts(s.http.Header[name])
		}
		line["answer"] = map[string]any{"status": s.http.Status, "headers": headers, "body": n.content(s.http.Body)}
		matcher["elapsed_ms"] = millis(s.http.Elapsed)
	}
	if s.cli != nil {
		line["answer"] = map[string]any{"exit": s.cli.Exit, "stdout": n.content(s.cli.Stdout), "stderr": n.content(s.cli.Stderr)}
		matcher["elapsed_ms"], matcher["killed"], matcher["stdout_closed"] = millis(s.cli.Elapsed), s.cli.Killed, s.cli.StdoutClosed
	}
	if len(matcher) != 0 {
		line["matcher"] = matcher
	}
	return line
}

func sortedHeaders(header http.Header) []string {
	names := make([]string, 0, len(header))
	for name := range header {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

type namedValue struct{ value, name string }

// numbered is true for a name that is only a kind, such as numberedRetry. The
// value gets its number when it first appears.
func (v namedValue) numbered() bool { return !strings.HasPrefix(v.name, "<") }

const numberedRetry = "retry"

type unresolvedValue struct {
	Value string `json:"value"`
	Place string `json:"place"`
}

// namer replaces the random values of a run by typed names. One value has one
// name, and two values never share one. Constants of the vector files stay.
type namer struct {
	origin    time.Time
	fixed     []namedValue // Longest first.
	assigned  map[string]string
	count     map[string]int
	literal   map[string]bool
	sources   [][]byte
	retryKeys map[string]bool
	scope     map[string][]string

	place      string
	unresolved []unresolvedValue
	reported   map[string]bool
	lookalike  bool

	naming  bool     // The first pass, which gives the numbers.
	peeking bool     // Show what is known. Name and report nothing.
	unnamed []string // Values without a name yet, found while peeking.
	ties    []tiedRecords
}

// tiedRecords are records that only random values tell apart. Their
// numbers or their places can be exchanged between two runs.
type tiedRecords struct {
	Place  string   `json:"place"`
	Family string   `json:"family"`
	Values []string `json:"values"`
}

func newNamer(origin time.Time, fixed []namedValue) *namer {
	n := &namer{origin: origin, assigned: map[string]string{}, ties: []tiedRecords{}, count: map[string]int{}, literal: map[string]bool{},
		retryKeys: map[string]bool{}, scope: map[string][]string{}, reported: map[string]bool{}}
	for _, value := range fixed {
		n.explicit(value)
		if value.numbered() || strings.HasPrefix(value.name, "<path:") || strings.HasPrefix(value.name, "<address:") {
			continue
		}
		sum := sha256.Sum256([]byte(value.value))
		n.assigned[hex.EncodeToString(sum[:])] = "<sha256:" + strings.Trim(value.name, "<>") + ">"
	}
	return n
}

// explicit also covers the value as it looks inside JSON and a contract path.
func (n *namer) explicit(value namedValue) {
	if value.value == "" {
		return
	}
	add := func(text, name string) {
		if !slices.ContainsFunc(n.fixed, func(known namedValue) bool { return known.value == text }) {
			n.fixed = append(n.fixed, namedValue{text, name})
		}
	}
	add(value.value, value.name)
	if quoted, err := json.Marshal(value.value); err == nil {
		add(string(quoted[1:len(quoted)-1]), value.name)
	}
	if strings.HasPrefix(value.name, "<path:") {
		add(platform.ToContractPath(value.value), strings.TrimSuffix(value.name, ">")+";contract>")
	}
	slices.SortStableFunc(n.fixed, func(a, b namedValue) int { return cmp.Compare(len(b.value), len(a.value)) })
}

var (
	exactPattern = regexp.MustCompile(`\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(?:\.\d{1,9})?Z` +
		`|\b(?:Mon|Tue|Wed|Thu|Fri|Sat|Sun), \d\d (?:Jan|Feb|Mar|Apr|May|Jun|Jul|Aug|Sep|Oct|Nov|Dec) \d{4} \d\d:\d\d:\d\d GMT\b` +
		`|\b[0-9a-f]{8}(?:-[0-9a-f]{4}){3}-[0-9a-f]{12}\b|\b[A-Za-z]+-[0-9a-z]{26}\b|\b[0-9a-f]{32,}\b`)
	runPattern  = regexp.MustCompile(`[A-Za-z0-9_-]{20,}`)
	idPattern   = regexp.MustCompile(`^([A-Za-z]+)-[0-9a-z]{26}$`)
	namePattern = regexp.MustCompile(`<(?:attempt|batch|bearer|proof|nonce|secret|sha256|retry|receipt|intent|effect|opaque|time|uuid|path|address|` +
		strings.Join(slices.Sorted(maps.Values(idKinds)), "|") + `):[^<>\s]*>`)
)

// idKinds names the ID prefixes of the product. A test reads the prefixes from
// the product source, so a new one cannot be missed.
var idKinds = map[string]string{"a": "agent", "r": "registration", "c": "credential", "j": "join", "s": "session",
	"m": "message", "d": "delivery", "l": "launch", "o": "observation", "p": "approval",
	"cm": "commitment", "wt": "wait", "os": "operator_step", "cp": "capacity"}

func idPrefix(token string) string {
	if parts := idPattern.FindStringSubmatch(token); parts != nil {
		return parts[1]
	}
	return ""
}

// secretLength is the length of a generated credential in base64.
const secretLength = 43

// keep marks the values that a contract file states itself.
func (n *namer) keep(raw []byte) {
	n.sources = append(n.sources, raw)
	for _, pattern := range []*regexp.Regexp{exactPattern, runPattern} {
		for _, token := range pattern.FindAll(raw, -1) {
			n.literal[string(token)] = true
		}
	}
}

// Attempt names and counter batches are random, but their shape does not show
// it. The product states them in these places.
var (
	attemptPattern = regexp.MustCompile(`(?:"attempt":"|--attempt )([a-z0-9]{6,16})\b`)
	batchPattern   = regexp.MustCompile(`"batch":"([0-9a-f]{32})"`)
)

func (n *namer) marked(pattern *regexp.Regexp, raw []byte, kind string) {
	for _, found := range pattern.FindAllSubmatch(raw, -1) {
		if value := string(found[1]); !n.stated(value) {
			n.explicit(namedValue{value, kind})
		}
	}
}

// stated is true for a word that a contract file holds.
func (n *namer) stated(word string) bool {
	return slices.ContainsFunc(n.sources, func(source []byte) bool { return bytes.Contains(source, []byte(word)) })
}

func (n *namer) text(text string) string {
	n.lookalike = n.lookalike || namePattern.MatchString(text)
	return n.replaceFixed(text, 0)
}

func (n *namer) texts(texts []string) []string {
	out := make([]string, len(texts))
	for i, text := range texts {
		out[i] = n.text(text)
	}
	return out
}

func (n *namer) err(err error) any {
	if err == nil {
		return nil
	}
	return n.text(err.Error())
}

func (n *namer) replaceFixed(text string, next int) string {
	for ; next < len(n.fixed); next++ {
		value := n.fixed[next]
		at := value.index(text)
		if at < 0 {
			continue
		}
		before := n.replaceFixed(text[:at], next+1)
		name := value.name
		if value.numbered() {
			name = n.number(name, value.value)
		}
		return before + name + n.replaceFixed(text[at+len(value.value):], next)
	}
	return replaceMatches(exactPattern, text, n.exact, func(rest string) string {
		return replaceMatches(runPattern, rest, n.run, func(rest string) string { return rest })
	})
}

// index does not find an address whose port goes on.
func (v namedValue) index(text string) int {
	numeric := strings.HasPrefix(v.name, "<address:")
	for from := 0; ; {
		at := strings.Index(text[from:], v.value)
		if at < 0 {
			return -1
		}
		at += from
		end := at + len(v.value)
		if !numeric || end == len(text) || text[end] < '0' || text[end] > '9' {
			return at
		}
		from = end
	}
}

func replaceMatches(pattern *regexp.Regexp, text string, match, rest func(string) string) string {
	var out strings.Builder
	done := 0
	for _, span := range pattern.FindAllStringIndex(text, -1) {
		out.WriteString(rest(text[done:span[0]]))
		out.WriteString(match(text[span[0]:span[1]]))
		done = span[1]
	}
	out.WriteString(rest(text[done:]))
	return out.String()
}

func (n *namer) exact(token string) string {
	if name := n.assigned[token]; name != "" {
		return name
	}
	if n.literal[token] {
		return token
	}
	switch {
	case strings.HasSuffix(token, "Z"):
		at, err := time.Parse(time.RFC3339Nano, token)
		if err != nil {
			return token
		}
		_, fraction, _ := strings.Cut(strings.TrimSuffix(token, "Z"), ".")
		return n.instant(at, len(fraction), token)
	case strings.HasSuffix(token, "GMT"):
		at, err := http.ParseTime(token)
		if err != nil {
			return token
		}
		return strings.TrimSuffix(n.instant(at, 3, token), ">") + "/http>"
	case idPrefix(token) != "":
		if kind := idKinds[idPrefix(token)]; kind != "" {
			return n.number(kind, token)
		}
		return n.visible(token)
	case strings.Contains(token, "-"):
		return n.number("uuid", token)
	default:
		return n.visible(token)
	}
}

// instant writes a time as milliseconds since the vector's clock began. A
// notation other than three decimals is part of the name.
func (n *namer) instant(at time.Time, decimals int, text string) string {
	const century = 100 * 365 * 24 * time.Hour
	since := at.Sub(n.origin)
	if since > century || since < -century {
		return text // A sentinel. A duration cannot hold every distance.
	}
	if n.peeking {
		return fmt.Sprintf("<at:%020d/%d>", int64(since+century), decimals)
	}
	value := strconv.FormatInt(since.Milliseconds(), 10)
	if since%time.Millisecond != 0 {
		value = strconv.FormatInt(int64(since), 10) + "ns"
	}
	if decimals != 3 {
		value += "/" + strconv.Itoa(decimals)
	}
	return "<time:" + value + ">"
}

// run looks at a longer word. It may be a credential that no variable holds,
// so its value is hidden, but the recording names the place.
func (n *namer) run(token string) string {
	if name := n.assigned[token]; name != "" {
		if strings.HasPrefix(name, "<opaque:") {
			n.report(name)
		}
		return name
	}
	if n.literal[token] {
		return token
	}
	mixed := strings.ContainsAny(token, "ABCDEFGHIJKLMNOPQRSTUVWXYZ") && strings.ContainsAny(token, "abcdefghijklmnopqrstuvwxyz")
	switch {
	case len(token) == secretLength || len(token) > secretLength && mixed:
		name := n.number("opaque", token)
		n.report(name)
		return name
	case mixed && strings.ContainsAny(token, "0123456789"):
		return n.visible(token)
	}
	return token
}

// visible keeps a value that may be random as it is, and reports it.
func (n *namer) visible(token string) string {
	if n.peeking {
		return "?"
	}
	n.report(token)
	return token
}

func (n *namer) report(value string) {
	if !n.peeking && !n.reported[value] {
		n.reported[value] = true
		n.unresolved = append(n.unresolved, unresolvedValue{value, n.place})
	}
}

func (n *namer) number(kind, value string) string {
	if name := n.assigned[value]; name != "" {
		return name
	}
	if n.peeking {
		n.unnamed = append(n.unnamed, value)
		return "?"
	}
	n.count[kind]++
	name := fmt.Sprintf("<%s:%d>", kind, n.count[kind])
	n.assigned[value] = name
	if kind == "delivery" {
		n.assigned[contract.HandoverEffectKey(value)] = "<effect:" + strings.Trim(name, "<>") + ">"
	}
	return name
}

// intent names the digest of a request that holds random values. The digest of
// a constant request is a constant and stays.
func (n *namer) intent(s *stepRecord) {
	h := s.step.HTTP
	if h == nil || h.Method != http.MethodPost || h.BodyText != nil || len(h.Body) == 0 || len(h.Query) != 0 || !s.substituted {
		return
	}
	if n.text(string(h.Body)) == string(h.Body) {
		return
	}
	operation := strings.ReplaceAll(strings.TrimPrefix(h.Path, "/v1/"), "/", ".")
	if digest, err := contract.IntentSHA256(operation, h.Body); err == nil {
		n.number("intent", digest)
	}
}

var scopeMembers = []string{"conversation_ref", "project", "program", "seat", "selection"}

// scopes collects the texts that a retry scope can hold beside IDs.
func (n *namer) scopes(raw []byte) {
	doc, err := match.Decode(raw)
	if err != nil {
		return
	}
	var walk func(any)
	walk = func(value any) {
		switch value := value.(type) {
		case []any:
			for _, item := range value {
				walk(item)
			}
		case map[string]any:
			for _, member := range scopeMembers {
				if text, _ := value[member].(string); text != "" {
					n.scope[member] = appendNew(n.scope[member], text)
				}
			}
			for _, item := range value {
				walk(item)
			}
		}
	}
	walk(doc)
}

func appendNew(list []string, value string) []string {
	if slices.Contains(list, value) {
		return list
	}
	return append(list, value)
}

// receipts names each receipt after the scope and the retry key it was made
// from. The keys of heartbeats and of CLI commands are not known: those
// receipts get a number, and the recording says how the relation is missing.
func (n *namer) receipts(hashes []string) {
	open := map[string]bool{}
	for _, hash := range hashes {
		open[hash] = n.assigned[hash] == ""
	}
	ids, keys := map[string][]string{}, []string{}
	for _, known := range []func(func(string)){
		func(add func(string)) {
			for value := range n.assigned {
				add(value)
			}
		},
		func(add func(string)) {
			for value := range n.literal {
				add(value)
			}
		},
	} {
		known(func(value string) {
			if prefix := idPrefix(value); prefix != "" {
				ids[prefix] = appendNew(ids[prefix], value)
			}
		})
	}
	for key := range n.retryKeys {
		keys = append(keys, key)
	}
	keys = append(keys, ids["o"]...)
	var scopes [][]any
	for _, session := range ids["s"] {
		scopes = append(scopes, []any{"session", session})
		for _, program := range n.scope["program"] {
			scopes = append(scopes, []any{"session", session, "program", program})
		}
	}
	for _, credential := range slices.Concat(ids["c"], ids["r"]) {
		for _, kind := range []string{"operator", "registration", "credential"} {
			scopes = append(scopes, []any{kind, credential})
		}
		for _, seat := range n.scope["seat"] {
			scopes = append(scopes, []any{"operator", credential, seat})
		}
	}
	for _, agent := range ids["a"] {
		for _, conversation := range n.scope["conversation_ref"] {
			scopes = append(scopes, []any{"base", agent, conversation})
		}
	}
	for _, project := range n.scope["project"] {
		for _, selection := range n.scope["selection"] {
			scopes = append(scopes, []any{"offer", project, selection})
		}
	}
	for _, scope := range scopes {
		for _, key := range keys {
			hash, err := storage.ReceiptHash(scope, key)
			if err != nil || !open[hash] {
				continue
			}
			parts := make([]string, 0, len(scope)+1)
			for _, part := range append(slices.Clone(scope), key) {
				parts = append(parts, nameText(strings.Trim(n.text(part.(string)), "<>")))
			}
			// A text of the vector could look like the name of another value.
			var taken []namedValue
			for value, name := range n.assigned {
				taken = append(taken, namedValue{value, name})
			}
			n.assigned[hash] = uniqueName(taken, "receipt:"+strings.Join(parts, "/"))
			open[hash] = false
		}
	}
	n.place = "scope and retry key of a receipt"
	for _, hash := range hashes {
		if open[hash] {
			open[hash] = false
			n.report(n.number("receipt", hash))
		}
	}
}

// nameText keeps a name free of characters that end it, one to one.
func nameText(text string) string {
	var out strings.Builder
	for _, b := range []byte(text) {
		if b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= '0' && b <= '9' || strings.IndexByte("-_.:#", b) >= 0 {
			out.WriteByte(b)
		} else {
			fmt.Fprintf(&out, "%%%02X", b)
		}
	}
	return out.String()
}

// json embeds a document that the harness itself encoded.
func (n *namer) json(raw json.RawMessage) any {
	if named := json.RawMessage(n.text(string(raw))); json.Valid(named) {
		return named
	}
	return n.content(raw)
}

// content keeps an answer byte for byte. Compact JSON is embedded, so that a
// reader can address its members. Anything else stays text.
func (n *namer) content(raw []byte) map[string]any {
	body, newline := bytes.CutSuffix(raw, []byte("\n"))
	if doc, ok := n.document(body); ok {
		return map[string]any{"json": doc, "newline": newline}
	}
	if !utf8.Valid(raw) {
		return map[string]any{"quoted": strconv.Quote(n.text(string(raw)))}
	}
	return map[string]any{"text": n.text(string(raw))}
}

func (n *namer) line(raw []byte) any {
	if doc, ok := n.document(raw); ok {
		return doc
	}
	if !utf8.Valid(raw) {
		return strconv.Quote(n.text(string(raw)))
	}
	return n.text(string(raw))
}

func (n *namer) document(raw []byte) (json.RawMessage, bool) {
	if len(raw) == 0 || raw[0] != '{' && raw[0] != '[' || !utf8.Valid(raw) {
		return nil, false
	}
	var compact bytes.Buffer
	if json.Compact(&compact, raw) != nil || !bytes.Equal(compact.Bytes(), raw) {
		return nil, false
	}
	named := json.RawMessage(n.text(string(raw)))
	return named, json.Valid(named)
}
