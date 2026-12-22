package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/storage"
)

var (
	keepSequences = flag.Int("keep-sequences", keepDefault(), "random sequences of TestKeepRecoveryInRandomUse")
	keepSeed      = flag.Int64("keep-seed", 1, "first seed of TestKeepRecoveryInRandomUse")
	keepTrace     = flag.Bool("keep-trace", false, "log the steps of every sequence")
)

// keepDefault is how many sequences a plain go test runs. One takes about 2
// seconds on Windows in CI, and the package has 10 minutes there.
func keepDefault() int {
	if runtime.GOOS == "windows" {
		return 25
	}
	return 200
}

const joinPath = "/v1/session/join"

var keepOpen = []string{"offered", "available", "choosing_workspace", "awaiting_approval", "awaiting_acknowledgement"}

// keepClock moves on at every read. With a frozen clock two joins get the
// same creation time, and the bus can then name the wrong one as newest.
type keepClock struct {
	base  *attachClock
	reads atomic.Int64
}

func (c *keepClock) Now() time.Time {
	return c.base.Now().Add(time.Duration(c.reads.Add(1)) * time.Millisecond)
}

type keepRun struct {
	*enrollHold
	rng      *rand.Rand
	clock    *keepClock
	steps    []string
	output   strings.Builder
	outputMu sync.Mutex
	secrets  map[string]bool
	unknown  map[string]string // acknowledgements whose reply was held or lost: retry key -> join
	noted    int               // held requests that are in unknown
	released int
	revision int  // the published revision of the roles
	second   bool // the worker role has its second text
	approval bool // the worker role needs an approval
	reached  map[string]bool
}

func newKeepRun(t *testing.T, seed int64) *keepRun {
	t.Helper()
	k := &keepRun{enrollHold: newEnrollHold(t), rng: rand.New(rand.NewSource(seed)),
		secrets: map[string]bool{}, unknown: map[string]string{}, reached: map[string]bool{}}
	k.clock = &keepClock{base: k.enrollHold.clock}
	k.h.clock = k.clock
	k.publish()
	return k
}

// publish publishes the roles as the operator has them now. A changed text or
// approval rule makes the bus refuse a replay, and a change back allows the
// original request again.
func (k *keepRun) publish() {
	k.t.Helper()
	k.revision++
	text := "Worker text."
	if k.second {
		text = "Worker text two."
	}
	k.publishRoles(k.revision,
		core.RoleEntry{Role: attachRole, Limit: 4, Capacity: 1, NeedsApproval: k.approval, Instructions: text, Grants: []string{"send", "observe"}},
		core.RoleEntry{Role: "lead", Limit: 2, Capacity: 1, NeedsApproval: true, Instructions: "Lead text.", Grants: []string{"send", "observe"}})
}

type keepReply struct {
	Code contract.Code
	Data struct {
		Boundary string
		Session  json.RawMessage
		Choices  []struct{ Label, Command string }
	}
}

// run runs one command of the real client. It may run on another goroutine,
// so it never stops the test itself.
func (k *keepRun) run(args ...string) keepReply {
	var stdout, stderr bytes.Buffer
	cli.MainWithHandlers(append(args, "--json"), nil, &stdout, &stderr, cli.LocalHandlers(nil, nil, nil, nil, nil, nil))
	k.outputMu.Lock()
	k.output.WriteString(stdout.String() + stderr.String())
	k.outputMu.Unlock()
	var reply keepReply
	_ = json.Unmarshal(stdout.Bytes(), &reply)
	return reply
}

func (k *keepRun) note(format string, args ...any) {
	k.steps = append(k.steps, fmt.Sprintf(format, args...))
}

// keepLocal is what the client has on this machine, without any secret value.
type keepLocal struct {
	saved   string            // the saved session of the conversation
	records map[string]string // unfinished acknowledgements: retry key -> attempt
	joins   map[string]string // unanswered joins: retry key -> attempt
	copies  map[string]string // pending entries: attempt -> hash of the credential
	hash    string            // hash of the saved session's credential
}

func (k *keepRun) files() keepLocal {
	k.t.Helper()
	got := keepLocal{records: map[string]string{}, joins: map[string]string{}, copies: map[string]string{}}
	raw, err := os.ReadFile(filepath.Join(filepath.Dir(k.local.ConfigFile()), "bearers.json"))
	attachMust(k.t, err)
	var store struct {
		Base     struct{ Bearer string }
		Sessions []struct {
			Conversation string `json:"conversation_ref"`
			Session      string
			Bearer       string
		}
		Pending []struct{ Attempt, Bearer string }
	}
	attachMust(k.t, json.Unmarshal(raw, &store))
	k.secrets[store.Base.Bearer] = true
	for _, s := range store.Sessions {
		k.secrets[s.Bearer] = true
		if s.Conversation == attachConversation {
			got.saved, got.hash = s.Session, wiringHash(s.Bearer)
		}
	}
	for _, p := range store.Pending {
		k.secrets[p.Bearer] = true
		got.copies[p.Attempt] = wiringHash(p.Bearer)
	}
	dir := filepath.Join(os.Getenv("XDG_STATE_HOME"), "agent-bus", "attempts")
	files, err := os.ReadDir(dir)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		k.t.Fatal(err)
	}
	for _, file := range files {
		raw, err := os.ReadFile(filepath.Join(dir, file.Name()))
		attachMust(k.t, err)
		var a struct {
			Attempt, Operation, State string
			Key                       string `json:"retry_key"`
			Local                     struct {
				Nonce *string `json:"channel_nonce"`
			}
		}
		attachMust(k.t, json.Unmarshal(raw, &a))
		k.secrets[a.Key] = true
		if a.Local.Nonce != nil {
			k.secrets[*a.Local.Nonce] = true
		}
		switch {
		case a.State == "settled" || a.State == "discarded":
		case a.Operation == "governance.acknowledge":
			got.records[a.Key] = a.Attempt
		case a.Operation == "session.join":
			got.joins[a.Key] = a.Attempt
		}
	}
	return got
}

// keepBus is what the bus has for this client's conversation.
type keepBus struct {
	live    map[string][2]string // live sessions: id -> retry key and credential hash of the request that gave it its credential
	hashes  map[string]string    // joins: intent -> hash of the credential that the bus has for it
	taken   bool                 // a later join took a live session over: its record is a join's
	ended   map[string]bool      // sessions that are no longer live
	shown   [][2]string          // joins that wait for an acknowledgement: intent and digest, oldest first
	waiting [][2]string          // joins that wait for an approval: intent and role
	states  map[string]string    // every join that a reply named
}

func (k *keepRun) bus() keepBus {
	k.t.Helper()
	got := keepBus{live: map[string][2]string{}, hashes: map[string]string{}, ended: map[string]bool{}, states: map[string]string{}}
	created, digests, joins := map[string][2]string{}, map[string]string{}, map[string]bool{}
	var order []string
	for _, r := range requestWindow(k.attachAcceptance, 0) {
		k.secrets[r.key] = true
		if id := r.data.Intent.ID; id != "" {
			if r.path == joinPath && r.code == contract.CodeOK && !r.replay && got.hashes[id] == "" {
				got.hashes[id] = r.body.Hash
			}
			if _, ok := digests[id]; !ok {
				order = append(order, id)
				digests[id] = ""
			}
			// The newest instructions that the bus presented for the join.
			if r.data.Policy != nil && r.data.Policy.Digest != "" {
				digests[id] = r.data.Policy.Digest
			}
		}
		// An acknowledgement creates a session. A later join of an agent whose saved
		// session has lapsed can take that session over with a new credential
		// (D111): from then on, that join's record is the one that recovers it.
		if id := r.data.Session.ID; r.code == contract.CodeOK && id != "" && !r.replay && (r.path == acknowledgePath || r.path == joinPath) {
			created[id], joins[id] = [2]string{r.key, r.body.Hash}, r.path == joinPath
			if r.path == acknowledgePath {
				created[id] = [2]string{r.key, got.hashes[r.data.Intent.ID]}
			}
		}
	}
	attachMust(k.t, k.store.View(func(tx *storage.Tx) error {
		for id, key := range created {
			state, _, err := k.h.app.Membership.State(tx, id)
			if err != nil {
				return err
			}
			if state == "idle" || state == "working" {
				got.live[id], got.taken = key, got.taken || joins[id]
			} else {
				got.ended[id] = true
			}
		}
		for _, id := range order {
			view, ok, err := k.h.app.Membership.Intent(tx, wiringProject, id)
			if err != nil {
				return err
			}
			if !ok {
				continue
			}
			got.states[id] = view.State
			switch {
			case view.State == "awaiting_acknowledgement" && digests[id] != "":
				got.shown = append(got.shown, [2]string{id, digests[id]})
			case view.State == "awaiting_approval" && view.Scope != nil:
				got.waiting = append(got.waiting, [2]string{id, view.Scope.Role})
			}
		}
		return nil
	}))
	return got
}

// check is the rule of this test. While the bus has a live session that this
// client hasn't saved, or an open join with an acknowledgement whose reply
// was held or lost, the record is still here, and its copy holds the
// credential that the bus has for the join.
func (k *keepRun) check() string {
	k.t.Helper()
	local, bus := k.files(), k.bus()
	for _, h := range k.held {
		k.secrets[h.Header.Get("Idempotency-Key")] = true
	}
	kept := func(key, hash string) bool {
		ref, ok := local.records[key]
		return ok && hash != "" && local.copies[ref] == hash
	}
	for id, by := range bus.live {
		key, hash := by[0], by[1]
		if !(local.saved == id && local.hash == hash) && !kept(key, hash) && !(hash != "" && local.copies[local.joins[key]] == hash) {
			return "the bus has a live session that this client hasn't saved with its credential, and the record is gone, or its credential is gone or differs"
		}
	}
	for key, intent := range k.unknown {
		switch state := bus.states[intent]; {
		case slices.Contains(keepOpen, state):
			if !kept(key, bus.hashes[intent]) {
				return "the bus has an open join with an unfinished acknowledgement, and the record is gone, or its credential is gone or differs"
			}
		case state != "joined" && state != "":
			k.reached["an unfinished acknowledgement of a join that is over"] = true
		}
	}
	if len(local.records) > 1 {
		k.reached["two records"] = true
	}
	return ""
}

// expect notes the acknowledgements whose reply the fixture has just held or
// lost since request before: the client can't know what the bus did with
// them. It takes them from the fixture, not from the client's records.
func (k *keepRun) expect(before int, lost bool, intent string) {
	for ; k.noted < len(k.held); k.noted++ {
		h := k.held[k.noted]
		raw, _ := io.ReadAll(h.Body)
		h.Body = io.NopCloser(bytes.NewReader(raw))
		var body struct{ Intent string }
		_ = json.Unmarshal(raw, &body)
		k.unknown[h.Header.Get("Idempotency-Key")] = body.Intent
	}
	for _, r := range requestWindow(k.attachAcceptance, before) {
		if lost && r.path == acknowledgePath {
			// A lost refusal names no join: then it is the join that the command named.
			if r.data.Intent.ID != "" {
				intent = r.data.Intent.ID
			}
			k.unknown[r.key] = intent
			return
		}
	}
}

func keepPick[T any](k *keepRun, list []T) T { return list[k.rng.Intn(len(list))] }

func keepSorted[K comparable](m map[K]string) []string {
	list := make([]string, 0, len(m))
	for _, v := range m {
		list = append(list, v)
	}
	slices.Sort(list)
	return list
}

// step runs one random step that is possible now.
func (k *keepRun) step() {
	local, bus := k.files(), k.bus()
	conversation := []string{"--conversation", attachConversation}
	advance := append([]string{"enroll", "advance"}, conversation...)
	// A reply is normal, or lost after the bus has acted. An acknowledgement can
	// also be held: the bus gets it later, or never. A join is never held: that
	// is a known limit.
	disturb := func(path string) string {
		switch n := k.rng.Intn(10); {
		case n < 2:
			k.lose = path
			return " (reply lost)"
		case n < 6 && path == acknowledgePath:
			k.hold = path
			return " (held)"
		}
		return ""
	}
	defer func() { k.hold, k.lose = "", "" }()
	var open []string
	for id, state := range bus.states {
		if slices.Contains(keepOpen, state) {
			open = append(open, id)
		}
	}
	slices.Sort(open)
	refs := keepSorted(local.records)
	type option struct {
		weight int
		run    func()
	}
	options := []option{
		{10, func() {
			role, how := keepPick(k, []string{attachRole, attachRole, "lead"}), disturb(joinPath)
			k.note("join as %s%s: %s", role, how, k.run(append([]string{"session", "join", "--project", wiringProject, "--role", role}, conversation...)...).Code)
		}},
		{8, func() {
			args, how := advance, ""
			switch n := k.rng.Intn(10); {
			case n < 3:
				args = append(args, "--project", wiringProject, "--role", keepPick(k, []string{attachRole, "lead"}))
				how = " with a role"
			case n < 5:
				how = disturb(joinPath)
			}
			got := k.run(args...)
			k.note("enroll advance%s: %s %s", how, got.Code, got.Data.Boundary)
		}},
		{4, func() {
			k.base().step.Add(int64(1 + k.rng.Intn(20)))
			attachMust(k.t, k.h.app.Sweeper.Sweep(k.clock.Now()))
			k.note("some seconds pass")
		}},
		{3, func() {
			k.base().step.Add(61)
			attachMust(k.t, k.h.app.Sweeper.Sweep(k.clock.Now()))
			k.note("61 seconds pass: joins expire and sessions lapse")
		}},
		{6, func() {
			if k.rng.Intn(2) == 0 {
				k.second = !k.second
				k.note("the operator changes the worker's instructions (second text: %t)", k.second)
			} else {
				k.approval = !k.approval
				k.note("the operator changes the worker's approval rule (needed: %t)", k.approval)
			}
			k.publish()
		}},
		{5, func() {
			// Two commands of the same conversation at the same time.
			second := advance
			if len(refs) > 0 && k.rng.Intn(2) == 0 {
				second = []string{"governance", "acknowledge", "--attempt", keepPick(k, refs)}
			} else if len(bus.shown) > 0 {
				second = append(slices.Clone(advance), "--digest", bus.shown[len(bus.shown)-1][1])
			}
			var codes [2]contract.Code
			var both sync.WaitGroup
			for i, args := range [][]string{advance, second} {
				both.Go(func() { codes[i] = k.run(args...).Code })
			}
			both.Wait()
			k.reached["two commands at once"] = true
			k.note("at the same time: enroll advance: %s, and %s: %s", codes[0], strings.Join(second[:2], " "), codes[1])
		}},
	}
	if len(bus.shown) > 0 {
		options = append(options, option{14, func() {
			join, how, before := bus.shown[len(bus.shown)-1], disturb(acknowledgePath), requestCount(k.attachAcceptance)
			lost := k.lose != ""
			got := k.run(append(slices.Clone(advance), "--digest", join[1])...)
			k.expect(before, lost && k.lose == "", join[0])
			k.note("enroll advance with the digest%s: %s %s", how, got.Code, got.Data.Boundary)
		}}, option{20, func() {
			join, how, before := keepPick(k, bus.shown), disturb(acknowledgePath), requestCount(k.attachAcceptance)
			lost := k.lose != ""
			got := k.run(append([]string{"governance", "acknowledge", "--intent", join[0], "--digest", join[1]}, conversation...)...)
			k.expect(before, lost && k.lose == "", join[0])
			k.note("acknowledge%s: %s", how, got.Code)
		}})
	}
	if k.released < len(k.held) {
		options = append(options, option{12, func() {
			// Held originals arrive in any order.
			i := k.released + k.rng.Intn(len(k.held)-k.released)
			k.held[i], k.held[k.released] = k.held[k.released], k.held[i]
			got := k.release(k.released)
			k.released++
			k.reached["a late original"] = true
			k.note("a held acknowledgement arrives: %s", got.code)
		}})
	}
	// Known limit (agent-bus#305): while a saved session has ended on the bus, a
	// discard is allowed. That state isn't generated.
	if len(refs) > 0 && !bus.ended[local.saved] {
		options = append(options, option{6, func() {
			k.note("discard a record: %s", k.run("governance", "acknowledge", "--attempt", keepPick(k, refs), "--discard").Code)
		}})
	}
	if len(open) > 0 {
		options = append(options, option{4, func() {
			id := keepPick(k, open)
			k.note("session cancel of a join that is %s: %s", bus.states[id], k.run("session", "cancel", "--intent", id).Code)
		}})
	}
	if len(bus.waiting) > 0 {
		options = append(options, option{10, func() {
			join := keepPick(k, bus.waiting)
			k.ok(k.post("project/configure", wiringOperator, fmt.Sprintf("keep-approve-%d", len(k.steps)),
				map[string]any{"action": "approve_intent", "project": wiringProject, "role": join[1], "intent": join[0]}), 200, nil)
			k.note("the operator approves a join")
		}})
	}
	if local.saved != "" {
		options = append(options, option{8, func() {
			k.note("session leave: %s", k.run(append([]string{"session", "leave"}, conversation...)...).Code)
		}})
	}
	total := 0
	for _, o := range options {
		total += o.weight
	}
	n := k.rng.Intn(total)
	for _, o := range options {
		if n -= o.weight; n < 0 {
			o.run()
			return
		}
	}
}

func (k *keepRun) base() *attachClock { return k.clock.base }

// Risk (agent-bus#273, D117): a sequence of commands, lost replies and late
// requests that nobody thought of deletes the only record or credential that
// recovers a session.
//
// Not generated, because they are known limits (D117, and the mission plan):
// a held join request, a second client, a server clock that moves back, and
// a discard while a saved session has ended on the bus (agent-bus#305). The
// last check isn't made when the saved session has ended on the bus
// (agent-bus#304, agent-bus#305), or when a later join took the session over
// and it isn't saved (agent-bus#311). The log line prints how often.
func TestKeepRecoveryInRandomUse(t *testing.T) {
	reached := map[string]int{}
	// Printed, not logged: a run that times out shows it too.
	fmt.Printf("TestKeepRecoveryInRandomUse: seeds %d to %d\n", *keepSeed, *keepSeed+int64(*keepSequences)-1)
	for seed := *keepSeed; seed < *keepSeed+int64(*keepSequences); seed++ {
		t.Run(fmt.Sprintf("seed=%d", seed), func(t *testing.T) {
			k := newKeepRun(t, seed)
			fail := func(what string) {
				t.Helper()
				t.Fatalf("%s.\nRun it again with -run 'TestKeepRecoveryInRandomUse' -args -keep-seed=%d -keep-sequences=1\n%s",
					what, seed, strings.Join(k.steps, "\n"))
			}
			for range 6 + k.rng.Intn(10) {
				k.step()
				if what := k.check(); what != "" {
					fail(what)
				}
			}
			// At the end, one enroll advance reaches the live session, or its choice to
			// continue does. Known limit
			// (agent-bus#304, agent-bus#305): not while a saved session has ended.
			// Enrolment recovers acknowledgements of first joins: a session that a
			// later join took over is that join's (D111), and isn't checked here.
			// After two lost rejoins nothing reaches such a session (agent-bus#311).
			// Both skips are counted, and the counts are printed.
			local, bus := k.files(), k.bus()
			switch {
			case len(bus.live) == 0:
			case bus.ended[local.saved]:
				reached["(not checked: a live session behind a saved session that has ended)"]++
			case bus.taken && local.saved == "":
				reached["(not checked: an unsaved session that a later join took over)"]++
			default:
				if local.saved == "" {
					reached["an unsaved session at the end"]++
				}
				got := k.run("enroll", "advance", "--conversation", attachConversation)
				k.note("the last enroll advance: %s %s", got.Code, got.Data.Boundary)
				// After a run that named another role, enrolment asks first (D107): the
				// choice to continue names the join's own role, and reaches the session.
				for _, choice := range got.Data.Choices {
					if got.Code == contract.CodeStateConflict && strings.HasPrefix(choice.Label, "Continue ") {
						got = k.run(strings.Fields(choice.Command)[1:]...)
						k.note("the choice to continue: %s %s", got.Code, got.Data.Boundary)
						reached["a session after the choice to continue"]++
						break
					}
				}
				if bus.taken && local.saved != "" && got.Code == contract.CodeUnauthenticated {
					// Two lost rejoins of a session that is still saved: the same known limit (agent-bus#311).
					reached["(not checked: a saved session that two lost rejoins took over)"]++
					break
				}
				var session string
				_ = json.Unmarshal(got.Data.Session, &session)
				if _, live := bus.live[session]; got.Code != contract.CodeOK || !live {
					fail("the bus has a live session for this client, and enroll advance didn't reach it")
				}
				reached["a session at the end"]++
			}
			if what := k.check(); what != "" {
				fail(what)
			}
			// NFR-003: nothing that the client printed holds a credential, a nonce, or a
			// retry key of a request that the fixture saw or of a record.
			for secret := range k.secrets {
				if secret != "" && strings.Contains(k.output.String(), secret) {
					fail("the client printed a credential, a nonce or a retry key")
				}
			}
			for what := range k.reached {
				reached[what]++
			}
			if *keepTrace {
				t.Log("\n" + strings.Join(k.steps, "\n"))
			}
		})
	}
	t.Logf("%d sequences reached: %v", *keepSequences, reached)
	for _, what := range []string{"an unfinished acknowledgement of a join that is over", "a late original", "two records", "two commands at once", "an unsaved session at the end"} {
		if *keepSequences >= 200 && reached[what] == 0 {
			t.Errorf("no sequence reached %s", what)
		}
	}
}

// Risk (FR-014, agent-bus#260): attach waits on a record that a refused
// enrolment has kept. If that record isn't an unfinished acknowledgement with
// its credential any more, or its replay command doesn't save the session,
// attach waits for nothing; if the record stays after the join was cancelled,
// attach never stops.
func TestKeptRecordIsWhatAttachWaitsOn(t *testing.T) {
	for _, cancelled := range []bool{false, true} {
		t.Run(fmt.Sprintf("cancelled=%t", cancelled), func(t *testing.T) {
			x := newEnrollHold(t)
			x.publishText(1, "Text one.", false)
			intent, _ := x.heldAcknowledgement()
			ref := enrollRetained(t)[0]
			// The role now needs an approval, so the bus refuses the replay.
			x.publishText(2, "Text one.", true)
			requireEnrollBoundary(t, runEnrollAdvance(t, x.attachAcceptance, attachConversation), "approval")
			k := &keepRun{enrollHold: x, secrets: map[string]bool{}, unknown: map[string]string{}}
			if local := k.files(); len(local.records) != 1 || local.copies[ref] != enrollJoinHash(t, x.attachAcceptance) || local.saved != "" {
				t.Fatalf("after the refused replay: %d unfinished acknowledgements, or the first has no copy with the join's credential", len(local.records))
			}
			if cancelled {
				x.ok(x.post("session/cancel", wiringBase, "keep-cancel", map[string]any{"intent": intent}), 200, nil)
				runEnrollAdvance(t, x.attachAcceptance, attachConversation)
				local := k.files()
				if _, copy := local.copies[ref]; len(local.records) != 0 || copy {
					t.Fatalf("the join was cancelled, and %d records are left; the copy is left: %t", len(local.records), copy)
				}
				return
			}
			// The client shows the replay command with the refusal.
			var stdout, stderr bytes.Buffer
			cli.MainWithHandlers([]string{"governance", "acknowledge", "--attempt", ref, "--json"}, nil, &stdout, &stderr, cli.LocalHandlers(nil, nil, nil, nil, nil, nil))
			var shown struct {
				Code     contract.Code
				NextStep struct{ Command string } `json:"next_step"`
			}
			attachMust(t, json.Unmarshal(stdout.Bytes(), &shown))
			if want := "agent-bus governance acknowledge --attempt " + ref; shown.Code != contract.CodeChoiceRequired || shown.NextStep.Command != want {
				t.Fatalf("the refused replay returned %s; its command is the replay of the record: %t", shown.Code, shown.NextStep.Command == want)
			}
			// The approval comes, and the bus carries out the original request.
			x.publishText(3, "Text one.", false)
			x.approve(intent)
			x.post("session/join", wiringBase, "keep-present-again", map[string]any{
				"conversation_ref": attachConversation, "from_intent": intent, "bearer_sha256": enrollJoinHash(t, x.attachAcceptance)})
			original := x.release(0)
			if code := x.command(strings.Fields(shown.NextStep.Command)[1:]...); code != contract.CodeOK || original.data.Session.ID == "" {
				t.Fatalf("the original request returned %s, and the shown command %s", original.code, code)
			}
			if local := k.files(); local.saved != original.data.Session.ID || len(local.records) != 0 {
				t.Fatalf("the shown command didn't save the session that the bus created; %d records are left", len(local.records))
			}
		})
	}
}

// Risk (FR-014, agent-bus#260): the bus refuses a replay, and the original
// request creates the session while attach runs. Without the record that the
// refusal kept, attach gives up after one second, before the session is saved.
// The record that goes, and the deadline, are in TestAttachWaitStatus.
func TestAttachWaitsOnARecordThatARefusalKept(t *testing.T) {
	x := newEnrollHold(t)
	x.publishText(1, "Text one.", false)
	intent, digest := x.heldAcknowledgement()
	p := x.startWait()
	p.instructions(intent, digest)
	// The role needs an approval for a while, so the bus refuses the replay.
	x.publishText(2, "Text one.", true)
	requireEnrollBoundary(t, runEnrollAdvance(t, x.attachAcceptance, attachConversation), "approval")
	x.publishText(3, "Text one.", false)
	x.approve(intent)
	x.post("session/join", wiringBase, "keep-present-again", map[string]any{
		"conversation_ref": attachConversation, "from_intent": intent, "bearer_sha256": enrollJoinHash(t, x.attachAcceptance)})
	// The original request arrives while a poll of attach is in flight.
	polls := x.attachAcceptance.gate(true, attachRequest.read)
	poll := x.heldBy(polls, 0, "a join poll of attach") // the gate is new: a poll may have reached it already
	original := x.release(0)
	if original.code != contract.CodeOK {
		t.Fatalf("the original request returned %s", original.code)
	}
	polls.release()
	conflict := p.answered(poll, plainConflict)
	file := p.waitsOn(intent)
	p.outlastsGrace()
	var replay cliAnswer
	session, _ := p.picksUp(enrollJoinHash(t, x.attachAcceptance), conflict, acknowledgement, func() { replay = x.returned(file.command()) })
	if replay.Code != contract.CodeOK || session != original.data.Session.ID {
		t.Fatalf("the replay returned %s, and attach didn't pick up the session that the original request created", replay.Code)
	}
	p.stopsClean()
}
