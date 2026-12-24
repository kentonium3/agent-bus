package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// noise is what two unchanged runs never share.
type noise struct{ duration, elapsed, date, setup, sha string }

var runNoise = [3]noise{
	{`,"duration_ms":1`, "61.7", "-363", "59", strings.Repeat("a1", 32)},
	{``, "64.5", "-364", "62", strings.Repeat("b2", 32)},
	{`,"duration_ms":2`, "58", "10637", "56", strings.Repeat("c3", 32)},
}

func stored(family, key, value string) string {
	return fmt.Sprintf(`{"family":%q,"key":%s,"value":{"json":%s,"newline":false}}`, family, key, value)
}

// alertRecords are the records of one alert: message, ID, delivery and inbox.
func alertRecords(n, sequence int, commit, to, event string) (message, id, delivery, inbox string) {
	message = stored("messaging/messages", fmt.Sprintf("[%d]", sequence), fmt.Sprintf(`{"alert":%s,"generation":%s,"id":"<message:%d>","sequence":%d,"to":[%q]}`, event, commit, n, sequence, to))
	id = stored("messaging/message_ids", fmt.Sprintf(`["<message:%d>"]`, n), fmt.Sprintf(`{"target":%d}`, sequence))
	delivery = stored("messaging/deliveries", fmt.Sprintf(`["<delivery:%d>"]`, n), fmt.Sprintf(`{"id":"<delivery:%d>","message":{"id":"<message:%d>","sequence":%d},"recipient":%q}`, n, n, sequence, to))
	inbox = stored("messaging/inbox", fmt.Sprintf(`[%q,%d,"<delivery:%d>"]`, to, sequence, n), `{"schema_version":1}`)
	return message, id, delivery, inbox
}

// The commitments 1 and 2 turn quiet at the same time, so their numbers 3 and 4
// are chance. Message 3 and 4 tell two sessions about one delivery. Message 5
// is another rule in the commit of the first two.
var quietOrder, otherOrder = [5]int{3, 4, 1, 2, 5}, [5]int{4, 3, 1, 2, 5}

func dump(n noise, order [5]int) string {
	quiet := func(commitment int) string {
		return fmt.Sprintf(`{"commitment":"<commitment:%d>","recipient_role":"lead","rule":"commitment_quiet"}`, commitment)
	}
	inactive := `{"delivery":"<delivery:9>","rule":"inactive"}`
	events := []struct{ commit, to, event string }{
		{"9", "<session:1>", quiet(1)}, {"9", "<session:1>", quiet(2)}, {"7", "<session:2>", inactive}, {"7", "<session:1>", inactive},
		{"9", "<session:1>", `{"away":{"since":"<time:90000>"},"rule":"session_away","session":"<session:2>"}`},
	}
	var messages, ids, deliveries, inbox []string
	for i, e := range events {
		m, id, d, in := alertRecords(i+1, order[i], e.commit, e.to, e.event)
		messages, ids, deliveries, inbox = append(messages, m), append(ids, id), append(deliveries, d), append(inbox, in)
	}
	list := []string{
		stored("identity/credentials", `["<credential:1>"]`, fmt.Sprintf(`{"created_at":"<time:%s>","last_change":{"name":"controller.configure"}}`, n.setup)),
		stored("identity/credentials", `["<credential:2>"]`, `{"created_at":"<time:70>","last_change":{"name":"identity.register"}}`),
		stored("manager/alerts", `["inactive","<delivery:9>",1]`, `{"message":"<message:4>","raised_at":"<time:80000>","rule":"inactive"}`),
	}
	for i := 1; i <= 2; i++ {
		list = append(list, stored("manager/commitments", fmt.Sprintf(`["p","<commitment:%d>"]`, i),
			fmt.Sprintf(`{"ladder":{"due_at":"<time:90000>","entered_at":"<time:90037>","lead_alert":{"message":"<message:%d>"},"owner_prompt":null}}`, i)))
	}
	list = append(append(append(append(list, deliveries...), inbox...), ids...), messages...)
	list = append(list, stored("status/counters", `["codes.ok"]`, `{"value":3336}`),
		stored("status/observations", `["<session:2>","wake_readiness"]`, fmt.Sprintf(`{"content_sha256":%q,"value":"ready"}`, n.sha)),
		stored("storage/retry_keys", `["<receipt:1>"]`, `{"last_change":{"actor":"<session:1>"},"operation":"session.refresh"}`),
		stored("storage/retry_keys", `["<receipt:2>"]`, `{"last_change":{"actor":"<session:2>"},"operation":"session.refresh"}`))
	return fmt.Sprintf(`"store":{"counters_carry":{"json":{"counts":{"codes.ok":1}}},"error":null,"records":[%s]}`, strings.Join(list, ","))
}

// vector writes a small recording. The last line still needs its count.
func vector(n noise, order [5]int) string {
	step := func(pointer, rest string) string {
		return fmt.Sprintf(`{"kind":"step","pointer":%q,"at_ms":5,"outcome":"passed"%s}`, pointer, rest)
	}
	return strings.Join([]string{
		`{"kind":"vector","schema_version":1,"id":"v"}`,
		step("fixture team /steps/0", ""),
		step("/vectors/0/steps/0", fmt.Sprintf(`,"bearer":"<bearer:lead>","answer":{"status":200,"headers":{"Date":["<time:%s/http>"]},"body":{"json":{"actor":"<session:1>","counters":7}}},"matcher":{"elapsed_ms":%s}`, n.date, n.elapsed)),
		step("/vectors/0/steps/1", ""),
		step("/vectors/0/steps/1/harness/args/steps/0", ""),
		fmt.Sprintf(`{"kind":"controller","start":1,"log":[{"at":"<time:2>","event":"start"},{"at":"<time:5>","event":"request"%s},{"at":"<time:6>","event":"retention_run","deleted":4}],%s}`, n.duration, dump(n, order)),
		fmt.Sprintf(`{"kind":"store_at_end",%s}`, dump(n, order)),
		`{"kind":"jump","pointer":"/vectors/0/steps/1","from_ms":5,"to_ms":90000,"beats":[{"actor":"lead","at_ms":30000},{"actor":"worker","at_ms":60000}],"path":"replay","reason":"short"}`,
		`{"kind":"wait","pointer":"/vectors/0/steps/1/harness/args/steps/0","asked_ms":2000,"slept_ms":0}`,
		fmt.Sprintf(`{"kind":"end","outcome":"passed","reason":"","problems":[],"complete":true,"unresolved":[{"value":%q,"place":"controller 1"}],"lines":LINES}`, n.sha),
	}, "\n") + "\n"
}

const testNoise = `{"schema_version":1,"rules":[
 {"fields":["controller/log/*/duration_ms"],"form":"milliseconds or absent","reason":"real time","vector":"v"},
 {"fields":["step/matcher/elapsed_ms"],"form":"milliseconds","reason":"real time","vector":"v"},
 {"fields":["step/answer/headers/Date/0"],"form":"http date","reason":"real clock","vector":"v"},
 {"fields":["controller/store/records/identity/credentials/*/value/json/created_at","store_at_end/store/records/identity/credentials/*/value/json/created_at"],
  "when":{"last_change/name":"controller.configure"},"form":"setup time","reason":"real clock","vector":"v"},
 {"fields":["controller/store/records/status/observations/*/value/json/content_sha256","store_at_end/store/records/status/observations/*/value/json/content_sha256"],
  "form":"sha256","reason":"covers a real time","vector":"v"},
 {"fields":["end/unresolved/*/value"],"form":"repeat","reason":"repeats the hashes","vector":"v"}]}`

type edit func(t *testing.T, text string) string

func replace(old, with string) edit {
	return func(t *testing.T, text string) string {
		t.Helper()
		if !strings.Contains(text, old) {
			t.Fatalf("the recording has no %s", old)
		}
		return strings.ReplaceAll(text, old, with)
	}
}

func first(old, with string) edit {
	return func(t *testing.T, text string) string {
		t.Helper()
		if !strings.Contains(text, old) {
			t.Fatalf("the recording has no %s", old)
		}
		return strings.Replace(text, old, with, 1)
	}
}

func edits(list ...edit) edit {
	return func(t *testing.T, text string) string {
		for _, change := range list {
			text = change(t, text)
		}
		return text
	}
}

// dropLine takes out the first line that holds the text.
func dropLine(part string) edit {
	return func(t *testing.T, text string) string {
		at := strings.Index(text, part)
		if at < 0 {
			t.Fatalf("no line with %s", part)
		}
		from, to := strings.LastIndexByte(text[:at], '\n')+1, at+strings.IndexByte(text[at:], '\n')+1
		return text[:from] + text[to:]
	}
}

// numbered runs a recording with another order of the alerts.
func numbered(order [5]int) edit {
	return func(_ *testing.T, text string) string {
		for i, n := range runNoise {
			if text == vector(n, quietOrder) {
				return vector(runNoise[i], order)
			}
		}
		panic("numbered must be the first change")
	}
}

type setupCase struct {
	edits     [3]edit
	batch     bool
	batchList string
	noise     string
	runJSON   [3]string
	files     func(dirs [3]string)
}

const wholeRun = `{"kind":"run","schema_version":1,"os":"linux","vectors":["v"],"complete":true,"incomplete":null}`

func diff(t *testing.T, s setupCase) (int, string) {
	t.Helper()
	root := t.TempDir()
	write := func(name, text string) string {
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		return file
	}
	var dirs [3]string
	for i := range dirs {
		text := vector(runNoise[i], quietOrder)
		if s.edits[i] != nil {
			text = s.edits[i](t, text)
		}
		text = strings.Replace(text, "LINES", fmt.Sprint(strings.Count(text, "\n")), 1)
		dirs[i] = filepath.Dir(write(fmt.Sprintf("%d/v.jsonl", i), text))
		inventory := wholeRun
		if s.runJSON[i] != "" {
			inventory = s.runJSON[i]
		}
		write(fmt.Sprintf("%d/run.json", i), inventory)
	}
	if s.files != nil {
		s.files(dirs)
	}
	batch, rules := s.batchList, testNoise
	if s.batch {
		batch = `"v"`
	}
	if s.noise != "" {
		rules = s.noise
	}
	expect := write("expect.json", fmt.Sprintf(`{"schema_version":1,"batch":[%s],"systems":{"linux":{"vectors":["v"],"excluded":["x"]},"darwin":{"vectors":["v","elsewhere"],"excluded":["nowhere"]}}}`, batch))
	var stdout, stderr bytes.Buffer
	code := run([]string{"--reference", dirs[0], "--reference", dirs[1], "--candidate", dirs[2], "--expect", expect, "--noise", write("noise.json", rules)}, &stdout, &stderr)
	return code, stdout.String() + stderr.String()
}

var batched = first(`"path":"replay","reason":"short"`, `"path":"batch"`)

func slept(ms string) edit { return first(`"slept_ms":0`, `"slept_ms":`+ms) }

// addJump adds a jump with this many beats, at the same place as the first one.
func addJump(beats int, path string) edit {
	list := strings.TrimSuffix(strings.Repeat(`{"actor":"lead","at_ms":1},`, beats), ",")
	return first(`{"kind":"wait"`, `{"kind":"jump","pointer":"/vectors/0/steps/1","beats":[`+list+`],`+path+"}\n"+`{"kind":"wait"`)
}

const sleptRule = `{"fields":["wait/slept_ms"],"form":"milliseconds","reason":"real time","vector":"v"}`

func withRule(rule string) string {
	return strings.Replace(testNoise, `"rules":[`, `"rules":[`+rule+",", 1)
}

// The mission must not shorten a wait. The real time varies, so half of the
// shorter reference is enough.
func TestCandidateMustSleep(t *testing.T) {
	for _, tt := range []struct {
		name  string
		slept [3]string
		code  int
	}{
		{"not at all", [3]string{"88000.5", "87000", "0"}, 1},
		{"less than half of the shorter one", [3]string{"88000", "2000", "999.9"}, 1},
		{"half of the shorter one", [3]string{"88000", "2000", "1000"}, 0},
		{"longer than both", [3]string{"1000", "2000", "88000"}, 0},
		{"no pause at all in any run", [3]string{"0.002", "0.001", "0"}, 0},
		{"equal references", [3]string{"2000", "2000", "999"}, 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := setupCase{noise: withRule(sleptRule)}
			if tt.slept[0] == tt.slept[1] {
				s.noise = "" // The rule would not be proven.
			}
			for i, ms := range tt.slept {
				s.edits[i] = slept(ms)
			}
			code, out := diff(t, s)
			if code != tt.code || code == 1 && !strings.Contains(out, "slept less than half of the shorter reference") {
				t.Errorf("exit %d, want %d\n%s", code, tt.code, out)
			}
		})
	}
}

// A vector on the batch list must batch every long jump, not only one of them.
func TestLongJumpsMustBatch(t *testing.T) {
	replay, batch := `"path":"replay","reason":"no marker"`, `"path":"batch"`
	for _, tt := range []struct {
		name  string
		beats int
		path  string
		code  int
		want  string
	}{
		{"long jump replayed", 1000, replay, 1, "jump in /vectors/0/steps/1 #2\n  a jump of 1000 beats replayed: no marker"},
		{"long jump batched", 1000, batch, 0, "verdict: EQUAL"},
		{"short jump replayed", 999, replay, 0, "verdict: EQUAL"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			reference := addJump(tt.beats, replay)
			code, out := diff(t, setupCase{batch: true, edits: [3]edit{reference, reference, edits(batched, addJump(tt.beats, tt.path))}})
			if code != tt.code || !strings.Contains(out, tt.want) {
				t.Errorf("exit %d, want %d and %q\n%s", code, tt.code, tt.want, out)
			}
		})
	}
	// Each one is printed, not only the first.
	two := edits(addJump(1000, replay), addJump(1200, replay))
	if code, out := diff(t, setupCase{batch: true, edits: [3]edit{two, two, edits(batched, two)}}); code != 1 ||
		!strings.Contains(out, "a jump of 1000 beats replayed") || !strings.Contains(out, "a jump of 1200 beats replayed") {
		t.Errorf("exit %d\n%s", code, out)
	}
	// Any other vector may replay a long jump, as today.
	if code, out := diff(t, setupCase{edits: [3]edit{two, two, two}}); code != 0 {
		t.Errorf("exit %d\n%s", code, out)
	}
}

func TestEqualRuns(t *testing.T) {
	for name, s := range map[string]setupCase{
		"unchanged":                        {},
		"tie in the candidate":             {edits: [3]edit{2: numbered(otherOrder)}},
		"tie in a reference":               {edits: [3]edit{1: numbered(otherOrder)}},
		"tie in both":                      {edits: [3]edit{1: numbered(otherOrder), 2: numbered(otherOrder)}},
		"batch":                            {batch: true, edits: [3]edit{2: batched}},
		"batch with a tie":                 {batch: true, edits: [3]edit{2: edits(numbered(otherOrder), batched)}},
		"another reason for a replay":      {edits: [3]edit{2: first(`"reason":"short"`, `"reason":"no marker"`)}},
		"measured value equal by chance":   {edits: [3]edit{first(`"<time:6>","event"`, `"<time:6>","duration_ms":1,"event"`), nil, first(`"<time:2>"`, `"<time:2>","duration_ms":9`)}},
		"rule of a vector outside the run": {noise: strings.Replace(testNoise, `"rules":[`, `"rules":[{"fields":["wait/slept_ms"],"form":"milliseconds","reason":"r","vector":"elsewhere"},`, 1)},
	} {
		t.Run(name, func(t *testing.T) {
			if code, out := diff(t, s); code != 0 || !strings.Contains(out, "verdict: EQUAL") {
				t.Errorf("exit %d\n%s", code, out)
			}
		})
	}
}

// Each change alone must be found, at the right place.
func TestDifferentRuns(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change edit
		want   string
	}{
		{"log line missing", first(`,{"at":"<time:6>","event":"retention_run","deleted":4}`, ""), "controller 1: /log/2"},
		{"another deletion", first(`"deleted":4`, `"deleted":5`), "controller 1: /log/2/deleted"},
		{"beat 1 s late in the log", first(`"at":"<time:5>"`, `"at":"<time:1005>"`), "controller 1: /log/1/at"},
		{"beat 1 s late in the list", first(`"at_ms":60000`, `"at_ms":61000`), "jump in /vectors/0/steps/1: /beats/1/at_ms"},
		{"beat missing", first(`{"actor":"lead","at_ms":30000},`, ""), "jump in /vectors/0/steps/1: /beats/0/actor"},
		{"step missing", dropLine(`"pointer":"/vectors/0/steps/0"`), "step /vectors/0/steps/0\n  missing in candidate"},
		{"nested step missing", dropLine(`"pointer":"/vectors/0/steps/1/harness/args/steps/0"`), "step /vectors/0/steps/1/harness/args/steps/0\n  missing in candidate"},
		{"step added", first(`{"kind":"controller"`, `{"kind":"step","pointer":"/vectors/0/steps/1"}`+"\n"+`{"kind":"controller"`), "step /vectors/0/steps/1 #2\n  added or moved in candidate"},
		{"jump missing", dropLine(`"kind":"jump"`), "jump in /vectors/0/steps/1\n  missing in candidate"},
		{"wait missing", dropLine(`"kind":"wait"`), "wait in /vectors/0/steps/1/harness/args/steps/0\n  missing in candidate"},
		{"controller missing", dropLine(`"kind":"controller"`), "controller 1\n  missing in candidate"},
		{"dump missing", replace(`"store":{"counters_carry"`, `"was":{"counters_carry"`), "line 6 (controller 1): no store dump"},
		{"dump empty", func(_ *testing.T, text string) string {
			at := strings.LastIndex(text, `"records":[`) + len(`"records":[`)
			return text[:at] + text[at+strings.Index(text[at:], "]}}\n"):]
		}, "line 7 (store_at_end): empty or failed store dump"},
		{"record without a key", first(`"key":["codes.ok"]`, `"key":[]`), "a store record without family, key or value"},
		{"log empty", first(`"log":[`, `"log":[],"was":[`), "wrong start number or empty log"},
		{"another start number", first(`"start":1`, `"start":2`), "wrong start number or empty log"},
		{"beats missing", first(`"beats"`, `"was"`), "no list of beats"},
		{"step exchanged", first(`"pointer":"/vectors/0/steps/0"`, `"pointer":"/vectors/0/steps/9"`), "inventory, 1 in this part"},
		{"no start", dropLine(`"kind":"vector"`), "the first line is not the start of the vector"},
		{"another format", first(`"schema_version":1,"id"`, `"schema_version":2,"id"`), "not the one start of this vector"},
		{"problem", first(`"problems":[]`, `"problems":["gap"]`), "the recording is not complete"},
		{"no step", func(t *testing.T, text string) string {
			for range 4 {
				text = dropLine(`"kind":"step"`)(t, text)
			}
			return text
		}, "candidate\n  no step"},
		{"not UTF-8", first(`"reason":""`, "\"reason\":\"\xff\""), "not UTF-8"},
		{"two values on a line", first(`"slept_ms":0}`, `"slept_ms":0} {}`), "data after the JSON value"},
		{"end dump missing", dropLine(`"kind":"store_at_end"`), "0 lines of kind store_at_end"},
		{"dump failed", first(`"error":null`, `"error":"cannot copy"`), "empty or failed store dump"},
		{"record missing", first(","+stored("storage/retry_keys", `["<receipt:2>"]`, `{"last_change":{"actor":"<session:2>"},"operation":"session.refresh"}`), ""), "controller 1: /store/records/storage/retry_keys/1"},
		{"credentials exchanged", replace(`"<bearer:lead>"`, `"<bearer:worker>"`), "step /vectors/0/steps/0: /bearer"},
		{"another actor's receipt", first(`{"last_change":{"actor":"<session:2>"},"operation"`, `{"last_change":{"actor":"<session:1>"},"operation"`), "controller 1: /store/records/storage/retry_keys/1/value/json/last_change/actor"},
		{"counter one higher", first(`"counts":{"codes.ok":1}`, `"counts":{"codes.ok":2}`), "controller 1: /store/counters_carry/json/counts/codes.ok"},
		{"stored counter", first(`"value":3336`, `"value":3337`), "controller 1: /store/records/status/counters/0/value/json/value"},
		{"alerts of two classes exchanged", numbered([5]int{5, 4, 1, 2, 3}), "/store/records/messaging/deliveries/0/value/json/message/sequence"},
		{"one alert to two recipients exchanged", numbered([5]int{3, 4, 2, 1, 5}), "/store/records/messaging/deliveries/2/value/json/message/sequence"},
		{"tie with another content", edits(numbered(otherOrder), first(`"id":"<message:2>","sequence":3,"to":["<session:1>"]`, `"id":"<message:2>","sequence":3,"to":["<session:2>"]`)), "/store/records/messaging/messages/3/value/json/to/0"},
		{"tie with a half exchange", edits(numbered(otherOrder), first(`["<session:1>",4,"<delivery:1>"]`, `["<session:1>",3,"<delivery:1>"]`)), "/store/records/messaging/inbox/"},
		{"log of a run that ended early", edits(dropLine(`"pointer":"/vectors/0/steps/1/harness/args/steps/0"`), first(`"deleted":4`, `"deleted":5`)), "controller 1: /log/2/deleted"},
		{"another failure at the same step", edits(first(`"outcome":"passed","reason":""`, `"outcome":"failed","reason":"status 409"`)), "end: /outcome"},
		{"order of members", first(`"at":"<time:2>","event":"start"`, `"event":"start","at":"<time:2>"`), "controller 1: /log/0/(order of members)"},
		{"another number of the same value", first(`"counters":7`, `"counters":7.0`), "step /vectors/0/steps/0: /answer/body/json/counters"},
		{"text instead of number", first(`"counters":7`, `"counters":"7"`), "step /vectors/0/steps/0: /answer/body/json/counters"},
		{"null instead of nothing", first(`"counters":7`, `"counters":7,"new":null`), "step /vectors/0/steps/0: /answer/body/json/new"},
		{"shorter wait", first(`"asked_ms":2000`, `"asked_ms":1000`), "wait in /vectors/0/steps/1/harness/args/steps/0: /asked_ms"},
		{"batch without permission", batched, "1 batches, but the vector is not on the batch list"},
		{"unknown path", first(`"path":"replay"`, `"path":"mixed"`), `unknown path "mixed"`},
		{"setup time of another record", first(`"<time:70>"`, `"<time:71>"`), "/store/records/identity/credentials/1/value/json/created_at"},
		{"setup time of 10 seconds", first(`"<time:56>"`, `"<time:10056>"`), "/store/records/identity/credentials/0/value/json/created_at"},
		{"setup time far away", first(`"<time:56>"`, `"<time:259200056>"`), "/store/records/identity/credentials/0/value/json/created_at"},
		{"measured time missing", first(`"elapsed_ms":58`, `"other":58`), "step /vectors/0/steps/0: /matcher/elapsed_ms"},
		{"hash missing", first(`"content_sha256":"`+runNoise[2].sha+`",`, ""), "/store/records/status/observations/0/value/json/content_sha256"},
		{"unresolved value that repeats nothing", first(`"unresolved":[{"value":"`+runNoise[2].sha, `"unresolved":[{"value":"`+strings.Repeat("d4", 32)), "end: /unresolved/0/value"},
		{"empty file", func(*testing.T, string) string { return "" }, "empty recording"},
		{"cut file", func(_ *testing.T, text string) string { return strings.TrimSuffix(text, "\n") }, "the last line is cut off"},
		{"end missing", dropLine(`"kind":"end"`), "0 lines of kind end"},
		{"wrong count of lines", first("LINES", "9"), "9 lines expected, 10 found"},
		{"not complete", first(`"complete":true`, `"complete":false`), "the recording is not complete"},
		{"vector twice", first(`{"kind":"step"`, `{"kind":"vector","schema_version":1,"id":"v"}`+"\n"+`{"kind":"step"`), "not the one start of this vector"},
		{"another vector in the file", first(`"id":"v"`, `"id":"w"`), "not the one start of this vector"},
		{"repeated key", first(`"kind":"wait"`, `"kind":"wait","kind":"wait"`), `repeated key "kind"`},
		{"unknown line", first(`"kind":"wait"`, `"kind":"other"`), "unknown kind of line"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			code, out := diff(t, setupCase{edits: [3]edit{2: tt.change}})
			if code != 1 || !strings.Contains(out, tt.want) || !strings.Contains(out, "verdict: NOT EQUAL") {
				t.Errorf("exit %d, want %q\n%s", code, tt.want, out)
			}
		})
	}
}

// All runs agree on the times, so only the numbers show the other order.
func TestAlertsThatDoNotTieKeepTheirOrder(t *testing.T) {
	for name, change := range map[string]edit{
		"another time":     replace(`"entered_at":"<time:90037>","lead_alert":{"message":"<message:2>"}`, `"entered_at":"<time:90038>","lead_alert":{"message":"<message:2>"}`),
		"another due time": replace(`"due_at":"<time:90000>","entered_at":"<time:90037>","lead_alert":{"message":"<message:2>"}`, `"due_at":"<time:90001>","entered_at":"<time:90037>","lead_alert":{"message":"<message:2>"}`),
		"unknown times":    edits(replace(`"lead_alert":{"message":"<message:1>"}`, `"lead_alert":null`), replace(`"lead_alert":{"message":"<message:2>"}`, `"lead_alert":null`)),
		"no named time":    edits(replace(`"entered_at":"<time:90037>","lead_alert":{"message":"<message:1>"}`, `"entered_at":"soon","lead_alert":{"message":"<message:1>"}`), replace(`"entered_at":"<time:90037>","lead_alert":{"message":"<message:2>"}`, `"entered_at":"soon","lead_alert":{"message":"<message:2>"}`)),
		"another rule":     replace(`"commitment":"<commitment:2>","recipient_role":"lead","rule":"commitment_quiet"`, `"commitment":"<commitment:2>","recipient_role":"lead","rule":"commitment_abandoned"`),
		"another commit":   replace(`"generation":9,"id":"<message:2>"`, `"generation":10,"id":"<message:2>"`),
		"another role":     replace(`"commitment":"<commitment:2>","recipient_role":"lead"`, `"commitment":"<commitment:2>","recipient_role":"owner"`),
	} {
		t.Run(name, func(t *testing.T) {
			if code, out := diff(t, setupCase{edits: [3]edit{change, change, change}}); code != 0 {
				t.Fatalf("control: exit %d\n%s", code, out)
			}
			code, out := diff(t, setupCase{edits: [3]edit{change, change, edits(numbered(otherOrder), change)}})
			if code != 1 || !strings.Contains(out, "/store/records/messaging/deliveries/0/value/json/message/sequence") {
				t.Errorf("exit %d\n%s", code, out)
			}
		})
	}
}

// What the references do not agree on proves nothing. It fails only where a
// new path was used, and for no other observation of the vector.
func TestReferencesThatDiffer(t *testing.T) {
	log, body := first(`"event":"start"`, `"event":"begin"`), first(`"counters":7`, `"counters":8`)
	excuse := func(field string) string {
		return strings.Replace(testNoise, `"rules":[`, `"rules":[{"fields":["`+field+`"],"form":"milliseconds","reason":"r","vector":"v"},`, 1)
	}
	withAnswer := excuse("step/answer/body/json/counters")
	excuseHash := strings.Replace(withAnswer, `"milliseconds","reason":"r"`, `"sha256","reason":"r"`, 1)
	hashes := func(operation string) (list [3]edit) {
		for i := range list {
			list[i] = first(`"counters":7`, fmt.Sprintf(`"operation":%q,"counters":%q`, operation, strings.Repeat(fmt.Sprint("ab", i, "0"), 16)))
		}
		list[2] = edits(list[2], batched)
		return list
	}
	for _, tt := range []struct {
		name string
		s    setupCase
		code int
		want string
	}{
		{"undecidable without a batch", setupCase{edits: [3]edit{1: log}}, 0, "undecidable: v, field controller/log/*/event, 1 times"},
		{"undecidable with a batch", setupCase{batch: true, edits: [3]edit{1: log, 2: batched}}, 1, "undecidable: v, field controller/log/*/event"},
		{"the rest is still compared", setupCase{edits: [3]edit{1: log, 2: body}}, 1, "step /vectors/0/steps/0: /answer/body/json/counters"},
		{"candidate unlike both", setupCase{edits: [3]edit{1: body, 2: first(`"counters":7`, `"counters":"x"`)}}, 1, "unlike both references"},
		{"a rule excuses an answer without a batch", setupCase{noise: withAnswer, edits: [3]edit{1: body}}, 0, "verdict: EQUAL"},
		{"no rule excuses an answer in a batch", setupCase{batch: true, noise: withAnswer, edits: [3]edit{1: body, 2: batched}}, 1, "undecidable: v, field step/answer/body/json/counters"},
		{"a hash in an answer in a batch", setupCase{batch: true, noise: excuseHash, edits: hashes("session.remove")}, 0, "verdict: EQUAL"},
		{"a hash in a status answer in a batch", setupCase{batch: true, noise: excuseHash, edits: hashes("session.status")}, 1, "undecidable: v, field step/answer/body/json/counters"},
		{"a hash in an unknown answer in a batch", setupCase{batch: true, noise: excuseHash, edits: hashes("")}, 1, "undecidable: v, field step/answer/body/json/counters"},
		{"a number in an answer in a batch", setupCase{batch: true, noise: withAnswer, edits: [3]edit{first(`"counters":7`, `"operation":"session.remove","counters":7`),
			first(`"counters":7`, `"operation":"session.remove","counters":8`), edits(first(`"counters":7`, `"operation":"session.remove","counters":7`), batched)}}, 1, "undecidable: v, field step/answer/body/json/counters"},
		{"no rule excuses a log line in a batch", setupCase{batch: true, noise: excuse("controller/log/*/deleted"), edits: [3]edit{1: first(`"deleted":4`, `"deleted":5`), 2: batched}}, 1, "undecidable: v, field controller/log/*/deleted"},
		{"no rule excuses a saved counter in a batch", setupCase{batch: true, noise: excuse("controller/store/counters_carry/json/counts/codes.ok"), edits: [3]edit{1: first(`{"codes.ok":1}`, `{"codes.ok":2}`), 2: batched}}, 1, "undecidable: v, field controller/store/counters_carry/json/counts/codes.ok"},
		{"no rule excuses a stored counter in a batch", setupCase{batch: true, noise: excuse("controller/store/records/status/counters/*/value/json/value"), edits: [3]edit{1: first(`"value":3336`, `"value":3337`), 2: batched}}, 1, "undecidable: v, field controller/store/records/status/counters/*/value/json/value"},
		{"asked time", setupCase{edits: [3]edit{1: first(`"asked_ms":2000`, `"asked_ms":2001`)}}, 1, "every wait must ask for the same time"},
		{"batch in a reference", setupCase{edits: [3]edit{1: batched}}, 1, "a reference must only replay"},
		{"no batch where one must be", setupCase{batch: true}, 1, "no batch, but the vector is on the batch list"},
		{"failed reference", setupCase{edits: [3]edit{first(`"outcome":"passed","reason"`, `"outcome":"failed","reason"`), first(`"outcome":"passed","reason"`, `"outcome":"failed","reason"`), first(`"outcome":"passed","reason"`, `"outcome":"failed","reason"`)}}, 1, "the reference did not pass"},
		{"failed second reference", setupCase{edits: [3]edit{1: first(`"outcome":"passed","reason"`, `"outcome":"failed","reason"`)}}, 1, "reference 2\n  the reference did not pass"},
		{"another reason of the same failure", setupCase{edits: [3]edit{
			first(`"outcome":"passed","reason":""`, `"outcome":"failed","failing_step":"/vectors/0/steps/0","reason":"status 409"`),
			first(`"outcome":"passed","reason":""`, `"outcome":"failed","failing_step":"/vectors/0/steps/0","reason":"status 409"`),
			first(`"outcome":"passed","reason":""`, `"outcome":"failed","failing_step":"/vectors/0/steps/0","reason":"status 500"`)}}, 1, "end: /reason"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if code, out := diff(t, tt.s); code != tt.code || !strings.Contains(out, tt.want) {
				t.Errorf("exit %d, want %d and %q\n%s", code, tt.code, tt.want, out)
			}
		})
	}
}

func TestNoiseRulesMustBeProven(t *testing.T) {
	add, slept := withRule, sleptRule
	for _, tt := range []struct {
		name string
		s    setupCase
		code int
		want string
	}{
		{"unused", setupCase{noise: add(slept)}, 1, "noise rule 1, field wait/slept_ms: matches nothing"},
		{"only the candidate", setupCase{noise: add(slept), edits: [3]edit{2: first(`"slept_ms":0`, `"slept_ms":4`)}}, 1, "noise rule 1, field wait/slept_ms: fits only a difference of the candidate"},
		{"rule of another vector", setupCase{noise: add(strings.Replace(slept, `"v"`, `"elsewhere"`, 1)), edits: [3]edit{1: first(`"slept_ms":0`, `"slept_ms":4`), 2: first(`"slept_ms":0`, `"slept_ms":4`)}}, 0, "undecidable: v, field wait/slept_ms"},
		{"noise that only the candidate shows", setupCase{edits: [3]edit{1: first(`"content_sha256":"`+runNoise[1].sha, `"content_sha256":"`+runNoise[0].sha)}}, 1, "controller 1: /store/records/status/observations/0/value/json/content_sha256"},
		{"without a rule", setupCase{noise: strings.Replace(testNoise, "step/matcher/elapsed_ms", "step/matcher/other", 1)}, 1, "undecidable: v, field step/matcher/elapsed_ms"},
		{"unknown form", setupCase{noise: add(strings.Replace(slept, "milliseconds", "anything", 1))}, 2, "unknown form"},
		{"no reason", setupCase{noise: add(strings.Replace(slept, "real time", " ", 1))}, 2, "are required"},
		{"star at the end", setupCase{noise: add(strings.Replace(slept, "wait/slept_ms", "wait/*", 1))}, 2, "the last part is a name"},
		{"star inside a name", setupCase{noise: add(strings.Replace(slept, "wait/slept_ms", "wait/s*/ms", 1))}, 2, "a star stands for one inner part"},
		{"absent outside the log", setupCase{noise: add(strings.Replace(slept, `"milliseconds"`, `"milliseconds or absent"`, 1))}, 2, "only a log line"},
		{"condition without a record", setupCase{noise: add(strings.Replace(slept, `"form"`, `"when":{"a":"b"},"form"`, 1))}, 2, "needs a store record"},
		{"unknown key", setupCase{noise: add(strings.Replace(slept, `"form"`, `"extra":1,"form"`, 1))}, 2, "unknown field"},
		{"vector of no system", setupCase{noise: add(strings.Replace(slept, `"v"`, `"typo"`, 1))}, 2, "rule 1: no system runs the vector typo"},
		{"vector that every system excludes", setupCase{noise: add(strings.Replace(slept, `"v"`, `"nowhere"`, 1))}, 2, "rule 1: no system runs the vector nowhere"},
		{"repeated key", setupCase{noise: add(strings.Replace(slept, `"form"`, `"reason":"a","form"`, 1))}, 2, `--noise: repeated key "reason"`},
		{"no rules", setupCase{noise: `{"schema_version":1}`}, 2, "are required"},
		{"another version", setupCase{noise: strings.Replace(testNoise, `"schema_version":1`, `"schema_version":2`, 1)}, 2, "are required"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if code, out := diff(t, tt.s); code != tt.code || !strings.Contains(out, tt.want) {
				t.Errorf("exit %d, want %d and %q\n%s", code, tt.code, tt.want, out)
			}
		})
	}
}

func TestInventoryOfRuns(t *testing.T) {
	for _, tt := range []struct {
		name string
		s    setupCase
		want string
	}{
		{"missing vector", setupCase{runJSON: [3]string{2: strings.Replace(wholeRun, `["v"]`, `[]`, 1)}}, "candidate: run.json: vector v is missing"},
		{"added vector", setupCase{runJSON: [3]string{1: strings.Replace(wholeRun, `["v"]`, `["v","w"]`, 1)}}, "reference 2: run.json: vector w is not expected"},
		{"duplicate vector", setupCase{runJSON: [3]string{2: strings.Replace(wholeRun, `["v"]`, `["v","v"]`, 1)}}, "candidate: a vector appears twice"},
		{"incomplete run", setupCase{runJSON: [3]string{2: strings.Replace(wholeRun, `true,"incomplete":null`, `false,"incomplete":["v"]`, 1)}}, "candidate: the recording is not complete: v"},
		{"another system", setupCase{runJSON: [3]string{2: strings.Replace(wholeRun, "linux", "darwin", 1)}}, `candidate: system "darwin" is not expected`},
		{"unknown system", setupCase{runJSON: [3]string{0: strings.Replace(wholeRun, "linux", "plan9", 1)}}, `reference 1: system "plan9" is not expected`},
		{"not a run", setupCase{runJSON: [3]string{2: strings.Replace(wholeRun, `"kind":"run"`, `"kind":"end"`, 1)}}, "candidate: run.json is not the list"},
		{"missing file", setupCase{files: func(dirs [3]string) { _ = os.Remove(filepath.Join(dirs[2], "v.jsonl")) }}, "candidate: files: vector v is missing"},
		{"added file", setupCase{files: func(dirs [3]string) { _ = os.WriteFile(filepath.Join(dirs[2], "note"), nil, 0o600) }}, "candidate: unexpected file note"},
		{"recording that is no file", setupCase{files: func(dirs [3]string) { _ = os.Mkdir(filepath.Join(dirs[2], "w.jsonl"), 0o700) }}, "candidate: unexpected file w.jsonl"},
		{"long value", setupCase{runJSON: [3]string{2: strings.Replace(wholeRun, `["v"]`, `["v","`+longValue+`"]`, 1)}}, "candidate: run.json: vector <hidden:"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if code, out := diff(t, tt.s); code != 1 || !strings.Contains(out, tt.want) || strings.Contains(out, longValue) {
				t.Errorf("exit %d, want %q\n%s", code, tt.want, out)
			}
		})
	}
}

func TestWrongUse(t *testing.T) {
	dir := t.TempDir()
	for _, tt := range []struct {
		args []string
		want string
	}{
		{nil, "are required"},
		{[]string{"--reference", dir, "--candidate", dir, "--expect", "e", "--noise", "n"}, "are required"},
		{[]string{"--reference", dir, "--reference", dir, "--candidate", t.TempDir(), "--expect", "e", "--noise", "n"}, "is given twice"},
		{[]string{"--reference", t.TempDir(), "--reference", dir, "--candidate", dir + "/.", "--expect", "e", "--noise", "n"}, "is given twice"},
		{[]string{"--reference", t.TempDir(), "--reference", t.TempDir(), "--candidate", dir, "--expect", "e", "--noise", "n", "extra"}, "are required"},
		{[]string{"--reference", t.TempDir(), "--reference", t.TempDir(), "--candidate", dir, "--expect", filepath.Join(dir, "none"), "--noise", "n"}, "--expect"},
	} {
		var stdout, stderr bytes.Buffer
		if code := run(tt.args, &stdout, &stderr); code != 2 || !strings.Contains(stderr.String(), tt.want) {
			t.Errorf("%v: exit %d, %s", tt.args, code, stderr.String())
		}
	}
	if code, out := diff(t, setupCase{batchList: `"other"`}); code != 2 || !strings.Contains(out, "other must batch, but this system does not list it") {
		t.Errorf("exit %d\n%s", code, out)
	}
	if code, out := diff(t, setupCase{batchList: `"x"`}); code != 0 {
		t.Errorf("excluded vector on the batch list: exit %d\n%s", code, out)
	}
}

func TestExpectationIsStrict(t *testing.T) {
	for _, text := range []string{
		`{"schema_version":1,"systems":{"linux":{"vectors":["v"],"excluded":[]}}}`,
		`{"schema_version":1,"batch":[],"systems":{"linux":{"vectors":[],"excluded":[]}}}`,
		`{"schema_version":1,"batch":[],"systems":{"linux":{"vectors":["v"],"excluded":["v"]}}}`,
		`{"schema_version":1,"batch":[],"systems":{"linux":{"vectors":["v"]}}}`,
		`{"schema_version":1,"batch":["v","v"],"systems":{"linux":{"vectors":["v"],"excluded":[]}}}`,
		`{"schema_version":1,"batch":["v"],"batch":[],"systems":{"linux":{"vectors":["v"],"excluded":[]}}}`,
	} {
		file := filepath.Join(t.TempDir(), "expect.json")
		if err := os.WriteFile(file, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		var expect expectation
		if readStrict(file, &expect) == nil && expect.check() == nil {
			t.Errorf("accepted %s", text)
		}
	}
}

// A vector that only starts a hosted test leaves almost nothing behind.
func TestWeakEvidenceIsListed(t *testing.T) {
	bare := func(t *testing.T, text string) string {
		return edits(dropLine(`"kind":"controller"`), dropLine(`"kind":"store_at_end"`), dropLine(`"kind":"jump"`), dropLine(`"kind":"wait"`),
			first(`{"kind":"end"`, `{"kind":"store_at_end","store":{"absent":true}}`+"\n"+`{"kind":"end"`))(t, text)
	}
	same := edits(bare, func(_ *testing.T, text string) string {
		for _, n := range runNoise {
			text = strings.NewReplacer(n.sha, "x", n.elapsed, "1", n.date+"/http", "2/http").Replace(text)
		}
		return text
	})
	code, out := diff(t, setupCase{edits: [3]edit{same, same, same}, noise: `{"schema_version":1,"rules":[]}`})
	if code != 0 || !strings.Contains(out, "no store was recorded): v") || !strings.Contains(out, "excluded, not compared: x") {
		t.Errorf("exit %d\n%s", code, out)
	}
}

var longValue = strings.Repeat("aB3_", 11)

func TestReportHidesLongValues(t *testing.T) {
	secret := longValue
	// The names of a store family and of a member reach the report too.
	named := replace(`"family":"status/counters"`, `"family":"status/`+secret+`"`)
	for name, s := range map[string]setupCase{
		"family with a change": {edits: [3]edit{named, named, edits(named, first(`"value":3336`, `"value":3337`))}},
		"field that is noise":  {edits: [3]edit{first(`"counters":7`, `"`+secret+`":7`), first(`"counters":7`, `"`+secret+`":8`), first(`"counters":7`, `"`+secret+`":7`)}},
	} {
		if _, out := diff(t, s); strings.Contains(out, secret) || !strings.Contains(out, "<hidden:") {
			t.Errorf("%s:\n%s", name, out)
		}
	}
	code, out := diff(t, setupCase{edits: [3]edit{2: edits(first(`"counters":7`, `"counters":"`+secret+`"`),
		dropLine(`"kind":"wait"`), first(`"outcome":"passed","reason":""`, `"outcome":"failed","reason":"`+secret+`"`))}})
	if code != 1 || strings.Contains(out, secret[:12]) || !strings.Contains(out, "<hidden:") {
		t.Errorf("exit %d\n%s", code, out)
	}
	// The cut goes through the word and leaves less than a long word of it.
	code, out = diff(t, setupCase{edits: [3]edit{2: first(`"counters":7`, `"counters":"`+strings.Repeat("ab ", 28)+secret+`"`)}})
	if code != 1 || strings.Contains(out, secret[:12]) || !strings.Contains(out, "<hidden:") {
		t.Errorf("exit %d\n%s", code, out)
	}
}
