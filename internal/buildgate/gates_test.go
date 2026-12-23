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
	{"contract", 1490, []string{"internal/contract", "internal/core", embeddedContracts}}, // Mission C WP06: measured +40 for the operator-profile type and the shell-exact operator command rendering in internal/core (C-6); WP02: measured +15 for inactivity policy default and rule constants; #226 WP01: +1 for CodeConversationHeld; commitments WP01: +12 for expiry thresholds and ProgramFloors; commitments WP05: measured +8 (exact) for the widened alert event and the four ladder rule constants; merge of main (seat-lifecycle-defects, #251) into feat/commitments: measured 1394 (exact); seat-lifecycle-resume WP03: measured +17 (exact) for the session view's away and retirement members and their two types; Mission C WP01 (D110); WP12 reconciles; merge of mission B format 5 into mission C lane-b: measured 1441 (1394 base +17 mission B +30 mission C); Mission C WP03: measured +9 for core.RepoPointer and PolicyView.Repos
	{"platform", 2005, []string{"internal/platform"}},                                     // kentonium3/agent-bus#88a: measured +95 for Windows service log
	{"storage", 3795, []string{"internal/storage"}},                                       // WP04: measured +23 for the inclusive history scan; slice 3 WP02: +34 format-3 shapes and capacity layout; merge with main: measured 3,409; commitments WP01: +3 frozen thresholds and floors; commitments WP02: +3 the three manager key layouts; commitments WP04: measured +7 (+7 over prior cap) for the format-3 relates_to commitment member and its exactly-one check; commitments WP05: measured +2 (+2 over prior cap) for the format-3 message alert widening; merge of main (seat-lifecycle-defects, #251) into feat/commitments: measured 3505, +40 freezing the three commitment families in format 4 (3545); seat-lifecycle-resume WP03: measured +122 for the format-5 step (73), the frozen format-5 shapes and their lookup helpers (48) and the format-4 target validation (1); WP03 round 2: measured +13 for the session_away branch check on the frozen alert event; seat-entry-point WP02: measured +105 for the format-6 step (57), the frozen format-6 shapes (47) and the format-5 target validation (1); WP02 round 1: measured +10 for the format-5 source check of policies and approvals
	{"identity", 979, []string{"internal/identity"}},
	{"governance", 1484, []string{"internal/governance"}},    // Mission C WP05: measured +45 for the governance-owned seat grant, the basis on the approval record, and the seat owner seam; program-messaging WP02: role filter and stale notice, +94 measured; commitments WP01: +11 over cap for floors and ProgramFloors; seat-entry-point WP02: measured +14 (+13 over prior cap) for the format-6 policy repos and seat grant basis shapes; Mission C WP03: measured +19 for the stored, sorted repo list, its approval-digest input and the inspect projection
	{"membership", 5876, []string{"internal/membership"}},    // Mission C WP05: measured +309 (+279 in round 1, +17 in round 2, +13 in round 3) for the seat configure fields and standing role approval, the derived phase and session members of the seat view, conversation ownership at configure and reserve with admission over the whole conversation history, the launch and epoch pins on start, the expected binding on an unwitnessed stop and the launch-proof witness (attended seat and reserving credential only), any live session of the conversation refusing a start, configure refusing a conversation joined elsewhere, the guarded uncertain release, and the seat grant on a launch-bound join and on an eligible resume; program-messaging WP02: role admission, replay and holder reads, +86 measured; slice 3 WP06: +28 departure and continuity hooks; commitments WP02: +37 OwnerSession, the live session of a commitment owner; commitments WP06: measured +18 (+18 over prior cap) for LeadHook.LeadDeparted and its calls at depart and lease expiry; merge of main (seat-lifecycle-defects, #251) into feat/commitments: measured 5528; seat-lifecycle-resume WP03: measured +14 for the four format-5 session members in the record and the live shape, and the away count; seat-entry-point WP02: measured +22 for the format-6 seat shape (attended backend, native workspace, three seat members and the schema branch check); Mission C WP03: measured +3 for repos in the presented join policy
	{"messaging", 3678, []string{"internal/messaging"}},      // WP04: measured +86 for program history, paging and per-snapshot access; slice 3: +444 related discussion, cancel, defer and stall rules; slice 3 follow-up WP01: measured +131 for capacity proposals; WP03: measured +43 for the delivery stall record and work-read facts; follow-up WP04: measured +7 for rule-specific not_begun currency and the kept assignee_gone stamp; commitments WP04: measured +77 (+77 over prior cap) for the commitment relation, the Commitments seam, tagged sends with live-lead or no-recipient routing, and the work-step progress helper at six call sites; commitments WP05: measured +11 (+11 over prior cap) for the widened alert shape and the four alert texts; commitments WP06: measured +15 (+15 over prior cap) for OpenWork, the open-obligation read for lead absence; seat-lifecycle-resume WP03: measured +17 (+7 over prior cap) for the session_away event members and their branch check
	{"roster", 361, []string{"internal/roster"}},             // commitments WP07: measured +12 (+2 over prior cap) for the Commitments dep and the candidate commitments fact; merge of main (seat-lifecycle-defects, #251) into feat/commitments: measured 361
	{"manager", 1816, []string{"internal/manager"}},          // WP06: measured +53 for rule-specific episode retention and queued-alert guards; commitments WP02: measured +431 (+429 over prior cap) for commitment.create/read with the stored record metadata, owner checks and the three family shapes; commitments WP03: measured +202 (+202 over prior cap) for keep, withdraw, pause and resume, the SetAway seam and the shared find and save helpers; commitments WP04: measured +57 (+57 over prior cap) for WorkProgress, Tagged and the shared progress effect; commitments WP05: measured +316 (+316 over prior cap) for the ladder rule source (thresholds with the program floor, deadline table, Due/Apply), operator steps with the OperatorChannel seam, and retained lead-alert delivery; commitments WP06: measured +174 (+174 over prior cap) for lead absence (open on departure and create, close on arrival, Due/Apply with T and its floor, owesWork, retained lead_absent step delivery) and the putStep/deliverStep generalization; review cycle 1: every absence write attributed to the lead_absent rule (-5); commitments WP07: measured +25 (+25 over prior cap) for Owned (the roster fact) and the shared activeCommitments scan, which replaces the WorkProgress and owesWork scans; commitments post-merge: measured -11 (ladder recipients at entry +2, find wrapper -3, putStep duplicate-step scan -10); seat-lifecycle-resume WP03: measured +21 for the session_away alert shape (rule, session subject, away detail and its check)
	{"status", 1738, []string{"internal/status"}},            // lead recalibration 2026-12-01 (4): 6a and 4a estimates after plan; go-statusline WP01: measured +47 for the non-renewing wake.self read; commitments WP02: +3 family read mappings; seat-lifecycle-resume WP03: measured +1 for the away session count
	{"api", 2161, []string{"internal/api"}},                  // Mission C WP05: measured +17 for the seat entry wiring seam and the seat grant wiring; WP02: measured +9 for the fenced hosted admission transaction; estate-cutover WP04: retain held program-read scan position, +13 measured (+1 above prior cap); merge with main (slice 3): measured 2,137; commitments WP02: +3 manager wiring of membership and governance; commitments WP04: measured +2 (+2 over prior cap) for the Commitments wiring and assertion; commitments WP07: measured +1 (+1 over prior cap) for the roster Commitments wiring; commitments post-merge: measured +1 for the six sweeper rules added to the server logger registry
	{"cli", 8810, []string{"internal/cli", "cmd/agent-bus"}}, // Mission C WP12: measured +1 for the line that tells the operator a removed seat's session does not resume, above the seat add next step (lead grant m-gwmucb7ghoa86mukryhguou59c); Mission C WP06: measured +52 for the seat add command row, the client profile as an operator profile with its command rendering, and the seat-owned local directory; Mission C WP05: measured +95 (+28 in round 1, +39 in round 2, +17 in round 3, +11 in round 4 for the decided identity saved in the attempt and compared on a same-key retry) for the expected binding on an unwitnessed stop, the launch proof on a witnessed one, start's re-probe before its own absence evidence and that stop first written ready to send, the decided identity carried into a refused resume, the retirement cause and resume window read by the fenced fresh-start decision, no hosted exemption from the unknown-history refusal, and the usage refusal of autostart off a terminal seat; Mission C WP04 round 7: measured +15 for no explicit stop while the bound session is live or unknown, in the shared decision, with the reboot exception and the pinned-stop refusal; Mission C WP04 round 6: measured +6 for the replay-only dispatched attempt, the unreadable proof and the fenced restart; Mission C WP04 round 5: measured +80 for the unknown-history refusal, live adoption, the released pinned restart, the closed journal targets and the boot id refusal; Mission C WP04: measured +507 for the start decision, the attended run, launch pins, the terminal_required stderr route and the review round 1 and 2 fixes; slice 3 follow-up WP01: measured +4 for the capacity commands and help (merged with go-statusline); go-statusline WP03: measured +215 for the statusline command (agent-bus#223), +24 for the Codex R1 fixes, +7 for R2; #186 F7/F9: measured +3 for message read help and provider values; agent-bus#217: measured +2 for relates_to nesting; program-messaging WP04: measured +1 for the program read command (merge with #172); post-merge review P-1: measured +1; lane merge for WP07: WP04 retained ack; slice 3: +14 relates-to and lifecycle helpnowledgement replay +78; WP03 review R1 +2; WP03 enroll advance and terminal-intent restart +420; WP05 command-only text output +3; WP02 EnrollJoin +6; WP01 grammar +4 (all measured); prior: lead recalibration 2026-12-11: post-merge keeper fold +21 and macOS TTY fix +48 (was 7157 on 2026-12-08); #226 WP02: measured +32 for the per-conversation attach hold; commitments WP03: measured +20 (+20 over prior cap) for the six commitment commands, their help and the --relates-to prefix; merge of main (seat-lifecycle-defects, #251) into feat/commitments: measured 8054
	{"transport", 749, []string{hostedTransport}},            // WP05: measured +13 for decoding the thread archive state
	{"t3double", 583, []string{hostedDouble}},                // WP05: measured +4 for archived-thread projection fixtures
	{"service", 2140, []string{"internal/service"}},          // lead ruling 2026-12-02: 6c measured + ~3% (2,069)
	{"launcher", 1234, []string{"internal/launcher"}},        // Mission C WP07: measured +112 for tmux consent (consent.go; +27 in review round 1, +4 in round 2); Mission C WP04 round 6: measured +8 for the boot id format check; Mission C WP04 round 5: measured -2 for the exact macOS boot id; Mission C WP04: measured +316 for Foreground, provider process identity, the verified stop and the terminal test; WP05: ProviderArgs extraction, measured +3
	{"install", 9012, []string{"internal/install"}},          // Mission C WP06: measured +479 for seat add (resolve, checkpoint under the provision lock, the two keyed seat writes, the staged and marked clone, the launch line), the seat-owned wake file and the launch print workspace_mismatch; seat-lifecycle WP09: measured +110 (lane-j merge: cap set to the measured 8533) (incl. review r1 bound lookup) for the D101 launch print workspace source and wake-config workspace; 4d: min(main cap 8,240 + 4d 229, floor(8,258 x 1.03)); includes the 10-line tag-only restore hook
	{"wake", 2615, []string{"internal/wake"}},                // Mission C WP01 (D110); WP12 reconciles. merge of main into seat-lifecycle: measured 2596; seat-lifecycle post-merge review F2: measured +11 (2583 -> 2594; +8 in round 2 to keep an accepted prompt's handle) for the bounded confirmation prompt; lane-j merge: measured 2583 (WP07 then WP08); seat-lifecycle WP08: measured +91 (2492 -> 2583, +20 in review round 1 for the bounded writer wait and saved-receipt notice) for the D100 terminal report, the saved-receipt exit and the D99 stale wake reminders; seat-lifecycle WP07: measured +90 (2402 -> 2492, +16 in review round 1 for the binding-long poller) for process-scoped confirmation (AD-9) and expiry-driven worker restart (AD-10); program-messaging WP05: measured +124 for program wake events and output-armed replies (2370 after post-merge fixes); prior #143: min(2288, 2214 * 103 / 100); Mission C WP03: measured +15 for repo pointers in the attach instructions notification
}

var excluded = []string{
	"internal/storage/stoppedstore", "internal/storage/storagetest", "internal/contract/shapetest", "internal/buildgate", "internal/e2e",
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
	"internal/contract": {embeddedContracts},
	"internal/core":     {"internal/contract"},
	"internal/storage":  {"internal/contract", "internal/platform", "internal/storage/keylayout"},
	"internal/storage/migrate": {"internal/storage", "internal/contract", "internal/platform",
		"internal/identity", "internal/governance", "internal/membership", "internal/messaging", "internal/roster", "internal/manager", "internal/status"},
	"internal/api/op": {"internal/core", "internal/storage", "internal/contract"},
	"internal/api": {"internal/api/op", "internal/storage/migrate", "internal/core", "internal/storage", "internal/contract", "internal/platform",
		"internal/identity", "internal/governance", "internal/membership", "internal/messaging", "internal/roster", "internal/manager", "internal/status"},
	"internal/cli":      {"internal/core", "internal/contract", "internal/platform", "internal/launcher", "internal/wake/instructions", embeddedContracts},
	"internal/install":  {"internal/storage", "internal/storage/migrate", "internal/identity", "internal/cli", "internal/launcher", "internal/platform", "internal/contract", "internal/service"},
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
	"internal/hygiene", "internal/contract/shapetest", "internal/buildgate", "internal/e2e",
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
