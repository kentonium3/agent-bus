// Command amendd135 rewrites the frozen contract vectors for freeze row D135
// (agent names and seat limits, mission agent-names-seat-limits-01MAV0GT).
//
// After D135 a join from a session creates a join seat, so every ordinary
// session carries a seat id. The lead ruled (L1 = (a), classes in Q2) that the
// frozen expectations are amended by this committed script, class by class,
// and that the script refuses anything outside its classes.
//
//	go run ./internal/contracttest/amendd135 -root <repo>
//	go run ./internal/contracttest/amendd135 -root <repo> -check -base <tree of the base commit>
//
// Without -check the vectors under <repo>/docs/design are rewritten in place;
// run that once, on the base tree. With -check the vectors of -base are
// rewritten in memory and compared with -root, which fails on any difference:
// that is the reproduction check. One line is printed per class with its count.
//
// The script edits bytes in place and never re-encodes a file, so the diff
// holds the class rewrites and the companion table and nothing else.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
)

// The literal written where a seat variable is bound or compared, as the
// launched-seat vectors already write it (slice-4 seat-ready.json).
const seatSample = "example-seat"

// A seat variable is its session variable plus this suffix. The runner's
// notMinted rule exempts names with it from OI-44 (run.go).
const seatSuffix = ".seat"

const seatIDLimit = 48

// machineChange is one companion change (lead ruling Q2, (c) and (d)): a
// machine name that would make an agent name longer than 48 characters is
// shortened. vector "" means the whole file.
type machineChange struct {
	file, vector string
	old, new     string
	count        int
}

// wording reports a class O row: a case's wording, which has spaces, where a
// machine name has none.
func (c machineChange) wording() bool { return strings.Contains(c.old, " ") }

var machineChanges = func() []machineChange {
	const one = "slice-1-contracts/vectors/"
	changes := []machineChange{
		// The reviewer of the shared fixtures: its name goes from 51 characters to 45.
		{one + "fixtures/project.json", "", "example-machine-reviewer", "example-m-reviewer", 2},
		{one + "fixtures/lease-expiry-project.json", "", "example-machine-reviewer", "example-m-reviewer", 2},
		{one + "roster.json", "", "example-machine-reviewer", "example-m-reviewer", 2},
		// The two workers of example-other in the program fixture: 51 and 53 become 45 and 47.
		{one + "fixtures/program_team.json", "", "example-machine-other-worker", "example-m-other-worker", 2},
		{one + "fixtures/program_team.json", "", "example-machine-other-worker-2", "example-m-other-worker-2", 2},
		// Agents registered inside one vector that join a pair where the name would not fit.
		{one + "join.json", "join-slot-full", "example-machine-worker3", "example-m-worker3", 2},
		{one + "messaging.json", "msg-operator-role-handoff", "example-machine-worker3", "example-m-worker3", 2},
		{one + "roster.json", "roster-available", "example-machine-worker3", "example-m-worker3", 4},
		{one + "roster.json", "roster-available", "example-machine-worker4", "example-m-worker4", 2},
		{one + "cli-attach.json", "attach-readiness-timing", "example-machine-worker3", "example-m-w3", 5},
		{"slice-5-contracts/vectors/restore.json", "rs-open-work-stalled", "example-machine-new-worker", "example-m-new-worker", 2},
	}
	// The worker of the shared fixtures joins the reviewer pair by command in
	// seven vectors, where its name would be 49 characters; it becomes 43
	// (lead ruling m-yy92iqrw2agwobaw1gppmiucad). The format-4 fixtures and
	// st-migrate-format-4-acknowledgements keep the old name: the pinned
	// binary registered those agents.
	for _, echo := range []struct {
		file  string
		count int
	}{
		{one + "fixtures/project.json", 2}, {one + "fixtures/lease-expiry-project.json", 2},
		{one + "capacity.json", 2}, {one + "cli-attach.json", 5}, {one + "cli.json", 4},
		{one + "governance-republish.json", 9}, {one + "http-common.json", 1}, {one + "join-workspace.json", 2},
		{one + "join.json", 7}, {one + "project.json", 4}, {one + "roster.json", 7}, {one + "session-offer.json", 9},
		{one + "session.json", 1}, {"slice-4-contracts/vectors/commitments-seat.json", 3},
		{"slice-4-contracts/vectors/seat-ready.json", 2},
	} {
		changes = append(changes, machineChange{echo.file, "", "example-machine-worker", "example-m-worker", echo.count})
	}
	// Class O (lead ruling m-9wth4jttwilfjs2x0emo2fsbud): the join menu uses the
	// admission count, so the reserved-slot case of entry-admission reads so.
	const entry = "slice-4-contracts/vectors/seat-entry.json"
	changes = append(changes,
		machineChange{entry, "", "Another conversation joins the role through an ordinary join and acknowledges",
			"Another conversation joins the role through an ordinary join", 1},
		machineChange{entry, "", "choice_required with limit 1, occupancy 1 and source admin_settings. The reservation is unchanged.",
			"ok with a menu that lists the role as full with limit 1 and 1 holder, and no choice for it. The reservation is unchanged.", 1})
	return changes
}()

// cliSessions names the session a CLI actor acts as, where a class needs the
// caller of a CLI step. A CLI reply does not carry the caller's session.
var cliSessions = map[string]map[string]string{"wait-cli": {"worker": "worker.session"}}

func main() {
	root := flag.String("root", ".", "repository root; its docs/design vectors are rewritten, or compared with -check")
	base := flag.String("base", "", "with -check: a tree of the base commit, holding docs/design")
	check := flag.Bool("check", false, "rewrite the vectors of -base in memory and fail if they differ from -root")
	flag.Parse()
	if err := run(*root, *base, *check); err != nil {
		fmt.Fprintln(os.Stderr, "amendd135:", err)
		os.Exit(1)
	}
}

func run(root, base string, check bool) error {
	source := root
	if check {
		if base == "" {
			return errors.New("-check needs -base, a tree of the base commit: the rewrite cannot be applied twice")
		}
		source = base
	}
	files, err := readVectors(source)
	if err != nil {
		return err
	}
	out, counts, refusals := amend(files, machineChanges)
	for _, line := range counts.lines() {
		fmt.Println(line)
	}
	if len(refusals) != 0 {
		for _, refusal := range refusals {
			fmt.Fprintln(os.Stderr, "refused:", refusal)
		}
		return fmt.Errorf("%d refusals; nothing was written", len(refusals))
	}
	var differing []string
	for _, name := range slices.Sorted(maps.Keys(out)) {
		path := filepath.Join(root, "docs", "design", filepath.FromSlash(name))
		if !check {
			if !bytes.Equal(files[name], out[name]) {
				if err := os.WriteFile(path, out[name], 0o644); err != nil {
					return err
				}
			}
			continue
		}
		if current, err := os.ReadFile(path); err != nil || !bytes.Equal(current, out[name]) {
			differing = append(differing, name)
		}
	}
	if len(differing) != 0 {
		return fmt.Errorf("the rewrite of -base differs from -root in %d files: %s", len(differing), strings.Join(differing, ", "))
	}
	return nil
}

// readVectors returns every vector and fixture file below docs/design, keyed
// by its slash-separated path below that directory.
func readVectors(root string) (map[string][]byte, error) {
	design := filepath.Join(root, "docs", "design")
	paths, err := filepath.Glob(filepath.Join(design, "slice-*-contracts", "vectors", "*.json"))
	if err != nil {
		return nil, err
	}
	fixtures, err := filepath.Glob(filepath.Join(design, "slice-*-contracts", "vectors", "fixtures", "*.json"))
	if err != nil {
		return nil, err
	}
	files := make(map[string][]byte)
	for _, path := range append(paths, fixtures...) {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, err
		}
		rel, err := filepath.Rel(design, path)
		if err != nil {
			return nil, err
		}
		files[filepath.ToSlash(rel)] = data
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no vector files below %s", design)
	}
	return files, nil
}

// classCounts holds what one run measured. D135 records these numbers.
type classCounts struct {
	a, b, c, d, e, f, g, h, i, j int
	eTexts, eTemplates           int
	ignored                      map[string]int // literal-only rewrites inside an ignored subtree, by class
	machines, machineRows        int
	hOld, iOld                   int
	hSeed, hStored               int // harness sites of class H: a seeded wait record, a stored declared_by expectation
	hSession, hEnd               int // and with them: a stored session seat expectation, an end.by where clause
	o                            int // class O: case wordings replaced
	m, mMoved, mIgnored          int
	mFiles                       map[string]bool
	nSteps, nRows, nIgnored      int
	nLiterals, nVectors          int
	nWords, nSixVectors          int
	nSix                         map[string]int // slice-6 store format samples raised, by key
	joinsChecked, choicesChecked int
	mintsChecked, mintsUnknown   int
}

func (c classCounts) lines() []string {
	note := func(class string) string {
		if n := c.ignored[class]; n != 0 {
			return fmt.Sprintf(" (%d of them inside an ignored subtree: the sample only, no rule)", n)
		}
		return ""
	}
	return []string{
		fmt.Sprintf("class A  session view in a single-session reply: %d%s", c.a, note("A")),
		fmt.Sprintf("class B  session view in a session list: %d%s", c.b, note("B")),
		fmt.Sprintf("class C  session view in a fixture: %d%s", c.c, note("C")),
		fmt.Sprintf("class D  session minted by a pinned earlier binary, left null: %d", c.d),
		fmt.Sprintf("class E  away alert seat: %d%s; body texts \"seat none\": %d samples and %d templates", c.e, note("E"), c.eTexts, c.eTemplates),
		fmt.Sprintf("class F  roster eligible seat: %d%s", c.f, note("F")),
		fmt.Sprintf("class G  stored session record: %d%s", c.g, note("G")),
		fmt.Sprintf("class H  wait declared_by of a session declarer: %d%s; left unchanged for an earlier binary's session: %d", c.h, note("H"), c.hOld),
		fmt.Sprintf("class I  wait end.by role string: %d%s; left unchanged for an earlier binary's session: %d", c.i, note("I"), c.iOld),
		fmt.Sprintf("class H  harness sites that seed or read a named session's stored record: seeded wait declarers given the seat: %d; "+
			"stored declared_by expectations: %d; stored session seat expectations: %d; end.by where clauses: %d", c.hSeed, c.hStored, c.hSession, c.hEnd),
		fmt.Sprintf("class J  role_owner_ambiguous command: %d", c.j),
		fmt.Sprintf("class M  controller.status families arrays given the two new rows: %d in %d files; count pointers moved by two: %d; "+
			"counts of the new rows ignored where the seats count is: %d; compared counts raised: 0 (no read compares the seats count)",
			c.m, len(c.mFiles), c.mMoved, c.mIgnored),
		fmt.Sprintf("class N  migration vectors taken to format 9: %d; format-9 step appended to a steps or pending list: %d; journal rows appended: %d; "+
			"ignore pointers added for them: %d; literals raised (to_version samples, journal counts, a later generation, the two reopen sites): %d",
			c.nVectors, c.nSteps, c.nRows, c.nIgnored, c.nLiterals),
		fmt.Sprintf("class N  titles and notes of those vectors that name the format: %d", c.nWords),
		fmt.Sprintf("class N  slice 6: vectors with a store format sample: %d; samples raised by one: store_format %d, target_format %d, format %d, binary_format %d",
			c.nSixVectors, c.nSix["store_format"], c.nSix["target_format"], c.nSix["format"], c.nSix["binary_format"]),
		fmt.Sprintf("class O  wording of the reserved-slot case of entry-admission: %d strings", c.o),
		fmt.Sprintf("companion  machine names shortened: %d strings in %d table rows", c.machines, c.machineRows),
		fmt.Sprintf("preflight  joins on an open pair checked: %d; join.choices reads checked: %d; mints checked: %d (machine not known: %d)",
			c.joinsChecked, c.choicesChecked, c.mintsChecked, c.mintsUnknown),
		fmt.Sprintf("total  \"seat\": null classified (A to G): %d", c.a+c.b+c.c+c.d+c.e+c.f+c.g),
	}
}

// amend applies the companion table and then the classes. It returns the new
// bytes of every file and what it refused; with a refusal the output is not to
// be written.
func amend(files map[string][]byte, changes []machineChange) (map[string][]byte, classCounts, []string) {
	a := &amender{
		changes:  changes,
		docs:     make(map[string]*document),
		fixtures: make(map[string]*document),
		after:    make(map[string]*state),
	}
	a.counts.ignored, a.counts.mFiles, a.counts.nSix = make(map[string]int), make(map[string]bool), make(map[string]int)
	out := make(map[string][]byte, len(files))
	for _, name := range slices.Sorted(maps.Keys(files)) {
		src := a.changeMachines(name, files[name])
		root, err := parse(src)
		if err != nil {
			a.refuse(name, "", "not valid JSON: "+err.Error())
			out[name] = src
			continue
		}
		doc := &document{name: name, src: src, root: root, rules: make(map[*node]*pendingRules)}
		a.docs[name] = doc
		if fixture := root.member("fixture"); fixture != nil {
			if a.fixtures[fixture.str] != nil {
				a.refuse(name, "", "duplicate fixture name "+fixture.str)
			}
			a.fixtures[fixture.str] = doc
		}
	}
	for _, change := range changes {
		if _, exists := files[change.file]; !exists {
			a.refuse(change.file, "", "companion table names a file that does not exist")
		}
	}
	for _, name := range slices.Sorted(maps.Keys(a.docs)) {
		doc := a.docs[name]
		if fixture := doc.root.member("fixture"); fixture != nil {
			a.fixtureState(fixture.str)
			continue
		}
		setup := doc.root.member("setup")
		for index, vector := range doc.root.member("vectors").list() {
			id := vector.member("id").text()
			a.where = id
			own := setup
			if s := vector.member("setup"); s != nil && s.kind == '"' {
				own = s
			}
			st := newState()
			if own.text() != "" {
				st = a.fixtureState(own.str).clone()
			}
			a.where = id
			a.steps(doc, st, vector.member("steps"), fmt.Sprintf("/vectors/%d/steps", index), id, false)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(a.docs)) {
		doc := a.docs[name]
		a.families(doc)
		a.formatNine(doc)
		doc.flushRules(a)
		result, err := doc.apply()
		if err != nil {
			a.refuse(name, "", err.Error())
			result = doc.src
		}
		a.checkLeftovers(name, result)
		out[name] = result
	}
	slices.Sort(a.refusals)
	return out, a.counts, a.refusals
}

type amender struct {
	changes  []machineChange
	docs     map[string]*document
	fixtures map[string]*document
	after    map[string]*state // state after a fixture and its parents
	counts   classCounts
	refusals []string
	where    string
}

func (a *amender) refuse(file, pointer, message string) {
	a.refusals = append(a.refusals, fmt.Sprintf("%s %s: %s", file, pointer, message))
}

// changeMachines applies the companion table to one file, as whole JSON
// strings only, and refuses a row whose count is not the one it states.
func (a *amender) changeMachines(name string, src []byte) []byte {
	for _, change := range a.changes {
		if change.file != name {
			continue
		}
		start, end := 0, len(src)
		if change.vector != "" {
			root, err := parse(src)
			if err != nil {
				return src
			}
			start, end = -1, -1
			for _, vector := range root.member("vectors").list() {
				if vector.member("id").text() == change.vector {
					start, end = vector.start, vector.end
				}
			}
			if start < 0 {
				a.refuse(name, "", "companion table: no vector "+change.vector)
				continue
			}
		}
		old, replacement := []byte(strconv.Quote(change.old)), []byte(strconv.Quote(change.new))
		if n := bytes.Count(src[start:end], old); n != change.count {
			a.refuse(name, "", fmt.Sprintf("companion table: %q appears %d times in %q, want %d", change.old, n, change.vector, change.count))
			continue
		}
		middle := bytes.ReplaceAll(src[start:end], old, replacement)
		src = slices.Concat(src[:start], middle, src[end:])
		if change.wording() {
			a.counts.o += change.count
			continue
		}
		a.counts.machines += change.count
		a.counts.machineRows++
	}
	return src
}

// checkLeftovers refuses what no class reached: every "seat": null left in a
// file must be one that class D counted, and no "seat none" text may remain
// beside a rewritten seat.
func (a *amender) checkLeftovers(name string, result []byte) {
	doc := a.docs[name]
	if doc == nil {
		return
	}
	var nulls int
	doc.root.walk("", func(pointer string, n *node) {
		if seat := n.member("seat"); seat != nil && seat.kind == 'n' {
			nulls++
		}
	})
	if nulls != doc.seatNulls {
		a.refuse(name, "", fmt.Sprintf("%d \"seat\": null in the file, but the classes reached %d", nulls, doc.seatNulls))
	}
	if n := bytes.Count(result, []byte("seat none")); n != doc.oldTexts {
		a.refuse(name, "", fmt.Sprintf("%d \"seat none\" texts remain, but class D accounts for %d", n, doc.oldTexts))
	}
}

func (a *amender) fixtureState(name string) *state {
	if st, done := a.after[name]; done {
		if st == nil {
			a.refuse(name, "", "fixture cycle")
			return newState()
		}
		return st
	}
	doc := a.fixtures[name]
	if doc == nil {
		a.refuse(a.where, "", "unknown setup fixture "+name)
		return newState()
	}
	a.after[name] = nil
	st := newState()
	if parent := doc.root.member("extends"); parent != nil && parent.kind == '"' {
		st = a.fixtureState(parent.str).clone()
	}
	a.steps(doc, st, doc.root.member("steps"), "/steps", "", true)
	a.after[name] = st
	return st
}

// state is what the classes need to know about a run so far.
type state struct {
	earlier       bool              // the server is a pinned earlier binary
	seatBound     map[string]bool   // seat variable of this session variable is bound
	fromEarlier   map[string]bool   // session variable bound while an earlier binary served
	bearerSession map[string]string // session bearer variable -> session variable
	intentBearer  map[string]string // intent variable -> session bearer variable of its join
	baseMachine   map[string]string // base bearer variable -> machine
	agentMachine  map[string]string // agent variable -> machine
	sessionRole   map[string]string
	sessionConv   map[string]string
	waitDeclarer  map[string]string // wait variable -> session variable
	waitEnder     map[string]string
}

func newState() *state {
	return &state{
		seatBound: map[string]bool{}, fromEarlier: map[string]bool{}, bearerSession: map[string]string{},
		intentBearer: map[string]string{}, baseMachine: map[string]string{}, agentMachine: map[string]string{},
		sessionRole: map[string]string{}, sessionConv: map[string]string{}, waitDeclarer: map[string]string{},
		waitEnder: map[string]string{},
	}
}

func (s *state) clone() *state {
	return &state{
		earlier: s.earlier, seatBound: maps.Clone(s.seatBound), fromEarlier: maps.Clone(s.fromEarlier),
		bearerSession: maps.Clone(s.bearerSession), intentBearer: maps.Clone(s.intentBearer),
		baseMachine: maps.Clone(s.baseMachine), agentMachine: maps.Clone(s.agentMachine),
		sessionRole: maps.Clone(s.sessionRole), sessionConv: maps.Clone(s.sessionConv),
		waitDeclarer: maps.Clone(s.waitDeclarer), waitEnder: maps.Clone(s.waitEnder),
	}
}

// matchable is one compared body with its rules: a step expectation or a
// store record.
type matchable struct {
	doc       *document
	holder    *node // the expect object or the store record
	body      *node
	at        string // pointer of the holder in the file, for messages
	bind      map[string]string
	vars      map[string]string
	templates map[string]string
	ignore    []string
	stored    bool
}

func (m *matchable) variable(pointer string) (name string, bound bool) {
	if name, ok := m.bind[pointer]; ok {
		return name, true
	}
	return m.vars[pointer], false
}

func (m *matchable) ignored(pointer string) bool {
	for _, prefix := range m.ignore {
		if pointer == prefix || strings.HasPrefix(pointer, prefix+"/") {
			return true
		}
	}
	return false
}

type call struct {
	vector       string
	fixture      bool
	method, path string
	bearer       string
	cliActor     string
	argv         []string
	request      *node
	subst        map[string]string
}

func (a *amender) steps(doc *document, st *state, steps *node, base, vector string, fixture bool) {
	for index, step := range steps.list() {
		pointer := fmt.Sprintf("%s/%d", base, index)
		c := call{vector: vector, fixture: fixture, subst: step.member("subst").strings()}
		if http := step.member("http"); http != nil {
			c.method, c.path = http.member("method").text(), http.member("path").text()
			c.bearer = http.member("auth").member("bearer").text()
			c.request = http.member("body")
		}
		if cli := step.member("cli"); cli != nil {
			c.cliActor = cli.member("actor").text()
			for _, arg := range cli.member("argv").list() {
				c.argv = append(c.argv, arg.text())
			}
		}
		harness := step.member("harness")
		if harness.member("action").text() == "server_start" {
			st.earlier = harness.member("args").member("secondary_executable").text() != ""
		}
		var bodies []*matchable
		if expect := step.member("expect"); expect.member("body") != nil && expect.member("body").kind == '{' {
			bodies = append(bodies, newMatchable(doc, expect, pointer+"/expect", false))
		}
		for i, record := range step.member("store").member("records").list() {
			if record.member("body") != nil && record.member("body").kind == '{' {
				bodies = append(bodies, newMatchable(doc, record, fmt.Sprintf("%s/store/records/%d", pointer, i), true))
			}
		}
		for _, m := range bodies {
			a.learn(st, c, m)
		}
		for _, m := range bodies {
			a.classify(st, c, m)
		}
		a.harnessSeats(doc, st, step, pointer, c.subst)
		if nested := harness.member("args").member("steps"); nested != nil && nested.kind == '[' {
			a.steps(doc, st, nested, pointer+"/harness/args/steps", vector, fixture)
		}
	}
}

func newMatchable(doc *document, holder *node, at string, stored bool) *matchable {
	m := &matchable{
		doc: doc, holder: holder, body: holder.member("body"), at: at, stored: stored,
		bind: holder.member("bind").strings(), vars: holder.member("vars").strings(),
		templates: holder.member("templates").strings(),
	}
	for _, pointer := range holder.member("ignore").list() {
		m.ignore = append(m.ignore, pointer.text())
	}
	return m
}

// learn records who is who before the classes run on the step: which binary
// minted a variable, which session a bearer is, and each agent's machine.
func (a *amender) learn(st *state, c call, m *matchable) {
	for _, name := range m.bind {
		st.fromEarlier[name] = st.earlier
	}
	if m.stored {
		return
	}
	data := m.body.member("data")
	if scope := m.vars["/scope/session"]; scope != "" && c.bearer != "" {
		st.bearerSession[c.bearer] = scope
	}
	hash, _ := strings.CutPrefix(c.subst["/http/body/bearer_sha256"], "sha256:")
	switch c.path {
	case "/v1/identity/register":
		machine := c.request.member("machine").text()
		if hash != "" && machine != "" {
			st.baseMachine[hash] = machine
		}
		if agent, _ := m.variable("/data/agent/id"); agent != "" && machine != "" {
			st.agentMachine[agent] = machine
		}
	case "/v1/session/join":
		if session, _ := m.variable("/data/session/id"); session != "" && hash != "" {
			st.bearerSession[hash] = session
		} else if intent, _ := m.variable("/data/intent/id"); intent != "" && hash != "" {
			st.intentBearer[intent] = hash
		}
	case "/v1/governance/acknowledge":
		intent := c.subst["/http/body/intent"]
		if session, _ := m.variable("/data/session/id"); session != "" && st.intentBearer[intent] != "" {
			st.bearerSession[st.intentBearer[intent]] = session
		}
	}
	views := []string{"/data/session"}
	for i := range data.member("sessions").list() {
		views = append(views, fmt.Sprintf("/data/sessions/%d", i))
	}
	for _, pointer := range views {
		view := m.body.at(pointer)
		if session, _ := m.variable(pointer + "/id"); session != "" && view != nil && view.kind == '{' {
			st.sessionRole[session] = view.member("role").text()
			st.sessionConv[session] = view.member("conversation_ref").text()
		}
	}
}

func (a *amender) caller(st *state, c call) string {
	if c.bearer != "" {
		return st.bearerSession[c.bearer]
	}
	return cliSessions[c.vector][c.cliActor]
}

func (a *amender) classify(st *state, c call, m *matchable) {
	doc := m.doc
	if !m.stored {
		a.preflight(st, c, m)
		a.ambiguousOwner(st, c, m)
	}
	m.body.walk("", func(pointer string, n *node) {
		if n.kind != '{' {
			return
		}
		if seat := n.member("seat"); seat != nil && seat.kind == 'n' {
			doc.seatNulls++
			a.seatNull(st, c, m, pointer, n, seat)
		}
		declarer := n.member("declared_by")
		if declarer != nil && declarer.kind == '{' && declarer.member("seat") == nil {
			a.waitDeclarer(st, c, m, pointer, declarer)
		}
		if declarer != nil {
			if end := n.member("end"); end != nil && end.kind == '{' {
				a.waitEnd(st, c, m, pointer, end.member("by"))
			}
		}
	})
}

// seatRule writes the sample at value and the rule that binds or compares the
// seat variable of session. It reports false when the seat stays as it is
// because an earlier binary minted the session (class D).
func (a *amender) seatRule(st *state, m *matchable, pointer string, value *node, sample, session string, minted bool, class string) bool {
	if m.ignored(pointer) {
		// Not compared, so there is nothing to bind; the sample keeps the
		// expected body true to the new shape.
		if session != "" && st.fromEarlier[session] {
			return false
		}
		if session == "" && slices.Contains(slices.Collect(maps.Values(st.fromEarlier)), true) {
			a.refuse(m.doc.name, m.at+pointer, "ignored seat in a run with an earlier binary's sessions; classify it by hand")
			return false
		}
		m.doc.replace(value, sample)
		a.counts.ignored[class]++
		return true
	}
	if session == "" {
		a.refuse(m.doc.name, m.at+pointer, "class "+class+": no session variable identifies this seat")
		return false
	}
	if st.fromEarlier[session] {
		return false
	}
	kind := "vars"
	if minted || !st.seatBound[session] {
		kind = "bind"
		st.seatBound[session] = true
	}
	m.doc.replace(value, sample)
	m.doc.rule(a, m, kind, pointer, session+seatSuffix)
	return true
}

func quoted(text string) string {
	var out bytes.Buffer
	encoder := json.NewEncoder(&out)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(text)
	return strings.TrimSuffix(out.String(), "\n")
}

func (a *amender) seatNull(st *state, c call, m *matchable, pointer string, holder, seat *node) {
	doc, at := m.doc, pointer+"/seat"
	list := strings.HasPrefix(pointer, "/data/sessions/") && strings.Count(pointer, "/") == 3
	switch {
	case m.stored && pointer == "":
		session, _ := m.variable("/id")
		if a.seatRule(st, m, at, seat, quoted(seatSample), session, false, "G") {
			a.counts.g++
		} else {
			a.counts.d++
		}
	case pointer == "/data/session" || list:
		session, minted := m.variable(pointer + "/id")
		class := "A"
		if list {
			class = "B"
		}
		if c.fixture {
			class = "C"
		}
		if !a.seatRule(st, m, at, seat, quoted(seatSample), session, minted, class) {
			a.counts.d++
			return
		}
		switch class {
		case "A":
			a.counts.a++
		case "B":
			a.counts.b++
		default:
			a.counts.c++
		}
		if minted && !m.ignored(at) {
			a.mintLength(st, m, pointer, holder)
		}
	case strings.HasSuffix(pointer, "/alert/away"):
		alert := strings.TrimSuffix(pointer, "/away")
		message := strings.TrimSuffix(alert, "/alert")
		session, _ := m.variable(alert + "/session")
		body := m.body.at(message + "/body")
		template := m.templates[message+"/body"]
		sample := body != nil && body.kind == '"' && strings.Contains(body.str, "seat none")
		if !a.seatRule(st, m, at, seat, quoted(seatSample), session, false, "E") {
			a.counts.d++
			doc.oldTexts += strings.Count(body.text(), "seat none") + strings.Count(template, "seat none")
			return
		}
		a.counts.e++
		switch {
		case strings.Contains(template, "seat none"):
			// The text names its session; an ignored alert has no variable.
			subject, _, _ := strings.Cut(strings.TrimPrefix(template, "Session {"), "} (")
			if !strings.HasPrefix(template, "Session {") || session != "" && session != subject || !st.seatBound[subject] {
				a.refuse(doc.name, m.at+message+"/body", "class E: the away text is not about a session whose seat is bound")
				return
			}
			doc.replaceText(m.holder.member("templates").member(message+"/body"), "seat none", "seat {"+subject+seatSuffix+"}")
			a.counts.eTemplates++
		case sample && !m.ignored(message+"/body"):
			a.refuse(doc.name, m.at+message+"/body", "class E: a compared away text with no template")
			return
		}
		if sample {
			doc.replaceText(body, "seat none", "seat "+seatSample)
			a.counts.eTexts++
		}
	case strings.HasPrefix(pointer, "/data/eligible/") && strings.Count(pointer, "/") == 3:
		session, _ := m.variable(pointer + "/session")
		indent := doc.indent(holder.keyAt("seat"))
		sample := "{\n" + indent + "  \"id\": " + quoted(seatSample) + ",\n" + indent + "  \"state\": \"ready\"\n" + indent + "}"
		if m.ignored(at) {
			a.seatRule(st, m, at, seat, sample, session, false, "F")
			a.counts.f++
			return
		}
		if session == "" {
			a.refuse(doc.name, m.at+pointer, "class F: no session variable identifies this seat")
			return
		}
		if st.fromEarlier[session] {
			a.counts.d++
			return
		}
		kind := "vars"
		if !st.seatBound[session] {
			kind, st.seatBound[session] = "bind", true
		}
		doc.replace(seat, sample)
		doc.rule(a, m, kind, at+"/id", session+seatSuffix)
		a.counts.f++
	default:
		a.refuse(doc.name, m.at+pointer, "a \"seat\": null outside the classes A to G")
	}
}

// waitDeclarer is class H: the declarer of a wait is now named by its seat too.
func (a *amender) waitDeclarer(st *state, c call, m *matchable, pointer string, declarer *node) {
	doc, at := m.doc, pointer+"/declared_by/seat"
	add := func() { doc.addMember(declarer, "seat", quoted(seatSample)) }
	if m.ignored(at) {
		add()
		a.counts.h++
		a.counts.ignored["H"]++
		return
	}
	wait, bound := m.variable(pointer + "/id")
	declare := c.path == "/v1/wait/declare" || slices.Contains(c.argv, "wait") && slices.Contains(c.argv, "declare")
	session := st.waitDeclarer[wait]
	if declare && (bound || session == "") {
		session = a.caller(st, c)
	}
	if wait == "" || session == "" {
		a.refuse(doc.name, m.at+pointer, "class H: cannot tell which session declared this wait")
		return
	}
	st.waitDeclarer[wait] = session
	if role := declarer.member("role").text(); st.sessionRole[session] != "" && st.sessionRole[session] != role {
		a.refuse(doc.name, m.at+pointer, fmt.Sprintf("class H: declarer role %q is not the role of %s", role, session))
		return
	}
	if st.fromEarlier[session] {
		a.counts.hOld++
		return
	}
	kind := "vars"
	if !st.seatBound[session] {
		kind, st.seatBound[session] = "bind", true
	}
	add()
	doc.rule(a, m, kind, at, session+seatSuffix)
	a.counts.h++
}

// harnessSeats extends class H to the harness (lead ruling
// m-deml3vbtncz9stoog2ynvkwklc): a step that seeds a wait record, or reads a
// stored record of a named session, states what the store now holds. The
// classes above reach replies and store records only.
func (a *amender) harnessSeats(doc *document, st *state, step *node, pointer string, subst map[string]string) {
	var added [][2]string
	name := func(at, session, class string, write func()) bool {
		switch {
		case session == "" || !st.seatBound[session]:
			a.refuse(doc.name, pointer+at, "class "+class+" (harness): no named session identifies this seat")
		case subst[at] != "":
			a.refuse(doc.name, pointer+at, "class "+class+" (harness): a subst rule exists already at this pointer")
		case !st.fromEarlier[session]:
			write()
			added = append(added, [2]string{at, quoted(session + seatSuffix)})
			return true
		}
		return false
	}
	declarer := func(at string, by *node, wait string, count *int) {
		if by == nil || by.kind != '{' || by.member("seat") != nil {
			return
		}
		session := st.waitDeclarer[wait]
		if role := by.member("role").text(); session != "" && st.sessionRole[session] != "" && st.sessionRole[session] != role {
			a.refuse(doc.name, pointer+at, fmt.Sprintf("class H (harness): declarer role %q is not the role of %s", role, session))
			return
		}
		if name(at+"/seat", session, "H", func() { doc.addMember(by, "seat", quoted(seatSample)) }) {
			*count++
		}
	}
	if write := step.member("store_write"); write.member("family").text() == "waits" {
		declarer("/store_write/record/declared_by", write.member("record").member("declared_by"), subst["/store_write/key/1"], &a.counts.hSeed)
	}
	args := step.member("harness").member("args")
	bucket, family, member, expect := args.member("bucket").text(), args.member("family").text(), args.member("member").text(), args.member("expect")
	switch action := step.member("harness").member("action").text(); {
	case action == "store_record_replace_member" && bucket == "manager" && family == "waits" && member == "declared_by":
		declarer("/harness/args/expect", expect, subst["/harness/args/key/1"], &a.counts.hStored)
	case action == "store_record_replace_member" && bucket == "membership" && family == "sessions" && member == "seat" && expect != nil && expect.kind == 'n':
		if name("/harness/args/expect", subst["/harness/args/key/0"], "G", func() { doc.replace(expect, quoted(seatSample)) }) {
			a.counts.hSession++
		}
	case action == "store_record_members" && bucket == "manager" && family == "waits":
		by := args.member("where").member("/end/by")
		if by == nil || !slices.Contains(sessionRoles, by.str) {
			break
		}
		var holders []string
		for session, role := range st.sessionRole {
			if role == by.str && !st.fromEarlier[session] {
				holders = append(holders, session)
			}
		}
		if len(holders) != 1 {
			a.refuse(doc.name, pointer+"/harness/args/where", fmt.Sprintf("class I (harness): %d sessions hold role %q, so end.by is not determined", len(holders), by.str))
		} else if name("/harness/args/where/~1end~1by", holders[0], "I", func() { doc.replace(by, quoted(seatSample)) }) {
			a.counts.hEnd++
		}
	}
	if len(added) == 0 {
		return
	}
	if existing := step.member("subst"); existing != nil && existing.kind == '{' && len(existing.vals) != 0 {
		for _, rule := range added {
			doc.addMember(existing, rule[0], rule[1])
		}
		return
	}
	open, shut := "{", "}"
	if bytes.IndexByte(doc.src[step.start:step.kpos[0]], '\n') >= 0 {
		indent := doc.indent(step.kpos[len(step.kpos)-1])
		open, shut = "{\n"+indent+"  ", "\n"+indent+"}"
	}
	doc.addMember(step, "subst", open+quoted(added[0][0])+": "+added[0][1]+shut)
}

var sessionRoles = []string{"lead", "reviewer", "worker"}

// waitEnd is class I: a session that ends a wait is named by its seat, not its
// role. operator, rule and session ids stay as they are.
func (a *amender) waitEnd(st *state, c call, m *matchable, pointer string, by *node) {
	doc, at := m.doc, pointer+"/end/by"
	if by == nil || by.kind != '"' || by.str == "operator" || by.str == "rule" || strings.HasPrefix(by.str, "example-") || strings.HasPrefix(by.str, "s-") {
		return
	}
	if !slices.Contains(sessionRoles, by.str) {
		a.refuse(doc.name, m.at+at, "class I: end.by is not a role this script knows: "+by.str)
		return
	}
	if m.ignored(at) {
		doc.replace(by, quoted(seatSample))
		a.counts.i++
		a.counts.ignored["I"]++
		return
	}
	wait, _ := m.variable(pointer + "/id")
	session := st.waitEnder[wait]
	ending := c.path == "/v1/wait/clear" || slices.Contains(c.argv, "wait") && slices.Contains(c.argv, "clear")
	if session == "" && ending {
		session = a.caller(st, c)
	}
	if wait == "" || session == "" {
		a.refuse(doc.name, m.at+at, "class I: cannot tell which session ended this wait")
		return
	}
	st.waitEnder[wait] = session
	if st.sessionRole[session] != "" && st.sessionRole[session] != by.str {
		a.refuse(doc.name, m.at+at, fmt.Sprintf("class I: end.by %q is not the role of %s", by.str, session))
		return
	}
	if st.fromEarlier[session] {
		a.counts.iOld++
		return
	}
	kind := "vars"
	if !st.seatBound[session] {
		kind, st.seatBound[session] = "bind", true
	}
	doc.replace(by, quoted(seatSample))
	doc.rule(a, m, kind, at, session+seatSuffix)
	a.counts.i++
}

// ambiguousOwner is class J: with a named holder the refusal carries the
// command that names the owner's seat (internal/manager/commitments.go).
func (a *amender) ambiguousOwner(st *state, c call, m *matchable) {
	command := m.body.at("/next_step/command")
	if m.body.member("code").text() != "role_owner_ambiguous" || command == nil || command.kind != 'n' {
		return
	}
	session := a.caller(st, c)
	role := c.request.member("owner_role").text()
	switch {
	case st.earlier || session == "" || st.fromEarlier[session] || !st.seatBound[session]:
		a.refuse(m.doc.name, m.at, "class J: the caller is not a named session of this binary")
	case role == "" || role != st.sessionRole[session] || st.sessionConv[session] == "":
		a.refuse(m.doc.name, m.at, "class J: the caller does not hold the owning role, so the named seat is not determined")
	default:
		text := "agent-bus commitment create --conversation " + st.sessionConv[session] + " --owner-seat %s --statement '<statement>'"
		m.doc.replace(command, quoted(fmt.Sprintf(text, seatSample)))
		m.doc.rule(a, m, "templates", "/next_step/command", fmt.Sprintf(text, "{"+session+seatSuffix+"}"))
		a.counts.j++
	}
}

// The two families of store format 9, in name order after membership/join_intents.
var newFamilies = [][2]string{{"membership/join_seats", "index"}, {"membership/seat_numbers", "record"}}

// families is class M: every controller.status body lists the two families of
// store format 9 after membership/join_intents, each written as that row is.
// Every rule pointer into a later row moves by two. Where a read ignores the
// count of membership/seats it ignores the counts of the new rows too: joins
// write all three. A read that compares the seats count is refused, because
// its new value is not known here.
func (a *amender) families(doc *document) {
	doc.root.walk("", func(pointer string, holder *node) {
		list := holder.member("body").member("data").member("families")
		if list == nil || list.kind != '[' {
			return
		}
		at := slices.IndexFunc(list.vals, func(row *node) bool { return row.member("name").text() == "membership/join_intents" })
		if at < 0 || at+1 >= len(list.vals) || list.vals[at+1].member("name").text() != "membership/seats" {
			a.refuse(doc.name, pointer, "class M: the families array does not hold membership/join_intents before membership/seats")
			return
		}
		row, text := list.vals[at], ""
		separator := string(doc.src[row.end:list.vals[at+1].start])
		for _, family := range newFamilies {
			written := strings.Replace(string(doc.src[row.start:row.end]), `"membership/join_intents"`, quoted(family[0]), 1)
			written = strings.Replace(written, `"record"`, quoted(family[1]), 1)
			if parsed, err := parse([]byte(written)); err != nil || parsed.member("name").text() != family[0] || parsed.member("kind").text() != family[1] ||
				row.member("kind").text() != "record" || row.member("records") == nil || string(doc.src[row.member("records").start:row.member("records").end]) != "0" {
				a.refuse(doc.name, pointer, "class M: the membership/join_intents row is not one this script can copy")
				return
			}
			text += separator + written
		}
		doc.edits = append(doc.edits, edit{row.end, row.end, text})
		a.counts.m++
		a.counts.mFiles[doc.name] = true

		count := func(index int) string { return fmt.Sprintf("/data/families/%d/records", index) }
		moved := func(pointer string) (string, bool) {
			rest, ok := strings.CutPrefix(pointer, "/data/families/")
			number, _, _ := strings.Cut(rest, "/")
			index, err := strconv.Atoi(number)
			if !ok || err != nil || index <= at {
				return pointer, false
			}
			return fmt.Sprintf("/data/families/%d%s", index+len(newFamilies), strings.TrimPrefix(rest, number)), true
		}
		ignoresSeats := false
		for i, member := range holder.vals {
			if holder.keys[i] == "body" {
				continue
			}
			member.walk("", func(_ string, n *node) {
				for k, key := range n.keys {
					if to, ok := moved(key); n.kind == '{' && ok {
						end := n.kpos[k] + len(quoted(key))
						if string(doc.src[n.kpos[k]:end]) != quoted(key) {
							a.refuse(doc.name, pointer, "class M: a rule pointer is not in its plain spelling: "+key)
							continue
						}
						doc.edits = append(doc.edits, edit{n.kpos[k], end, quoted(to)})
						a.counts.mMoved++
					}
				}
				if n.kind != '"' {
					return
				}
				if holder.keys[i] == "ignore" && (n.str == "/data/families" || n.str == count(at+1)) {
					ignoresSeats = true
				}
				if holder.keys[i] == "ignore" && n.str == count(at+1) {
					doc.edits = append(doc.edits, edit{n.start, n.start, quoted(count(at+1)) + ", " + quoted(count(at+2)) + ", "})
					a.counts.mIgnored += len(newFamilies)
				}
				if to, ok := moved(n.str); ok {
					doc.replace(n, quoted(to))
					a.counts.mMoved++
				}
			})
		}
		if strings.HasSuffix(pointer, "/expect") && !ignoresSeats {
			a.refuse(doc.name, pointer, "class M: this read compares the count of membership/seats; set its new value by hand")
		}
	})
}

// nineVectors are the frozen migration vectors that named format 8 as the
// newest format (gate G1; lead ruling m-cjz7xtvu4aelukce9sq40l5wd6).
var nineVectors = map[string][]string{
	"slice-1-contracts/vectors/store-migrate.json": {"st-migrate-slice1", "st-migrate-format-2", "st-migrate-format-4-acknowledgements",
		"st-migrate-format-5", "st-migrate-format-5-rollback", "st-migrate-legacy-approval", "st-migrate-scoped-approval",
		"st-migrate-corrupt-identity-rollback"},
	"slice-5-contracts/vectors/migrate-report.json": {"mig-plan-format-1", "mig-plan-format-2", "mig-journal-applied"},
	"slice-1-contracts/vectors/store-reopen.json":   {"st-newer-format-3", "st-format-4-binary-refuses-format-5"},
}

// nineLiterals are the single values class N raises: the journal has one more
// row, a record written after the migration is one generation later, the
// future-format store is one past the new format, and the pinned format-4
// binary meets a format-9 store. old and new are source spellings; inside a
// string they are a part of it.
var nineLiterals = []struct{ vector, pointer, old, new string }{
	{"st-migrate-slice1", "/steps/4/harness/args/count", "7", "8"},
	{"st-migrate-slice1", "/steps/12/store/records/0/body/generation", "23", "24"},
	{"st-migrate-format-2", "/steps/4/harness/args/count", "6", "7"},
	{"st-migrate-corrupt-identity-rollback", "/steps/19/harness/args/count", "6", "7"},
	{"st-newer-format-3", "/steps/1/store_write/raw_text", `\"format_version\":9,`, `\"format_version\":10,`},
	{"st-newer-format-3", "/steps/5/expect/body/data/from_version", "9", "10"},
	{"st-newer-format-3", "/steps/6/expect/body/data/from_version", "9", "10"},
	{"st-format-4-binary-refuses-format-5", "/steps/1/harness/args/expect/format_version", "8", "9"},
	{"st-format-4-binary-refuses-format-5", "/steps/5/expect/body/data/from_version", "8", "9"},
	// Slice 6: a store taken from format 2 to 9 is at generation 8, and the
	// vector writes the next one.
	{"in-rollback-store-written", "/steps/10/harness/args/expect", "7", "8"},
	{"in-rollback-store-written", "/steps/10/harness/args/value", "8", "9"},
	{"in-rollback-store-written", "/steps/11/harness/args/expect/generation", "8", "9"},
}

// nineWords are the titles and notes of the listed vectors that name the
// newest format, or the one past it.
var nineWords = []struct{ vector, pointer, old, new string }{
	{"st-migrate-slice1", "/title", "from format 1 to 8", "from format 1 to 9"},
	{"st-migrate-legacy-approval", "/title", "survives 2 to 8", "survives 2 to 9"},
	{"st-migrate-scoped-approval", "/title", "survive 2 to 8", "survive 2 to 9"},
	{"st-migrate-format-4-acknowledgements", "/title", "Format 3 to 8", "Format 3 to 9"},
	{"st-newer-format-3", "/title", "refuse a format-9 store", "refuse a format-10 store"},
	{"st-newer-format-3", "/note", "now 9 (D128)", "now 10 (D135)"},
	{"st-format-4-binary-refuses-format-5", "/title", "refuses a format-8 store", "refuses a format-9 store"},
}

// sixVectors is where the slice-6 vectors live. Class N covers all of them:
// each store_format, target_format, format and binary_format sample there is a
// store format, 8 for the newest and 9 for a release one past it, and both
// move up by one. Nothing else in slice 6 holds a format number but the one
// controller migrate reply and the three values in nineLiterals.
const sixVectors = "slice-6-contracts/vectors/"

var sixKeys = []string{"store_format", "target_format", "format", "binary_format"}

// formatNine is class N: store format 9 adds one migration step. In the
// listed vectors every reply that lists the steps to the newest format gains
// the format-9 step, with the generations that follow the step before it; the
// to_version sample beside it becomes 9; every journal list gains the row of
// that step; and where the rules ignore a member of the last entry they ignore
// it in the new one. The single values of nineLiterals follow.
func (a *amender) formatNine(doc *document) {
	for _, vector := range doc.root.member("vectors").list() {
		id := vector.member("id").text()
		listed, six := slices.Contains(nineVectors[doc.name], id), strings.HasPrefix(doc.name, sixVectors)
		if !listed && !six {
			continue
		}
		before := len(doc.edits)
		vector.walk("", func(pointer string, holder *node) {
			for i, key := range holder.keys {
				if value := holder.vals[i]; six && value.kind == '0' && slices.Contains(sixKeys, key) {
					switch written := string(doc.src[value.start:value.end]); written {
					case "8", "9":
						doc.replace(value, map[string]string{"8": "9", "9": "10"}[written])
						a.counts.nSix[key]++
					case "2":
					default:
						a.refuse(doc.name, id+pointer+"/"+key, "class N: a store format that is not 2, 8 or 9")
					}
				}
			}
			data := holder.member("body").member("data")
			for _, list := range []struct {
				member, last string
				bump         []string
				count        *int
			}{
				{"steps", `"format-8"`, []string{"from", "to", "generation_before", "generation_after"}, &a.counts.nSteps},
				{"pending", `"format-8"`, []string{"from", "to"}, &a.counts.nSteps},
				{"rows", "", []string{"sequence", "from_version", "to_version", "generation_before", "generation_after"}, &a.counts.nRows},
				{"migrations", "", []string{"sequence", "from_version", "to_version", "generation_before", "generation_after"}, &a.counts.nRows},
			} {
				entries := data.member(list.member).list()
				if len(entries) == 0 {
					continue
				}
				index := len(entries) - 1
				last := entries[index]
				newest := last.member("to")
				if list.last == "" {
					newest = last.member("to_version")
				}
				if newest == nil || string(doc.src[newest.start:newest.end]) != "8" {
					continue
				}
				// The new entry is the last one, each number one higher.
				text, cursor := "", last.start
				for i, value := range last.vals {
					written := string(doc.src[value.start:value.end])
					switch {
					case slices.Contains(list.bump, last.keys[i]):
						number, err := strconv.Atoi(written)
						if err != nil {
							a.refuse(doc.name, id+pointer, "class N: a step number is not an integer")
							return
						}
						written = strconv.Itoa(number + 1)
					case last.keys[i] == "name":
						if written != list.last {
							a.refuse(doc.name, id+pointer, "class N: the last step is not format-8")
							return
						}
						written = `"format-9"`
					}
					text += string(doc.src[cursor:value.start]) + written
					cursor = value.end
				}
				text += string(doc.src[cursor:last.end])
				separator := ", "
				if index > 0 {
					separator = string(doc.src[entries[index-1].end:last.start])
				}
				doc.edits = append(doc.edits, edit{last.end, last.end, separator + text})
				*list.count++
				if sample := data.member("to_version"); list.last != "" && sample != nil && string(doc.src[sample.start:sample.end]) == "8" {
					doc.replace(sample, "9")
					a.counts.nLiterals++
				}
				// The ignored members of the last entry, for the new one, after them.
				prefix := fmt.Sprintf("/data/%s/%d/", list.member, index)
				ignored := holder.member("ignore").list()
				var added string
				var after *node
				for i, rule := range ignored {
					if member, ok := strings.CutPrefix(rule.text(), prefix); ok {
						separator := ", "
						if i > 0 {
							separator = string(doc.src[ignored[i-1].end:rule.start])
						}
						added += "," + strings.TrimPrefix(separator, ",") + quoted(fmt.Sprintf("/data/%s/%d/%s", list.member, index+1, member))
						after = rule
						a.counts.nIgnored++
					}
				}
				if after != nil {
					doc.edits = append(doc.edits, edit{after.end, after.end, added})
				}
			}
		})
		for _, literal := range nineLiterals {
			if literal.vector != id {
				continue
			}
			value := vector.at(literal.pointer)
			if value == nil || !strings.Contains(string(doc.src[value.start:value.end]), literal.old) ||
				value.kind != '"' && string(doc.src[value.start:value.end]) != literal.old {
				a.refuse(doc.name, id+literal.pointer, "class N: the value is not "+literal.old)
				continue
			}
			doc.replaceText(value, literal.old, literal.new)
			a.counts.nLiterals++
		}
		for _, word := range nineWords {
			if word.vector != id {
				continue
			}
			value := vector.at(word.pointer)
			if value == nil || value.kind != '"' || !strings.Contains(string(doc.src[value.start:value.end]), word.old) {
				a.refuse(doc.name, id+word.pointer, "class N: the text lacks "+word.old)
				continue
			}
			doc.replaceText(value, word.old, word.new)
			a.counts.nWords++
		}
		switch {
		case len(doc.edits) == before && listed:
			a.refuse(doc.name, id, "class N: the vector names no format-8 site")
		case len(doc.edits) == before:
		case six:
			a.counts.nSixVectors++
		default:
			a.counts.nVectors++
		}
	}
}

func nameLength(machine, project, role string) int {
	return len(machine + "-" + project + "-" + role + "-1")
}

// preflight refuses a join the candidate would now answer seat_name_too_long,
// and a join.choices read that would now list a pair as name_too_long.
func (a *amender) preflight(st *state, c call, m *matchable) {
	if st.earlier {
		return
	}
	data := m.body.member("data")
	switch c.path {
	case "/v1/session/join":
		project, role := c.request.member("project").text(), c.request.member("role").text()
		intent := data.member("intent")
		scope := intent.member("scope")
		launch := intent.member("launch_id")
		if project == "" || role == "" || scope.member("project").text() != project || scope.member("role").text() != role ||
			launch == nil || launch.kind != 'n' {
			return
		}
		machine := st.baseMachine[c.bearer]
		if machine == "" {
			if session := st.bearerSession[c.bearer]; session != "" {
				return // A continuity join: the seat exists already.
			}
			a.refuse(m.doc.name, m.at, "preflight: no machine is known for the join's bearer "+c.bearer)
			return
		}
		a.counts.joinsChecked++
		if n := nameLength(machine, project, role); n > seatIDLimit {
			a.refuse(m.doc.name, m.at, fmt.Sprintf("preflight: the join by %s for %s/%s would make a %d-character name", machine, project, role, n))
		}
	case "/v1/join/choices":
		machine := st.baseMachine[c.bearer]
		pairs := data.member("pairs").list()
		if len(pairs) == 0 {
			return
		}
		if machine == "" {
			a.refuse(m.doc.name, m.at, "preflight: no machine is known for the join.choices reader "+c.bearer)
			return
		}
		a.counts.choicesChecked++
		for _, pair := range pairs {
			project, role := pair.member("project").text(), pair.member("role").text()
			accepting := pair.member("accepting")
			if accepting == nil || accepting.kind != 't' || string(m.doc.src[accepting.start:accepting.end]) != "true" ||
				nameLength(machine, project, role) <= seatIDLimit {
				continue
			}
			a.refuse(m.doc.name, m.at, fmt.Sprintf("preflight: %s reading %s/%s would see name_too_long; shorten the machine", machine, project, role))
		}
	}
}

// mintLength checks the name of a session this step minted, which also covers
// joins made through the CLI.
func (a *amender) mintLength(st *state, m *matchable, pointer string, view *node) {
	agent, _ := m.variable(pointer + "/agent")
	machine := st.agentMachine[agent]
	if machine == "" {
		a.counts.mintsUnknown++
		return
	}
	a.counts.mintsChecked++
	project, role := view.member("project").text(), view.member("role").text()
	if n := nameLength(machine, project, role); n > seatIDLimit {
		a.refuse(m.doc.name, m.at+pointer, fmt.Sprintf("preflight: the session minted for %s in %s/%s would have a %d-character name", machine, project, role, n))
	}
}

// document is one file with the edits and rules collected for it.
type document struct {
	name      string
	src       []byte
	root      *node
	edits     []edit
	rules     map[*node]*pendingRules
	holders   []*node
	seatNulls int // "seat": null the classes reached, rewritten or not
	oldTexts  int // "seat none" texts class D leaves
}

type edit struct {
	start, end int
	text       string
}

type pendingRules struct {
	kinds map[string][][2]string
	seen  map[string]bool
}

func (d *document) replace(n *node, text string) {
	d.edits = append(d.edits, edit{n.start, n.end, text})
}

// replaceText changes part of a string value, in its source spelling.
func (d *document) replaceText(n *node, old, replacement string) {
	raw := string(d.src[n.start:n.end])
	d.replace(n, strings.ReplaceAll(raw, old, replacement))
}

// indent returns the white space that starts the line holding position.
func (d *document) indent(position int) string {
	start := bytes.LastIndexByte(d.src[:position], '\n') + 1
	end := start
	for end < position && (d.src[end] == ' ' || d.src[end] == '\t') {
		end++
	}
	return string(d.src[start:end])
}

// addMember appends a member to a non-empty object, in the object's own layout.
func (d *document) addMember(object *node, key, value string) {
	last := len(object.vals) - 1
	separator := ", "
	if bytes.IndexByte(d.src[object.start:object.kpos[0]], '\n') >= 0 {
		separator = ",\n" + d.indent(object.kpos[last])
	}
	end := object.vals[last].end
	d.edits = append(d.edits, edit{end, end, separator + quoted(key) + ": " + value})
}

func (d *document) rule(a *amender, m *matchable, kind, pointer, variable string) {
	pending := d.rules[m.holder]
	if pending == nil {
		pending = &pendingRules{kinds: make(map[string][][2]string), seen: make(map[string]bool)}
		d.rules[m.holder] = pending
		d.holders = append(d.holders, m.holder)
	}
	existing := map[string]map[string]string{"bind": m.bind, "vars": m.vars, "templates": m.templates}[kind]
	if _, taken := existing[pointer]; taken || pending.seen[kind+pointer] {
		a.refuse(d.name, m.at+pointer, "a "+kind+" rule exists already at this pointer")
		return
	}
	pending.seen[kind+pointer] = true
	pending.kinds[kind] = append(pending.kinds[kind], [2]string{pointer, variable})
}

func (d *document) flushRules(a *amender) {
	for _, holder := range d.holders {
		pending := d.rules[holder]
		for _, kind := range []string{"bind", "vars", "templates"} {
			rules := pending.kinds[kind]
			if len(rules) == 0 {
				continue
			}
			existing := holder.member(kind)
			if existing != nil && existing.kind == '{' && len(existing.vals) != 0 {
				for _, rule := range rules {
					d.addMember(existing, rule[0], quoted(rule[1]))
				}
				continue
			}
			multiline := bytes.IndexByte(d.src[holder.start:holder.kpos[0]], '\n') >= 0
			indent := d.indent(holder.kpos[len(holder.kpos)-1])
			var text strings.Builder
			text.WriteString("{")
			for i, rule := range rules {
				if i != 0 {
					text.WriteString(",")
				}
				if multiline {
					text.WriteString("\n" + indent + "  ")
				} else if i != 0 {
					text.WriteString(" ")
				}
				text.WriteString(quoted(rule[0]) + ": " + quoted(rule[1]))
			}
			if multiline {
				text.WriteString("\n" + indent)
			}
			text.WriteString("}")
			if existing != nil {
				d.replace(existing, text.String())
			} else {
				d.addMember(holder, kind, text.String())
			}
		}
	}
}

// apply returns the source with every edit made. Edits never overlap; edits at
// one position keep the order they were collected in.
func (d *document) apply() ([]byte, error) {
	edits := slices.Clone(d.edits)
	sort.SliceStable(edits, func(i, j int) bool { return edits[i].start < edits[j].start })
	var out bytes.Buffer
	position := 0
	for _, e := range edits {
		if e.start < position {
			return nil, fmt.Errorf("overlapping edits at byte %d", e.start)
		}
		out.Write(d.src[position:e.start])
		out.WriteString(e.text)
		position = e.end
	}
	out.Write(d.src[position:])
	return out.Bytes(), nil
}

// node is a JSON value with its position in the source.
type node struct {
	kind       byte // '{', '[', '"', 'n' (null), 't' (true or false), '0' (number)
	start, end int
	keys       []string
	kpos       []int // position of each key's opening quote
	vals       []*node
	str        string
}

func (n *node) member(key string) *node {
	if n == nil || n.kind != '{' {
		return nil
	}
	if i := slices.Index(n.keys, key); i >= 0 {
		return n.vals[i]
	}
	return nil
}

func (n *node) keyAt(key string) int {
	return n.kpos[slices.Index(n.keys, key)]
}

func (n *node) list() []*node {
	if n == nil || n.kind != '[' {
		return nil
	}
	return n.vals
}

func (n *node) text() string {
	if n == nil || n.kind != '"' {
		return ""
	}
	return n.str
}

func (n *node) strings() map[string]string {
	out := make(map[string]string)
	if n != nil && n.kind == '{' {
		for i, key := range n.keys {
			out[key] = n.vals[i].text()
		}
	}
	return out
}

// at follows a JSON pointer whose segments need no unescaping.
func (n *node) at(pointer string) *node {
	for _, segment := range strings.Split(strings.TrimPrefix(pointer, "/"), "/") {
		switch {
		case pointer == "":
			return n
		case n == nil:
			return nil
		case n.kind == '[':
			index, err := strconv.Atoi(segment)
			if err != nil || index < 0 || index >= len(n.vals) {
				return nil
			}
			n = n.vals[index]
		default:
			n = n.member(segment)
		}
	}
	return n
}

func (n *node) walk(pointer string, visit func(string, *node)) {
	if n == nil {
		return
	}
	visit(pointer, n)
	for i, value := range n.vals {
		if n.kind == '{' {
			value.walk(pointer+"/"+n.keys[i], visit)
		} else {
			value.walk(pointer+"/"+strconv.Itoa(i), visit)
		}
	}
}

type parser struct {
	src []byte
	pos int
}

func parse(src []byte) (*node, error) {
	p := &parser{src: src}
	root, err := p.value()
	if err != nil {
		return nil, err
	}
	p.space()
	if p.pos != len(src) {
		return nil, fmt.Errorf("byte %d: text after the document", p.pos)
	}
	return root, nil
}

func (p *parser) space() {
	for p.pos < len(p.src) && strings.IndexByte(" \t\r\n", p.src[p.pos]) >= 0 {
		p.pos++
	}
}

func (p *parser) value() (*node, error) {
	p.space()
	if p.pos >= len(p.src) {
		return nil, errors.New("unexpected end")
	}
	n := &node{start: p.pos}
	switch c := p.src[p.pos]; {
	case c == '{' || c == '[':
		n.kind = c
		closing := byte('}')
		if c == '[' {
			closing = ']'
		}
		p.pos++
		for first := true; ; first = false {
			p.space()
			if first && p.pos < len(p.src) && p.src[p.pos] == closing {
				p.pos++
				break
			}
			if c == '{' {
				key, err := p.value()
				if err != nil || key.kind != '"' {
					return nil, fmt.Errorf("byte %d: object key expected", p.pos)
				}
				n.keys, n.kpos = append(n.keys, key.str), append(n.kpos, key.start)
				p.space()
				if p.pos >= len(p.src) || p.src[p.pos] != ':' {
					return nil, fmt.Errorf("byte %d: colon expected", p.pos)
				}
				p.pos++
			}
			value, err := p.value()
			if err != nil {
				return nil, err
			}
			n.vals = append(n.vals, value)
			p.space()
			if p.pos < len(p.src) && p.src[p.pos] == ',' {
				p.pos++
				continue
			}
			if p.pos < len(p.src) && p.src[p.pos] == closing {
				p.pos++
				break
			}
			return nil, fmt.Errorf("byte %d: comma or close expected", p.pos)
		}
	case c == '"':
		n.kind = '"'
		for p.pos++; p.pos < len(p.src) && p.src[p.pos] != '"'; p.pos++ {
			if p.src[p.pos] == '\\' {
				p.pos++
			}
		}
		if p.pos >= len(p.src) {
			return nil, errors.New("unterminated string")
		}
		p.pos++
		if err := json.Unmarshal(p.src[n.start:p.pos], &n.str); err != nil {
			return nil, fmt.Errorf("byte %d: %w", n.start, err)
		}
	default:
		for p.pos < len(p.src) && strings.IndexByte(",]} \t\r\n", p.src[p.pos]) < 0 {
			p.pos++
		}
		switch word := string(p.src[n.start:p.pos]); word {
		case "null":
			n.kind = 'n'
		case "true", "false":
			n.kind = 't'
		default:
			if !json.Valid([]byte(word)) {
				return nil, fmt.Errorf("byte %d: unexpected %q", n.start, word)
			}
			n.kind = '0'
		}
	}
	n.end = p.pos
	return n, nil
}
