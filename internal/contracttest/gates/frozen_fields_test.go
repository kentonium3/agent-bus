package gates

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/contracttest/load"
	"github.com/kentonium3/agent-bus/internal/contracttest/match"
)

const (
	oldWakeWarning = "No wake readiness has been observed for this session yet; it is not eligible for wake-dependent work until it is."
	newWakeWarning = "No wake readiness has been observed for this session yet. Check project.roster for wake readiness before assigning wake-dependent work."
)

// These are the measured D6, D7 and D15 changes recorded in freeze.md.
var frozenReadinessIDs = strings.Fields(`
	attach-channel-unconfirmed lx-lead-reads-renew lx-retired st-e
`)

var frozenWarningIDs = strings.Fields(`
	attach-ack-out-of-band attach-last-notified attach-muted-replacement
	attach-readiness-timing attach-restart attach-restart-expired attach-wake-hint
	attach-wrong-nonce cli-join-lost-first-reply cli-replay-not-ok join-approval-gate
	join-approval-kept-on-slot-failure join-conversation-per-agent join-live-conflict
	join-one-live-session join-pending-hash-conflict join-slot-full
	msg-delivery-other-project msg-recipient-project-scope msg-send-membership-switch
	rec-ack-nonce-lost rec-attach-rotation-lost rec-register-lost roster-available
	work-assign-lead-only work-remove-holder work-successor-lead
`)

var frozenWorkspaceIDs = strings.Fields(`
	attach-ack-out-of-band attach-channel-unconfirmed attach-last-notified
	attach-muted-replacement attach-readiness-timing attach-restart
	attach-restart-expired attach-wake-hint attach-wrong-nonce
	cli-join-launch-id-unsupported cli-join-lost-first-reply cli-join-menu-verbatim
	cli-lost-begin cli-replay-not-ok dep-revoke hc-bearer-kind hc-bearer-kind-left
	join-approval-gate join-approval-kept-on-slot-failure join-stale-choice
	lx-rejoin msg-delivery-nonparty-evidence msg-delivery-other-project
	msg-recipient-project-scope msg-send-membership-switch rec-ack-nonce-lost
	rec-attach-rotation-lost rec-register-lost rec-rejoin-rotation-lost
	roster-available st-a2 work-assign-lead-only work-destination-no-dedup
	work-force-cancel work-lead-rejoin-alert work-reconcile
	work-reconcile-destination work-remove-holder work-stalled-finish
	work-stalled-resume work-successor-lead
`)

// D21 also adds references to these frozen requests. Expectations stay frozen.
var frozenFirstUseWorkspaceIDs = strings.Fields(`
	join-conversation-per-agent join-live-conflict join-one-live-session
	join-pending-hash-conflict join-replay join-slot-full join-stale-awaiting-ack
	join-superseded prj-approve-wrong-state
`)

var retiredFrozenIDs = []string{"gov-publish-key-reuse", "gov-publish-second", "st-newer-format"}

const migrateCurrentLabel = "frozen vector cl-migrate-current"
const rosterAvailableLabel = "frozen vector roster-available"
const cliJoinMenuLabel = "frozen vector cli-join-menu-verbatim"
const knownExpiredID = "identity-lockout-known-expired"

// The vector was added after the pre-slice-2 baseline. Pin its pre-5b
// body from ae3866ecdebcf26fc7d7a916b2cb4c81c591e7a6.
//
//go:embed testdata/identity-lockout-known-expired-pre-5b.json
var knownExpiredBaseline []byte

const republishKeyReuseID = "gov-republish-key-reuse"
const republishKeyReuseInboxStep = 11

// Pin the later vector's pre-S3 body from 1f523809.
//
//go:embed testdata/gov-republish-key-reuse-pre-s3.json
var republishKeyReuseBaseline []byte

func TestFrozenFields(t *testing.T) {
	checkRealTree(t, checkFrozenFields)
	for _, control := range []struct {
		name string
		want []string
	}{
		{"pass", nil},
		{"changed-field", []string{"frozen vector control-id step 0 /expect/body/status: value changed"}},
		{"lost-step", []string{"frozen vector control-id /steps: step count changed from 1 to 0"}},
		{"changed-id", []string{"frozen vector control-id: missing"}},
	} {
		t.Run(control.name, func(t *testing.T) {
			checkControl(t, func(root string) []string {
				got := compareFrozenPackages(filepath.Join("testdata", "frozen-fields", "before"), filepath.Join(root, sliceOne), true)
				if !slices.Equal(got, control.want) {
					t.Fatalf("failures = %q, want %q", got, control.want)
				}
				return got
			}, filepath.Join("frozen-fields", control.name), control.want...)
		})
	}
}

func TestFrozenPinnedReadTwins(t *testing.T) {
	checkRealTree(t, checkFrozenPinnedReadTwins)
}

func TestFrozenAgentLockoutRosterStep(t *testing.T) {
	checkRealTree(t, func(root string) []string {
		var failures []string
		vectors, _ := frozenDocuments(filepath.Join(root, sliceOne), false, &failures)
		const id = "identity-lockout-class-agent"
		steps := frozenArray(vectors[id]["steps"])
		// D40 pins the complete request and expectation for the operator roster
		// success under the agent-class lock.
		const step = 26
		const want = "cf498a3ef2c2c2b328cc511dd95846e65b26251f37c6fd0b7972c4a094a7dc77"
		if len(steps) > step {
			raw, err := json.Marshal(steps[step])
			if err == nil && fmt.Sprintf("%x", sha256.Sum256(raw)) == want {
				return failures
			}
		}
		return append(failures, "frozen vector "+id+" step 26 differs from the D40 operator roster probe")
	})
}

func checkFrozenPinnedReadTwins(root string) []string {
	var failures []string
	vectors, _ := frozenDocuments(filepath.Join(root, sliceOne), false, &failures)
	// D38's three twins were added after the pre-Slice-2 snapshot. These are
	// their canonical JSON digests at 7e40c52, before the approved response edits.
	for _, twin := range []struct {
		site     frozenVectorStep
		baseline string
	}{
		{frozenVectorStep{"join-approval-required-read-http", 4}, "41a3bcf012695c6328ba52c608b4410e934224da696c55731f00b6b057ad7cbc"},
		{frozenVectorStep{"join-approval-required-ack-http", 4}, "3ce84d25503ed65b5b7f4b2865a64ffb15a1d5ad5fd3b40b6015fe5b2a787f05"},
		{frozenVectorStep{"prj-approve-stale-role-http", 13}, "90b9e87802ba729cd89264770be2c46e6ce8b262897984b9111791fa7785e6f8"},
	} {
		vector := vectors[twin.site.id]
		for _, field := range []struct {
			path     string
			new, old any
			added    bool
		}{
			{"/expect/status", json.Number("200"), json.Number("409"), false},
			{"/expect/body/status", "ok", "refused", false},
			{"/expect/body/code", "ok", "choice_required", false},
			{"/expect/body/message", "The operation completed.", "A decision is needed before this can go ahead; no session or launch was created.", false},
			{"/expect/body/next_step", nil, map[string]any{"text": "Re-run with one of the commands in data.choices.", "command": nil}, false},
			{"/expect/body/data/policy", nil, nil, true},
			{"/expect/body/data/session", nil, nil, true},
		} {
			parent, key := frozenStepField(vector, twin.site.index, field.path)
			value, exists := parent[key]
			if !exists || !reflect.DeepEqual(value, field.new) {
				failures = append(failures, fmt.Sprintf("frozen vector %s step %d %s: missing D38 value", twin.site.id, twin.site.index, field.path))
				continue
			}
			if field.added {
				delete(parent, key)
			} else {
				parent[key] = field.old
			}
		}
		if twin.site.id == "prj-approve-stale-role-http" {
			removeFrozenRoleFull(vector, 8, &failures)
			removeFrozenRoleFull(vector, 19, &failures)
		}
		restoreFrozenExportVersionOne(vector, twin.site.id, &failures)
		revertFrozenAgentNames(vector)
		if twin.site.id == "prj-approve-stale-role-http" {
			revertFrozenTwinMenu(vector, &failures)
		}
		canonical, err := json.Marshal(vector)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(canonical)) != twin.baseline {
			failures = append(failures, fmt.Sprintf("frozen vector %s: content differs from S2 outside the D38 response changes", twin.site.id))
		}
	}
	return failures
}

// D6 foundations (contract deltas K-6 to K-8 and K-16): each frozen join menu
// gains exactly this full_roles list. Every role named here has limit 1.
var frozenFullRoleSteps = map[frozenVectorStep][]string{
	{"attach-wake-hint", 6}: {"lead", "reviewer"}, {"cli-join-menu-verbatim", 0}: {"lead", "reviewer"},
	{"id-hash-taken", 2}: {}, {"id-hash-taken", 3}: {}, {"join-approval-kept-on-slot-failure", 6}: {"lead"},
	{"join-bad-params", 0}: {}, {"join-hash-taken", 1}: {}, {"join-menu", 0}: {}, {"join-slot-full", 4}: {"reviewer"},
	{"join-stale-awaiting-ack", 0}: {}, {"join-stale-choice", 0}: {},
	{"roster-available", 1}: {"lead", "reviewer"}, {"roster-available", 11}: {"lead", "reviewer"},
}

const frozenFullRolesPath = "/expect/body/data/full_roles"

func frozenFullRoles(roles []string) []any {
	list := []any{}
	for _, role := range roles {
		list = append(list, map[string]any{
			"project": "example-project", "role": role, "limit": json.Number("1"), "holders": json.Number("1"),
			"message":  "All slots for " + role + " in example-project are held (1 of 1). The limit is an admin setting.",
			"command":  "agent-bus session status --project example-project",
			"approver": "operator",
		})
	}
	return list
}

func applyFrozenFullRoles(id string, vector map[string]any) {
	for site, roles := range frozenFullRoleSteps {
		if site.id == id {
			addFrozenField(vector, site.index, frozenFullRolesPath, frozenFullRoles(roles))
		}
	}
}

// revertFrozenTwinMenu removes the D6 foundations changes from the stale-role
// twin so its whole-vector pin still holds: two full_roles lists, and the
// offered project and role in the answers of its two offers and in the
// requests that accept them (K-16).
func revertFrozenTwinMenu(vector map[string]any, failures *[]string) {
	const label = "frozen vector prj-approve-stale-role-http step %d %s: missing D6 foundations value"
	for _, menu := range []struct {
		index int
		roles []string
	}{{8, []string{"lead"}}, {19, []string{"lead", "reviewer"}}} {
		data, key := frozenStepField(vector, menu.index, frozenFullRolesPath)
		if data == nil || !reflect.DeepEqual(data[key], frozenFullRoles(menu.roles)) {
			*failures = append(*failures, fmt.Sprintf(label, menu.index, frozenFullRolesPath))
			continue
		}
		delete(data, key)
	}
	for index, role := range map[int]string{10: "reviewer", 22: "lead"} {
		scope := " --project example-project --role " + role
		for _, path := range []string{
			"/expect/body/data/choices/0/command", "/expect/body/data/choices/1/command",
			"/expect/templates/~1data~1choices~10~1command", "/expect/templates/~1data~1choices~11~1command",
		} {
			fields, key := frozenStepField(vector, index, path)
			command, _ := fields[key].(string)
			if !strings.Contains(command, scope+" --from-intent ") {
				*failures = append(*failures, fmt.Sprintf(label, index, path))
				continue
			}
			fields[key] = strings.Replace(command, scope, "", 1)
		}
		// The accept that follows each offer names the same scope.
		body, _ := frozenStepField(vector, index+1, "/http/body/role")
		if body["project"] != "example-project" || body["role"] != role {
			*failures = append(*failures, fmt.Sprintf(label, index+1, "/http/body/role"))
			continue
		}
		delete(body, "project")
		delete(body, "role")
	}
}

func TestFrozenMigrateCurrentRejectsOtherChanges(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	var failures []string
	before, _ := frozenDocuments(filepath.Join(root, "internal", "contracttest", "gates", "testdata", "pre-slice-2"), true, &failures)
	after, _ := frozenDocuments(filepath.Join(root, sliceOne), false, &failures)
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	old, current := before["cl-migrate-current"], after["cl-migrate-current"]
	step := frozenObject(frozenArray(current["steps"])[1])
	body := frozenObject(frozenObject(step["expect"])["body"])
	frozenObject(body["data"])["root"] = "/example/other"
	compareFrozenDocument(migrateCurrentLabel, old, current, false, false, false, &failures)
	want := []string{migrateCurrentLabel + " step 1 /expect/body/data/root: value changed"}
	if !slices.Equal(failures, want) {
		t.Fatalf("failures = %q, want %q", failures, want)
	}
}

func TestFrozenRosterAvailableRejectsOtherChanges(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	var failures []string
	before, _ := frozenDocuments(filepath.Join(root, "internal", "contracttest", "gates", "testdata", "pre-slice-2"), true, &failures)
	after, _ := frozenDocuments(filepath.Join(root, sliceOne), false, &failures)
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	old, current := before["roster-available"], after["roster-available"]
	step := frozenObject(frozenArray(current["steps"])[2])
	body := frozenObject(frozenObject(step["expect"])["body"])
	frozenObject(body["data"])["role"] = "reviewer"
	compareFrozenDocument(rosterAvailableLabel, old, current, false, true, true, &failures)
	want := []string{rosterAvailableLabel + " step 2 /expect/body/data/role: value changed"}
	if !slices.Equal(failures, want) {
		t.Fatalf("failures = %q, want %q", failures, want)
	}
}

func TestFrozenKnownExpiredRejectsOtherChanges(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	var failures []string
	current, _ := frozenDocuments(filepath.Join(root, sliceOne), false, &failures)
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	const path = "/store_write/record/kind"
	replaceFrozenField(current[knownExpiredID], 1, path, "base", "session")
	compareFrozenKnownExpired(current[knownExpiredID], &failures)
	want := []string{"frozen vector " + knownExpiredID + " step 1 " + path + ": value changed"}
	if !slices.Equal(failures, want) {
		t.Fatalf("failures = %q, want %q", failures, want)
	}
}

func compareFrozenKnownExpired(current map[string]any, failures *[]string) {
	label := "frozen vector " + knownExpiredID
	pinned, err := match.Decode(knownExpiredBaseline)
	old := frozenObject(pinned)
	switch {
	case err != nil || old["id"] != knownExpiredID:
		*failures = append(*failures, label+": invalid pre-5b baseline")
	case current == nil:
		*failures = append(*failures, label+": missing")
	default:
		compareFrozenDocument(label, old, current, false, false, false, failures)
	}
}

func TestFrozenRepublishKeyReuseRejectsOtherChanges(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	var failures []string
	current, _ := frozenDocuments(filepath.Join(root, sliceOne), false, &failures)
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	const path = "/expect/body/data/items/0/message/subject"
	replaceFrozenField(current[republishKeyReuseID], republishKeyReuseInboxStep, path, "Instructions changed", "Example changed subject")
	compareFrozenRepublishKeyReuse(current[republishKeyReuseID], &failures)
	want := []string{"frozen vector " + republishKeyReuseID + " step 11 " + path + ": value changed"}
	if !slices.Equal(failures, want) {
		t.Fatalf("failures = %q, want %q", failures, want)
	}
}

func compareFrozenRepublishKeyReuse(current map[string]any, failures *[]string) {
	label := "frozen vector " + republishKeyReuseID
	pinned, err := match.Decode(republishKeyReuseBaseline)
	old := frozenObject(pinned)
	if err != nil || old["id"] != republishKeyReuseID {
		*failures = append(*failures, label+": invalid pre-S3 baseline")
		return
	}
	if current == nil {
		*failures = append(*failures, label+": missing")
		return
	}
	compareFrozenDocument(label, old, current, false, false, false, failures)
}

func checkFrozenFields(root string) []string {
	current := filepath.Join(root, sliceOne)
	failures := compareFrozenPackages(filepath.Join(root, "internal", "contracttest", "gates", "testdata", "pre-slice-2"), current, false)
	failures = append(failures, checkFrozenAcknowledgeEnums(current)...)
	return append(failures, checkFrozenSliceFive(root)...)
}

// D-C (agent-bus#26) retires exactly this placeholder in favor of the CI vector.
const retiredSliceFiveID = "snap-busy-rehearsal"
const sliceFiveReplacementID = "snap-busy-lockout"

func checkFrozenSliceFive(root string) []string {
	var failures []string
	baseline := filepath.Join(root, "internal", "contracttest", "gates", "testdata", "pre-slice-5-integration")
	before, _ := frozenDocuments(baseline, true, &failures)
	after, _ := frozenDocuments(filepath.Join(root, sliceFive), false, &failures)
	checkSliceFiveRetirement(before, after, &failures)
	for id, old := range before {
		if id == retiredSliceFiveID {
			continue
		}
		label := "frozen vector " + id
		if current := after[id]; current != nil {
			if !checkSupersededD109(id, current, &failures) {
				compareFrozenSliceFiveVector(id, old, current, &failures)
			}
		} else {
			failures = append(failures, label+": missing")
		}
	}
	slices.Sort(failures)
	return failures
}

func checkSliceFiveRetirement(before, after map[string]map[string]any, failures *[]string) {
	if before[retiredSliceFiveID] == nil {
		*failures = append(*failures, "frozen vector "+retiredSliceFiveID+": retirement missing from baseline")
	}
	if after[retiredSliceFiveID] != nil {
		*failures = append(*failures, "frozen vector "+retiredSliceFiveID+": retired id still present")
	}
	if after[sliceFiveReplacementID]["ci"] != true {
		*failures = append(*failures, "frozen vector "+sliceFiveReplacementID+": CI replacement missing")
	}
}

func TestFrozenSliceFiveRetirementRejectsOtherChanges(t *testing.T) {
	retired := map[string]any{"ci": false}
	replacement := map[string]any{"ci": true}
	for _, control := range []struct {
		name                           string
		baseline, resurrected, current map[string]any
		want                           string
	}{
		{"lost baseline", nil, nil, replacement, "frozen vector snap-busy-rehearsal: retirement missing from baseline"},
		{"resurrected", retired, retired, replacement, "frozen vector snap-busy-rehearsal: retired id still present"},
		{"lost replacement", retired, nil, nil, "frozen vector snap-busy-lockout: CI replacement missing"},
		{"disabled replacement", retired, nil, retired, "frozen vector snap-busy-lockout: CI replacement missing"},
	} {
		t.Run(control.name, func(t *testing.T) {
			before := map[string]map[string]any{retiredSliceFiveID: control.baseline}
			after := map[string]map[string]any{retiredSliceFiveID: control.resurrected, sliceFiveReplacementID: control.current}
			var failures []string
			checkSliceFiveRetirement(before, after, &failures)
			if !slices.Equal(failures, []string{control.want}) {
				t.Fatalf("failures = %q, want %q", failures, control.want)
			}
		})
	}
}

type frozenVectorStep struct {
	id    string
	index int
}

const frozenApprovalRequestRole = "/http/body/role"
const frozenApprovalChoiceTemplate = "/expect/templates/~1data~1choices~10~1command"
const frozenApprovalChoiceSample = "/expect/body/data/choices/0/command"

type frozenApprovalChoice struct {
	index           int
	project, intent string
	sample          bool
}

// D36 records the exact steps and values for the scoped approval wire and store changes.
var frozenApprovalChanges = map[string]struct {
	requests []int
	role     string
	choices  []frozenApprovalChoice
	records  []int
}{
	"frozen vector join-stale-choice": {
		choices: []frozenApprovalChoice{
			{1, "example-project", "{worker.intent2}", false},
			{2, "example-project", "{worker.intent2}", false},
		},
	},
	"frozen vector join-approval-gate": {
		requests: []int{2, 3}, role: "lead",
		choices: []frozenApprovalChoice{
			{0, "example-project", "{lead.intent}", true},
			{1, "example-project", "{lead.intent}", true},
		},
	},
	"frozen vector join-approval-kept-on-slot-failure": {
		requests: []int{1, 3}, role: "lead",
		choices: []frozenApprovalChoice{
			{0, "example-project", "{worker.intent}", true},
			{2, "example-project", "{lead.intent}", true},
		},
		records: []int{8, 9},
	},
	"frozen vector prj-approve-unknown":     {requests: []int{0}, role: "worker"},
	"frozen vector prj-approve-wrong-state": {requests: []int{1}, role: "worker"},
	"frozen vector msg-delivery-other-project": {
		requests: []int{6}, role: "lead",
		choices: []frozenApprovalChoice{{5, "example-other", "{lead2.intent}", false}},
	},
	"frozen vector msg-recipient-project-scope": {
		requests: []int{6}, role: "lead",
		choices: []frozenApprovalChoice{{5, "example-other", "{lead2.intent}", false}},
	},
	"frozen vector msg-send-membership-switch": {
		requests: []int{6}, role: "lead",
		choices: []frozenApprovalChoice{{5, "example-other", "{lead2.intent}", false}},
	},
	"frozen vector work-successor-lead": {
		requests: []int{8}, role: "lead",
		choices: []frozenApprovalChoice{{7, "example-project", "{lead2.intent}", false}},
	},
	"frozen fixture vectors/fixtures/team.json": {
		requests: []int{1}, role: "lead",
		choices: []frozenApprovalChoice{{0, "example-project", "{lead.intent}", true}},
	},
	"frozen vector rs-open-work-stalled": {
		requests: []int{25}, role: "lead",
		choices: []frozenApprovalChoice{{24, "example-project", "{new.lead.intent}", true}},
	},
	"frozen vector rs-old-attempt": {
		requests: []int{20}, role: "lead",
		choices: []frozenApprovalChoice{{19, "example-project", "{new.lead.intent}", true}},
	},
}

func applyFrozenApprovalChanges(label string, old map[string]any) {
	change := frozenApprovalChanges[label]
	for _, index := range change.requests {
		addFrozenField(old, index, frozenApprovalRequestRole, change.role)
	}
	const command = "agent-bus project configure --project %s --approve-intent %s"
	const roleFlag = " --role lead"
	for _, choice := range change.choices {
		template := fmt.Sprintf(command, choice.project, choice.intent)
		replaceFrozenField(old, choice.index, frozenApprovalChoiceTemplate, template, template+roleFlag)
		if choice.sample {
			sample := fmt.Sprintf(command, choice.project, "j-example")
			replaceFrozenField(old, choice.index, frozenApprovalChoiceSample, sample, sample+roleFlag)
		}
	}
	for _, index := range change.records {
		addFrozenField(old, index, "/store/records/0/body/project", "example-project")
		addFrozenField(old, index, "/store/records/0/body/role", "lead")
	}
}

func TestFrozenApprovalScopeRejectsOtherChanges(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	var failures []string
	before, _ := frozenDocuments(filepath.Join(root, "internal", "contracttest", "gates", "testdata", "pre-slice-2"), true, &failures)
	after, _ := frozenDocuments(filepath.Join(root, sliceOne), false, &failures)
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	const id = "join-approval-kept-on-slot-failure"
	const label = "frozen vector " + id
	replaceFrozenField(after[id], 8, "/store/records/0/body/state", "approved", "consumed")
	compareFrozenDocument(label, before[id], after[id], false, true, true, &failures)
	want := []string{label + " step 8 /store/records/0/body/state: value changed"}
	if !slices.Equal(failures, want) {
		t.Fatalf("failures = %q, want %q", failures, want)
	}

	checkFrozenSliceFiveSibling(t, frozenVectorStep{"rs-old-attempt", 20}, frozenApprovalRequestRole, "lead", "worker")
}

// D27 carries D7's wording into these three warning messages.
var sliceFiveWakeSteps = []frozenVectorStep{
	{"rs-open-work-stalled", 21},
	{"rs-open-work-stalled", 27},
	{"rs-old-attempt", 22},
}

const sliceFiveWakeMessagePath = "/expect/body/warnings/0/message"

const (
	expectVarsPath = "/expect/vars"
	recordVarsPath = "/store/records/0/vars"
	stepSubstPath  = "/subst"
)

type frozenFormatBinding struct {
	form     string
	pointers []string
}

// D33 binds current-format fields at these exact vector steps and pointers.
var frozenCurrentFormatSites = func() map[frozenVectorStep]frozenFormatBinding {
	status := frozenFormatBinding{expectVarsPath, []string{"/data/store/format", "/data/store/binary_format"}}
	meta := frozenFormatBinding{recordVarsPath, []string{"/format_version"}}
	return map[frozenVectorStep]frozenFormatBinding{
		{"cl-migrate-current", 1}:          {expectVarsPath, []string{"/data/from_version", "/data/to_version"}},
		{"log-rule-applied", 2}:            status,
		{"ret-superseded-observation", 23}: status,
		{"ret-replay-receipt", 23}:         status,
		{"ret-settled-reservation", 16}:    status,
		{"ret-idle", 7}:                    meta,
		{"ret-idle", 11}:                   meta,
		{"ret-idle", 13}:                   status,
		{"stat-ok", 0}:                     status,
		{"stat-cli-ok", 0}:                 status,
		{"stat-messages-page-two", 2}:      status,
		{"stat-messages-page-two", 3}:      status,
		{"stat-index-refused", 1}:          status,
		{"stat-retry-family-refused", 1}:   status,
		{"stat-heartbeat-unknown", 2}:      status,
		{"stat-heartbeat-stale", 3}:        status,
		{"stat-heartbeat-failing", 2}:      status,
		{"stat-pending-old", 5}:            status,
		{"stat-pending-young", 5}:          status,
		{"stat-counters", 0}:               status,
		{"stat-counters", 6}:               status,
		{"stat-counter-carry", 9}:          status,
		{"stat-counter-carry", 12}:         status,
		{"stat-cli-invalid-response", 0}: {stepSubstPath, []string{
			"/harness/args/response/body/data/store/format",
			"/harness/args/response/body/data/store/binary_format",
		}},
	}
}()

func applyFrozenCurrentFormat(id string, vector map[string]any) {
	for site, binding := range frozenCurrentFormatSites {
		if site.id != id {
			continue
		}
		owner, member := frozenStepField(vector, site.index, binding.form)
		if owner == nil {
			continue
		}
		for _, pointer := range binding.pointers {
			path := pointer
			if binding.form != stepSubstPath {
				path = strings.TrimSuffix(binding.form, "/vars") + "/body" + pointer
			}
			body, key := frozenStepField(vector, site.index, path)
			literal, _ := body[key].(json.Number)
			if literal != "1" && literal != "2" {
				continue
			}
			rules := frozenObject(owner[member])
			if rules == nil {
				rules = make(map[string]any)
				owner[member] = rules
			}
			if _, exists := rules[pointer]; !exists {
				// Pin the serialized example and add the exact variable read
				// or substitution. The diff still compares the whole step.
				body[key] = json.Number("2")
				rules[pointer] = match.CurrentFormat
			}
		}
	}
}

type historicalFormatExample struct {
	field, rule, selector, source string
}

// D28 updated the examples at these sites. Their covering rules stay frozen.
var historicalFormatExamples = func() map[frozenVectorStep][]historicalFormatExample {
	expect := func(rule, selector, source string) historicalFormatExample {
		return historicalFormatExample{"/expect/body" + selector, "/expect/" + rule, selector, source}
	}
	const storeFormat = "/data/store/format"
	const manifestFormat = "/data/manifest/format_version"
	const inspectionFormat = "/harness/args/expect_manifest/format_version"
	binaryFormat := expect("ignore", "/data/store/binary_format", "")
	statusStore := []historicalFormatExample{expect("ignore", storeFormat, ""), binaryFormat}
	migrationVersions := []historicalFormatExample{
		expect("vars", "/data/from_version", "live.format"),
		expect("vars", "/data/to_version", "live.format"),
	}
	snapshotManifest := []historicalFormatExample{expect("bind", manifestFormat, "snapshot.format_version")}
	inspectManifest := []historicalFormatExample{{inspectionFormat, stepSubstPath, inspectionFormat, "snapshot.format_version"}}
	return map[frozenVectorStep][]historicalFormatExample{
		{"cmp-ok", 24}:                   statusStore,
		{"cmp-ok", 33}:                   statusStore,
		{"mig-plan-current", 2}:          {expect("bind", storeFormat, "live.format"), binaryFormat},
		{"mig-plan-current", 5}:          migrationVersions,
		{"rs-unsafe-mode", 5}:            snapshotManifest,
		{"rs-manifest-missing", 5}:       snapshotManifest,
		{"rs-manifest-invalid", 5}:       snapshotManifest,
		{"rs-snapshot-hash", 5}:          snapshotManifest,
		{"rs-manifest-generation", 5}:    snapshotManifest,
		{"rs-manifest-generation", 7}:    inspectManifest,
		{"rs-manifest-last-sequence", 5}: snapshotManifest,
		{"rs-manifest-hat", 5}:           snapshotManifest,
		{"rs-manifest-origin", 5}:        snapshotManifest,
		{"rs-manifest-format", 5}:        snapshotManifest,
		{"rs-manifest-format", 7}:        inspectManifest,
		{"rs-confirmation", 5}:           snapshotManifest,
		{"rs-operator-after-restore", 5}: snapshotManifest,
		{"rs-old-bearers", 6}:            snapshotManifest,
		{"rs-revocation-kept", 5}:        snapshotManifest,
		{"rs-open-work-stalled", 6}:      snapshotManifest,
		{"rs-old-attempt", 8}:            snapshotManifest,
		{"snap-ok", 3}:                   statusStore,
		{"snap-ok", 4}:                   snapshotManifest,
		{"snap-ok", 5}:                   inspectManifest,
		{"snap-ok", 6}:                   statusStore,
		{"snap-repeat", 3}:               snapshotManifest,
		{"snap-repeat", 4}:               {expect("vars", manifestFormat, "snapshot.format_version")},
	}
}()

// D112 (admin-settings WP10): from store format 7 a snapshot manifest binds
// its settings. Exactly the frozen steps that expect a manifest, which are the
// manifest sites of historicalFormatExamples, gain the admin_settings member,
// its two captures, and the example format 7 the schema requires with it.
func applyFrozenSnapshotSettings(id string, old map[string]any) {
	for site, examples := range historicalFormatExamples {
		if site.id != id {
			continue
		}
		for _, example := range examples {
			manifest, isManifest := strings.CutSuffix(example.field, "manifest/format_version")
			if !isManifest {
				continue
			}
			manifest += "manifest"
			pointer := strings.TrimSuffix(example.selector, "/format_version")
			replaceFrozenField(old, site.index, example.field, json.Number("2"), json.Number("7"))
			addFrozenField(old, site.index, manifest+"/admin_settings",
				map[string]any{"sha256": strings.Repeat("0", 64), "size": json.Number("0")})
			for member, source := range map[string]string{"sha256": "snapshot.settings_sha256", "size": "snapshot.settings_size"} {
				addFrozenField(old, site.index, example.rule+"/"+jsonPointerSegment(pointer+"/admin_settings/"+member), source)
			}
		}
	}
}

// D112 (admin-settings WP11): a restore replaces the settings with the store,
// so its confirmation binds four values: the snapshot, the snapshot's
// settings, the live store and the live settings file. Exactly the template of
// the confirmation input in rs-confirmation changes. The live settings file of
// that vector is the one the controller loaded, whose digest the snapshot
// already captured, so no step is added.
var frozenRestoreConfirmation = frozenVectorStep{"rs-confirmation", 8}

const (
	frozenRestoreConfirmationPath = "/subst/~1harness~1args~1content"
	oldRestoreConfirmation        = `template:["{snapshot.sha256}","{live.sha256}"]`
	newRestoreConfirmation        = `template:["{snapshot.sha256}","{snapshot.settings_sha256}","{live.sha256}","{snapshot.settings_sha256}"]`
)

func applyFrozenRestoreConfirmation(id string, old map[string]any) {
	if id == frozenRestoreConfirmation.id {
		replaceFrozenField(old, frozenRestoreConfirmation.index, frozenRestoreConfirmationPath, oldRestoreConfirmation, newRestoreConfirmation)
	}
}

func TestFrozenRestoreConfirmationRejectsOtherChanges(t *testing.T) {
	t.Run("the old two values", func(t *testing.T) {
		checkFrozenSliceFiveSibling(t, frozenRestoreConfirmation, frozenRestoreConfirmationPath, newRestoreConfirmation, oldRestoreConfirmation)
	})
	t.Run("another step", func(t *testing.T) {
		checkFrozenSliceFiveSibling(t, frozenVectorStep{frozenRestoreConfirmation.id, 9}, "/harness/args/into", "confirmation.input", "snapshot.sha256")
	})
}

func TestFrozenSnapshotSettingsRejectsOtherChanges(t *testing.T) {
	t.Run("another example size", func(t *testing.T) {
		checkFrozenSliceFiveSibling(t, frozenVectorStep{"snap-ok", 4}, "/expect/body/data/manifest/admin_settings/size",
			json.Number("0"), json.Number("1"))
	})
	t.Run("another capture name", func(t *testing.T) {
		const rule = "/subst/~1harness~1args~1expect_manifest~1admin_settings~1sha256"
		checkFrozenSliceFiveSibling(t, frozenVectorStep{"rs-manifest-format", 7}, rule, "snapshot.settings_sha256", "snapshot.sha256")
	})
	t.Run("a step without a manifest", func(t *testing.T) {
		site := frozenVectorStep{"snap-ok", 3}
		checkFrozenSliceFiveMutation(t, site, func(vector map[string]any) {
			addFrozenField(vector, site.index, "/expect/body/data/admin_settings_extra", true)
		}, "/expect/body/data/admin_settings_extra: field added")
	})
}

func TestHistoricalFormatExamplesHaveCoveringRules(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	var failures []string
	vectors, _ := frozenDocuments(filepath.Join(root, sliceFive), false, &failures)
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	for site, examples := range historicalFormatExamples {
		t.Run(fmt.Sprintf("%s/%d", site.id, site.index), func(t *testing.T) {
			for _, example := range examples {
				owner, member := frozenStepField(vectors[site.id], site.index, example.rule)
				rule := owner[member]
				if example.rule == "/expect/ignore" {
					if !slices.Contains(frozenArray(rule), any(example.selector)) {
						t.Errorf("%s: %s is missing %q", example.field, example.rule, example.selector)
					}
				} else if got := frozenObject(rule)[example.selector]; got != example.source {
					t.Errorf("%s: %s[%q] = %v, want %q", example.field, example.rule, example.selector, got, example.source)
				}
			}
		})
	}
}

func TestFrozenSliceFiveFormatRejectsOtherChanges(t *testing.T) {
	t.Run("wrong source variable", func(t *testing.T) {
		site := frozenVectorStep{"stat-cli-invalid-response", 0}
		const pointer = "/harness/args/response/body/data/store/format"
		checkFrozenSliceFiveMutation(t, site, func(vector map[string]any) {
			step, member := frozenStepField(vector, site.index, stepSubstPath)
			frozenObject(step[member])[pointer] = "example.format"
		}, "/subst/"+jsonPointerSegment(pointer)+": value changed")
	})
	t.Run("adjacent record index", func(t *testing.T) {
		site := frozenVectorStep{"ret-idle", 11}
		checkFrozenSliceFiveMutation(t, site, func(vector map[string]any) {
			store, member := frozenStepField(vector, site.index, "/store/records")
			records := frozenArray(store[member])
			vars := frozenObject(frozenObject(records[0])["vars"])
			moved := map[string]any{"vars": map[string]any{"/format_version": vars["/format_version"]}}
			delete(vars, "/format_version")
			store[member] = append(records, moved)
		}, "/store/records: value changed")
	})
	t.Run("altered filename suffix", func(t *testing.T) {
		site := frozenVectorStep{"rs-manifest-generation", 10}
		const selector = "/harness/args/to"
		checkFrozenSliceFiveMutation(t, site, func(vector map[string]any) {
			step, member := frozenStepField(vector, site.index, stepSubstPath)
			rules := frozenObject(step[member])
			template, _ := rules[selector].(string)
			stem, ok := strings.CutSuffix(template, ".db")
			if !ok {
				t.Fatalf("expected a .db filename substitution at %s", selector)
			}
			rules[selector] = stem + ".bak"
		}, "/subst/~1harness~1args~1to: value changed")
	})
	t.Run("removed capture", func(t *testing.T) {
		site := frozenVectorStep{"snap-ok", 4}
		const pointer = "/data/manifest/format_version"
		checkFrozenSliceFiveMutation(t, site, func(vector map[string]any) {
			expect, member := frozenStepField(vector, site.index, "/expect/bind")
			delete(frozenObject(expect[member]), pointer)
		}, "/expect/bind/"+jsonPointerSegment(pointer)+": field removed")
	})
	t.Run("refusal version", func(t *testing.T) {
		checkFrozenSliceFiveSibling(t, frozenVectorStep{"rs-manifest-format", 12}, "/expect/body/data/from_version",
			json.Number("9999"), json.Number("2"))
	})
	t.Run("unrelated sibling", func(t *testing.T) {
		checkFrozenSliceFiveSibling(t, frozenVectorStep{"stat-ok", 0}, "/expect/body/schema_version",
			json.Number("1"), json.Number("2"))
	})
}

// D29 inserts exactly the two merged registry entries at these status body
// paths. The relay stub has the same list under its synthetic response body.
var sliceFiveFamilySteps = []frozenVectorStep{
	{"cmp-ok", 24},
	{"cmp-ok", 33},
	{"log-rule-applied", 2},
	{"mig-plan-current", 2},
	{"ret-superseded-observation", 23},
	{"ret-replay-receipt", 23},
	{"ret-settled-reservation", 16},
	{"ret-idle", 13},
	{"snap-ok", 3},
	{"snap-ok", 6},
	{"stat-ok", 0},
	{"stat-cli-ok", 0},
	{"stat-messages-page-two", 2},
	{"stat-messages-page-two", 3},
	{"stat-index-refused", 1},
	{"stat-retry-family-refused", 1},
	{"stat-heartbeat-unknown", 2},
	{"stat-heartbeat-stale", 3},
	{"stat-heartbeat-failing", 2},
	{"stat-pending-old", 5},
	{"stat-pending-young", 5},
	{"stat-counters", 0},
	{"stat-counters", 6},
	{"stat-counter-carry", 9},
	{"stat-counter-carry", 12},
}

var sliceFiveIndexedFamilySteps = []frozenVectorStep{
	{"stat-ok", 0},
	{"stat-cli-ok", 0},
	{"stat-index-refused", 1},
	{"stat-retry-family-refused", 1},
}

func applyFrozenFamilyChanges(id string, vector map[string]any) {
	for _, site := range sliceFiveFamilySteps {
		if site.id == id {
			insertFrozenFamilies(vector, site.index, "/expect/body/data/families")
		}
	}
	if id == "stat-cli-invalid-response" {
		insertFrozenFamilies(vector, 0, "/harness/args/response/body/data/families")
	}
	for _, site := range sliceFiveIndexedFamilySteps {
		if site.id == id {
			rebaseFrozenFamilyIgnores(vector, site.index)
		}
	}
	if id == "stat-retry-family-refused" {
		moveFrozenFamilyCount(vector, 1, "/expect/bind", 22, 24)
		moveFrozenFamilyCount(vector, 1, "/expect/differs", 27, 29)
	}
	applyFrozenCapacityChange(id, vector)
	applyFrozenCommitmentFamilies(id, vector)
	applyFrozenWaitFamily(id, vector)
	applyFrozenSignalFamily(id, vector)
	applyFrozenNameFamilies(id, vector)
}

// D104 (2026-12-21, commitments WP02) inserts manager/commitments,
// manager/lead_absence and manager/operator_steps after manager/alerts in the
// slice-5 status surfaces and shifts every later family count pointer by three;
// the full comparison still rejects any other change to these vectors.
func applyFrozenCommitmentFamilies(id string, vector map[string]any) {
	applyManagerFamilyDelta(id, vector, 31, 11, [][2]string{
		{"manager/commitments", "commitment.read"}, {"manager/lead_absence", "controller.status"},
		{"manager/operator_steps", "controller.status"},
	})
}

// D108 (2026-12-21, declared-waits WP01) adds manager/waits after the D104 families.
func applyFrozenWaitFamily(id string, vector map[string]any) {
	applyManagerFamilyDelta(id, vector, 34, 14, [][2]string{{"manager/waits", "wait.list"}})
}

// D128 (2026-12-24, external-signals WP01) adds manager/signals before manager/waits.
func applyFrozenSignalFamily(id string, vector map[string]any) {
	applyManagerFamilyDelta(id, vector, 35, 14, [][2]string{{"manager/signals", "signal.status"}})
}

// D135 (2026-12-27, agent-names-seat-limits WP02; class M of the amendment
// script internal/contracttest/amendd135) adds membership/join_seats and
// membership/seat_numbers after membership/join_intents and shifts every later
// family count pointer by two. Where a read ignores the count of
// membership/seats, it ignores the two new counts as well: a join writes all
// three. The full comparison still rejects any other change to these vectors.
func applyFrozenNameFamilies(id string, vector map[string]any) {
	const at = 20
	row := func(name, kind string) map[string]any {
		return map[string]any{"name": name, "owner": "membership", "kind": kind, "records": json.Number("0"), "read": "controller.status"}
	}
	applyFrozenFamilyDelta(id, vector, 36, at, []any{row("membership/join_seats", "index"), row("membership/seat_numbers", "record")})
	for _, site := range sliceFiveIndexedFamilySteps {
		if site.id != id {
			continue
		}
		fields, key := frozenStepField(vector, site.index, "/expect/ignore")
		ignored := frozenArray(fields[key])
		if seats := slices.Index(ignored, any(frozenFamilyCountPath(at+2))); seats >= 0 {
			fields[key] = slices.Insert(ignored, seats, any(frozenFamilyCountPath(at)), any(frozenFamilyCountPath(at+1)))
		}
	}
}

func applyManagerFamilyDelta(id string, vector map[string]any, oldCount, at int, familiesToAdd [][2]string) {
	var rows []any
	for _, row := range familiesToAdd {
		rows = append(rows, map[string]any{"name": row[0], "owner": "manager", "kind": "record",
			"records": json.Number("0"), "read": row[1]})
	}
	applyFrozenFamilyDelta(id, vector, oldCount, at, rows)
}

// applyFrozenFamilyDelta inserts rows at one index of every status family list
// that has oldCount rows, and moves every later count pointer of the vector.
func applyFrozenFamilyDelta(id string, vector map[string]any, oldCount, at int, rows []any) {
	insert := func(index int, path string) {
		fields, key := frozenStepField(vector, index, path)
		families := frozenArray(fields[key])
		if len(families) != oldCount {
			return
		}
		fields[key] = slices.Insert(families, at, slices.Clone(rows)...)
	}
	for _, site := range sliceFiveFamilySteps {
		if site.id == id {
			insert(site.index, "/expect/body/data/families")
		}
	}
	if id == "stat-cli-invalid-response" {
		insert(0, "/harness/args/response/body/data/families")
	}
	shift := func(pointer string) string {
		number, family := strings.CutPrefix(pointer, frozenFamilyCountPrefix)
		number, count := strings.CutSuffix(number, "/records")
		if i, err := strconv.Atoi(number); family && count && err == nil && i >= at {
			return frozenFamilyCountPath(i + len(rows))
		}
		return pointer
	}
	var walk func(any) any
	walk = func(value any) any {
		switch v := value.(type) {
		case string:
			return shift(v)
		case []any:
			for i := range v {
				v[i] = walk(v[i])
			}
		case map[string]any:
			out := make(map[string]any, len(v))
			for key, item := range v {
				out[shift(key)] = walk(item)
			}
			return out
		}
		return value
	}
	for key, item := range vector {
		vector[key] = walk(item)
	}
}

// D89 (2026-12-12) inserts only messaging/capacity in the D29 status
// surfaces. Apply the exact row and count-pointer shifts to the baseline;
// the full comparison still rejects changes to this row or any sibling.
// D89 (2026-12-20, slice 3 follow-up WP02): the inserted row reads through capacity.read.
func applyFrozenCapacityChange(id string, vector map[string]any) {
	insert := func(index int, path string) {
		fields, key := frozenStepField(vector, index, path)
		families := frozenArray(fields[key])
		if len(families) == 30 {
			fields[key] = slices.Insert(families, 18, any(map[string]any{
				"name": "messaging/capacity", "owner": "messaging", "kind": "record",
				"records": json.Number("0"), "read": "capacity.read",
			}))
		}
	}
	for _, site := range sliceFiveFamilySteps {
		if site.id == id {
			insert(site.index, "/expect/body/data/families")
		}
	}
	if id == "stat-cli-invalid-response" {
		insert(0, "/harness/args/response/body/data/families")
	}
	for _, site := range sliceFiveIndexedFamilySteps {
		if site.id != id {
			continue
		}
		fields, key := frozenStepField(vector, site.index, "/expect/ignore")
		var rebased []any
		for _, pointer := range frozenArray(fields[key]) {
			path, _ := pointer.(string)
			if path == frozenFamilyCountPath(18) {
				rebased = append(rebased, frozenFamilyCountPath(18))
			}
			for i := 18; i < 30; i++ {
				if path == frozenFamilyCountPath(i) {
					pointer = frozenFamilyCountPath(i + 1)
					break
				}
			}
			rebased = append(rebased, pointer)
		}
		fields[key] = rebased
	}
	if id == "stat-retry-family-refused" {
		moveFrozenFamilyCount(vector, 1, "/expect/bind", 24, 25)
		moveFrozenFamilyCount(vector, 1, "/expect/differs", 29, 30)
	}
}

func insertFrozenFamilies(vector map[string]any, index int, path string) {
	fields, key := frozenStepField(vector, index, path)
	families := frozenArray(fields[key])
	if len(families) != 28 {
		return
	}
	programs := map[string]any{
		"name": "governance/programs", "owner": "governance", "kind": "record",
		"records": json.Number("0"), "read": "controller.status",
	}
	lockouts := map[string]any{
		"name": "identity/lockouts", "owner": "identity", "kind": "index",
		"records": json.Number("0"), "read": "controller.status",
	}
	families = slices.Insert(families, 3, any(programs))
	fields[key] = slices.Insert(families, 8, any(lockouts))
}

const frozenFamilyCountPrefix = "/data/families/"

func frozenFamilyCountPath(index int) string {
	return fmt.Sprintf("%s%d/records", frozenFamilyCountPrefix, index)
}

func rebaseFrozenFamilyIgnores(vector map[string]any, index int) {
	fields, key := frozenStepField(vector, index, "/expect/ignore")
	ignored := frozenArray(fields[key])
	rebased := make([]any, 0, len(ignored)+2)
	for _, pointer := range ignored {
		path, _ := pointer.(string)
		number, family := strings.CutPrefix(path, frozenFamilyCountPrefix)
		number, count := strings.CutSuffix(number, "/records")
		if !family || !count {
			rebased = append(rebased, pointer)
			continue
		}
		i, err := strconv.Atoi(number)
		if err != nil {
			rebased = append(rebased, pointer)
			continue
		}
		// Ignore the two new counts. Existing count checks move with their families.
		switch i {
		case 3:
			rebased = append(rebased, frozenFamilyCountPath(3))
		case 7:
			rebased = append(rebased, frozenFamilyCountPath(8))
		}
		if i >= 7 {
			i += 2
		} else if i >= 3 {
			i++
		}
		rebased = append(rebased, frozenFamilyCountPath(i))
	}
	if fields != nil {
		fields[key] = rebased
	}
}

func moveFrozenFamilyCount(vector map[string]any, index int, path string, from, to int) {
	fields, key := frozenStepField(vector, index, path)
	pointers := frozenObject(fields[key])
	before := frozenFamilyCountPath(from)
	if value, ok := pointers[before]; ok {
		delete(pointers, before)
		pointers[frozenFamilyCountPath(to)] = value
	}
}

// D104, D108, D128 and D135 move the compared count from family 22 to 29.
func TestFrozenSliceFiveFamilyChangesRejectOtherChanges(t *testing.T) {
	checkFrozenSliceFiveSibling(t, frozenVectorStep{"stat-ok", 0}, "/expect/body/data/families/3/read", "controller.status", "work.read")
	checkFrozenSliceFiveSibling(t, frozenVectorStep{"stat-index-refused", 1}, "/expect/body/data/families/29/records", json.Number("1"), json.Number("0"))
	// D135: a new row of another kind, and a new count that is compared, are other changes.
	checkFrozenSliceFiveSibling(t, frozenVectorStep{"stat-ok", 0}, "/expect/body/data/families/20/kind", "index", "record")
	checkFrozenSliceFiveMutation(t, frozenVectorStep{"stat-ok", 0}, func(vector map[string]any) {
		fields, key := frozenStepField(vector, 0, "/expect/ignore")
		fields[key] = slices.DeleteFunc(frozenArray(fields[key]), func(pointer any) bool { return pointer == frozenFamilyCountPath(21) })
	}, "/expect/ignore: value changed")
}

// D30 adds one workspace reference field at each of these restore join steps.
var sliceFiveRestoreWorkspaceRefs = map[frozenVectorStep]string{
	{"rs-open-work-stalled", 20}: "example-workspace-worker",
	{"rs-open-work-stalled", 24}: "example-workspace-lead",
	{"rs-open-work-stalled", 26}: "example-workspace-lead",
	{"rs-old-attempt", 19}:       "example-workspace-lead",
	{"rs-old-attempt", 21}:       "example-workspace-lead",
}

const sliceFiveRestoreWorkspacePath = "/http/body/workspace_ref"

func TestFrozenSliceFiveRestoreWorkspaceReferences(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	var failures []string
	vectors, _ := frozenDocuments(filepath.Join(root, sliceFive), false, &failures)
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	for site, want := range sliceFiveRestoreWorkspaceRefs {
		fields, key := frozenStepField(vectors[site.id], site.index, sliceFiveRestoreWorkspacePath)
		if got := fields[key]; got != want {
			t.Errorf("%s step %d %s = %v, want %q", site.id, site.index, sliceFiveRestoreWorkspacePath, got, want)
		}
	}
}

func TestFrozenSliceFiveRestoreWorkspaceChangesRejectOtherChanges(t *testing.T) {
	for site := range sliceFiveRestoreWorkspaceRefs {
		t.Run(fmt.Sprintf("%s/%d", site.id, site.index), func(t *testing.T) {
			checkFrozenSliceFiveSibling(t, site, "/http/body/project", "example-project", "other-project")
			checkFrozenSliceFiveSibling(t, site, "/expect/body/code", "ok", "choice_required")
		})
	}
}

func compareFrozenSliceFiveVector(id string, old, current map[string]any, failures *[]string) {
	for _, site := range sliceFiveWakeSteps {
		if site.id == id {
			replaceFrozenField(old, site.index, sliceFiveWakeMessagePath, oldWakeWarning, newWakeWarning)
		}
	}
	for site, examples := range historicalFormatExamples {
		if site.id == id {
			for _, example := range examples {
				replaceFrozenField(old, site.index, example.field, json.Number("1"), json.Number("2"))
			}
		}
	}
	applyFrozenSnapshotSettings(id, old)
	applyFrozenRestoreConfirmation(id, old)
	applyFrozenFamilyChanges(id, old)
	applyFrozenSliceFiveExpiry(id, old)
	for site, reference := range sliceFiveRestoreWorkspaceRefs {
		if site.id == id {
			replaceFrozenField(old, site.index, sliceFiveRestoreWorkspacePath, nil, reference)
		}
	}
	compareFrozenDocument("frozen vector "+id, old, current, false, false, false, failures)
}

// Apply the approved transition to the baseline so the normal comparison still
// checks every field, including the new value at the allowed path.
func replaceFrozenField(vector map[string]any, index int, path string, old, new any) {
	fields, key := frozenStepField(vector, index, path)
	if fields != nil && reflect.DeepEqual(fields[key], old) {
		fields[key] = new
	}
}

func addFrozenField(vector map[string]any, index int, path string, value any) {
	fields, key := frozenStepField(vector, index, path)
	if _, exists := fields[key]; fields != nil && !exists {
		fields[key] = value
	}
}

func frozenStepField(vector map[string]any, index int, path string) (map[string]any, string) {
	steps := frozenArray(vector["steps"])
	if index >= len(steps) {
		return nil, ""
	}
	var node any = steps[index]
	parent, key, _ := strings.Cut(strings.TrimPrefix(path, "/"), "/")
	for key != "" {
		switch value := node.(type) {
		case map[string]any:
			node = value[unescapeFrozenPointerSegment(parent)]
		case []any:
			i, err := strconv.Atoi(parent)
			if err != nil || i < 0 || i >= len(value) {
				return nil, ""
			}
			node = value[i]
		default:
			return nil, ""
		}
		parent, key, _ = strings.Cut(key, "/")
	}
	return frozenObject(node), unescapeFrozenPointerSegment(parent)
}

func unescapeFrozenPointerSegment(segment string) string {
	return strings.ReplaceAll(strings.ReplaceAll(segment, "~1", "/"), "~0", "~")
}

func TestFrozenSliceFiveWakeRejectsOtherChanges(t *testing.T) {
	for _, site := range sliceFiveWakeSteps {
		t.Run(fmt.Sprintf("%s/%d", site.id, site.index), func(t *testing.T) {
			checkFrozenSliceFiveSibling(t, site, "/expect/body/warnings/0/code", "wake_not_observed", "unexpected")
		})
	}
}

func checkFrozenSliceFiveSibling(t *testing.T, site frozenVectorStep, path string, from, to any) {
	t.Helper()
	checkFrozenSliceFiveMutation(t, site, func(vector map[string]any) {
		replaceFrozenField(vector, site.index, path, from, to)
	}, path+": value changed")
}

func checkFrozenSliceFiveMutation(t *testing.T, site frozenVectorStep, mutate func(map[string]any), message string) {
	t.Helper()
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	var failures []string
	before, _ := frozenDocuments(filepath.Join(root, "internal", "contracttest", "gates", "testdata", "pre-slice-5-integration"), true, &failures)
	after, _ := frozenDocuments(filepath.Join(root, sliceFive), false, &failures)
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	mutate(after[site.id])
	compareFrozenSliceFiveVector(site.id, before[site.id], after[site.id], &failures)
	want := []string{fmt.Sprintf("frozen vector %s step %d %s", site.id, site.index, message)}
	if !slices.Equal(failures, want) {
		t.Fatalf("failures = %q, want %q", failures, want)
	}
}

func checkFrozenAcknowledgeEnums(dir string) []string {
	// D24 adds exactly these two codes to /allOf/1/properties/code/enum in
	// each acknowledgement response. Pin the preceding codes as well.
	common := strings.Fields("ok choice_required state_conflict not_found request_invalid request_too_large " +
		"version_unsupported method_not_allowed unauthenticated session_expired not_member internal_error retry_key_reused forbidden")
	cliOnly := strings.Fields("usage_invalid confirmation_required interrupted credential_missing insecure_endpoint " +
		"root_not_found unsafe_location outcome_unknown bus_unreachable response_invalid redirect_refused " +
		"response_too_large could_not_check prerequisite_missing")
	pkg, _ := load.Load(dir)
	var failures []string
	for _, surface := range []string{"op", "cli"} {
		id := "urn:agent-bus:contract:" + surface + ".governance.acknowledge.response:1"
		schema := pkg.Schemas[id]
		want := slices.Clone(common)
		if surface == "cli" {
			want = append(want, cliOnly...)
		}
		want = append(want, "busy", "seat_name_too_long") // D135 adds the second.
		if surface == "cli" {
			want = append(want, "location_not_writable") // D136: client-local, so the CLI schema only.
		}
		if schema != nil {
			allOf := frozenArray(frozenObject(schema.Doc)["allOf"])
			if len(allOf) > 1 {
				properties := frozenObject(frozenObject(allOf[1])["properties"])
				enum := frozenArray(frozenObject(properties["code"])["enum"])
				if slices.EqualFunc(enum, want, func(value any, code string) bool { return value == code }) {
					continue
				}
			}
		}
		failures = append(failures, id+" /allOf/1/properties/code/enum: changed from the D24 enumeration")
	}
	return failures
}

// Use the raw JSON loaded by Load so unmodeled members, nulls and array order
// are kept in the comparison.
func frozenDocuments(dir string, snapshotsOnly bool, failures *[]string) (vectors, fixtures map[string]map[string]any) {
	pkg, findings := load.Load(dir)
	for _, finding := range findings {
		// The snapshots intentionally contain just vectors and JSON fixtures.
		if snapshotsOnly && ((finding.File == "catalogue.json" || finding.File == "contract-tests.md") && finding.Message == "file does not exist" ||
			finding.File == "schemas" && finding.Message == "path does not exist") {
			continue
		}
		*failures = append(*failures, fmt.Sprintf("%s: %s: %s", dir, finding.File, finding.Message))
	}
	vectors = make(map[string]map[string]any)
	fixtures = make(map[string]map[string]any)
	for file, doc := range pkg.VectorDocs {
		if strings.HasPrefix(file, "vectors/fixtures/") {
			fixtures[file] = frozenObject(doc)
			continue
		}
		for _, value := range frozenArray(frozenObject(doc)["vectors"]) {
			vector := frozenObject(value)
			id, _ := vector["id"].(string)
			if id == "" || vectors[id] != nil {
				*failures = append(*failures, fmt.Sprintf("%s: empty or duplicate vector id %q", file, id))
			}
			vectors[id] = vector
		}
	}
	return vectors, fixtures
}

func compareFrozenPackages(before, after string, afterIsSnapshot bool) []string {
	var failures []string
	oldVectors, oldFixtures := frozenDocuments(before, true, &failures)
	newVectors, newFixtures := frozenDocuments(after, afterIsSnapshot, &failures)
	if !afterIsSnapshot {
		compareFrozenKnownExpired(newVectors[knownExpiredID], &failures)
		compareFrozenRepublishKeyReuse(newVectors[republishKeyReuseID], &failures)
		checkFrozenLeaseExpiryFixtures(newFixtures, &failures)
	}
	checkFreshCLIJoinSetup(oldVectors["attach-wake-hint"], newVectors["cli-join-menu-verbatim"], &failures)
	for id, old := range oldVectors {
		label := "frozen vector " + id
		current := newVectors[id]
		switch {
		case slices.Contains(retiredFrozenIDs, id):
			if current != nil {
				failures = append(failures, label+": retired id still present")
			}
		case current == nil:
			failures = append(failures, label+": missing")
		case !afterIsSnapshot && checkSupersededD109(id, current, &failures):
		default:
			workspace := slices.Contains(frozenWorkspaceIDs, id) || slices.Contains(frozenFirstUseWorkspaceIDs, id)
			compareFrozenDocument(label, old, current, slices.Contains(frozenReadinessIDs, id),
				slices.Contains(frozenWarningIDs, id), workspace, &failures)
		}
	}
	for name, old := range oldFixtures {
		label := "frozen fixture " + name
		if current := newFixtures[name]; current != nil {
			team := name == "vectors/fixtures/team.json"
			compareFrozenDocument(label, old, current, false, team, team, &failures)
		} else {
			failures = append(failures, label+": missing")
		}
	}
	slices.Sort(failures)
	return failures
}

// D25 runs the original CLI menu assertions with a freshly registered base.
func checkFreshCLIJoinSetup(attach, current map[string]any, failures *[]string) {
	steps := frozenArray(current["steps"])
	attachSteps := frozenArray(attach["steps"])
	if len(steps) != 4 || len(attachSteps) < 1 {
		return
	}
	diffFrozenJSON(cliJoinMenuLabel+" setup step 0", "", attachSteps[0], steps[0], failures)
	want := map[string]any{"harness": map[string]any{"action": "write_cli_state", "args": map[string]any{
		"actor": "worker3", "conversation": nil, "include": []any{"base"},
	}}}
	diffFrozenJSON(cliJoinMenuLabel+" setup step 1", "", want, steps[1], failures)
	current["steps"] = steps[2:]
}

func compareFrozenDocument(label string, old, current map[string]any, readiness, warning, workspace bool, failures *[]string) {
	if id, ok := strings.CutPrefix(label, "frozen vector "); ok {
		applyFrozenCurrentFormat(id, old)
		applyFrozenFormatThree(id, old)
		applyFrozenWorkActivity(id, old)
		applyFrozenBegunCancellation(id, old, current)
		applyFrozenReadFacts(id, old)
		applyFrozenLeaseExpiryChanges(id, old)
		applyFrozenLaunchProofChanges(id, old)
		applyFrozenSeatLifecycle(id, old)
		applyFrozenAwayResume(id, old)
		applyFrozenAdminSettings(id, old)
		applyFrozenFullRoles(id, old)
		applyFrozenNextStepCommands(id, old)
	}
	applyFrozenExportVersionThree(old)
	applyFrozenApprovalChanges(label, old)
	oldSteps := frozenArray(old["steps"])
	currentSteps := frozenArray(current["steps"])
	if len(oldSteps) != len(currentSteps) {
		*failures = append(*failures, fmt.Sprintf("%s /steps: step count changed from %d to %d", label, len(oldSteps), len(currentSteps)))
		return
	}
	for index, value := range oldSteps {
		step := frozenObject(value)
		updated := frozenObject(currentSteps[index])
		if label == cliJoinMenuLabel {
			cli := frozenObject(step["cli"])
			if cli["actor"] == "worker" {
				cli["actor"] = "worker3"
			}
		}
		if readiness {
			removeOwnReadiness(step, updated)
		}
		if warning {
			updateFrozenWarning(frozenObject(step["expect"]))
		}
		if workspace {
			removeWorkspaceReference(step, updated)
		}
		if label == rosterAvailableLabel && (index == 2 || index == 12) {
			addFrozenRosterSelection(step)
		}
		applyFrozenAgentNames(label, step, currentSteps[index])
		diffFrozenJSON(fmt.Sprintf("%s step %d", label, index), "", value, currentSteps[index], failures)
	}
	delete(old, "steps")
	delete(current, "steps")
	diffFrozenJSON(label, "", old, current, failures)
}

// D63 changes four HTTP missing-proof steps and one CLI refusal.
func applyFrozenLaunchProofChanges(id string, vector map[string]any) {
	var http bool
	var steps []int
	switch id {
	case "join-launch-and-scope":
		http, steps = true, []int{0, 1, 2}
	case "join-unknown-launch":
		http, steps = true, []int{0}
	case "cli-join-launch-id-unsupported":
		steps = []int{0}
	}
	for _, index := range steps {
		replaceFrozenField(vector, index, "/expect/body/code", "unsupported", "request_invalid")
		replaceFrozenField(vector, index, "/expect/body/message",
			"This build does not support the requested option, platform or provider.", "The request does not match its schema.")
		replaceFrozenField(vector, index, "/expect/body/data/pointer", "/launch_id", "/launch_proof")
		replaceFrozenField(vector, index, "/expect/body/next_step/text",
			"Choose a supported value from data.supported.", "Correct the member named by data.pointer, then send again.")
		data, key := frozenStepField(vector, index, "/expect/body/data/supported")
		if reflect.DeepEqual(data[key], []any{}) {
			delete(data, key)
		}
		addFrozenField(vector, index, "/expect/body/data/reason", "missing")
		if http {
			replaceFrozenField(vector, index, "/expect/status", json.Number("422"), json.Number("400"))
			step, key := frozenStepField(vector, index, "/request_schema")
			if step[key] == "urn:agent-bus:contract:op.session.join.request:1" {
				delete(step, key)
			}
		}
	}
}

func TestFrozenLaunchProofRejectsDrift(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	var failures []string
	before, _ := frozenDocuments(filepath.Join(root, "internal", "contracttest", "gates", "testdata", "pre-slice-2"), true, &failures)
	after, _ := frozenDocuments(filepath.Join(root, sliceOne), false, &failures)
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	const id = "join-unknown-launch"
	const label = "frozen vector " + id
	replaceFrozenField(after[id], 0, "/expect/body/data/pointer", "/launch_proof", "/launch_id")
	replaceFrozenField(after[id], 0, "/expect/body/status", "refused", "ok")
	compareFrozenDocument(label, before[id], after[id], false, false, false, &failures)
	slices.Sort(failures)
	want := []string{
		label + " step 0 /expect/body/data/pointer: value changed",
		label + " step 0 /expect/body/status: value changed",
	}
	if !slices.Equal(failures, want) {
		t.Fatalf("failures = %q, want %q", failures, want)
	}
}

const frozenLeaseWaitPath = "/harness/args/seconds"

// D53 records the exact fixture switch and timing edits for these nine vectors.
var frozenLeaseExpiryChanges = map[string][]struct {
	index    int
	path     string
	old, new any
}{
	"lx-gone": {
		{1, frozenLeaseWaitPath, json.Number("8"), json.Number("88")},
	},
	"lx-rejoin": {
		{1, frozenLeaseWaitPath, json.Number("8"), json.Number("88")},
	},
	"lx-retired": {
		{2, frozenLeaseWaitPath, json.Number("22"), json.Number("133")},
	},
	"lx-wake-stale": {
		{2, frozenLeaseWaitPath, json.Number("7"), json.Number("88")},
	},
	"lx-begin-before-expiry": {
		{2, frozenLeaseWaitPath, json.Number("4"), json.Number("46")},
		{4, frozenLeaseWaitPath, json.Number("3"), json.Number("46")},
		{5, "/note",
			"About one second after the original lease deadline, and before the renewed one, the claim is still leased.",
			"About 8 s after the original lease deadline and 38 s before the renewed one, the claim is still leased."},
	},
	"lx-expired-before-sweep": {
		{2, frozenLeaseWaitPath, json.Number("8"), json.Number("88")},
	},
	"lx-lead-reads-renew": {
		{1, frozenLeaseWaitPath, json.Number("4"), json.Number("46")},
		{2, "/http/query/wait_seconds", "4", "46"},
		{2, "/expect/elapsed_min_seconds", json.Number("4"), json.Number("46")},
		{3, frozenLeaseWaitPath, json.Number("4"), json.Number("46")},
		{3, "/note",
			"8 s since the stop and 4 s since the held read answered: past the lease if only writes renewed, inside it because the held read renewed at its final authorization.",
			"The plain read follows 92 s of configured waits since initial authorization of the held read. The initial renewal alone would have expired 8 s earlier. Final authorization renewed the lease, leaving about 38 s."},
		{5, frozenLeaseWaitPath, json.Number("4"), json.Number("46")},
		{6, "/note",
			"12 s after its last write, twice the 6 s test lease, the lead is still idle: its reads renewed it.",
			"The lead is still idle 46 s after the plain read and 92 s after final authorization of the held read. The plain read renewed the lease, whose previous deadline passed about 8 s ago."},
	},
	"lx-restart-floor": {
		{6, frozenLeaseWaitPath, json.Number("10"), json.Number("88")},
		{6, "/note",
			"Ten seconds stopped is at least 3 s past the old 6 s lease plus the 1 s sweep window.",
			"With the server stopped, 88 s takes the sessions at least 4 s past their old deadlines before restart."},
		{8, frozenLeaseWaitPath, json.Number("2"), json.Number("3")},
		{8, "/note",
			"At about R + 2, the lead refresh, operator status and alert read are about 4 s before the R + 6 floor.",
			"At about R + 3, the lead refresh, operator status and alert read start with about 81 s before the R + 84 floor."},
		{12, frozenLeaseWaitPath, json.Number("2"), json.Number("43")},
		{12, "/note",
			"At about R + 4, the second lead refresh is about 2 s before the R + 6 floor.",
			"At about R + 46, the second lead refresh has about 38 s before the R + 84 floor."},
		{14, frozenLeaseWaitPath, json.Number("4"), json.Number("46")},
		{14, "/note",
			"At about R + 8, the late checks have at least 1 s of margin after the R + 6 floor plus the 1 s sweep window, and about 2 s before the lead’s renewed lease ends.",
			"At about R + 92, the worker is about 8 s past the R + 84 floor, and the lead has about 38 s left on its renewed lease."},
	},
	"lx-restart-floor-live": {
		{6, frozenLeaseWaitPath, json.Number("3"), json.Number("46")},
		{6, "/note",
			"Three seconds stopped leaves about 3 s on the freshly renewed 6 s worker lease at restart. The status, stop and startup overhead can total up to 2 s while leaving at least 1 s before the old deadline.",
			"After 46 s stopped, the old worker lease has about 38 s left for the restart to floor it."},
		{8, frozenLeaseWaitPath, json.Number("4"), json.Number("46")},
		{8, "/note",
			"At about R + 4, the worker status and refresh are at least 1 s after the old lease deadline and about 2 s before the R + 6 floor.",
			"At about R + 46, the worker status and refresh follow the old deadline by at least 8 s and precede the R + 84 floor by about 38 s."},
		{11, frozenLeaseWaitPath, json.Number("4"), json.Number("46")},
		{11, "/note",
			"At about R + 8, the reviewer check has at least 1 s of margin after the R + 6 floor plus the 1 s sweep window, and is about 2 s before the worker’s renewed lease ends.",
			"At about R + 92, the reviewer is about 8 s past the R + 84 floor, and the worker has about 38 s left on its renewed lease."},
	},
}

func applyFrozenLeaseExpiryChanges(id string, vector map[string]any) {
	changes, ok := frozenLeaseExpiryChanges[id]
	if !ok {
		return
	}
	if _, exists := vector["setup"]; !exists {
		vector["setup"] = "lease-expiry-team"
	}
	for _, change := range changes {
		replaceFrozenField(vector, change.index, change.path, change.old, change.new)
	}
}

// These D53 fixtures replace the shared setup for the frozen lease vectors.
// D112 adds the settings fixture value to the project fixture and makes its
// export version 3, which states no timer, limit or capacity.
func checkFrozenLeaseExpiryFixtures(fixtures map[string]map[string]any, failures *[]string) {
	for _, fixture := range []struct {
		path, want string
	}{
		{"vectors/fixtures/lease-expiry-project.json", "bbccf14285f518b7fb56739372cf17e772a7d9c4e6388a9aa13f0ff52668fea1"},
		{"vectors/fixtures/lease-expiry-team.json", "be5b7aae6d185d9fda8b74425b4e0ccd9f6989c4aa5e39c1d3de59870fbb4e29"},
	} {
		// The digest is of the fixture before D135, so a copy is taken back.
		var before map[string]any
		raw, err := json.Marshal(fixtures[fixture.path])
		if err == nil {
			decoder := json.NewDecoder(bytes.NewReader(raw))
			decoder.UseNumber()
			err = decoder.Decode(&before)
		}
		if err == nil {
			revertFrozenAgentNames(before)
			raw, err = json.Marshal(before)
		}
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != fixture.want {
			*failures = append(*failures, "frozen fixture "+fixture.path+": differs from D53")
		}
	}
}

func TestFrozenLeaseExpiryRejectsOtherChanges(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	var failures []string
	before, _ := frozenDocuments(filepath.Join(root, "internal", "contracttest", "gates", "testdata", "pre-slice-2"), true, &failures)
	after, _ := frozenDocuments(filepath.Join(root, sliceOne), false, &failures)
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	const id = "lx-lead-reads-renew"
	const label = "frozen vector " + id
	const sibling = "/expect/status"
	replaceFrozenField(after[id], 2, sibling, json.Number("200"), json.Number("409"))
	replaceFrozenField(after[id], 1, frozenLeaseWaitPath, json.Number("46"), json.Number("47"))
	compareFrozenDocument(label, before[id], after[id], true, false, false, &failures)
	want := []string{
		label + " step 1 " + frozenLeaseWaitPath + ": value changed",
		label + " step 2 " + sibling + ": value changed",
	}
	if !slices.Equal(failures, want) {
		t.Fatalf("failures = %q, want %q", failures, want)
	}
}

// Slice 5b adds just these required members and one format-zero CLI check.
func applyFrozenFormatThree(id string, vector map[string]any) {
	epoch := json.Number("1")
	switch id {
	case "id-register-other-bearer":
		replaceFrozenField(vector, 3, "/store/records/0/body/epoch", nil, epoch)
	case knownExpiredID:
		replaceFrozenField(vector, 1, "/store_write/record/epoch", nil, epoch)
	case "ret-idle":
		for _, step := range []int{7, 11} {
			replaceFrozenField(vector, step, "/store/records/0/body/identity_epoch", nil, epoch)
		}
	case "st-older-format":
		steps := frozenArray(vector["steps"])
		if len(steps) != 3 {
			return
		}
		run := frozenObject(steps[2])
		migrate := maps.Clone(run)
		cli := maps.Clone(frozenObject(run["cli"]))
		argv := slices.Clone(frozenArray(cli["argv"]))
		argv[2] = "migrate"
		cli["argv"] = argv
		migrate["cli"] = cli
		expect := maps.Clone(frozenObject(run["expect"]))
		expect["schema"] = "urn:agent-bus:contract:cli.controller.migrate.response:1"
		body := maps.Clone(frozenObject(expect["body"]))
		body["operation"] = "controller.migrate"
		expect["body"] = body
		migrate["expect"] = expect
		vector["steps"] = append(steps, migrate)
	}
}

// D17 binds the selection at this path on the initial and return-to-available reads.
func addFrozenRosterSelection(step map[string]any) {
	expect := frozenObject(step["expect"])
	data := frozenObject(frozenObject(expect["body"])["data"])
	available := frozenArray(data["available"])
	frozenObject(available[0])["selection"] = "example-selection"
	bind := frozenObject(expect["bind"])
	if bind == nil {
		bind = make(map[string]any)
		expect["bind"] = bind
	}
	bind["/data/available/0/selection"] = "worker3.selection"
}

func removeOwnReadiness(old, current map[string]any) {
	expect := frozenObject(old["expect"])
	body := frozenObject(expect["body"])
	if body["operation"] != "session.status" || body["status"] != "ok" {
		return
	}
	http := frozenObject(old["http"])
	actor, _ := http["actor"].(string)
	if actor == "" || frozenObject(http["auth"])["bearer"] != actor+".session_bearer" {
		return
	}
	oldSessions := frozenArray(frozenObject(body["data"])["sessions"])
	currentExpect := frozenObject(current["expect"])
	currentBody := frozenObject(currentExpect["body"])
	currentSessions := frozenArray(frozenObject(currentBody["data"])["sessions"])
	for i, value := range oldSessions {
		path := fmt.Sprintf("/data/sessions/%d", i)
		if i >= len(currentSessions) || frozenObject(expect["vars"])[path+"/id"] != actor+".session" {
			continue
		}
		if _, exists := frozenObject(value)["readiness"]; exists {
			continue
		}
		session := frozenObject(currentSessions[i])
		if readiness := frozenObject(session["readiness"]); readiness != nil {
			delete(session, "readiness")
			for field := range readiness {
				removeNewPointer(expect, currentExpect, "bind", path+"/readiness/"+jsonPointerSegment(field))
			}
		}
	}
}

func updateFrozenWarning(value any) {
	switch value := value.(type) {
	case map[string]any:
		if value["code"] == "wake_not_observed" && value["message"] == oldWakeWarning {
			value["message"] = newWakeWarning
		}
		for _, child := range value {
			updateFrozenWarning(child)
		}
	case []any:
		for _, child := range value {
			updateFrozenWarning(child)
		}
	}
}

func removeWorkspaceReference(old, current map[string]any) {
	if old["request_schema"] == "urn:agent-bus:contract:op.session.join.request:1" {
		oldBody := frozenObject(frozenObject(old["http"])["body"])
		body := frozenObject(frozenObject(current["http"])["body"])
		if _, exists := oldBody["workspace_ref"]; !exists {
			if ref, ok := body["workspace_ref"].(string); ok && ref != "" {
				delete(body, "workspace_ref")
				removeNewPointer(old, current, "subst", "/http/body/workspace_ref")
			}
		}
	}
	oldArgs := frozenArray(frozenObject(old["cli"])["argv"])
	cli := frozenObject(current["cli"])
	args := frozenArray(cli["argv"])
	if len(oldArgs) >= 3 && slices.Equal(oldArgs[:3], []any{"agent-bus", "session", "join"}) &&
		!slices.Contains(oldArgs, any("--workspace-ref")) && len(args) == len(oldArgs)+2 && args[len(oldArgs)] == "--workspace-ref" {
		if ref, ok := args[len(oldArgs)+1].(string); ok && ref != "" {
			cli["argv"] = args[:len(oldArgs)]
			removeNewPointer(old, current, "subst", fmt.Sprintf("/cli/argv/%d", len(oldArgs)+1))
		}
	}
}

func removeNewPointer(old, current map[string]any, member, path string) {
	if _, exists := frozenObject(old[member])[path]; exists {
		return
	}
	pointers := frozenObject(current[member])
	if _, exists := pointers[path]; exists {
		delete(pointers, path)
		if len(pointers) == 0 {
			if _, existed := old[member]; !existed {
				delete(current, member)
			}
		}
	}
}

func diffFrozenJSON(label, path string, old, current any, failures *[]string) {
	if reflect.DeepEqual(old, current) {
		return
	}
	switch old := old.(type) {
	case map[string]any:
		if current, ok := current.(map[string]any); ok {
			for key, value := range old {
				child := path + "/" + jsonPointerSegment(key)
				if updated, exists := current[key]; exists {
					diffFrozenJSON(label, child, value, updated, failures)
				} else {
					*failures = append(*failures, fmt.Sprintf("%s %s: field removed", label, child))
				}
			}
			for key := range current {
				if _, exists := old[key]; !exists {
					*failures = append(*failures, fmt.Sprintf("%s %s/%s: field added", label, path, jsonPointerSegment(key)))
				}
			}
			return
		}
	case []any:
		if current, ok := current.([]any); ok && len(current) == len(old) {
			for i, value := range old {
				diffFrozenJSON(label, fmt.Sprintf("%s/%d", path, i), value, current[i], failures)
			}
			return
		}
	}
	*failures = append(*failures, fmt.Sprintf("%s %s: value changed", label, path))
}

func jsonPointerSegment(key string) string {
	return strings.ReplaceAll(strings.ReplaceAll(key, "~", "~0"), "/", "~1")
}

func frozenObject(value any) map[string]any {
	object, _ := value.(map[string]any)
	return object
}

func frozenArray(value any) []any {
	array, _ := value.([]any)
	return array
}

func TestFrozenFieldsRejectsSliceFiveChange(t *testing.T) {
	control := copyPackages(t)
	// Copy the pinned baselines so the control exercises the same gate as CI.
	for _, name := range []string{"pre-slice-2", "pre-slice-5-integration"} {
		path := filepath.Join("internal", "contracttest", "gates", "testdata", name)
		copyFrozenPackage(t, control, path)
	}
	editFrozenVector(t, control, sliceFive, filepath.Join("vectors", "retention.json"), "ret-idle", "ret-idle-renamed", false)
	want := []string{"frozen vector ret-idle: missing"}
	if got := checkFrozenFields(control); !slices.Equal(got, want) {
		t.Fatalf("failures = %q, want %q", got, want)
	}
}

// D103 adds the current expiry to every ok refresh. Slice 5 masks it on these
// refresh expectations and their stored receipts.
func applyFrozenSliceFiveExpiry(id string, vector map[string]any) {
	responses := map[string][]int{"ret-settled-reservation": {1, 3}, "ret-protected": {7, 8}, "ret-live-replay": {6}}
	receipts := map[string][]int{"ret-settled-reservation": {6, 7, 14}, "ret-protected": {16, 17, 32, 33}}
	steps := frozenArray(vector["steps"])
	for _, index := range responses[id] {
		expect := frozenObject(frozenObject(steps[index])["expect"])
		expect["ignore"] = append(frozenArray(expect["ignore"]), "/data/expiry")
	}
	for _, index := range receipts[id] {
		store := frozenObject(frozenObject(steps[index])["store"])
		record := frozenObject(frozenArray(store["records"])[0])
		record["ignore"] = append(frozenArray(record["ignore"]), "/result/data/expiry")
	}
}

// D89 adds begin activity facts to these exact frozen delivery records.
func applyFrozenWorkActivity(id string, vector map[string]any) {
	sites := map[string][2]int{"st-c1": {1, 11}, "st-g": {4, 10}, "st-request-expiry": {2, 10}}
	site, ok := sites[id]
	if !ok {
		return
	}
	steps := frozenArray(vector["steps"])
	expect := frozenObject(frozenObject(steps[site[0]])["expect"])
	ignore := frozenArray(expect["ignore"])
	expect["ignore"] = slices.DeleteFunc(ignore, func(value any) bool { return value == "/data/delivery/updated_at" })
	expect["bind"] = map[string]any{"/data/delivery/updated_at": "activity." + id}
	replaceFrozenField(vector, site[1], "/store/records/0/body/last_activity_at", nil, "2000-01-01T00:00:00.000Z")
	replaceFrozenField(vector, site[1], "/store/records/0/body/episode_seq", nil, json.Number("2"))
	replaceFrozenField(vector, site[1], "/store/records/0/vars/~1last_activity_at", nil, "activity."+id)
}

// D89 (2026-12-20, slice 3 follow-up WP03) adds the FR-005 work.read members
// to these exact frozen reads, and the WP05 completion adds the delivery stall
// stamp to one restore record; every other field stays compared.
func applyFrozenReadFacts(id string, vector map[string]any) {
	const at = "2000-01-01T00:00:00.000Z"
	switch id {
	case "work-cancel-begun":
		addFrozenField(vector, 4, "/expect/body/data/obligations/0/cancellation",
			map[string]any{"requested_by": "s-example0000000000000000020", "requested_at": at})
		addFrozenField(vector, 4, "/expect/vars/~1data~1obligations~10~1cancellation~1requested_by", "lead.session")
		addFrozenField(vector, 4, "/expect/ignore", []any{"/data/obligations/0/cancellation/requested_at"})
	case "work-successor-lead":
		addFrozenField(vector, 11, "/expect/body/data/obligations/0/stall", map[string]any{"rule": "delivery_stalled", "since": at})
		addFrozenField(vector, 11, "/expect/ignore", []any{"/data/obligations/0/stall/since"})
	case "rs-open-work-stalled":
		// The slice-5 restore stamps the stalled delivery record (PP-6), since ignored.
		addFrozenField(vector, 14, "/store/records/0/body/stall", map[string]any{"rule": "delivery_stalled", "since": at})
		ignore := []any{"/revision", "/generation", "/created_at", "/updated_at", "/message/sequence"}
		replaceFrozenField(vector, 14, "/store/records/0/ignore", ignore, append(slices.Clone(ignore), "/stall/since"))
	}
}

// Slice 3 freeze row D89 replaces only the begun-cancel expectation and inserts
// one assignee notice read. Pin both complete additions before normalizing;
// every original request, final read and sibling vector remains compared.
func applyFrozenBegunCancellation(id string, old, current map[string]any) {
	if id != "work-cancel-begun" {
		return
	}
	oldSteps, steps := frozenArray(old["steps"]), frozenArray(current["steps"])
	if len(oldSteps) != 4 || len(steps) != 5 {
		return
	}
	for _, pin := range []struct {
		value any
		want  string
	}{
		{frozenObject(steps[2])["expect"], "13d8de6d5fd518d893277764e9d3cf715523635d3958ef145df5f9e39cda6aab"},
		{steps[3], "0507350e2144fcf60bc7ed9d40f331af53bbc68e875a29e6ef1b3251888e5c84"},
	} {
		raw, err := json.Marshal(pin.value)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != pin.want {
			return
		}
	}
	if old["title"] == "Once begun, a cancel without force is refused" {
		old["title"] = "Begun cancellation notifies only the assignee and keeps work open"
	}
	frozenObject(oldSteps[2])["expect"] = frozenObject(steps[2])["expect"]
	old["steps"] = slices.Insert(oldSteps, 3, steps[3])
}

// D99 and D103 (seat-lifecycle-defects, 2026-12-20): ok session.refresh and
// continuity session.join results carry the project's current expiry, and a
// stale session's reads carry the acknowledgement_stale warning. Exactly these
// steps change; every other field stays frozen.
func applyFrozenSeatLifecycle(id string, vector map[string]any) {
	expiry := func(lease, retirement, notBegun int64) map[string]any {
		n := func(v int64) json.Number { return json.Number(strconv.FormatInt(v, 10)) }
		return map[string]any{
			"session_lease_seconds": n(lease), "heartbeat_seconds": n(2), "retirement_seconds": n(retirement),
			"observation_interval_seconds": n(2), "handover_lease_seconds": n(4), "join_intent_seconds": n(120),
			"launch_join_seconds": n(4), "stall_not_begun_seconds": n(notBegun),
		}
	}
	team, leaseExpiry := expiry(6, 12, 8), expiry(84, 45, 84)
	steps := map[string][]int{
		"cli-lost-begin": {6}, "rec-rejoin-rotation-lost": {5}, "ses-refresh": {0, 1, 2}, "st-a2": {8, 9},
		"msg-delivery-nonparty-evidence": {4}, "work-stalled-resume": {6}, "work-stalled-finish": {4},
		"work-force-cancel": {8}, "work-reconcile-destination": {6}, "work-reconcile": {6},
		"work-lead-rejoin-alert": {6}, "work-destination-no-dedup": {6},
	}
	leaseSteps := map[string][]int{"lx-rejoin": {3, 5}, "lx-restart-floor": {9, 13, 19}, "lx-restart-floor-live": {3, 10}}
	for _, index := range steps[id] {
		addFrozenField(vector, index, "/expect/body/data/expiry", team)
	}
	for _, index := range leaseSteps[id] {
		addFrozenField(vector, index, "/expect/body/data/expiry", leaseExpiry)
	}
	if id != republishKeyReuseID {
		return
	}
	for _, index := range []int{4, 8, 11} {
		warnings, key := frozenStepField(vector, index, "/expect/body/warnings")
		if warnings != nil && reflect.DeepEqual(warnings[key], []any{}) {
			warnings[key] = []any{map[string]any{"code": "acknowledgement_stale",
				"message": "Some of your instructions changed. Run the command to read them, then acknowledge the digest it shows.",
				"command": "agent-bus governance inspect --conversation example-conv-worker"}}
		}
	}
	if cites := frozenArray(vector["cites"]); !slices.Contains(cites, any("D99")) {
		vector["cites"] = append(cites, "D99")
	}
}

// D109 rewords the not_member next step. Every other frozen field stays compared.
func applyFrozenAwayResume(id string, vector map[string]any) {
	const oldText = "Ask the project lead to add this session, then send again."
	const newText = "Run next_step.command when one is given; otherwise stop and report it to the project lead."
	for _, index := range map[string][]int{
		"cli-replay-not-ok": {11, 17}, "dep-leave": {3}, "dep-revoke": {6}, "hc-bearer-kind-left": {2},
		"lx-retired": {6}, "msg-not-member": {2}, "msg-send-membership-switch": {11, 12}, "ret-protected": {26},
		"ses-remove": {3}, "ses-status-other": {1},
	}[id] {
		replaceFrozenField(vector, index, "/expect/body/next_step/text", oldText, newText)
	}
	// Store format 5 adds four members to every stored session.
	for _, index := range map[string][]int{"st-e": {7}, "st-c1": {10}}[id] {
		for member, value := range map[string]any{"away_since": nil, "away_episode": json.Number("0"), "retirement": nil, "returned_at": nil} {
			addFrozenField(vector, index, "/store/records/0/body/"+member, value)
		}
	}
	applyFrozenAwayCounter(vector)
	// D109: the reviewer's lapse after the 7 s wait makes it away, not gone
	// (seat-lifecycle-resume WP04, 2026-12-21). The rule_applied log line the
	// vector guards is unchanged.
	if id == "log-rule-applied" {
		replaceFrozenField(vector, 2, "/expect/body/data/sessions/away", json.Number("0"), json.Number("1"))
		replaceFrozenField(vector, 2, "/expect/body/data/sessions/gone", json.Number("1"), json.Number("0"))
	}
}

// D109 (K-12) adds the away count to every session counter object. The count
// must be present, and stays compared like any other field.
func applyFrozenAwayCounter(value any) {
	switch node := value.(type) {
	case map[string]any:
		counter := len(node) == 5
		for _, state := range []string{"idle", "working", "gone", "left", "retired"} {
			_, present := node[state]
			counter = counter && present
		}
		if counter {
			node["away"] = json.Number("0")
		}
		for _, child := range node {
			applyFrozenAwayCounter(child)
		}
	case []any:
		for _, child := range node {
			applyFrozenAwayCounter(child)
		}
	}
}

// D112 moves timers, limits, capacities and floors to the settings file. These
// frozen vectors gain the settings fixture value for what their own
// publication states, and the mint-guard refusals gain the limit, the
// occupancy and who sets it. Nothing else in them changes.
var frozenAdminSettings = func() map[string]string {
	const other = `{"projects":{"example-other":{"role_limits":{"worker":3},"role_capacity":{"worker":2}}}}`
	return map[string]string{
		"attach-readiness-timing":     `{"projects":{"example-readiness-timing":{"observation_interval_seconds":4,"role_limits":{"worker":3},"role_capacity":{"worker":2}}}}`,
		"msg-delivery-other-project":  other,
		"msg-recipient-project-scope": other,
		"msg-send-membership-switch":  other,
		"work-assign-lead-only":       other,
	}
}()

var frozenRoleFullSteps = map[string]int{"join-slot-full": 4, "join-approval-kept-on-slot-failure": 6, "roster-available": 11}

var frozenRoleFull = map[string]any{"limit": json.Number("1"), "occupancy": json.Number("1"), "source": "admin_settings"}

func applyFrozenAdminSettings(id string, vector map[string]any) {
	if id == "gov-export-invalid" {
		// The member this vector named was a role's limit, which an export no
		// longer has. It now names a grant, which is still a team rule.
		replaceFrozenField(vector, 0, "/http/body/export/roles/0/grants",
			[]any{"send", "respond", "assign", "roster", "remove", "reconcile", "observe"}, []any{"send", "example-unknown"})
		replaceFrozenField(vector, 0, "/expect/body/data/pointer", "/export/roles/0/limit", "/export/roles/0/grants/1")
	}
	if id == "join-approval-gate" {
		// A digest other than the one presented now names the join read.
		replaceFrozenField(vector, 4, "/expect/body/next_step/command", nil,
			"agent-bus session join --conversation example-conv-lead --project example-project --role lead")
	}
	if raw, ok := frozenAdminSettings[id]; ok {
		decoder := json.NewDecoder(strings.NewReader(raw))
		decoder.UseNumber()
		var value map[string]any
		if err := decoder.Decode(&value); err != nil {
			panic(err)
		}
		vector["admin_settings"] = value
	}
	if index, ok := frozenRoleFullSteps[id]; ok {
		for member, value := range frozenRoleFull {
			addFrozenField(vector, index, "/expect/body/data/"+member, value)
		}
	}
	applyFrozenSettingsReports(id, vector)
}

// D112 reports the settings file of a store at format 7: controller migrate
// names it, and controller status adds the six settings members. The file's
// path is compared, and its digest is ignored because the file has the hat.
func applyFrozenSettingsReports(id string, vector map[string]any) {
	const at = "/expect/body/data/"
	file := func(member string, value any) map[string]any {
		return map[string]any{"path": "/example/path/admin-settings.json", "sha256": strings.Repeat("0", 64), member: value}
	}
	report := func(index int, ignored ...any) {
		addFrozenField(vector, index, "/expect/templates", map[string]any{"/data/admin_settings/path": "{root}/admin-settings.json"})
		addFrozenField(vector, index, "/expect/ignore", []any{})
		if expect, key := frozenStepField(vector, index, "/expect/ignore"); expect != nil {
			expect[key] = append(ignored, frozenArray(expect[key])...)
		}
	}
	const digest = "/data/admin_settings/sha256"
	if id == "cl-migrate-current" {
		addFrozenField(vector, 1, at+"admin_settings", file("superseded", []any{}))
		report(1, digest)
	}
	for _, site := range sliceFiveFamilySteps {
		if site.id != id {
			continue
		}
		members := map[string]any{"admin_settings": file("schema_version", json.Number("1"))}
		for _, list := range []string{"admin_settings_unmatched", "admin_settings_constrained", "combination_warnings", "short_lease", "default_limit_roles"} {
			members[list] = []any{}
		}
		ignored := []any{digest, "/data/short_lease", "/data/default_limit_roles"}
		switch id {
		case "mig-plan-current": // Its store has no project, so no role either.
			ignored = ignored[:2]
			members["admin_settings_unmatched"] = []any{map[string]any{"pointer": "/projects/example-project", "kind": "project"}}
		case "stat-ok": // The one vector that compares every list.
			ignored = ignored[:1]
			var short []any
			for _, project := range []string{"", "example-project"} {
				for _, reason := range []string{"ordinary_clients", "hosted_tick"} {
					entry := map[string]any{"seconds": json.Number("6"), "reason": reason}
					if project != "" {
						entry["project"] = project
					}
					short = append(short, entry)
				}
			}
			members["short_lease"] = short
			members["default_limit_roles"] = []any{
				map[string]any{"project": "example-project", "role": "lead"},
				map[string]any{"project": "example-project", "role": "reviewer"},
			}
		}
		for member, value := range members {
			addFrozenField(vector, site.index, at+member, value)
		}
		report(site.index, ignored...)
	}
}

// D112 makes a governance export version 3: it loses its timers and each
// role's limit and capacity, which are admin settings. The rule rewrites only
// those members of each export a frozen step sends, so any other change to
// the export or to the step is still reported.
func applyFrozenExportVersionThree(document map[string]any) {
	for _, value := range frozenArray(document["steps"]) {
		body := frozenObject(frozenObject(frozenObject(value)["http"])["body"])
		export, ok := body["export"].(map[string]any)
		if !ok {
			continue
		}
		delete(export, "expiry")
		if _, versioned := export["schema_version"]; versioned {
			export["schema_version"] = json.Number("3")
		}
		for _, role := range frozenArray(export["roles"]) {
			delete(frozenObject(role), "limit")
			delete(frozenObject(role), "capacity")
		}
	}
}

// restoreFrozenExportVersionOne puts back what D112 took out of each export of
// a digest-pinned vector: the base timers and the base limits and capacities,
// which is what those vectors stated. An export that still states one of them
// is reported.
func restoreFrozenExportVersionOne(vector map[string]any, id string, failures *[]string) {
	number := func(n int) json.Number { return json.Number(strconv.Itoa(n)) }
	for index, value := range frozenArray(vector["steps"]) {
		body := frozenObject(frozenObject(frozenObject(value)["http"])["body"])
		export, ok := body["export"].(map[string]any)
		if !ok {
			continue
		}
		_, timers := export["expiry"]
		if export["schema_version"] != json.Number("3") || timers {
			*failures = append(*failures, fmt.Sprintf("frozen vector %s step %d /http/body/export: not a version 3 export", id, index))
		}
		export["schema_version"] = json.Number("1")
		export["expiry"] = map[string]any{"session_lease_seconds": number(6), "heartbeat_seconds": number(2), "retirement_seconds": number(12),
			"observation_interval_seconds": number(2), "handover_lease_seconds": number(4), "join_intent_seconds": number(120),
			"launch_join_seconds": number(4), "stall_not_begun_seconds": number(8)}
		for _, entry := range frozenArray(export["roles"]) {
			role := frozenObject(entry)
			_, limited := role["limit"]
			if _, sized := role["capacity"]; limited || sized {
				*failures = append(*failures, fmt.Sprintf("frozen vector %s step %d /http/body/export/roles: states a limit or capacity", id, index))
			}
			role["limit"], role["capacity"] = number(1), number(0)
			if role["role"] == "worker" {
				role["limit"], role["capacity"] = number(3), number(2)
			}
		}
	}
}

// removeFrozenRoleFull takes the D112 members off a digest-pinned vector.
func removeFrozenRoleFull(vector map[string]any, index int, failures *[]string) {
	for member, want := range frozenRoleFull {
		data, key := frozenStepField(vector, index, "/expect/body/data/"+member)
		if !reflect.DeepEqual(data[key], want) {
			*failures = append(*failures, fmt.Sprintf("frozen vector step %d /expect/body/data/%s: missing D112 value", index, member))
		}
		delete(data, key)
	}
}

// Risk: the D112 allowance hides another change to a frozen vector.
func TestFrozenAdminSettingsRejectsOtherChanges(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	var failures []string
	before, _ := frozenDocuments(filepath.Join(root, "internal", "contracttest", "gates", "testdata", "pre-slice-2"), true, &failures)
	after, _ := frozenDocuments(filepath.Join(root, sliceOne), false, &failures)
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	const settings, full, migrated = "work-assign-lead-only", "join-slot-full", "cl-migrate-current"
	replaceFrozenField(after[migrated], 1, "/expect/body/data/admin_settings/superseded", []any{}, []any{"/example/other"})
	compareFrozenDocument("frozen vector "+migrated, before[migrated], after[migrated], false, false, false, &failures)
	projects := after[settings]["admin_settings"].(map[string]any)["projects"].(map[string]any)
	projects["example-other"].(map[string]any)["role_limits"].(map[string]any)["worker"] = json.Number("4")
	replaceFrozenField(after[full], 4, "/expect/body/data/occupancy", json.Number("1"), json.Number("2"))
	replaceFrozenField(after[full], 4, "/expect/status", json.Number("409"), json.Number("200"))
	compareFrozenDocument("frozen vector "+settings, before[settings], after[settings], false, true, true, &failures)
	compareFrozenDocument("frozen vector "+full, before[full], after[full], false, true, true, &failures)
	// The export rule covers only the members D112 removed: a team rule
	// changed in the same export, a setting left in it and another version
	// are each reported, and so is any other change to the one vector whose
	// request the rule rewrites.
	const export, invalid = "gov-plan-forbidden", "gov-export-invalid"
	sent := frozenObject(frozenObject(frozenObject(frozenArray(after[export]["steps"])[0])["http"])["body"])["export"].(map[string]any)
	roles := frozenArray(sent["roles"])
	frozenObject(roles[0])["instructions"] = "Example changed instructions."
	frozenObject(roles[1])["capacity"] = json.Number("0")
	sent["schema_version"] = json.Number("2")
	replaceFrozenField(after[invalid], 0, "/expect/body/data/reason", "format", "type")
	compareFrozenDocument("frozen vector "+export, before[export], after[export], false, true, true, &failures)
	compareFrozenDocument("frozen vector "+invalid, before[invalid], after[invalid], false, true, true, &failures)
	slices.Sort(failures)
	want := []string{
		"frozen vector " + migrated + " step 1 /expect/body/data/admin_settings/superseded: value changed",
		"frozen vector " + invalid + " step 0 /expect/body/data/reason: value changed",
		"frozen vector " + export + " step 0 /http/body/export/roles/0/instructions: value changed",
		"frozen vector " + export + " step 0 /http/body/export/roles/1/capacity: field added",
		"frozen vector " + export + " step 0 /http/body/export/schema_version: value changed",
		"frozen vector " + full + " step 4 /expect/body/data/occupancy: value changed",
		"frozen vector " + full + " step 4 /expect/status: value changed",
		"frozen vector " + settings + " /admin_settings/projects/example-other/role_limits/worker: value changed",
	}
	if !slices.Equal(failures, want) {
		t.Fatalf("failures = %q, want %q", failures, want)
	}
}

// D111 (next-step-commands, 2026-12-21): returned commands carry every
// required option, the project notice names the full inspect command, and the
// membership_changed replay names the operator in place of a discard command.
// Exactly these fields change; every other field stays frozen.
func applyFrozenNextStepCommands(id string, vector map[string]any) {
	const command, template = "/expect/body/next_step/command", "/expect/templates/~1next_step~1command"
	const worker, request, delivery = "s-example0000000000000000023", "m-example0000000000000000054", "d-example0000000000000000055"
	const assign = "agent-bus work assign --conversation example-conv-lead --assignee %s --subject '<subject>' --body-file -"
	const begin = "agent-bus work begin --conversation example-conv-worker --delivery %s"
	const finish = "agent-bus work finish --conversation example-conv-worker --request %s --outcome '<outcome>' --body-file -"
	const remove = "agent-bus session remove%s --session %s --dry-run"
	const conversation = " --conversation example-conv-lead"
	filled := func(index int, old, form, example, variable string) {
		replaceFrozenField(vector, index, command, old, fmt.Sprintf(form, example))
		addFrozenField(vector, index, "/expect/templates", map[string]any{"/next_step/command": fmt.Sprintf(form, variable)})
	}
	switch id {
	case "msg-kind-request":
		filled(0, "agent-bus work assign", assign, worker, "{worker.session}")
	case "msg-kind-reply":
		replaceFrozenField(vector, 0, command, "agent-bus message reply",
			"agent-bus message reply --conversation example-conv-lead --reply-to '<message>' --body-file -")
	case "msg-ack-work":
		filled(1, "agent-bus work begin", begin, delivery, "{d.r}")
	case "msg-reply-work":
		filled(1, "agent-bus work finish", finish, request, "{m.r}")
	case "ses-remove-preview-bound":
		replaceFrozenField(vector, 3, command, fmt.Sprintf(remove, "", worker), fmt.Sprintf(remove, conversation, worker))
		replaceFrozenField(vector, 3, template, fmt.Sprintf(remove, "", "{worker.session}"), fmt.Sprintf(remove, conversation, "{worker.session}"))
	case "cli-replay-not-ok":
		replaceFrozenField(vector, 17, command, "agent-bus message send --attempt exampleatt --discard", nil)
		addFrozenField(vector, 17, "/expect/body/data/actor", "operator")
		expect, key := frozenStepField(vector, 17, "/expect/templates")
		if reflect.DeepEqual(expect[key], map[string]any{"/next_step/command": "agent-bus message send --attempt {att} --discard"}) {
			delete(expect, key)
		}
	case republishKeyReuseID:
		const notice = "The instructions for project changed (digest {publish.%s.worker}). Run \"agent-bus governance inspect%s"
		const oldEnd = "\" to read them, then acknowledge with \"agent-bus governance acknowledge\"."
		const newEnd = " --conversation example-conv-worker\" to read them, then acknowledge the digest that inspect shows."
		for _, site := range []struct {
			index        int
			item, digest string
		}{{4, "0", "a"}, {8, "0", "a"}, {11, "0", "a"}, {11, "1", "b"}} {
			replaceFrozenField(vector, site.index, "/expect/templates/~1data~1items~1"+site.item+"~1message~1body",
				fmt.Sprintf(notice, site.digest, oldEnd), fmt.Sprintf(notice, site.digest, newEnd))
		}
	}
}

// The D111 exception rewrites only the old command: any other value at the
// same field, and any sibling field, is still reported.
func TestFrozenNextStepCommandsRejectOtherChanges(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	for _, mutation := range []struct{ path, want string }{
		{"/expect/body/next_step/command", "value changed"},
		{"/expect/body/next_step/text", "value changed"},
	} {
		var failures []string
		old, _ := frozenDocuments(filepath.Join(root, "internal", "contracttest", "gates", "testdata", "pre-slice-2"), true, &failures)
		current, _ := frozenDocuments(filepath.Join(root, sliceOne), false, &failures)
		if len(failures) != 0 {
			t.Fatal(failures)
		}
		const id = "msg-ack-work"
		fields, key := frozenStepField(current[id], 1, mutation.path)
		fields[key] = "agent-bus work begin"
		compareFrozenDocument("frozen vector "+id, old[id], current[id], false, false, false, &failures)
		want := []string{"frozen vector " + id + " step 1 " + mutation.path + ": " + mutation.want}
		if !slices.Equal(failures, want) {
			t.Fatalf("failures = %q, want %q", failures, want)
		}
	}
}

// D135 (agent-names-seat-limits, 2026-12-27): a join from a session creates a
// seat, so an ordinary session carries its agent name. The frozen vectors were
// amended by the committed script internal/contracttest/amendd135, class by
// class (freeze.md D135, item 5). Exactly these rewrites are applied to the
// baseline, and only where the current vector holds the rewrite, so every
// other field stays frozen:
//   - a null seat of a session view, a stored session record or an away alert
//     becomes the sample "example-seat", bound or compared as a variable
//     named "<session variable>.seat", or left unruled inside an ignored
//     subtree (classes A, B, C, E and G);
//   - a null seat of a roster eligible entry becomes {id, state: ready} with
//     the same rule at its id (class F);
//   - a wait's declared_by gains the seat, and a role in end.by becomes the
//     seat (classes H and I);
//   - "seat none" in an away text becomes the seat, in the sample and in its
//     template (class E);
//   - the role_owner_ambiguous refusal gains its command (class J);
//   - the machine names of the companion table are shortened.
//
// A session of a pinned earlier binary keeps its null seat (class D), which
// needs no rule here.
const frozenSeatSample = "example-seat"

var frozenSeatVariable = regexp.MustCompile(`^[a-z0-9_.]+\.seat$`)
var frozenAwayTemplate = regexp.MustCompile(`seat \{[a-z0-9_.]+\.seat\}`)
var frozenOwnerSeatSample = regexp.MustCompile(`^agent-bus commitment create --conversation [a-z0-9-]+ --owner-seat example-seat --statement '<statement>'$`)
var frozenOwnerSeatTemplate = regexp.MustCompile(`^agent-bus commitment create --conversation [a-z0-9-]+ --owner-seat \{[a-z0-9_.]+\.seat\} --statement '<statement>'$`)
var frozenSeatViews = regexp.MustCompile(`^(/data/session|/data/sessions/[0-9]+|.*/alert/away|)$`)
var frozenEligible = regexp.MustCompile(`^/data/eligible/[0-9]+$`)

// The companion table of the script, by where a change is allowed: a fixture
// file, a vector id, or "" for any frozen vector.
var frozenMachineChanges = []struct{ where, old, new string }{
	{"", "example-machine-worker", "example-m-worker"},
	{"frozen fixture vectors/fixtures/project.json", "example-machine-worker", "example-m-worker"},
	{"frozen fixture vectors/fixtures/project.json", "example-machine-reviewer", "example-m-reviewer"},
	{"frozen fixture vectors/fixtures/lease-expiry-project.json", "example-machine-worker", "example-m-worker"},
	{"frozen fixture vectors/fixtures/lease-expiry-project.json", "example-machine-reviewer", "example-m-reviewer"},
	{"frozen fixture vectors/fixtures/program_team.json", "example-machine-other-worker", "example-m-other-worker"},
	{"frozen fixture vectors/fixtures/program_team.json", "example-machine-other-worker-2", "example-m-other-worker-2"},
	{"frozen vector roster-waits", "example-machine-reviewer", "example-m-reviewer"},
	{"frozen vector join-slot-full", "example-machine-worker3", "example-m-worker3"},
	{"frozen vector msg-operator-role-handoff", "example-machine-worker3", "example-m-worker3"},
	{"frozen vector roster-available", "example-machine-worker3", "example-m-worker3"},
	{"frozen vector roster-available", "example-machine-worker4", "example-m-worker4"},
	{"frozen vector attach-readiness-timing", "example-machine-worker3", "example-m-w3"},
	{"frozen vector rs-open-work-stalled", "example-machine-new-worker", "example-m-new-worker"},
}

func applyFrozenAgentNames(label string, old, current any) {
	switch old := old.(type) {
	case map[string]any:
		current := frozenObject(current)
		if current == nil {
			return
		}
		if body, updated := frozenObject(old["body"]), frozenObject(current["body"]); body != nil && updated != nil {
			names := frozenAgentNames{old: old, current: current}
			names.owner(body, updated)
			names.walk("", body, updated)
		}
		for key, value := range old {
			if text, ok := value.(string); ok {
				old[key] = frozenMachine(label, text, current[key])
			} else {
				applyFrozenAgentNames(label, value, current[key])
			}
		}
	case []any:
		current := frozenArray(current)
		for i, value := range old {
			if i >= len(current) {
				return
			}
			if text, ok := value.(string); ok {
				old[i] = frozenMachine(label, text, current[i])
			} else {
				applyFrozenAgentNames(label, value, current[i])
			}
		}
	}
}

func frozenMachine(label, old string, current any) string {
	for _, change := range frozenMachineChanges {
		vector := strings.HasPrefix(label, "frozen vector ")
		if old == change.old && current == change.new && (change.where == label || change.where == "" && vector) {
			return change.new
		}
	}
	return old
}

// frozenAgentNames is one compared body with its rules: an expectation or a
// stored record, in the baseline and now.
type frozenAgentNames struct{ old, current map[string]any }

// ruled reports whether the current vector binds or compares pointer as a seat
// variable, and gives the baseline the same rule; or whether pointer is not
// compared at all.
func (n frozenAgentNames) ruled(pointer string) bool {
	for _, ignored := range frozenArray(n.current["ignore"]) {
		if prefix, _ := ignored.(string); prefix == pointer || strings.HasPrefix(pointer, prefix+"/") {
			return true
		}
	}
	for _, kind := range []string{"bind", "vars"} {
		name, _ := frozenObject(n.current[kind])[pointer].(string)
		if !frozenSeatVariable.MatchString(name) {
			continue
		}
		rules := frozenObject(n.old[kind])
		if rules == nil {
			rules = make(map[string]any)
			n.old[kind] = rules
		}
		if _, exists := rules[pointer]; !exists {
			rules[pointer] = name
		}
		return true
	}
	return false
}

func (n frozenAgentNames) walk(pointer string, old, current any) {
	switch old := old.(type) {
	case []any:
		current := frozenArray(current)
		for i, value := range old {
			if i < len(current) {
				n.walk(fmt.Sprintf("%s/%d", pointer, i), value, current[i])
			}
		}
	case map[string]any:
		current := frozenObject(current)
		if current == nil {
			return
		}
		n.seat(pointer, old, current)
		n.wait(pointer, old, current)
		n.awayText(pointer, old, current)
		for key, value := range old {
			n.walk(pointer+"/"+jsonPointerSegment(key), value, current[key])
		}
	}
}

func (n frozenAgentNames) seat(pointer string, old, current map[string]any) {
	seat, exists := old["seat"]
	if !exists || seat != nil {
		return
	}
	eligible := map[string]any{"id": frozenSeatSample, "state": "ready"}
	switch {
	case frozenSeatViews.MatchString(pointer) && current["seat"] == frozenSeatSample && n.ruled(pointer+"/seat"):
		old["seat"] = frozenSeatSample
	case frozenEligible.MatchString(pointer) && reflect.DeepEqual(current["seat"], eligible) && n.ruled(pointer+"/seat/id"):
		old["seat"] = eligible
	}
}

func (n frozenAgentNames) wait(pointer string, old, current map[string]any) {
	declarer, updated := frozenObject(old["declared_by"]), frozenObject(current["declared_by"])
	if declarer == nil || updated == nil {
		return
	}
	if _, exists := declarer["seat"]; !exists && updated["seat"] == frozenSeatSample && n.ruled(pointer+"/declared_by/seat") {
		declarer["seat"] = frozenSeatSample
	}
	end, ended := frozenObject(old["end"]), frozenObject(current["end"])
	if by, _ := end["by"].(string); slices.Contains([]string{"lead", "reviewer", "worker"}, by) &&
		ended["by"] == frozenSeatSample && n.ruled(pointer+"/end/by") {
		end["by"] = frozenSeatSample
	}
}

func (n frozenAgentNames) awayText(pointer string, old, current map[string]any) {
	const none = "seat none"
	text, _ := old["body"].(string)
	if away := frozenObject(frozenObject(old["alert"])["away"]); away == nil || !strings.Contains(text, none) {
		return
	}
	if sample := strings.ReplaceAll(text, none, "seat "+frozenSeatSample); current["body"] == sample {
		old["body"] = sample
	}
	at := pointer + "/body"
	templates := frozenObject(n.old["templates"])
	template, _ := templates[at].(string)
	updated, _ := frozenObject(n.current["templates"])[at].(string)
	if strings.Contains(template, none) && frozenAwayTemplate.ReplaceAllString(updated, none) == template {
		templates[at] = updated
	}
}

// owner is class J: the refusal of an ambiguous role owner now names the
// command, with the owner's seat as a template.
func (n frozenAgentNames) owner(old, current map[string]any) {
	step, updated := frozenObject(old["next_step"]), frozenObject(current["next_step"])
	command, _ := updated["command"].(string)
	const at = "/next_step/command"
	template, _ := frozenObject(n.current["templates"])[at].(string)
	if old["code"] != "role_owner_ambiguous" || step == nil || step["command"] != nil ||
		!frozenOwnerSeatSample.MatchString(command) || !frozenOwnerSeatTemplate.MatchString(template) ||
		strings.Replace(template, strings.TrimSuffix(strings.SplitN(template, "--owner-seat ", 2)[1], " --statement '<statement>'"), frozenSeatSample, 1) != command {
		return
	}
	step["command"] = command
	templates := frozenObject(n.old["templates"])
	if templates == nil {
		templates = make(map[string]any)
		n.old["templates"] = templates
	}
	if _, exists := templates[at]; !exists {
		templates[at] = template
	}
}

// revertFrozenAgentNames takes a document whose baseline is a digest back to
// its form before D135: a session seat bound or compared as a seat variable
// is null again with no rule, and the two fixture machines have their old
// names. Anything else D135 might have changed stays, and fails the digest.
func revertFrozenAgentNames(value any) {
	machines := map[string]string{"example-m-worker": "example-machine-worker", "example-m-reviewer": "example-machine-reviewer"}
	switch value := value.(type) {
	case []any:
		for i, item := range value {
			if text, ok := item.(string); ok && machines[text] != "" {
				value[i] = machines[text]
			}
			revertFrozenAgentNames(item)
		}
	case map[string]any:
		body := frozenObject(value["body"])
		for _, kind := range []string{"bind", "vars"} {
			rules := frozenObject(value[kind])
			for pointer, name := range rules {
				view, isSeat := strings.CutSuffix(pointer, "/seat")
				text, _ := name.(string)
				if body == nil || !isSeat || !frozenSeatViews.MatchString(view) || !frozenSeatVariable.MatchString(text) {
					continue
				}
				holder := map[string]any{"steps": []any{body}}
				if fields, key := frozenStepField(holder, 0, pointer); fields[key] == frozenSeatSample {
					fields[key] = nil
					delete(rules, pointer)
				}
			}
		}
		for key, item := range value {
			if text, ok := item.(string); ok && machines[text] != "" {
				value[key] = machines[text]
			}
			revertFrozenAgentNames(item)
		}
	}
}

// Risk: the D135 allowance hides another change to a frozen vector. Each
// change below is close to a class rewrite and is not one: a seat sample with
// no rule, a seat compared as a variable that is not a seat variable, an
// eligible seat in another state, another null that takes the sample, and a
// machine name the companion table does not give that vector.
func TestFrozenAgentNamesRejectsOtherChanges(t *testing.T) {
	root, err := load.FindModuleRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	var failures []string
	before, _ := frozenDocuments(filepath.Join(root, "internal", "contracttest", "gates", "testdata", "pre-slice-2"), true, &failures)
	after, _ := frozenDocuments(filepath.Join(root, sliceOne), false, &failures)
	if len(failures) != 0 {
		t.Fatal(failures)
	}
	const full, eligible, status = "join-slot-full", "roster-eligible", "ses-status"
	compare := func(id string) {
		workspace := slices.Contains(frozenWorkspaceIDs, id) || slices.Contains(frozenFirstUseWorkspaceIDs, id)
		compareFrozenDocument("frozen vector "+id, before[id], after[id], slices.Contains(frozenReadinessIDs, id), slices.Contains(frozenWarningIDs, id), workspace, &failures)
	}
	rules, key := frozenStepField(after[full], 3, "/expect/bind/~1data~1session~1seat")
	if rules[key] != "reviewer.session.seat" {
		t.Fatalf("%s step 3 binds the seat as %v", full, rules[key])
	}
	delete(rules, key)
	replaceFrozenField(after[full], 1, "/http/body/machine", "example-m-worker3", "example-m-worker4")
	replaceFrozenField(after[eligible], 0, "/expect/body/data/eligible/0/seat/state", "ready", "vacant")
	replaceFrozenField(after[status], 0, "/expect/vars/~1data~1sessions~10~1seat", "worker.session.seat", "worker.agent")
	replaceFrozenField(after[status], 0, "/expect/body/next_step", nil, frozenSeatSample)
	compare(full)
	compare(eligible)
	compare(status)
	slices.Sort(failures)
	want := []string{
		"frozen vector " + full + " step 1 /http/body/machine: value changed",
		"frozen vector " + full + " step 3 /expect/body/data/session/seat: value changed",
		"frozen vector " + eligible + " step 0 /expect/body/data/eligible/0/seat: value changed",
		"frozen vector " + eligible + " step 0 /expect/vars/~1data~1eligible~10~1seat~1id: field added",
		"frozen vector " + status + " step 0 /expect/body/data/sessions/0/seat: value changed",
		"frozen vector " + status + " step 0 /expect/body/next_step: value changed",
		"frozen vector " + status + " step 0 /expect/vars/~1data~1sessions~10~1seat: field added",
	}
	if !slices.Equal(failures, want) {
		t.Fatalf("failures = %q, want %q", failures, want)
	}
}
