package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

// A JSON document is an *object, a []any, or a leaf with its text. Keys keep
// their order, and a repeated key is an error.
type object struct {
	keys    []string
	members map[string]any
}

type leaf string

// absent stands for a value that a recording does not have.
const absent = leaf("(absent)")

func decode(data []byte) (any, error) {
	if !utf8.Valid(data) {
		return nil, errors.New("not UTF-8")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	value, err := decodeValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); err != io.EOF {
		return nil, errors.New("data after the JSON value")
	}
	return value, nil
}

func decodeValue(decoder *json.Decoder) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, err
	}
	switch token := token.(type) {
	case string:
		return leaf(strconv.Quote(token)), nil
	case json.Delim:
		if token == '[' {
			list := []any{}
			for decoder.More() {
				item, err := decodeValue(decoder)
				if err != nil {
					return nil, err
				}
				list = append(list, item)
			}
			_, err = decoder.Token()
			return list, err
		}
		o := &object{members: map[string]any{}}
		for decoder.More() {
			token, err := decoder.Token()
			if err != nil {
				return nil, err
			}
			key, _ := token.(string)
			if _, repeated := o.members[key]; repeated {
				return nil, fmt.Errorf("repeated key %q", key)
			}
			value, err := decodeValue(decoder)
			if err != nil {
				return nil, err
			}
			o.keys, o.members[key] = append(o.keys, key), value
		}
		_, err = decoder.Token()
		return o, err
	case nil:
		return leaf("null"), nil
	default:
		return leaf(fmt.Sprint(token)), nil
	}
}

// at gives the member at the end of the keys, or absent.
func at(value any, keys ...string) any {
	for _, key := range keys {
		o, ok := value.(*object)
		if !ok {
			return absent
		}
		if value, ok = o.members[key]; !ok {
			return absent
		}
	}
	return value
}

func text(value any) string {
	var out strings.Builder
	var write func(any)
	write = func(value any) {
		switch value := value.(type) {
		case leaf:
			out.WriteString(string(value))
		case []any:
			out.WriteByte('[')
			for i, item := range value {
				if i > 0 {
					out.WriteByte(',')
				}
				write(item)
			}
			out.WriteByte(']')
		case *object:
			out.WriteByte('{')
			for i, key := range value.keys {
				if i > 0 {
					out.WriteByte(',')
				}
				out.WriteString(strconv.Quote(key) + ":")
				write(value.members[key])
			}
			out.WriteByte('}')
		}
	}
	write(value)
	return out.String()
}

// plain gives the content of a string leaf.
func plain(value any) string {
	content, err := strconv.Unquote(text(value))
	if err != nil {
		return ""
	}
	return content
}

func (o *object) drop(key string) {
	delete(o.members, key)
	o.keys = slices.DeleteFunc(o.keys, func(known string) bool { return known == key })
}

// recording is one vector as one run showed it.
type recording struct {
	lines       []recordedLine
	stores      []*object // Family to records, one for each dump.
	controllers int
	batches     int
}

type recordedLine struct {
	kind, label string
	doc         *object
	replayed    string // A long jump that did not batch: how long it was, and why.
}

func (r *recording) end() *object { return r.lines[len(r.lines)-1].doc }

// readRecording also checks that nothing is missing inside the file.
func readRecording(dir, id string) (*recording, error) {
	data, err := os.ReadFile(filepath.Join(dir, id+".jsonl"))
	if err != nil {
		return nil, err
	}
	return parseRecording(id, data)
}

func parseRecording(id string, data []byte) (*recording, error) {
	if len(data) == 0 {
		return nil, errors.New("empty recording")
	}
	if data[len(data)-1] != '\n' {
		return nil, errors.New("the last line is cut off")
	}
	r, seen, number := &recording{}, map[string]int{}, 0
	for raw := range bytes.Lines(data) {
		number++
		value, err := decode(raw)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", number, err)
		}
		doc, ok := value.(*object)
		if !ok {
			return nil, fmt.Errorf("line %d: not a JSON object", number)
		}
		line := recordedLine{kind: plain(at(doc, "kind")), doc: doc}
		line.label = line.kind
		switch line.kind {
		case "vector":
			if number != 1 || at(doc, "schema_version") != leaf("1") || plain(at(doc, "id")) != id {
				err = errors.New("not the one start of this vector")
			}
		case "step":
			line.label += " " + plain(at(doc, "pointer"))
		case "controller":
			r.controllers++
			line.label += fmt.Sprintf(" %d", r.controllers)
			if log, _ := at(doc, "log").([]any); at(doc, "start") != leaf(strconv.Itoa(r.controllers)) || len(log) == 0 {
				err = errors.New("wrong start number or empty log")
			} else {
				err = r.addStore(doc)
			}
		case "store_at_end":
			err = r.addStore(doc)
		case "jump", "wait":
			line.label += " in " + plain(at(doc, "pointer"))
			if line.kind == "jump" {
				line.replayed, err = r.addJump(doc)
			}
		case "end":
			if at(doc, "complete") != leaf("true") || text(at(doc, "problems")) != "[]" {
				err = errors.New("the recording is not complete")
			} else if at(doc, "lines") != leaf(strconv.Itoa(number)) {
				err = fmt.Errorf("%s lines expected, %d found", text(at(doc, "lines")), number)
			}
		default:
			err = errors.New("unknown kind of line")
		}
		if number == 1 && line.kind != "vector" {
			err = errors.New("the first line is not the start of the vector")
		}
		if err != nil {
			return nil, fmt.Errorf("line %d (%s): %w", number, line.label, err)
		}
		// A step can run more than once under one pointer.
		if seen[line.label]++; seen[line.label] > 1 {
			line.label += fmt.Sprintf(" #%d", seen[line.label])
		}
		r.lines = append(r.lines, line)
	}
	// The end counts the lines, so no line can follow it.
	for _, kind := range []string{"store_at_end", "end"} {
		if seen[kind] != 1 {
			return nil, fmt.Errorf("%d lines of kind %s, want 1", seen[kind], kind)
		}
	}
	if !slices.ContainsFunc(r.lines, func(line recordedLine) bool { return line.kind == "step" }) {
		return nil, errors.New("no step")
	}
	return r, nil
}

const longJump = 1000 // Beats. A vector on the batch list must batch such a jump.

// addJump takes the path out of the line. The batch list decides about it.
func (r *recording) addJump(doc *object) (replayed string, err error) {
	beats, ok := at(doc, "beats").([]any)
	if !ok {
		return "", errors.New("no list of beats")
	}
	switch plain(at(doc, "path")) {
	case "batch":
		r.batches++
	case "replay":
		if len(beats) >= longJump {
			replayed = fmt.Sprintf("a jump of %d beats replayed: %s", len(beats), plain(at(doc, "reason")))
		}
	default:
		return "", fmt.Errorf("unknown path %s", text(at(doc, "path")))
	}
	doc.drop("path")
	doc.drop("reason")
	return replayed, nil
}

// addStore checks a dump and groups its records by family, so that a missing
// record moves only its own family.
func (r *recording) addStore(doc *object) error {
	store, ok := at(doc, "store").(*object)
	if !ok {
		return errors.New("no store dump")
	}
	if text(store) == `{"absent":true}` {
		return nil
	}
	records, _ := at(store, "records").([]any)
	if at(store, "error") != leaf("null") || len(records) == 0 {
		return errors.New("empty or failed store dump")
	}
	families := &object{members: map[string]any{}}
	for _, record := range records {
		family := plain(at(record, "family"))
		if key, _ := at(record, "key").([]any); family == "" || len(key) == 0 || at(record, "value") == any(absent) {
			return errors.New("a store record without family, key or value")
		}
		list, known := families.members[family].([]any)
		if !known {
			families.keys = append(families.keys, family)
		}
		families.members[family] = append(list, record)
	}
	store.members["records"] = families
	r.stores = append(r.stores, families)
	return nil
}

func records(store *object, family string) []any {
	list, _ := at(store, family).([]any)
	return list
}

// alert is one alert message, with what decides its place in a commit.
type alert struct {
	message  string
	sequence leaf
	order    string // Rule, role of the recipient and own time. Empty if the time is not known.
}

// alerts groups the alerts by commit and subject, in the order of the numbers.
func (r *recording) alerts() map[string]map[string][]alert {
	commits, known := map[string]map[string][]alert{}, map[string]bool{}
	for _, store := range r.stores {
		for _, record := range records(store, "messaging/messages") {
			message := at(record, "value", "json")
			sequence, _ := at(message, "sequence").(leaf)
			event, ok := at(message, "alert").(*object)
			if id := text(at(message, "id")); ok && !known[id] {
				known[id] = true
				subject, own := r.ownTime(event, id)
				a := alert{message: id, sequence: sequence}
				if own != "" {
					a.order = text(at(event, "rule")) + text(at(event, "recipient_role")) + own
				}
				commit := text(at(message, "generation"))
				if commits[commit] == nil {
					commits[commit] = map[string][]alert{}
				}
				commits[commit][subject] = append(commits[commit][subject], a)
			}
		}
	}
	for _, subjects := range commits {
		for _, list := range subjects {
			slices.SortFunc(list, func(a, b alert) int { return compareKeys(a.sequence, b.sequence) })
		}
	}
	return commits
}

// ownTime finds the time by which the product orders an alert. A commitment
// shows it only while the alert is its latest one. Without a time there is no tie.
func (r *recording) ownTime(event *object, message string) (subject, own string) {
	var times []any
	if session := at(event, "session"); session != any(absent) {
		subject, times = text(session), []any{at(event, "away", "since")}
	}
	for _, store := range r.stores {
		if delivery := at(event, "delivery"); delivery != any(absent) {
			subject = text(delivery)
			for _, record := range records(store, "manager/alerts") {
				if raised := at(record, "value", "json"); text(at(raised, "message")) == message {
					times = []any{at(raised, "raised_at")}
				}
			}
		}
		if commitment := at(event, "commitment"); commitment != any(absent) {
			subject = text(commitment)
			for _, record := range records(store, "manager/commitments") {
				ladder := at(record, "value", "json", "ladder")
				if text(at(ladder, "lead_alert", "message")) == message || text(at(ladder, "owner_prompt")) == message {
					times = []any{at(ladder, "entered_at"), at(ladder, "due_at")}
				}
			}
		}
	}
	if subject == "" {
		return message, ""
	}
	for _, time := range times {
		if !strings.HasPrefix(plain(time), "<time:") {
			return subject, ""
		}
		own += text(time)
	}
	return subject, own
}

func sequences(alerts []alert) (list []leaf) {
	for _, a := range alerts {
		list = append(list, a.sequence)
	}
	return list
}

func tied(a, b []alert) bool {
	return slices.EqualFunc(a, b, func(a, b alert) bool { return a.order != "" && a.order == b.order })
}

// exchangeTies gives r the numbers of the reference where chance decided them:
// two subjects of one commit whose alerts agree in class, rule and time. The
// class follows from the rule. It exchanges numbers and drops nothing, so the
// comparison still sees every record. It returns the number of moved alerts.
func (r *recording) exchangeTies(reference *recording) int {
	wanted, moved := reference.alerts(), map[string][2]leaf{}
	for commit, subjects := range r.alerts() {
		for subject, have := range subjects {
			want := wanted[commit][subject]
			if slices.Equal(sequences(want), sequences(have)) {
				continue
			}
			// The reference decides what ties. If r has another rule or time, the
			// records show it.
			for _, place := range wanted[commit] {
				if tied(want, place) && slices.Equal(sequences(place), sequences(have)) {
					for i, a := range have {
						moved[a.message] = [2]leaf{a.sequence, want[i].sequence}
					}
				}
			}
		}
	}
	if len(moved) == 0 {
		return 0
	}
	// A number that already is the wanted one was wrong, and must stay wrong.
	renumber := func(message string, number any) any {
		pair, ok := moved[message]
		switch {
		case ok && number == any(pair[0]):
			return pair[1]
		case ok && number == any(pair[1]):
			return pair[0]
		}
		return number
	}
	for _, store := range r.stores {
		messages := map[string]string{}
		for _, record := range records(store, "messaging/deliveries") {
			delivery := at(record, "value", "json")
			messages[text(at(delivery, "id"))] = text(at(delivery, "message", "id"))
		}
		for _, record := range records(store, "messaging/messages") {
			key := at(record, "key").([]any)
			key[0] = renumber(text(at(record, "value", "json", "id")), key[0])
		}
		for _, record := range records(store, "messaging/inbox") {
			if key := at(record, "key").([]any); len(key) == 3 {
				key[1] = renumber(messages[text(key[2])], key[1])
			}
		}
		for _, record := range records(store, "messaging/message_ids") {
			if entry, _ := at(record, "value", "json").(*object); entry != nil && entry.members["target"] != nil {
				entry.members["target"] = renumber(text(at(record, "key").([]any)[0]), entry.members["target"])
			}
		}
	}
	// Everywhere else the number stands beside the ID of its message.
	var walk func(any)
	walk = func(value any) {
		switch value := value.(type) {
		case []any:
			for _, item := range value {
				walk(item)
			}
		case *object:
			if number, ok := value.members["sequence"].(leaf); ok {
				value.members["sequence"] = renumber(text(at(value, "id")), number)
			}
			for _, key := range value.keys {
				walk(value.members[key])
			}
		}
	}
	for _, line := range r.lines {
		walk(line.doc)
	}
	return len(moved)
}

// sortNumbered orders the two families whose keys hold the numbers. The order
// in the file only repeats the keys, and these are compared.
func (r *recording) sortNumbered() {
	for _, store := range r.stores {
		for _, family := range []string{"messaging/messages", "messaging/inbox"} {
			slices.SortStableFunc(records(store, family), func(a, b any) int {
				return slices.CompareFunc(at(a, "key").([]any), at(b, "key").([]any), compareKeys)
			})
		}
	}
}

func compareKeys[T any](a, b T) int {
	numberA, errA := strconv.ParseUint(text(a), 10, 64)
	numberB, errB := strconv.ParseUint(text(b), 10, 64)
	if errA == nil && errB == nil {
		return cmp.Compare(numberA, numberB)
	}
	return strings.Compare(text(a), text(b))
}

// form says how the values of a noise rule look. A measured value is real time.
// It differs in every run, so two equal references do not make it exact. Any
// other noise is excused only where the two references differ.
type form struct {
	pattern  *regexp.Regexp // Nil: the same values were excused elsewhere.
	measured bool
}

var forms = map[string]form{
	"milliseconds":           {regexp.MustCompile(`^\d+(\.\d+)?$`), true},
	"milliseconds or absent": {regexp.MustCompile(`^(\d+(\.\d+)?|\(absent\))$`), true}, // The log leaves out a zero.
	"http date":              {regexp.MustCompile(`^"<time:-?\d+/http>"$`), true},
	"setup time":             {regexp.MustCompile(`^"<time:\d{1,4}>"$`), true}, // Under 10 seconds.
	"sha256":                 {regexp.MustCompile(`^"[0-9a-f]{64}"$`), false},
	"repeat":                 {nil, false},
}

type noiseRule struct {
	Fields []string          `json:"fields"`
	When   map[string]string `json:"when"` // Members that the store record must have.
	Form   string            `json:"form"`
	Reason string            `json:"reason"`
	Vector string            `json:"vector"` // Shows the noise.

	active bool // The vector belongs to this comparison.
	proven []int
	used   []int
}

func (n *noiseRule) check() error {
	if _, ok := forms[n.Form]; !ok {
		return fmt.Errorf("unknown form %q", n.Form)
	}
	if len(n.Fields) == 0 || strings.TrimSpace(n.Reason) == "" || n.Vector == "" {
		return errors.New("fields, reason and vector are required")
	}
	for i, field := range n.Fields {
		parts := strings.Split(field, "/")
		if strings.ContainsAny(field, `[]?\`) || len(parts) < 2 || parts[0] == "*" || parts[len(parts)-1] == "*" ||
			slices.Contains(n.Fields[:i], field) || slices.ContainsFunc(parts, func(part string) bool { return part == "" || part != "*" && strings.Contains(part, "*") }) {
			return fmt.Errorf("field %q: a star stands for one inner part, and the last part is a name", field)
		}
		if n.Form == "milliseconds or absent" && !strings.HasPrefix(field, "controller/log/") {
			return fmt.Errorf("field %q: only a log line may leave out a value", field)
		}
		if len(n.When) != 0 && !strings.Contains(field, "/store/records/") {
			return fmt.Errorf("field %q: \"when\" needs a store record", field)
		}
	}
	n.proven, n.used = make([]int, len(n.Fields)), make([]int, len(n.Fields))
	return nil
}

// result counts the observations of one vector.
type result struct {
	id                                                    string
	total, equal, measured, noise, undecidable, different int
	batches, ties                                         int
	mustBatch, weak                                       bool
	differences                                           []finding // The first one of each part.
	open                                                  []finding // Undecidable, one for each field.
}

type finding struct {
	part, place, detail string
	count               int
}

func (r *result) passed() bool {
	return r.different == 0 && (r.undecidable == 0 || !r.mustBatch && r.batches == 0)
}

func addFinding(list []finding, part, place, detail string) []finding {
	for i := range list {
		if list[i].part == part {
			list[i].count++
			return list
		}
	}
	return append(list, finding{part, place, detail, 1})
}

func (r *result) differ(part, place, detail string) {
	r.total++
	r.different++
	r.differences = addFinding(r.differences, part, place, detail)
}

type comparison struct {
	*result
	rules   []*noiseRule
	line    recordedLine
	record  [3]any // The store record around the current value.
	excused map[[3]string]bool
}

var runNames = [3]string{"reference 1", "reference 2", "candidate"}

// compare takes the two references and the candidate, in this order.
func compare(id string, runs [3]*recording, mustBatch bool, rules []*noiseRule) *result {
	c := &comparison{result: &result{id: id, mustBatch: mustBatch, batches: runs[2].batches}, rules: rules, excused: map[[3]string]bool{}}
	// Without a controller and a store only the steps are left as evidence.
	c.weak = !slices.ContainsFunc(runs[:], func(r *recording) bool { return r.controllers != 0 || len(r.stores) != 0 })
	c.paths(runs)
	c.inventory(runs)
	for _, r := range runs[1:] {
		c.ties += r.exchangeTies(runs[0])
	}
	for _, r := range runs {
		r.sortNumbered()
	}
	// Labels are unique. A line that one run lacks already failed the inventory,
	// and the lines that all have can still show where the difference began.
	for _, line := range runs[0].lines {
		docs := [3]any{line.doc}
		for i, r := range runs[1:] {
			if n := slices.IndexFunc(r.lines, func(other recordedLine) bool { return other.label == line.label }); n >= 0 {
				docs[i+1] = r.lines[n].doc
			}
		}
		if docs[1] != nil && docs[2] != nil {
			c.line = line
			c.walk("", docs)
		}
	}
	for i, r := range runs[:2] {
		if outcome := text(at(r.end(), "outcome")); outcome != `"passed"` {
			c.differ("reference", runNames[i], "the reference did not pass: "+outcome)
		}
	}
	return c.result
}

func (c *comparison) paths(runs [3]*recording) {
	for i, r := range runs[:2] {
		if r.batches != 0 {
			c.differ("paths", runNames[i], "a reference must only replay")
		}
	}
	switch {
	case c.mustBatch && c.batches == 0:
		c.differ("paths", runNames[2], "no batch, but the vector is on the batch list")
	case !c.mustBatch && c.batches != 0:
		c.differ("paths", runNames[2], fmt.Sprintf("%d batches, but the vector is not on the batch list", c.batches))
	}
	for _, line := range runs[2].lines {
		if c.mustBatch && line.replayed != "" { // Each has its own reason, so none is left out.
			c.total++
			c.different++
			c.differences = append(c.differences, finding{"paths", line.label, line.replayed, 1})
		}
	}
}

// inventory compares steps, starts, dumps, jumps and waits before any value.
func (c *comparison) inventory(runs [3]*recording) {
	labels := func(r *recording) (list []string) {
		for _, line := range r.lines {
			list = append(list, line.label)
		}
		return list
	}
	want := labels(runs[0])
	for i, r := range runs[1:] {
		have, n := labels(r), 0
		if slices.Equal(want, have) {
			continue
		}
		for n < len(want) && n < len(have) && want[n] == have[n] {
			n++
		}
		// Both lists end with the same line, so there is one at n in each.
		place, detail := want[n], "missing in "+runNames[i+1]
		if slices.Contains(have, want[n]) {
			place, detail = have[n], "added or moved in "+runNames[i+1]
		}
		if outcome := text(at(r.end(), "outcome")); outcome != `"passed"` {
			detail += fmt.Sprintf("; it ended with %s at %s: %s", outcome, text(at(r.end(), "failing_step")), text(at(r.end(), "reason")))
		}
		c.differ("inventory", place, detail)
	}
}

// walk goes through three documents at once down to the single observations.
func (c *comparison) walk(place string, v [3]any) {
	objects, lists := [3]*object{}, [3][]any{}
	allObjects, allLists := true, true
	for i := range v {
		var ok bool
		objects[i], ok = v[i].(*object)
		allObjects = allObjects && ok
		lists[i], ok = v[i].([]any)
		allLists = allLists && ok
	}
	switch {
	case allObjects:
		if objects[0].members["family"] != nil && objects[0].members["key"] != nil {
			for i := range v {
				c.record[i] = at(v[i], "value", "json")
			}
		}
		var keys []string
		for _, o := range objects {
			for _, key := range o.keys {
				if !slices.Contains(keys, key) {
					keys = append(keys, key)
				}
			}
		}
		var order [3]any
		for i, o := range objects {
			var common []string
			for _, key := range o.keys {
				if objects[0].members[key] != nil && objects[1].members[key] != nil && objects[2].members[key] != nil {
					common = append(common, key)
				}
			}
			order[i] = leaf(strings.Join(common, " "))
		}
		if order[0] != order[1] || order[0] != order[2] {
			c.judge(place+"/(order of members)", order)
		}
		for _, key := range keys {
			c.walk(place+"/"+key, [3]any{at(v[0], key), at(v[1], key), at(v[2], key)})
		}
	case allLists:
		for i := range max(len(lists[0]), len(lists[1]), len(lists[2])) {
			item := [3]any{absent, absent, absent}
			for run, list := range lists {
				if i < len(list) {
					item[run] = list[i]
				}
			}
			c.walk(place+"/"+strconv.Itoa(i), item)
		}
	default:
		c.judge(place, v)
	}
}

// allows says whether a rule may excuse this field. In a vector that batches,
// none excuses a log line, a counter or an answer. A deletion moves records or
// makes them absent, which no form of a store field covers. An answer can hold
// a hash of random IDs, which is never the same twice. Only a status answer
// must be the same even there.
func (c *comparison) allows(form, field string) bool {
	if !c.mustBatch || strings.HasPrefix(field, "step/answer/headers/Date/") {
		return true
	}
	if duration, _ := path.Match("controller/log/*/duration_ms", field); duration {
		return true
	}
	if strings.HasPrefix(field, "step/answer/") {
		answer := at(c.line.doc, "answer")
		operation := plain(at(answer, "body", "json", "operation")) + plain(at(answer, "stdout", "json", "operation"))
		return form == "sha256" && operation != "" && !strings.HasSuffix(operation, ".status")
	}
	return !strings.HasPrefix(field, "controller/log/") && !strings.Contains(field, "/store/counters_carry/") &&
		!strings.Contains(field, "/store/records/status/counters/")
}

// judge gives one observation its class.
func (c *comparison) judge(place string, v [3]any) {
	values := [3]string{text(v[0]), text(v[1]), text(v[2])}
	noisy := values[0] != values[1]
	if c.line.kind+place == "wait/slept_ms" && hardlySlept(values) {
		c.differ(c.line.kind, c.line.label+": "+place, "the candidate slept less than half of the shorter reference: "+showValues(values))
		return
	}
	if !noisy && values[0] == values[2] {
		c.total++
		c.equal++
		return
	}
	field, part := c.line.kind+place, c.line.kind
	if strings.HasPrefix(place, "/log/") {
		part += " log"
	} else if family, ok := strings.CutPrefix(place, "/store/records/"); ok {
		names := strings.SplitN(family, "/", 3)
		part += " store " + strings.Join(names[:min(2, len(names))], "/")
	}
	if measured, ok := c.excuse(field, values, noisy); ok {
		c.total++
		if measured {
			c.measured++
		} else {
			c.noise++
			c.excused[values] = true
		}
		return
	}
	where, detail := c.line.label+": "+place, showValues(values)
	switch {
	case !noisy:
		c.differ(part, where, detail)
	case field == "wait/asked_ms":
		c.differ(part, where, "every wait must ask for the same time: "+detail)
	case shape(v[2]) != shape(v[0]) && shape(v[2]) != shape(v[1]):
		c.differ(part, where, "unlike both references: "+detail)
	default:
		c.total++
		c.undecidable++
		c.open = addFinding(c.open, numbers.ReplaceAllString(field, "/*"), where, detail)
	}
}

// hardlySlept sees a wait that became shorter, which no noise rule may excuse.
func hardlySlept(values [3]string) bool {
	var slept [3]float64
	for i, value := range values {
		var err error
		if slept[i], err = strconv.ParseFloat(value, 64); err != nil {
			return false // Then it is no time, and the ordinary comparison judges it.
		}
	}
	shorter := min(slept[0], slept[1])
	return shorter >= 1 && slept[2] < shorter/2 // Below a millisecond there was no pause, only the clock's own time.
}

var numbers = regexp.MustCompile(`/\d+\b`)

// shape is the kind of a value: nothing, null, a number, a text and so on.
func shape(value any) string {
	first := text(value)[:1]
	if first >= "0" && first <= "9" || first == "-" {
		return "number"
	}
	return first
}

// excuse looks for a rule that covers the values of all three runs.
func (c *comparison) excuse(field string, values [3]string, noisy bool) (measured, ok bool) {
	for _, r := range c.rules {
		if !r.active || !c.allows(r.Form, field) {
			continue
		}
		for i, pattern := range r.Fields {
			if fits, _ := path.Match(pattern, field); !fits || !c.recordHas(r.When) {
				continue
			}
			f := forms[r.Form]
			switch {
			case f.pattern == nil && !c.excused[values]:
				continue
			case f.pattern != nil && slices.ContainsFunc(values[:], func(value string) bool { return !f.pattern.MatchString(value) }):
				continue
			}
			r.used[i]++
			if noisy {
				r.proven[i]++
			}
			if f.measured || noisy {
				return f.measured, true
			}
		}
	}
	return false, false
}

func (c *comparison) recordHas(when map[string]string) bool {
	for key, want := range when {
		for _, record := range c.record {
			if plain(at(record, strings.Split(key, "/")...)) != want {
				return false
			}
		}
	}
	return true
}

// ruleErrors names the rules that the two references do not prove.
func ruleErrors(rules []*noiseRule) (list []string) {
	for i, r := range rules {
		for n, field := range r.Fields {
			switch {
			case !r.active || r.proven[n] != 0:
			case r.used[n] != 0:
				list = append(list, fmt.Sprintf("noise rule %d, field %s: fits only a difference of the candidate", i+1, field))
			default:
				list = append(list, fmt.Sprintf("noise rule %d, field %s: matches nothing", i+1, field))
			}
		}
	}
	return list
}

// showValues prints the values around their first difference.
func showValues(values [3]string) string {
	for i := range values {
		values[i] = hide(values[i])
	}
	from := 0
	for from < len(values[0]) && strings.HasPrefix(values[1], values[0][:from+1]) && strings.HasPrefix(values[2], values[0][:from+1]) {
		from++
	}
	out := make([]string, len(values))
	for i, value := range values {
		out[i] = fmt.Sprintf("%s %s", runNames[i], around(value, from))
	}
	return strings.Join(out, " | ")
}
