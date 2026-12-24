package e2e

import (
	"bufio"
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/adminsettings"
	"github.com/kentonium3/agent-bus/internal/adminsettings/settingstest"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

func buildBinarySuffixed(t *testing.T) (string, string) {
	t.Helper()
	root, err := os.Getwd()
	if err != nil {
		t.Fatal("cannot determine the working directory")
	}
	for {
		if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
			break
		}
		parent := filepath.Dir(root)
		if parent == root {
			t.Fatal("cannot locate the module root")
		}
		root = parent
	}
	dir := ""
	if runnerTemp := os.Getenv("RUNNER_TEMP"); runnerTemp != "" {
		dir, err = os.MkdirTemp(runnerTemp, "bus-rehearsal-")
		if err != nil {
			t.Fatal("cannot create a runner temp directory")
		}
		t.Cleanup(func() { _ = os.RemoveAll(dir) })
	} else {
		dir = t.TempDir()
	}
	bin := filepath.Join(dir, "agent-bus")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	cmd := exec.Command("go", "build", "-o", bin, "./cmd/agent-bus")
	cmd.Dir = root
	if err := cmd.Run(); err != nil {
		t.Fatalf("building the rehearsal binary failed (%T)", err)
	}
	return bin, root
}

func stopRehearsal(t *testing.T, server *controller) {
	t.Helper()
	var err error
	// Windows cannot deliver SIGTERM. Wait for the same process in either case.
	if runtime.GOOS == "windows" {
		err = server.cmd.Process.Kill()
	} else {
		err = server.cmd.Process.Signal(syscall.SIGTERM)
	}
	if err != nil {
		t.Fatal("could not stop the rehearsal controller")
	}
	select {
	case <-server.done:
		if runtime.GOOS != "windows" {
			checkReply(t, "stop controller", "controller.run", nil, server.out.Bytes(),
				server.cmd.ProcessState.ExitCode(), 0, contract.CodeOK)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("controller did not exit after stop")
	}
}

type rehearsalSession struct {
	actor
	ref, id string
}

type rehearsal struct {
	operator          actor
	lead, worker      rehearsalSession
	server            *controller
	root, listen, hat string
	trust, bearer     string
	roleDigests       map[string]string
	// twoValueConfirmation is set while a binary from before the settings
	// file runs the restore.
	twoValueConfirmation bool
}

func configureRehearsal(t *testing.T, bin, busHat string) *rehearsal {
	t.Helper()
	return configureRehearsalWith(t, bin, busHat, nil)
}

// configureRehearsalWith also puts settings into the new root before the
// controller first starts, since a restart is the only way to apply them.
func configureRehearsalWith(t *testing.T, bin, busHat string, settings *adminsettings.File) *rehearsal {
	t.Helper()
	r := &rehearsal{
		operator: actor{bin, t.TempDir()},
		root:     filepath.Join(physicalTempDir(t), "bus"), listen: freeLoopbackAddress(t), hat: busHat,
	}
	r.trust, r.bearer = filepath.Join(r.root, "trust-root.crt"), filepath.Join(r.root, "operator.bearer")
	runOK(t, r.operator, "configure controller", "controller", "configure", "--root", r.root,
		"--hat", busHat, "--origin", origin, "--listen", r.listen)
	if settings != nil {
		settings.Hat = busHat
		settingstest.Write(t, r.root, *settings)
	}
	r.server = startController(t, r.operator, r.root)
	r.server.ready(t, r.trust, r.listen) // A newly configured store starts at generation 1.
	r.install(t, r.operator, "example-operator", r.listen, r.bearer)
	return r
}

func setupRehearsal(t *testing.T, bin, moduleRoot string, workers, capacity int) *rehearsal {
	t.Helper()
	return setupRehearsalRoot(t, bin, moduleRoot, workers, capacity, false)
}

// setupHistoricalRehearsal is setupRehearsal for a root that a binary from
// before the admin settings file starts first. Such a root has no settings
// file: the export alone carries the timers and role values, and the
// migration has to derive the file from it.
func setupHistoricalRehearsal(t *testing.T, bin, moduleRoot string, workers, capacity int) *rehearsal {
	t.Helper()
	return setupRehearsalRoot(t, bin, moduleRoot, workers, capacity, true)
}

func setupRehearsalRoot(t *testing.T, bin, moduleRoot string, workers, capacity int, historical bool) *rehearsal {
	t.Helper()
	export := fixtureExport(t, moduleRoot)
	var policy struct{ Roles []map[string]any }
	raw := readRehearsalFile(t, export)
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || json.Unmarshal(raw, &policy) != nil {
		t.Fatal("could not read the rehearsal policy")
	}
	// The base timers of the contract fixtures, with automatic stalling and
	// lease expiration kept outside the rehearsal.
	timers := adminsettings.Values{"session_lease_seconds": 3600, "heartbeat_seconds": 2, "retirement_seconds": 7200,
		"observation_interval_seconds": 2, "handover_lease_seconds": 4, "join_intent_seconds": 120,
		"launch_join_seconds": 4, "stall_not_begun_seconds": 3600}
	// A current root has these values in the admin settings file, and its
	// export states none of them. A historical root has no file: its binary
	// reads the export as it was then, which states them all.
	var settings *adminsettings.File
	if historical {
		for _, role := range policy.Roles {
			role["limit"], role["capacity"] = 1, 0
			if role["role"] == "worker" {
				role["limit"], role["capacity"] = workers, capacity
			}
		}
		fields["schema_version"], fields["roles"], fields["expiry"] = json.RawMessage("1"), marshal(t, policy.Roles), marshal(t, timers)
	} else {
		settings = &adminsettings.File{Defaults: timers, Projects: map[string]adminsettings.Project{
			project: {RoleLimits: map[string]int{"worker": workers}, RoleCapacity: map[string]int{"worker": capacity}}}}
	}
	r := configureRehearsalWith(t, bin, hat, settings)
	export = ownerRehearsalFile(t, "policy.json", marshal(t, fields))
	runOK(t, r.operator, "create project", "project", "configure", "--project", project, "--create")
	r.roleDigests = r.publish(t, export)
	key := r.issue(t, workers+1)
	r.lead = r.join(t, key, "lead", newRef(t))
	r.worker = r.join(t, key, "worker", newRef(t))
	return r
}

// publish plans and publishes the export's project and returns the digest
// of each role, which a session acknowledges when it joins.
func (r *rehearsal) publish(t *testing.T, export string) map[string]string {
	t.Helper()
	var plan struct {
		Digest   string `json:"project_digest"`
		Revision int    `json:"expected_revision"`
		Roles    []struct{ Role, Digest string }
	}
	decodeData(t, runOK(t, r.operator, "plan governance", "governance", "plan", "--export-file", export), &plan)
	digests := make(map[string]string, len(plan.Roles))
	for _, role := range plan.Roles {
		digests[role.Role] = role.Digest
	}
	runOK(t, r.operator, "publish governance", "governance", "publish", "--export-file", export,
		"--digest", plan.Digest, "--expected-revision", strconv.Itoa(plan.Revision))
	return digests
}

func (r *rehearsal) install(t *testing.T, a actor, machine, listen, bearerFile string) {
	t.Helper()
	args := []string{"install", "configure", "--origin", origin, "--hat", r.hat, "--machine", machine,
		"--trust-root-file", r.trust, "--connect", listen}
	if bearerFile != "" {
		args = append(args, "--operator-bearer-file", bearerFile)
	}
	runOK(t, a, "configure client", args...)
}

func (r *rehearsal) issue(t *testing.T, uses int) string {
	t.Helper()
	key := filepath.Join(t.TempDir(), "registration.bearer")
	runOK(t, r.operator, "issue registration key", "identity", "issue", "--max-registrations", strconv.Itoa(uses),
		"--expires-in-seconds", "3600", "--secret-out", key)
	return key
}

func (r *rehearsal) join(t *testing.T, key, role, ref string) rehearsalSession {
	t.Helper()
	return r.joinProject(t, key, project, "example-"+role, role, ref, r.roleDigests[role])
}

// joinProject joins one session to any project of the bus, from its own
// scratch home, with the digest of the role as that project published it.
func (r *rehearsal) joinProject(t *testing.T, key, project, machine, role, ref, digest string) rehearsalSession {
	t.Helper()
	a := actor{r.operator.bin, t.TempDir()}
	r.install(t, a, machine, r.listen, "")
	runOK(t, a, "register "+role, registrationArgs(key)...)
	var joined struct{ Intent struct{ ID, State string } }
	decodeData(t, runOK(t, a, "join "+role, "session", "join", "--project", project, "--role", role,
		"--conversation", ref), &joined)
	if role == "lead" {
		runOK(t, r.operator, "approve lead", "project", "configure", "--project", project, "--approve-intent", joined.Intent.ID, "--role", role)
	}
	var acknowledged struct{ Session struct{ ID, State string } }
	decodeData(t, runOK(t, a, "acknowledge "+role, "governance", "acknowledge", "--conversation", ref,
		"--intent", joined.Intent.ID, "--digest", digest), &acknowledged)
	if acknowledged.Session.ID == "" || acknowledged.Session.State != "idle" {
		t.Fatalf("acknowledgement did not create an idle %s session", role)
	}
	return rehearsalSession{actor: a, ref: ref, id: acknowledged.Session.ID}
}

func registrationArgs(key string) []string {
	return []string{"identity", "register", "--registration-secret-file", key, "--provider", "claude_code", "--model", "example-model"}
}

func TestRehearsalSetup(t *testing.T) {
	bin, moduleRoot := buildBinarySuffixed(t)
	r := setupRehearsal(t, bin, moduleRoot, 1, 2)
	var status struct{ Sessions []struct{ ID, State string } }
	decodeData(t, runOK(t, r.operator, "read session status", "session", "status", "--project", project), &status)
	states := map[string]string{}
	for _, session := range status.Sessions {
		states[session.ID] = session.State
	}
	if len(states) != 2 || states[r.lead.id] != "idle" || states[r.worker.id] != "idle" {
		t.Fatal("expected both joined sessions to read idle")
	}
	stopRehearsal(t, r.server)
}

type rehearsalAssignment struct {
	Message, Delivery struct{ ID string }
}

func (r *rehearsal) assignmentArgs(t *testing.T) []string {
	t.Helper()
	return []string{"work", "assign", "--conversation", r.lead.ref, "--assignee", r.worker.id,
		"--subject", "Example assignment", "--body-file", writeFile(t, "work.txt", []byte(noteBody)), "--allow-not-wake-ready"}
}

func (r *rehearsal) assign(t *testing.T) rehearsalAssignment {
	t.Helper()
	var work rehearsalAssignment
	decodeData(t, runOK(t, r.lead.actor, "assign work", r.assignmentArgs(t)...), &work)
	if work.Message.ID == "" || !deliveryPattern.MatchString(work.Delivery.ID) {
		t.Fatal("assignment missing message or delivery identity")
	}
	return work
}

type rehearsalDelivery struct {
	ID, Consumption string
	EffectKey       string `json:"effect_key"`
}

func (r *rehearsal) delivery(t *testing.T, work rehearsalAssignment) rehearsalDelivery {
	t.Helper()
	var data struct{ Deliveries []rehearsalDelivery }
	decodeData(t, runOK(t, r.operator, "inspect delivery", "message", "delivery", "--message", work.Message.ID), &data)
	if len(data.Deliveries) != 1 || data.Deliveries[0].ID != work.Delivery.ID || !digestPattern.MatchString(data.Deliveries[0].EffectKey) {
		t.Fatal("expected a single matching delivery with an effect key")
	}
	return data.Deliveries[0]
}

type rehearsalSnapshot struct {
	Snapshot string
	Manifest struct {
		SHA256   string
		Settings struct{ SHA256 string } `json:"admin_settings"`
	}
}

// restoreDigest is what a restore confirmation binds: the snapshot, its
// settings, the live store and the live settings file. An absent one is null.
// A binary from before the settings file binds two values, the snapshot and
// the live store: the expectation follows the binary that runs the restore.
func (r *rehearsal) restoreDigest(t *testing.T, snap rehearsalSnapshot) string {
	t.Helper()
	if r.twoValueConfirmation {
		return fmt.Sprintf("%x", sha256.Sum256(marshal(t, [2]string{snap.Manifest.SHA256, fmt.Sprintf("%x", r.storeHash(t))})))
	}
	digest := func(name string) *string {
		raw, err := os.ReadFile(filepath.Join(r.root, name))
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			t.Fatal("could not read a live file")
		}
		hash := fmt.Sprintf("%x", sha256.Sum256(raw))
		return &hash
	}
	var settings *string
	if snap.Manifest.Settings.SHA256 != "" {
		settings = &snap.Manifest.Settings.SHA256
	}
	return fmt.Sprintf("%x", sha256.Sum256(marshal(t, [4]*string{&snap.Manifest.SHA256, settings, digest("store.db"), digest(adminsettings.FileName)})))
}

func (r *rehearsal) snapshot(t *testing.T) rehearsalSnapshot {
	t.Helper()
	var snap rehearsalSnapshot
	decodeData(t, runOK(t, r.operator, "take snapshot", "controller", "snapshot"), &snap)
	if !strings.HasPrefix(snap.Snapshot, "store-") || filepath.Base(snap.Snapshot) != snap.Snapshot ||
		!digestPattern.MatchString(snap.Manifest.SHA256) {
		t.Fatal("invalid snapshot basename or digest")
	}
	return snap
}

func (r *rehearsal) restoreArgs(snap rehearsalSnapshot) []string {
	return []string{"controller", "restore", "--root", r.root, "--snapshot", snap.Snapshot}
}

func (r *rehearsal) confirmation(t *testing.T, snap rehearsalSnapshot, confirm ...string) string {
	t.Helper()
	args := r.restoreArgs(snap)
	if len(confirm) > 0 {
		args = append(args, "--confirm", confirm[0])
	}
	live := r.storeHash(t)
	var data struct {
		Digest string `json:"expected_digest"`
	}
	code := contract.CodeConfirmationRequired
	decodeData(t, r.operator.run(t, "probe restore confirmation", contract.ExitCode(code), code, args...), &data)
	if data.Digest != r.restoreDigest(t, snap) || r.storeHash(t) != live {
		t.Fatal("confirmation did not bind the snapshot, its settings and the unchanged live files")
	}
	return data.Digest
}

type restoreResult struct {
	Snapshot, Backup string
	BearerFile       string `json:"operator_bearer_file"`
	Credentials      int    `json:"credentials_revoked"`
	Keys             int    `json:"registration_keys_revoked"`
	Sessions         int    `json:"sessions_retired"`
	Work             int    `json:"work_stalled"`
	Alerts           int
}

func (r *rehearsal) activate(t *testing.T, snap rehearsalSnapshot, digest string, wantWork, wantAlerts int) restoreResult {
	t.Helper()
	old := readRehearsalFile(t, r.bearer)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	cmd := r.operator.command(ctx, append(r.restoreArgs(snap), "--confirm", digest)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	if err != nil && cmd.ProcessState == nil {
		t.Fatal("could not start restore")
	}
	var result restoreResult
	decodeData(t, checkReply(t, "activate restore", "controller.restore", nil, stdout,
		cmd.ProcessState.ExitCode(), 0, contract.CodeOK), &result)
	requireRehearsalOwnerFile(t, r.bearer)
	raw := readRehearsalFile(t, r.bearer)
	secret := bytes.TrimSpace(raw)
	if len(secret) == 0 || bytes.Equal(old, raw) || bytes.Contains(stdout, secret) || bytes.Contains(stderr.Bytes(), secret) {
		t.Fatal("restore failed to rotate the operator secret or exposed it in command output")
	}
	if result.Snapshot != snap.Snapshot || result.BearerFile != "operator.bearer" ||
		result.Credentials == 0 || result.Keys == 0 || result.Sessions != 2 ||
		result.Work != wantWork || result.Alerts != wantAlerts {
		t.Fatalf("restore reported an incomplete identity reset %+v", result)
	}
	requireRehearsalOwnerFile(t, r.backupPath(t, result.Backup))
	return result
}

func (r *rehearsal) restore(t *testing.T, snap rehearsalSnapshot, wantWork, wantAlerts int) {
	t.Helper()
	stopRehearsal(t, r.server)
	r.activate(t, snap, r.confirmation(t, snap), wantWork, wantAlerts)
	r.restart(t)
}

func (r *rehearsal) restart(t *testing.T) (uint64, time.Duration) {
	t.Helper()
	client := r.httpClient(t)
	started := time.Now()
	r.server = startController(t, r.operator, r.root)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		generation, err := r.readyGeneration(ctx, client)
		if err == nil {
			return generation, time.Since(started)
		}
		select {
		case <-r.server.done:
			t.Fatal("controller exited before readiness after reopen")
		case <-ctx.Done():
			t.Fatal("controller did not reach readiness after reopen")
		case <-ticker.C:
		}
	}
}

func (r *rehearsal) reprovision(t *testing.T) {
	t.Helper()
	r.install(t, r.operator, "example-operator", r.listen, r.bearer)
}

func (r *rehearsal) rejoin(t *testing.T) {
	t.Helper()
	r.reprovision(t)
	key := r.issue(t, 2)
	lead := r.join(t, key, "lead", r.lead.ref)
	worker := r.join(t, key, "worker", r.worker.ref)
	if lead.id == r.lead.id || worker.id == r.worker.id {
		t.Fatal("the post-restore runbook reused a retired session")
	}
	r.lead, r.worker = lead, worker
}

func (r *rehearsal) backupPath(t *testing.T, name string) string {
	t.Helper()
	if !strings.HasPrefix(name, "store.db.replaced-") || filepath.Base(name) != name {
		t.Fatal("invalid backup basename")
	}
	return filepath.Join(r.root, name)
}

func (r *rehearsal) storeHash(t *testing.T) [32]byte {
	t.Helper()
	return fileHash(t, filepath.Join(r.root, "store.db"))
}

func fileHash(t *testing.T, path string) [32]byte {
	t.Helper()
	return sha256.Sum256(readRehearsalFile(t, path))
}

func readRehearsalFile(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("could not read a rehearsal file (%T)", err)
	}
	return raw
}

func ownerRehearsalFile(t *testing.T, name string, contents []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := platform.WriteAtomic(path, contents, 0600); err != nil {
		t.Fatal("could not create an owner-only fixture")
	}
	return path
}

func requireRehearsalOwnerFile(t *testing.T, path string) {
	t.Helper()
	if runtime.GOOS == "windows" {
		if platform.CheckOwnerOnly(path) != nil {
			t.Fatal("expected a file with an owner-only ACL")
		}
	} else {
		requireMode(t, path, 0600)
	}
}

func (r *rehearsal) readWork(t *testing.T, s rehearsalSession, view string) []struct {
	Request, State string
	Delivery       rehearsalDelivery
} {
	t.Helper()
	var data struct {
		Obligations []struct {
			Request, State string
			Delivery       rehearsalDelivery
		}
	}
	decodeData(t, runOK(t, s.actor, "read obligations", "work", "read", "--conversation", s.ref, "--view", view), &data)
	return data.Obligations
}

func (r *rehearsal) reconcile(t *testing.T, d rehearsalDelivery, evidence string, extra ...string) {
	t.Helper()
	args := []string{"message", "reconcile", "--conversation", r.lead.ref, "--delivery", d.ID, "--facet", "consumption",
		"--outcome", "safe_to_retry", "--evidence", evidence, "--effect-key", d.EffectKey}
	var data struct{ Delivery rehearsalDelivery }
	decodeData(t, runOK(t, r.lead.actor, "reconcile restored delivery", append(args, extra...)...), &data)
	if data.Delivery.ID != d.ID || data.Delivery.Consumption != "pending" || data.Delivery.EffectKey != d.EffectKey {
		t.Fatal("reconciliation did not preserve the delivery identity and effect key")
	}
}

func TestRestoreRehearsals(t *testing.T) {
	bin, moduleRoot := buildBinarySuffixed(t)
	for _, test := range []struct {
		name string
		run  func(*testing.T, *rehearsal, rehearsalAssignment)
	}{
		{"untouched-assignment-survives-stalled", rehearsalUntouched},
		{"counting-destination-effect-once", rehearsalCounting},
		{"post-snapshot-revocation-holds", rehearsalRevocation},
		{"rs-operator-after-restore", rehearsalOperator},
		{"replayed-attempt-creates-nothing", rehearsalReplay},
		{"refusals-leave-store-unchanged", rehearsalRefusals},
		{"rerun-after-interrupt", rehearsalRerun},
		{"interrupted-restore-blocks-and-resumes", rehearsalInterrupted},
	} {
		t.Run(test.name, func(t *testing.T) {
			r := setupRehearsal(t, bin, moduleRoot, 1, 2)
			test.run(t, r, r.assign(t))
			stopRehearsal(t, r.server)
		})
	}
}

func rehearsalUntouched(t *testing.T, r *rehearsal, work rehearsalAssignment) {
	before := r.delivery(t, work)
	if before.Consumption != "pending" {
		t.Fatal("assignment was not untouched at the snapshot")
	}
	r.restore(t, r.snapshot(t), 1, 1)
	r.rejoin(t)
	after := r.delivery(t, work)
	if after.EffectKey != before.EffectKey || after.Consumption != "stalled" {
		t.Fatal("restore failed to stall the same delivery and preserve its effect key")
	}
	var status struct {
		Records struct {
			Items []struct {
				ID     string
				Change struct{ By, Name string } `json:"last_change"`
			}
		}
	}
	decodeData(t, runOK(t, r.operator, "inspect delivery rule", "controller", "status",
		"--family", "messaging/deliveries"), &status)
	found := false
	for _, row := range status.Records.Items {
		if row.ID == after.ID {
			found = row.Change.By == "rule" && row.Change.Name == "restore"
		}
	}
	if !found {
		t.Fatal("stalled delivery was not written by rule restore")
	}
	obligations := r.readWork(t, r.lead, "requested")
	if len(obligations) != 1 || obligations[0].Request != work.Message.ID || obligations[0].State != "open" ||
		obligations[0].Delivery.ID != after.ID || obligations[0].Delivery.Consumption != "stalled" {
		t.Fatal("restore did not preserve exactly one open obligation with the same stalled delivery")
	}
	if len(r.readWork(t, r.worker, "assigned")) != 0 {
		t.Fatal("restore offered old work to the new worker")
	}
	var inbox struct{ Items []json.RawMessage }
	decodeData(t, runOK(t, r.worker.actor, "read worker inbox", "message", "read", "--conversation", r.worker.ref), &inbox)
	if len(inbox.Items) != 0 {
		t.Fatal("new worker received an unsolicited delivery")
	}
	var alerts struct {
		Items []struct {
			Message struct {
				Kind  string
				Alert struct{ Rule, Delivery, Request string }
			}
		}
	}
	decodeData(t, runOK(t, r.lead.actor, "read replacement lead inbox", "message", "read",
		"--conversation", r.lead.ref), &alerts)
	if len(alerts.Items) != 1 || alerts.Items[0].Message.Kind != "alert" ||
		alerts.Items[0].Message.Alert.Rule != "delivery_stalled" ||
		alerts.Items[0].Message.Alert.Delivery != after.ID || alerts.Items[0].Message.Alert.Request != work.Message.ID {
		t.Fatal("replacement lead did not receive the stalled-delivery alert")
	}
	r.reconcile(t, after, "destination_absent")
}

func rehearsalCounting(t *testing.T, r *rehearsal, work rehearsalAssignment) {
	delivery := r.delivery(t, work)
	snap := r.snapshot(t)
	runOK(t, r.worker.actor, "begin snapshotted work", "work", "begin", "--conversation", r.worker.ref, "--delivery", delivery.ID)
	effects := map[string]int{}
	apply := func(key string) {
		if effects[key] == 0 {
			effects[key]++
		}
	}
	apply(delivery.EffectKey)
	runOK(t, r.worker.actor, "finish snapshotted work", "work", "finish", "--conversation", r.worker.ref,
		"--request", work.Message.ID, "--outcome", "completed", "--body-file", writeFile(t, "result.txt", []byte(noteBody)))
	r.restore(t, snap, 1, 1)
	r.rejoin(t)
	stalled := r.delivery(t, work)
	if stalled.Consumption != "stalled" || stalled.EffectKey != delivery.EffectKey || effects[stalled.EffectKey] != 1 {
		t.Fatal("restored work did not refer to the effect already recorded at the destination")
	}
	r.reconcile(t, stalled, "destination_idempotent", "--reference", "example-destination")
	apply(r.delivery(t, work).EffectKey)
	if len(effects) != 1 || effects[delivery.EffectKey] != 1 {
		t.Fatal("the destination applied the effect more than once")
	}
}

func rehearsalRevocation(t *testing.T, r *rehearsal, _ rehearsalAssignment) {
	key := r.issue(t, 1)
	snap := r.snapshot(t)
	worker := r.worker.credentials(t)
	runOK(t, r.operator, "revoke worker after snapshot", "identity", "revoke", "--agent", worker.Base.Agent)
	r.restore(t, snap, 1, 1)
	code := contract.CodeUnauthenticated
	r.worker.run(t, "reject revoked worker", contract.ExitCode(code), code,
		"message", "read", "--conversation", r.worker.ref)
	r.worker.run(t, "reject revoked base credential", contract.ExitCode(code), code,
		"session", "join", "--conversation", newRef(t), "--project", project, "--role", "worker")
	a := actor{r.operator.bin, t.TempDir()}
	r.install(t, a, "example-registrant", r.listen, "")
	a.run(t, "reject pre-restore registration key", contract.ExitCode(code), code, registrationArgs(key)...)
}

func rehearsalOperator(t *testing.T, r *rehearsal, _ rehearsalAssignment) {
	r.restore(t, r.snapshot(t), 1, 1)
	code := contract.CodeUnauthenticated
	r.operator.run(t, "reject old operator", contract.ExitCode(code), code, "controller", "status")
	r.reprovision(t)
	r.issue(t, 1)
}

// Closing a pinned TLS connection after reading the request creates an actual
// unsettled CLI attempt without letting the write reach the controller.
func (r *rehearsal) interruptedAssignment(t *testing.T) string {
	t.Helper()
	pair, err := tls.LoadX509KeyPair(filepath.Join(r.root, "tls-server.crt"), filepath.Join(r.root, "tls-server.private"))
	if err != nil {
		t.Fatal("could not load TLS for the interrupted attempt")
	}
	listener, err := tls.Listen("tcp", freeLoopbackAddress(t), &tls.Config{
		Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12,
	})
	if err != nil {
		t.Fatal("could not start the loopback attempt endpoint")
	}
	defer listener.Close()
	read := make(chan bool, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			read <- false
			return
		}
		_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
		request, err := http.ReadRequest(bufio.NewReader(conn))
		if err == nil {
			_, err = io.Copy(io.Discard, request.Body)
			_ = request.Body.Close()
		}
		_ = conn.Close()
		read <- err == nil
	}()
	r.install(t, r.lead.actor, "example-lead", listener.Addr().String(), "")
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	var reply struct{ Attempt string }
	cmd := r.lead.command(ctx, r.assignmentArgs(t)...)
	raw, err := cmd.Output()
	if err != nil && cmd.ProcessState == nil {
		t.Fatal("could not start interrupted assignment")
	}
	code := contract.CodeOutcomeUnknown
	checkReply(t, "interrupted assignment", "work.assign", nil, raw, cmd.ProcessState.ExitCode(), contract.ExitCode(code), code)
	if !<-read || json.Unmarshal(raw, &reply) != nil || len(reply.Attempt) < 6 ||
		strings.Trim(reply.Attempt, "abcdefghijklmnopqrstuvwxyz0123456789") != "" {
		t.Fatal("interrupted assignment did not leave a valid attempt")
	}
	return reply.Attempt
}

func attemptPath(a actor, ref string) string {
	return filepath.Join(a.home, "state", "agent-bus", "attempts", ref+".json")
}

func rehearsalReplay(t *testing.T, r *rehearsal, _ rehearsalAssignment) {
	ref := r.interruptedAssignment(t)
	oldPath := attemptPath(r.lead.actor, ref)
	attempt := readRehearsalFile(t, oldPath)
	r.restore(t, r.snapshot(t), 1, 1)
	r.rejoin(t)
	path := attemptPath(r.lead.actor, ref)
	if err := platform.WriteAtomic(path, attempt, 0600); err != nil {
		t.Fatal("could not retain the old attempt in the re-registered client's state")
	}
	before := r.status(t).counts()
	code := contract.CodeNotMember
	r.lead.run(t, "reject old membership binding", contract.ExitCode(code), code, "work", "assign", "--attempt", ref)
	runOK(t, r.lead.actor, "discard pre-restore attempt", "work", "assign", "--attempt", ref, "--discard")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("discard did not remove the attempt")
	}
	after := r.status(t).counts()
	if before["messaging/obligations"] != 1 || after["messaging/obligations"] != before["messaging/obligations"] ||
		after["messaging/messages"] != before["messaging/messages"] {
		t.Fatal("attempt replay changed the work or message count")
	}
}

func rehearsalRefusals(t *testing.T, r *rehearsal, _ rehearsalAssignment) {
	snap := r.snapshot(t)
	live := r.storeHash(t)
	code := contract.CodeBusy
	r.operator.run(t, "refuse online restore", contract.ExitCode(code), code, r.restoreArgs(snap)...)
	if r.storeHash(t) != live {
		t.Fatal("busy restore changed the store")
	}
	stopRehearsal(t, r.server)
	digest := r.confirmation(t, snap)
	wrongDigit := "0"
	if digest[0] == '0' {
		wrongDigit = "1"
	}
	r.confirmation(t, snap, wrongDigit+digest[1:])

	foreign := configureRehearsal(t, r.operator.bin, "example-other")
	other := foreign.snapshot(t)
	stopRehearsal(t, foreign.server)
	for _, name := range []string{other.Snapshot, other.Snapshot + ".manifest.json"} {
		raw := readRehearsalFile(t, filepath.Join(foreign.root, "snapshots", name))
		if err := platform.WriteAtomic(filepath.Join(r.root, "snapshots", name), raw, 0600); err != nil {
			t.Fatal("could not stage a foreign snapshot")
		}
	}
	live = r.storeHash(t)
	code = contract.CodeStateConflict
	var refusal struct{ Member string }
	decodeData(t, r.operator.run(t, "refuse another hat's snapshot", contract.ExitCode(code), code,
		r.restoreArgs(other)...), &refusal)
	if refusal.Member != "hat" || r.storeHash(t) != live {
		t.Fatal("foreign snapshot was not refused for hat without changing the store")
	}
	r.restart(t)
}

// Risk (AD-7, SC-006): the shipped binary lets a command run on a root whose
// restore was interrupted, or cannot bring that root back without a manual
// edit. The record is written by hand, as after a crash whose stage was lost:
// the binary exposes no interruption hook. Every other command refuses with
// the restore command. The restore asks for a confirmation, rebuilds the set,
// puts the snapshot's settings back byte for byte, and the bus starts.
func rehearsalInterrupted(t *testing.T, r *rehearsal, _ rehearsalAssignment) {
	snap := r.snapshot(t)
	stopRehearsal(t, r.server)
	settings := filepath.Join(r.root, adminsettings.FileName)
	saved := readRehearsalFile(t, settings)
	edited := adminsettings.Default(r.hat)
	edited.Defaults["join_intent_seconds"] = 900
	if bytes.Equal(settingstest.Write(t, r.root, edited), saved) {
		t.Fatal("fixture: the settings edit changed nothing")
	}
	// The store that the interrupted restore confirmed, in its backup.
	live := readRehearsalFile(t, filepath.Join(r.root, "store.db"))
	backup := "store.db.replaced-1-2026-01-02T03-04-05.678Z"
	if err := platform.WriteAtomic(filepath.Join(r.root, backup), live, 0600); err != nil {
		t.Fatal("could not write the store backup")
	}
	zero := strings.Repeat("0", 64)
	record := fmt.Sprintf(`{"schema_version":1,"snapshot":{"name":%q,"sha256":%q,"settings_sha256":%q},`+
		`"original":{"store":{"sha256":"%x","backup":%q},"settings":null},`+
		`"stage":{"directory":"restore.stage-AAAAAAAAAAAAAAAAAAAAAAAAAA","store_sha256":%q,"settings_sha256":%q,"bearer_sha256":%q},`+
		`"result":{"credentials_revoked":0,"registration_keys_revoked":0,"sessions_retired":0,"work_stalled":0,"alerts":0,"identity_epoch_fallback":false}}`+"\n",
		snap.Snapshot, snap.Manifest.SHA256, snap.Manifest.Settings.SHA256, sha256.Sum256(live), backup, zero, zero, zero)
	pending := filepath.Join(r.root, contract.RestorePendingFile)
	if err := platform.WriteAtomic(pending, []byte(record), 0600); err != nil {
		t.Fatal("could not write the pending record")
	}
	before := r.storeHash(t)
	want := "agent-bus controller restore --root " + r.root + " --snapshot " + snap.Snapshot
	conflict := contract.CodeStateConflict
	for operation, args := range map[string][]string{
		"controller.run":           {"controller", "run", "--root", r.root},
		"controller.migrate":       {"controller", "migrate", "--root", r.root},
		"controller.compact":       {"controller", "compact", "--root", r.root},
		"controller.settings.init": {"controller", "settings", "init", "--root", r.root},
	} {
		ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
		cmd := r.operator.command(ctx, args...)
		out, _ := cmd.Output()
		cancel()
		if cmd.ProcessState == nil {
			t.Fatalf("%s could not start", operation)
		}
		checkReply(t, "command during a pending restore", operation, args, out, cmd.ProcessState.ExitCode(), contract.ExitCode(conflict), conflict)
		var reply struct {
			Data     struct{ Pending string }
			NextStep struct{ Command string } `json:"next_step"`
		}
		if json.Unmarshal(out, &reply) != nil || reply.Data.Pending != "restore" || reply.NextStep.Command != want {
			t.Fatalf("%s did not name the pending restore's command", operation)
		}
	}
	if r.storeHash(t) != before || !bytes.Equal(readRehearsalFile(t, pending), []byte(record)) {
		t.Fatal("a blocked command changed the store or the record")
	}
	r.activate(t, snap, r.confirmation(t, snap), 1, 1)
	if !bytes.Equal(readRehearsalFile(t, settings), saved) {
		t.Fatal("the restore did not put the snapshot's settings back byte for byte")
	}
	if _, err := os.Lstat(pending); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("the finished restore left its record")
	}
	r.restart(t)
	r.rejoin(t)
}

func rehearsalRerun(t *testing.T, r *rehearsal, _ rehearsalAssignment) {
	snap := r.snapshot(t)
	stopRehearsal(t, r.server)
	before := r.storeHash(t)
	firstDigest := r.confirmation(t, snap)
	first := r.activate(t, snap, firstDigest, 1, 1)
	afterFirst := r.storeHash(t)
	// The binary exposes no interruption hook. Treat the first publication
	// as completed and retry with its now-stale confirmation.
	secondDigest := r.confirmation(t, snap, firstDigest)
	if secondDigest == firstDigest {
		t.Fatal("retry did not require confirmation for the newly published store")
	}
	second := r.activate(t, snap, secondDigest, 1, 1)
	backups, err := filepath.Glob(filepath.Join(r.root, "store.db.replaced-*"))
	if err != nil || len(backups) != 2 || first.Backup == second.Backup ||
		sha256.Sum256(readRehearsalFile(t, r.backupPath(t, first.Backup))) != before ||
		sha256.Sum256(readRehearsalFile(t, r.backupPath(t, second.Backup))) != afterFirst {
		t.Fatal("expected one exact backup of the prior live store per restore")
	}
	first.Backup, second.Backup = "", ""
	if first != second {
		t.Fatal("rerun from the same snapshot reported different reset effects")
	}
	r.restart(t)
	r.rejoin(t)
}

func TestRestoreRejectsPendingBearerFromLostAcknowledgement(t *testing.T) {
	bin, moduleRoot := buildBinarySuffixed(t)
	r := setupRehearsal(t, bin, moduleRoot, 2, 2)
	snap := r.snapshot(t)
	s := rehearsalSession{actor: actor{bin, t.TempDir()}, ref: newRef(t)}
	r.install(t, s.actor, "example-returning", r.listen, "")
	runOK(t, s.actor, "register returning worker", registrationArgs(r.issue(t, 1))...)
	joinArgs := []string{"session", "join", "--project", project, "--role", "worker", "--conversation", s.ref}
	var joined struct{ Intent struct{ ID string } }
	decodeData(t, runOK(t, s.actor, "join after snapshot", joinArgs...), &joined)

	var saved struct {
		Pending []struct{ Kind, Bearer string }
	}
	path := filepath.Join(s.home, "config", "agent-bus", "bearers.json")
	if json.Unmarshal(readRehearsalFile(t, path), &saved) != nil || len(saved.Pending) != 1 ||
		saved.Pending[0].Kind != "session" || saved.Pending[0].Bearer == "" {
		t.Fatal("CLI failed to retain the session candidate")
	}
	client := r.httpClient(t)
	ack := []string{"governance", "acknowledge", "--conversation", s.ref, "--intent", joined.Intent.ID, "--digest", r.roleDigests["worker"]}
	r.dropAcknowledgementReply(t, s, client, ack)

	r.restore(t, snap, 0, 0)
	r.reprovision(t)
	r.install(t, s.actor, "example-returning", r.listen, "")
	runOK(t, s.actor, "re-register returning worker in the same home", registrationArgs(r.issue(t, 1))...)

	// Send the retained digest with the replacement base, proving that the
	// server enforces the reset even if the client still offers that candidate.
	body := marshal(t, map[string]any{
		"schema_version": 1, "conversation_ref": s.ref, "project": project, "role": "worker",
		"bearer_sha256": fmt.Sprintf("%x", sha256.Sum256([]byte(saved.Pending[0].Bearer))),
	})
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "https://"+r.listen+"/v1/session/join", bytes.NewReader(body))
	if err != nil {
		t.Fatal("could not construct the retained-candidate request")
	}
	req.Host = strings.TrimPrefix(origin, "https://")
	req.Header.Set("Authorization", "Bearer "+s.credentials(t).Base.Bearer)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", newRef(t))
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal("retained-candidate request failed")
	}
	var reply envelope
	err = json.NewDecoder(resp.Body).Decode(&reply)
	resp.Body.Close()
	if err != nil || resp.StatusCode != http.StatusConflict || reply.Code != contract.CodeStateConflict {
		t.Fatalf("server did not reject the pre-reset candidate: HTTP %d, code %s", resp.StatusCode, reply.Code)
	}

	decodeData(t, runOK(t, s.actor, "join again with a fresh candidate", joinArgs...), &joined)
	ack[5] = joined.Intent.ID
	runOK(t, s.actor, "acknowledge the replacement session", ack...)
	stopRehearsal(t, r.server)
}

// Forward the actual CLI request and let the real server commit before
// closing the CLI connection without sending a reply.
func (r *rehearsal) dropAcknowledgementReply(t *testing.T, s rehearsalSession, client *http.Client, args []string) {
	t.Helper()
	pair, err := tls.LoadX509KeyPair(filepath.Join(r.root, "tls-server.crt"), filepath.Join(r.root, "tls-server.private"))
	if err != nil {
		t.Fatal("could not load TLS for the interrupted acknowledgement")
	}
	listener, err := tls.Listen("tcp", freeLoopbackAddress(t), &tls.Config{
		Certificates: []tls.Certificate{pair}, MinVersion: tls.VersionTLS12,
	})
	if err != nil {
		t.Fatal("could not start the loopback acknowledgement endpoint")
	}
	defer listener.Close()
	committed := make(chan bool, 1)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			committed <- false
			return
		}
		defer conn.Close()
		_ = conn.SetDeadline(time.Now().Add(10 * time.Second))
		req, err := http.ReadRequest(bufio.NewReader(conn))
		if err != nil {
			committed <- false
			return
		}
		req.RequestURI = ""
		req.URL.Scheme, req.URL.Host = "https", r.listen
		resp, err := client.Do(req)
		if err != nil {
			committed <- false
			return
		}
		_, err = io.Copy(io.Discard, resp.Body)
		resp.Body.Close()
		committed <- err == nil && resp.StatusCode == http.StatusOK
	}()
	r.install(t, s.actor, "example-returning", listener.Addr().String(), "")
	code := contract.CodeOutcomeUnknown
	s.run(t, "lose committed acknowledgement reply", contract.ExitCode(code), code, args...)
	if !<-committed {
		t.Fatal("controller did not commit the interrupted acknowledgement")
	}
}
