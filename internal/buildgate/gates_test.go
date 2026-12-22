package buildgate

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"go/parser"
	"go/token"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
)

type budget struct {
	name string
	max  int
	dirs []string
}

const embeddedContracts, hostedTransport, hostedDouble, clock = "docs/design/slice-1-contracts", "internal/hostedtransport", "internal/hostedtransport/t3double", "internal/contracttest/clockwire"

var budgets = []budget{
	{"contract", 1487, []string{"internal/contract", "internal/core", embeddedContracts}}, // admin-settings WP11: measured +49 (1438 -> 1487, exact) for the closed shape of the restore record and its file name, shared by the storage guard, the refusal and the restore; WP02: measured +15 for inactivity policy default and rule constants; #226 WP01: +1 for CodeConversationHeld; commitments WP01: +12 for expiry thresholds and ProgramFloors; commitments WP05: measured +8 (exact) for the widened alert event and the four ladder rule constants; merge of main (seat-lifecycle-defects, #251) into feat/commitments: measured 1394 (exact); seat-lifecycle-resume WP03: measured +17 (exact) for the session view's away and retirement members and their two types; Mission C WP01 (D110); WP12 reconciles; merge of mission B format 5 into mission C lane-b: measured 1441 (1394 base +17 mission B +30 mission C); admin-settings WP03: measured +4 (1445, exact) for the four code constants admin_settings_invalid, admin_settings_missing, admin_setting_in_export and role_owner_ambiguous; admin-settings WP04: measured -7 (1438, exact) for core.InactiveSeconds, a default at the point of use, removed
	{"platform", 2005, []string{"internal/platform"}},                                     // kentonium3/agent-bus#88a: measured +95 for Windows service log
	{"adminsettings", 990, []string{"internal/adminsettings"}},                            // admin-settings WP11, Windows path form: measured +1 (989 -> 990, exact) for the contract path in the refusal data; admin-settings WP11: measured +15 (974 -> 989, exact) for the refusal that names the command of an unfinished restore; lane merge of WP05 and WP08: measured 974; admin-settings WP08 review round 2: measured +16 (940 -> 956, exact) for joining two commands for the admin's shell; WP08 review round 1: measured +18 (922 -> 940, exact) for the one store-format decision every start path shares and the Windows permission repair; WP08: measured +253 (669 -> 922, exact) for the start refusals with their shell-quoted repair commands (84) and the comparison of the file with the store, shared by status and the offline check (169); admin-settings WP01: measured 634 (exact) for the new settings file package; review round 1: measured +30 (664) for duplicates in every object, case-folded values, the UTF-8 check and the unreadable reason; round 2: measured +5 (669) for the hat mismatch beside the pattern failure and two comments; WP05 review round 2: measured +18 (687) for Bounds, which the export converter reads so that no second table of bounds exists
	{"storage", 4809, []string{"internal/storage"}},                                       // admin-settings WP11 review round 3: measured +34 (4775 -> 4809, exact) for the opener comparing the opened file with the size the store states before any data page is read; admin-settings WP11 review round 2: measured +26 (4749 -> 4775, exact) for the size rule that names a file cut short, and a joined error counting as unreadable only when every member does; admin-settings WP11 review round 1: measured +12 (4737 -> 4749, exact) for the named errors that mean a file is not a readable store; admin-settings WP11: measured +38 (4699 -> 4737, exact) for the unfinished-restore check under the root lock on every exclusive open; admin-settings WP10 review round 1: measured +1 (4698 -> 4699, exact) for the statement that ReadSnapshot does not hash the database; admin-settings WP10: measured +115 (4583 -> 4698, exact) for the settings a snapshot carries: the manifest member and the published settings member (54), the verified read with the format rule for the member (56), and the name from the store and settings digests together (5); admin-settings WP09 review round 2: measured +24 (4559 -> 4583, exact) for the trial translation that finds an impossible date before publishing (22) and the path and command in the refusal of a changed settings file (2); admin-settings WP09 review round 1: measured +5 (4554 -> 4559, exact) for the settings check before the commit and the source check before publishing, less the removal of a duplicate copy; admin-settings WP09: measured +759 (3795 -> 4554, exact) for the 6 to 7 migration: the settings extraction, its one publication, the converted governance rows, the carried acknowledgements and the frozen format-7 shapes; WP04: measured +23 for the inclusive history scan; slice 3 WP02: +34 format-3 shapes and capacity layout; merge with main: measured 3,409; commitments WP01: +3 frozen thresholds and floors; commitments WP02: +3 the three manager key layouts; commitments WP04: measured +7 (+7 over prior cap) for the format-3 relates_to commitment member and its exactly-one check; commitments WP05: measured +2 (+2 over prior cap) for the format-3 message alert widening; merge of main (seat-lifecycle-defects, #251) into feat/commitments: measured 3505, +40 freezing the three commitment families in format 4 (3545); seat-lifecycle-resume WP03: measured +122 for the format-5 step (73), the frozen format-5 shapes and their lookup helpers (48) and the format-4 target validation (1); WP03 round 2: measured +13 for the session_away branch check on the frozen alert event; seat-entry-point WP02: measured +105 for the format-6 step (57), the frozen format-6 shapes (47) and the format-5 target validation (1); WP02 round 1: measured +10 for the format-5 source check of policies and approvals
	{"identity", 979, []string{"internal/identity"}},
	{"governance", 1730, []string{"internal/governance"}},    // program-messaging WP02: role filter and stale notice, +94 measured; commitments WP01: +11 over cap for floors and ProgramFloors; seat-entry-point WP02: measured +14 (+13 over prior cap) for the format-6 policy repos and seat grant basis shapes; admin-settings WP04: measured +53 (1420 -> 1473) for serving timers, floors, limits and capacities from the injected settings value, less ProgramFloors; WP04 review round 1: measured +7 (1480) for FlooredExpiry, so that only the commitment thresholds scan programs; admin-settings WP05: measured +202 (1480 -> 1682) for the export converter (129), the one refusal that lists every obsolete export member and program floors before the shape check, the role without admin values and the explicit digest version; WP05 review round 1: measured +16 (1698) for checking the source export before the converter rewrites it; WP05 review round 2: measured +32 (1730) for refusing an unknown role member at its pointer (+7) and checking an old export's bounds and required members before dropping them (+25)
	{"membership", 5564, []string{"internal/membership"}},    // program-messaging WP02: role admission, replay and holder reads, +86 measured; slice 3 WP06: +28 departure and continuity hooks; commitments WP02: +37 OwnerSession, the live session of a commitment owner; commitments WP06: measured +18 (+18 over prior cap) for LeadHook.LeadDeparted and its calls at depart and lease expiry; merge of main (seat-lifecycle-defects, #251) into feat/commitments: measured 5528; seat-lifecycle-resume WP03: measured +14 for the four format-5 session members in the record and the live shape, and the away count; seat-entry-point WP02: measured +22 for the format-6 seat shape (attended backend, native workspace, three seat members and the schema branch check)
	{"messaging", 3673, []string{"internal/messaging"}},      // WP04: measured +86 for program history, paging and per-snapshot access; slice 3: +444 related discussion, cancel, defer and stall rules; slice 3 follow-up WP01: measured +131 for capacity proposals; WP03: measured +43 for the delivery stall record and work-read facts; follow-up WP04: measured +7 for rule-specific not_begun currency and the kept assignee_gone stamp; commitments WP04: measured +77 (+77 over prior cap) for the commitment relation, the Commitments seam, tagged sends with live-lead or no-recipient routing, and the work-step progress helper at six call sites; commitments WP05: measured +11 (+11 over prior cap) for the widened alert shape and the four alert texts; commitments WP06: measured +15 (+15 over prior cap) for OpenWork, the open-obligation read for lead absence; seat-lifecycle-resume WP03: measured +17 (+7 over prior cap) for the session_away event members and their branch check; admin-settings WP04: measured -5 (3673) for the handover and not-begun defaults removed
	{"roster", 361, []string{"internal/roster"}},             // commitments WP07: measured +12 (+2 over prior cap) for the Commitments dep and the candidate commitments fact; merge of main (seat-lifecycle-defects, #251) into feat/commitments: measured 361
	{"manager", 1798, []string{"internal/manager"}},          // WP06: measured +53 for rule-specific episode retention and queued-alert guards; commitments WP02: measured +431 (+429 over prior cap) for commitment.create/read with the stored record metadata, owner checks and the three family shapes; commitments WP03: measured +202 (+202 over prior cap) for keep, withdraw, pause and resume, the SetAway seam and the shared find and save helpers; commitments WP04: measured +57 (+57 over prior cap) for WorkProgress, Tagged and the shared progress effect; commitments WP05: measured +316 (+316 over prior cap) for the ladder rule source (thresholds with the program floor, deadline table, Due/Apply), operator steps with the OperatorChannel seam, and retained lead-alert delivery; commitments WP06: measured +174 (+174 over prior cap) for lead absence (open on departure and create, close on arrival, Due/Apply with T and its floor, owesWork, retained lead_absent step delivery) and the putStep/deliverStep generalization; review cycle 1: every absence write attributed to the lead_absent rule (-5); commitments WP07: measured +25 (+25 over prior cap) for Owned (the roster fact) and the shared activeCommitments scan, which replaces the WorkProgress and owesWork scans; commitments post-merge: measured -11 (ladder recipients at entry +2, find wrapper -3, putStep duplicate-step scan -10); seat-lifecycle-resume WP03: measured +21 for the session_away alert shape (rule, session subject, away detail and its check); admin-settings WP04: measured -18 (1798) for the threshold defaults and floor read removed from the ladder
	{"status", 1807, []string{"internal/status"}},            // admin-settings WP08 review round 2: measured +5 (1802 -> 1807, exact) for the stored-format seam the status test answers through at each format; WP08: measured +64 (1738 -> 1802, exact) for the six settings members of controller status, their reader and the format from which they show; lead recalibration 2026-12-01 (4): 6a and 4a estimates after plan; go-statusline WP01: measured +47 for the non-renewing wake.self read; commitments WP02: +3 family read mappings; seat-lifecycle-resume WP03: measured +1 for the away session count
	{"api", 2356, []string{"internal/api"}},                  // admin-settings WP11: measured +10 (2346 -> 2356, exact) for the unfinished-restore refusal of a start and of controller migrate; lane merge of WP05 and WP08: measured 2346; admin-settings WP08 review round 1: measured +18 (2288 -> 2306, exact) for the migrate command on a direct run; WP08: measured +123 (2165 -> 2288, exact) for the required settings file at start, the refusal in the service log, the store facts read and the status wiring; WP02: measured +9 for the fenced hosted admission transaction; estate-cutover WP04: retain held program-read scan position, +13 measured (+1 above prior cap); merge with main (slice 3): measured 2,137; commitments WP02: +3 manager wiring of membership and governance; commitments WP04: measured +2 (+2 over prior cap) for the Commitments wiring and assertion; commitments WP07: measured +1 (+1 over prior cap) for the roster Commitments wiring; commitments post-merge: measured +1 for the six sweeper rules added to the server logger registry; admin-settings WP04: measured +22 (2143 -> 2165) for loading the settings file at start, its refusal and the injection; admin-settings WP05: measured +40 (2165 -> 2205) for the obsolete-member check ahead of the key, shape and replay steps, and the converter's read of the root's settings
	{"cli", 8301, []string{"internal/cli", "cmd/agent-bus"}}, // admin-settings WP11 review round 2: measured +8 (8293 -> 8301, exact) for the plain-text next step of an unconfirmed restore; admin-settings WP10 review round 1: measured +10 (8283 -> 8293, exact) for the manifest rule in the snapshot reply: settings from format 7 and none below it, the digest form and the size floor; admin-settings WP10: measured +2 (8281 -> 8283, exact) for the settings member in the snapshot reply shape; lane merge of WP05 and WP08: measured 8281; admin-settings WP08 narrow check: measured +5 (8127 -> 8132, exact) for the case-sensitive store format reader; admin-settings WP08: measured +7 (8120 -> 8127, exact) for the two settings commands, their help and their handler; admin-settings WP02: measured +49 (8054 -> 8103) for the surface class of every command, the admin help list and the registry view the surface test reads; review round 1: measured +17 (8120) for the session-callable flag, the named hosted attach texts and the default help taking its classes explicitly; slice 3 follow-up WP01: measured +4 for the capacity commands and help (merged with go-statusline); go-statusline WP03: measured +215 for the statusline command (agent-bus#223), +24 for the Codex R1 fixes, +7 for R2; #186 F7/F9: measured +3 for message read help and provider values; agent-bus#217: measured +2 for relates_to nesting; program-messaging WP04: measured +1 for the program read command (merge with #172); post-merge review P-1: measured +1; lane merge for WP07: WP04 retained ack; slice 3: +14 relates-to and lifecycle helpnowledgement replay +78; WP03 review R1 +2; WP03 enroll advance and terminal-intent restart +420; WP05 command-only text output +3; WP02 EnrollJoin +6; WP01 grammar +4 (all measured); prior: lead recalibration 2026-12-11: post-merge keeper fold +21 and macOS TTY fix +48 (was 7157 on 2026-12-08); #226 WP02: measured +32 for the per-conversation attach hold; commitments WP03: measured +20 (+20 over prior cap) for the six commitment commands, their help and the --relates-to prefix; merge of main (seat-lifecycle-defects, #251) into feat/commitments: measured 8054; admin-settings WP05: measured +125 (8120 -> 8245) for the governance convert command and the repair command a refused export names; WP05 review round 1: measured +24 (8269) for ShellCommand, the one OS-aware quoting function, moved here from install
	{"transport", 749, []string{hostedTransport}},            // WP05: measured +13 for decoding the thread archive state
	{"t3double", 583, []string{hostedDouble}},                // WP05: measured +4 for archived-thread projection fixtures
	{"service", 2140, []string{"internal/service"}},          // lead ruling 2026-12-02: 6c measured + ~3% (2,069)
	{"launcher", 800, []string{"internal/launcher"}},         // WP05: ProviderArgs extraction, measured +3
	{"install", 9778, []string{"internal/install"}},          // admin-settings WP11 review round 2: measured -5 (9783 -> 9778, exact), the empty-file case moved to storage; admin-settings WP11 review round 1: measured +32 (9751 -> 9783, exact) for settings never replaced in place, the settings digest carried from its source, the second directory sync after the record is cleared, the abort when the original store cannot be prepared, the record read when the lock is held, and the stage name rule; admin-settings WP11: measured +909 (8842 -> 9751, exact) for the restore behind a durable record: the stage, the record, resume and finish, the rebuild of a damaged stage, the settings and store backups, a pre-cutover snapshot migrated in the stage, a pre-cutover live store read with its own format, and the blocked commands; admin-settings WP09 review round 1: measured +12 (8830 -> 8842, exact) for the settings check before each stop of a resumed update and the migration refusal kept with the migrated step; admin-settings WP09: measured +102 (8728 -> 8830, exact) for the migration refusal and superseded files an update reports, and the settings check before it stops a controller; lane merge of WP05 and WP08: measured 8728; admin-settings WP08 review round 2: measured +21 (8727 -> 8748, exact) for the way out a busy format check names; WP08 review round 1: measured +33 (8694 -> 8727, exact) for the store format asked of a running controller, the repair root and the settings rollback that removes only its own bytes; WP08: measured +161 (8533 -> 8694, exact) for the settings init and check commands, the defaults on a new root and the validation before start; seat-lifecycle WP09: measured +110 (lane-j merge: cap set to the measured 8533) (incl. review r1 bound lookup) for the D101 launch print workspace source and wake-config workspace; 4d: min(main cap 8,240 + 4d 229, floor(8,258 x 1.03)); includes the 10-line tag-only restore hook; admin-settings WP05 review round 1: measured -20 (8513), ShellCommand moved to cli
	{"wake", 2652, []string{"internal/wake"}},                // lane merge of WP05 and WP08: measured 2652; Mission C WP01 (D110); WP12 reconciles. merge of main into seat-lifecycle: measured 2596; seat-lifecycle post-merge review F2: measured +11 (2583 -> 2594; +8 in round 2 to keep an accepted prompt's handle) for the bounded confirmation prompt; lane-j merge: measured 2583 (WP07 then WP08); seat-lifecycle WP08: measured +91 (2492 -> 2583, +20 in review round 1 for the bounded writer wait and saved-receipt notice) for the D100 terminal report, the saved-receipt exit and the D99 stale wake reminders; seat-lifecycle WP07: measured +90 (2402 -> 2492, +16 in review round 1 for the binding-long poller) for process-scoped confirmation (AD-9) and expiry-driven worker restart (AD-10); program-messaging WP05: measured +124 for program wake events and output-armed replies (2370 after post-merge fixes); prior #143: min(2288, 2214 * 103 / 100); admin-settings WP05: measured +56 (2596 -> 2652) for leaving operator-only and admin-only envelope clauses out of what the MCP tools advertise
}

var excluded = []string{
	"internal/storage/stoppedstore", "internal/storage/storagetest", "internal/contract/shapetest", "internal/buildgate", "internal/e2e",
	"internal/adminsettings/settingstest",
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func countLines(root, dir string, skip []string) (int, error) {
	tree := os.DirFS(root)
	lines := 0
	err := fs.WalkDir(tree, dir, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if slices.Contains(skip, path) || dir == hostedTransport && path == hostedDouble {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		data, err := fs.ReadFile(tree, path)
		if err != nil {
			return err
		}
		lines += bytes.Count(data, []byte{'\n'})
		if len(data) != 0 && data[len(data)-1] != '\n' {
			lines++
		}
		return nil
	})
	return lines, err
}

func checkBudget(name string, lines, max int) error {
	if lines > max {
		return fmt.Errorf("%s: %d lines exceeds budget %d", name, lines, max)
	}
	return nil
}

func TestSizeGate(t *testing.T) {
	root := moduleRoot(t)
	t.Logf("%-14s %6s %6s", "component", "lines", "limit")
	total := 0
	for _, b := range budgets {
		count := 0
		for _, dir := range b.dirs {
			n, err := countLines(root, dir, excluded)
			if err != nil {
				t.Fatal(err)
			}
			count += n
		}
		t.Logf("%-14s %6d %6d", b.name, count, b.max)
		if b.name == "contract" || b.name == "launcher" {
			if count != b.max {
				t.Errorf("%s: %d lines differs from exact budget %d", b.name, count, b.max)
			}
		} else if err := checkBudget(b.name, count, b.max); err != nil {
			t.Error(err)
		}
		total += count
	}
	// Kent 2026-12-01: total tracking-only. The total is reported, not gated;
	// the component budgets above remain the gates.
	t.Logf("%-14s %6d (tracking only)", "total", total)
	for _, dir := range excluded {
		n, err := countLines(root, dir, nil)
		if os.IsNotExist(err) {
			t.Logf("excluded %-32s %6d", dir, 0)
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("excluded %-32s %6d", dir, n)
	}
}

func runGo(t *testing.T, root string, args ...string) []byte {
	t.Helper()
	cmd := exec.Command("go", args...)
	cmd.Dir = root
	out, err := cmd.Output()
	if err != nil {
		if exit, ok := err.(*exec.ExitError); ok {
			t.Fatalf("go %v: %v\n%s", args, err, exit.Stderr)
		}
		t.Fatalf("go %v: %v", args, err)
	}
	return out
}

func checkModules(info []byte, native bool) error {
	var deps []string
	scanner := bufio.NewScanner(bytes.NewReader(info))
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) >= 2 && fields[0] == "dep" {
			deps = append(deps, fields[1])
		}
	}
	if err := scanner.Err(); err != nil {
		return err
	}
	want := []string{"go.etcd.io/bbolt", "golang.org/x/sys"}
	if native {
		want = append([]string{"github.com/coder/websocket"}, want...)
	}
	slices.Sort(deps)
	if !slices.Equal(deps, want) {
		return fmt.Errorf("linked modules = %v, want %v", deps, want)
	}
	return nil
}

func TestLinkedModules(t *testing.T) {
	root := moduleRoot(t)
	bin := filepath.Join(t.TempDir(), "agent-bus")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	runGo(t, root, "build", "-o", bin, "./cmd/agent-bus")
	if err := checkModules(runGo(t, root, "version", "-m", bin), runtime.GOOS == "linux" || runtime.GOOS == "darwin"); err != nil {
		t.Fatal(err)
	}
}

const module = "github.com/kentonium3/agent-bus/"

var allowedEdges = map[string][]string{
	"internal/contract":                   {embeddedContracts},
	"internal/core":                       {"internal/contract"},
	"internal/adminsettings":              {"internal/contract", "internal/core", "internal/platform"},
	"internal/adminsettings/settingstest": {"internal/adminsettings", "internal/core"},
	"internal/storage":                    {"internal/contract", "internal/platform", "internal/storage/keylayout"},
	"internal/storage/migrate": {"internal/storage", "internal/contract", "internal/platform",
		"internal/adminsettings", // Admin-settings WP09: the 6 to 7 step writes the settings file.
		"internal/identity", "internal/governance", "internal/membership", "internal/messaging", "internal/roster", "internal/manager", "internal/status"},
	"internal/api/op": {"internal/core", "internal/storage", "internal/contract"},
	"internal/api": {"internal/api/op", "internal/storage/migrate", "internal/core", "internal/storage", "internal/contract", "internal/platform", "internal/adminsettings",
		"internal/identity", "internal/governance", "internal/membership", "internal/messaging", "internal/roster", "internal/manager", "internal/status"},
	"internal/cli":      {"internal/core", "internal/contract", "internal/platform", "internal/launcher", "internal/wake/instructions", embeddedContracts},
	"internal/install":  {"internal/storage", "internal/storage/migrate", "internal/identity", "internal/cli", "internal/launcher", "internal/platform", "internal/contract", "internal/service", "internal/adminsettings"},
	"internal/service":  {"internal/cli", "internal/storage", "internal/platform", "internal/contract"},
	"internal/launcher": {"internal/contract"},
	"internal/wake":     {"internal/cli", "internal/launcher", "internal/contract", "internal/wake/instructions"},
	"cmd/agent-bus":     {"internal/api", "internal/cli", "internal/install", "internal/wake"},
}

var serverComponents = []string{
	"internal/identity", "internal/governance", "internal/membership", "internal/messaging",
	"internal/roster", "internal/manager", "internal/status",
}

var serverEdges = []string{"internal/core", "internal/storage", "internal/contract", "internal/platform", "internal/api/op", "internal/governance/admission"}

var forbidden = []string{
	"internal/storage/stoppedstore", "internal/storage/storagetest", "internal/contracttest", "internal/schemacheck",
	"internal/hygiene", "internal/contract/shapetest", "internal/buildgate", "internal/e2e", "internal/adminsettings/settingstest",
}

type listedPackage struct {
	ImportPath, Dir                              string
	GoFiles, CgoFiles, TestGoFiles, XTestGoFiles []string
	Imports                                      []string
	Module                                       *struct{ Path string }
}

func isUnder(path, dir string) bool { return path == dir || strings.HasPrefix(path, dir+"/") }

func checkDependency(pkg listedPackage) error {
	for _, dir := range forbidden {
		if isUnder(pkg.ImportPath, module+dir) {
			return fmt.Errorf("forbidden product dependency %s", pkg.ImportPath)
		}
	}
	if pkg.Module != nil && strings.Contains(strings.ToLower(pkg.Module.Path), "jsonschema") {
		return fmt.Errorf("forbidden product module %s", pkg.Module.Path)
	}
	return nil
}

func checkEdges(pkg listedPackage) error { return checkBuiltEdges(pkg, "") }
func checkBuiltEdges(pkg listedPackage, tag string) error {
	from, ok := strings.CutPrefix(pkg.ImportPath, module)
	if !ok {
		return nil
	}
	allowed := allowedEdges[from]
	if slices.Contains(serverComponents, from) {
		allowed = serverEdges
	}
	if from == "internal/governance" {
		// Governance alone holds the settings value and serves it to the others (admin settings AD-1).
		allowed = append(slices.Clone(allowed), "internal/adminsettings")
	}
	for _, path := range pkg.Imports {
		to, internal := strings.CutPrefix(path, module)
		if internal && !slices.Contains(allowed, to) && !(tag == "contractclock" && (from == "cmd/agent-bus" && to == clock ||
			from == clock && (to == "internal/api" || to == "internal/platform" || to == "internal/wake"))) && !(from == "internal/cli" && to == hostedTransport && slices.Contains(pkg.GoFiles, "hosted_create_integration.go")) {
			if from == "internal/platform" && to == "internal/contract" {
				if err := checkPlatformStubImport(pkg, path); err != nil {
					return err
				}
				continue
			}
			return fmt.Errorf("forbidden import edge %s -> %s", from, to)
		}
	}
	return nil
}

// WP02's disposable platform stub returns the shared ErrNotBuilt sentinel.
// Every other platform source is subject to the production edge table.
func checkPlatformStubImport(pkg listedPackage, path string) error {
	found := false
	for _, name := range slices.Concat(pkg.GoFiles, pkg.CgoFiles) {
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(pkg.Dir, name), nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imported := range file.Imports {
			importPath, _ := strconv.Unquote(imported.Path.Value)
			if importPath != path {
				continue
			}
			if name != "stub_wp02.go" {
				return fmt.Errorf("forbidden import edge internal/platform -> internal/contract from %s", name)
			}
			found = true
		}
	}
	if !found {
		return fmt.Errorf("forbidden import edge internal/platform -> internal/contract")
	}
	return nil
}

func checkListed(t *testing.T, out []byte, check func(listedPackage) error) {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(out))
	for {
		var pkg listedPackage
		err := decoder.Decode(&pkg)
		if err == io.EOF {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		if err := check(pkg); err != nil {
			t.Error(err)
		}
	}
}

func TestImportGraph(t *testing.T) {
	root := moduleRoot(t)
	checkListed(t, runGo(t, root, "list", "-deps", "-json", "./cmd/agent-bus"), checkDependency)
	// Independently list every component, including ones not yet used by the skeleton.
	patterns := []string{"./cmd/agent-bus"}
	for _, b := range budgets {
		for _, dir := range b.dirs {
			if isUnder(dir, "internal") && !isUnder(dir, hostedTransport) {
				patterns = append(patterns, "./"+dir+"/...")
			}
		}
	}
	checkListed(t, runGo(t, root, append([]string{"list", "-json"}, patterns...)...), func(pkg listedPackage) error {
		path := strings.TrimPrefix(pkg.ImportPath, module)
		if slices.ContainsFunc(forbidden, func(dir string) bool { return isUnder(path, dir) }) {
			return nil
		}
		if err := checkDependency(pkg); err != nil {
			return err
		}
		for _, path := range pkg.Imports {
			if err := checkDependency(listedPackage{ImportPath: path}); err != nil {
				return err
			}
		}
		return checkEdges(pkg)
	})
}

func TestHostedIntegrationIsolation(t *testing.T) {
	root, native := moduleRoot(t), runtime.GOOS == "linux" || runtime.GOOS == "darwin"
	runGo(t, root, "build", "-mod=readonly", "-tags=hostedintegration", "-o", filepath.Join(t.TempDir(), "agent-bus"), "./cmd/agent-bus")
	for _, tag := range []string{"", "contractclock", "hostedintegration"} {
		tagged := tag == "hostedintegration" && native
		sources := map[string][]string{
			"cmd/agent-bus": {"hosted_attach_integration.go"},
			"internal/cli": {"hosted_attach_integration.go", "hosted_closeout_integration.go", "hosted_create_integration.go",
				"hosted_preallow_integration.go", "hosted_resume_integration.go"},
			"internal/install":    {"t3_pairing_integration.go"},
			"internal/membership": {"hosted_attach_integration.go", "hosted_closeout_integration.go"},
			hostedTransport:       {"create.go", "discovery.go", "dispatch.go", "exchange.go", "rpc.go", "stop.go"},
		}
		checkListed(t, runGo(t, root, "list", "-mod=readonly", "-deps", "-json", "-tags="+tag, "./cmd/agent-bus"), func(pkg listedPackage) error {
			path := strings.TrimPrefix(pkg.ImportPath, module)
			if isUnder(path, hostedDouble) || !native && (isUnder(path, hostedTransport) || isUnder(path, "github.com/coder/websocket")) {
				t.Errorf("unexpected hosted dependency in %s with tags %q", path, tag)
			}
			for _, file := range sources[path] {
				if slices.Contains(pkg.GoFiles, file) != native {
					t.Errorf("unexpected selection of %s in %s with tags %q", file, path, tag)
				}
			}
			delete(sources, path)
			switch path {
			case "cmd/agent-bus":
				if slices.Contains(pkg.TestGoFiles, "hosted_create_test.go") != tagged {
					t.Errorf("unexpected hosted worker selection with tags %q", tag)
				}
			case "internal/install":
				if slices.Contains(pkg.GoFiles, "restore_hostedintegration.go") != tagged {
					t.Errorf("unexpected restore checkpoint selection with tags %q", tag)
				}
			case hostedTransport:
				if slices.Contains(pkg.GoFiles, "launch_hooks_hostedintegration.go") != tagged ||
					slices.Contains(pkg.GoFiles, "launch_hooks_shipped.go") != (native && !tagged) {
					t.Errorf("unexpected hosted crash callback selection with tags %q", tag)
				}
			case "internal/membership", "internal/cli":
				if slices.Contains(pkg.TestGoFiles, "hosted_attach_integration_test.go") != tagged ||
					path == "internal/membership" && slices.Contains(pkg.TestGoFiles, "hosted_closeout_integration_test.go") != tagged ||
					path == "internal/cli" && (slices.Contains(pkg.XTestGoFiles, "hosted_shipped_refusal_integration_test.go") != tagged ||
						slices.Contains(pkg.XTestGoFiles, "hosted_lifecycle_integration_test.go") != tagged) {
					t.Errorf("unexpected hosted fixture selection in %s with tags %q", path, tag)
				}
			}
			if path == "cmd/agent-bus" || path == "internal/cli" {
				checkHostedCreateFixture(t, path, pkg, tagged)
			}
			return checkBuiltEdges(pkg, tag)
		})
		if native && len(sources) != 0 {
			t.Errorf("missing hosted packages with tags %q: %v", tag, sources)
		}
	}
	if native {
		checkListed(t, runGo(t, root, "list", "-mod=readonly", "-json", "-tags=hostedintegration", "./"+hostedTransport+"/..."), checkEdges)
	}
}

func checkHostedCreateFixture(t *testing.T, path string, pkg listedPackage, tagged bool) {
	t.Helper()
	const fixture = "hosted_create_hostedintegration.go"
	if path == "internal/cli" && slices.Contains(pkg.GoFiles, fixture) != tagged {
		t.Error("unexpected hosted create fixture installer selection")
	}
	for _, name := range slices.Concat(pkg.GoFiles, pkg.CgoFiles, pkg.TestGoFiles, pkg.XTestGoFiles) {
		want := 0
		switch name {
		case "hosted_create_test.go", "hosted_shipped_refusal_integration_test.go", fixture:
			want = 1
		}
		src, err := os.ReadFile(filepath.Join(pkg.Dir, name))
		if err != nil || bytes.Count(src, []byte("InstallHostedCreate(")) != want ||
			name == "hosted_create_test.go" && !bytes.Contains(src, []byte("func TestMain(")) {
			t.Errorf("unexpected hosted create fixture installation in %s/%s", path, name)
		}
	}
}

func TestEmbeddedContractImports(t *testing.T) {
	root := moduleRoot(t)
	paths, err := fs.Glob(os.DirFS(root), embeddedContracts+"/*.go")
	if err != nil || len(paths) == 0 {
		t.Fatalf("finding embedded contract sources: %v, %v", paths, err)
	}
	for _, path := range paths {
		file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, path), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatal(err)
		}
		for _, imported := range file.Imports {
			name, _ := strconv.Unquote(imported.Path.Value)
			if name != "embed" {
				t.Errorf("%s imports %q, only embed is allowed", path, name)
			}
		}
	}
}

func TestSeededViolations(t *testing.T) {
	for name, err := range map[string]error{
		"size":          checkBudget("example", 2, 1),
		"module":        checkModules([]byte("dep go.etcd.io/bbolt v1\ndep golang.org/x/sys v1\ndep example.test/third v1\n"), false),
		"dependency":    checkDependency(listedPackage{ImportPath: module + "internal/contracttest/run"}),
		"platform edge": checkEdges(listedPackage{ImportPath: module + "internal/platform", Imports: []string{module + "internal/contract"}}),
		"import edge":   checkEdges(listedPackage{ImportPath: module + "internal/cli", Imports: []string{module + "internal/api"}}),
	} {
		if err == nil {
			t.Errorf("%s violation passed", name)
		}
	}
}
