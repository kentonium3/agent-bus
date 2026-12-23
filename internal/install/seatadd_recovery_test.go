package install

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

var seatDesk = []string{"--project", "sample", "--role", "worker", "--seat", "desk"}

// requireSameIdentity checks that a recovered add finished the seat it began:
// one conversation, and each of the two retry keys reused for its own write.
func (b *seatBus) requireSameIdentity(before seatProvision) {
	b.t.Helper()
	after, _ := b.checkpoint("desk")
	if after.Step != "approved" || after.Conversation != before.Conversation || after.RetryKeys != before.RetryKeys {
		b.t.Errorf("recovered checkpoint %+v, began as %+v", after, before)
	}
	for i, write := range b.writes {
		// Only the approving write carries the conversation (agent-bus#225 post-merge F2).
		key, conversation := before.RetryKeys[0], any(nil)
		if _, approves := write.body["workspace"]; approves {
			key, conversation = before.RetryKeys[1], before.Conversation
		}
		if write.key != key || write.body["conversation_ref"] != conversation {
			b.t.Errorf("seat write %d used another key or conversation: %+v", i+1, write)
		}
	}
}

// Risk (Quickstart 1): a re-run with different inputs silently re-points a
// part-provisioned seat at another repo, workspace or role, or replaces its
// conversation and retry keys.
func TestSeatAddCheckpointIdentity(t *testing.T) {
	bus := seatAddFixture(t, "owner/name", "owner/other")
	provisionFault = func(step string) error {
		if step == "after_rename" {
			return errors.New("interrupted")
		}
		return nil
	}
	t.Cleanup(func() { provisionFault = func(string) error { return nil } })
	bus.add(contract.CodeUnsafeLocation, append(seatDesk, "--repo", "owner/name")...)
	saved, before := bus.checkpoint("desk")
	file := filepath.Join(bus.local.SeatDir("desk"), "provision.json")
	for _, changed := range [][]string{
		{"--project", "sample", "--role", "worker", "--seat", "desk", "--repo", "owner/other"},
		{"--project", "sample", "--role", "worker", "--seat", "desk", "--workspace", t.TempDir()},
		{"--project", "sample", "--role", "lead", "--seat", "desk", "--repo", "owner/name"},
	} {
		reply := bus.add(contract.CodeStateConflict, changed...)
		if reply.Data["path"] != platform.ToContractPath(file) || reply.Data["seat"] != "desk" {
			t.Errorf("%v: refusal data %v, want the checkpoint %s", changed, reply.Data, file)
		}
	}
	if _, after := bus.checkpoint("desk"); !bytes.Equal(before, after) || len(bus.writes) != 1 {
		t.Fatalf("a changed re-run touched the checkpoint or the seat: %d writes", len(bus.writes))
	}
	// The control: the same inputs, with or without the repo the list resolved, resume.
	provisionFault = func(string) error { return nil }
	bus.add(contract.CodeOK, seatDesk...)
	bus.requireSameIdentity(saved)
}

// Risk (Quickstart 2): a failed or interrupted clone counts as an approved
// workspace, or its leftovers block the retry or survive into the workspace.
func TestSeatAddInterruptedClone(t *testing.T) {
	bus := seatAddFixture(t, "owner/name")
	head := bus.git(filepath.Join(bus.remotes, "owner", "name.git"), "rev-parse", "HEAD")
	remote := filepath.Join(bus.remotes, "owner", "name.git")
	maintenanceOK(t, os.Rename(remote, remote+".away"))
	reply := bus.add(contract.CodePrerequisiteMissing, seatDesk...) // in the frozen seat.add code list; exit 2
	saved, _ := bus.checkpoint("desk")
	if _, approved := bus.writes[0].body["workspace"]; len(bus.writes) != 1 || approved || saved.Step != "requested" || reply.Data["program"] != "git" || len(reply.Data) != 2 {
		t.Fatalf("a failed clone: %+v, step %s, data %v; want the requested seat with no workspace", bus.writes, saved.Step, reply.Data)
	}
	// Git's own account goes to stderr only; the refusal names the same recipe to run again once access is back.
	retry := cli.OperatorCommand(bus.local.OperatorProfile(), "agent-bus seat add --project sample --role worker --seat desk --repo owner/name")
	if reply.NextStep.Command == nil || *reply.NextStep.Command != retry {
		t.Fatalf("a failed clone: data %v, next step %v, want %q", reply.Data, reply.NextStep.Command, retry)
	}
	requireMissing(t, bus.final("sample", "desk"))
	bus.requireNoAuthority("a failed clone")
	// A clone that stopped part-way: leftovers inside this seat's marked staging parent.
	staging := filepath.Join(filepath.Dir(bus.final("sample", "desk")), ".desk.staging")
	if !saved.owns(filepath.Join(staging, stagingMarker)) {
		t.Fatal("the staging parent does not carry this seat's marker")
	}
	maintenanceOK(t, os.MkdirAll(filepath.Join(staging, "repo", "partial"), 0700))
	maintenanceOK(t, os.Rename(remote+".away", remote))
	bus.add(contract.CodeOK, seatDesk...)
	bus.requireWorkspace(bus.final("sample", "desk"), "owner/name", head, "desk")
	requireMissing(t, filepath.Join(bus.final("sample", "desk"), "partial"))
	bus.requireSameIdentity(saved)
}

// requireNoAuthority checks the property of a failed add (agent-bus#225
// post-merge F2): the seat on the bus has no conversation, role approval or
// operator profile recorded.
func (b *seatBus) requireNoAuthority(when string) {
	b.t.Helper()
	for _, member := range []string{"conversation_ref", "role_approval", "operator_profile", "workspace"} {
		if b.seat[member] != nil {
			b.t.Errorf("%s left %s recorded on the seat: %v", when, member, b.seat)
		}
	}
}

// Risk (agent-bus#225 post-merge F2): the add fails after its first seat
// write, at the checkpoint or the wake file, and the seat is left holding a
// conversation and a role approval for a workspace that was never approved.
func TestSeatAddFailureAfterClaimRecordsNothing(t *testing.T) {
	for _, point := range []string{"checkpoint", "wake"} {
		t.Run(point, func(t *testing.T) {
			bus := seatAddFixture(t, "owner/name")
			dir := bus.local.SeatDir("desk")
			bus.onWrite = func(n int, _ map[string]any) {
				if point == "wake" { // A directory where the wake file belongs.
					maintenanceOK(t, os.Mkdir(filepath.Join(dir, "wake.json"), 0700))
				} else if n == 1 { // The checkpoint can no longer be replaced.
					maintenanceOK(t, os.Chmod(dir, 0500))
					t.Cleanup(func() { _ = os.Chmod(dir, 0700) })
				}
			}
			var out, stderr bytes.Buffer
			exit := cli.MainWithHandlers(append([]string{"seat", "add", "--json"}, seatDesk...), nil, &out, &stderr, Handlers())
			if exit == 0 || len(bus.writes) != 1 {
				t.Fatalf("exit %d after %d seat writes, want a failure after the first: %s %s", exit, len(bus.writes), &out, &stderr)
			}
			bus.requireNoAuthority("a failure at the " + point)
		})
	}
}

// Risk (Quickstart 25): a crash just before the rename loses the verified
// clone for good, or one just after it makes the seat's own workspace look
// foreign (workspace_exists) so the add can never finish.
func TestSeatAddRenameRecovery(t *testing.T) {
	for _, point := range []string{"before_rename", "after_rename"} {
		t.Run(point, func(t *testing.T) {
			bus := seatAddFixture(t, "owner/name")
			head := bus.git(filepath.Join(bus.remotes, "owner", "name.git"), "rev-parse", "HEAD")
			provisionFault = func(step string) error {
				if step == point {
					return errors.New("interrupted")
				}
				return nil
			}
			t.Cleanup(func() { provisionFault = func(string) error { return nil } })
			bus.add(contract.CodeUnsafeLocation, seatDesk...)
			saved, _ := bus.checkpoint("desk")
			if _, err := os.Lstat(bus.final("sample", "desk")); (err == nil) != (point == "after_rename") || len(bus.writes) != 1 {
				t.Fatalf("interrupted %s: workspace present %t after %d writes", point, err == nil, len(bus.writes))
			}
			provisionFault = func(string) error { return nil }
			bus.add(contract.CodeOK, seatDesk...)
			bus.requireWorkspace(bus.final("sample", "desk"), "owner/name", head, "desk")
			bus.requireSameIdentity(saved)
			if len(bus.writes) != 3 {
				t.Errorf("%d seat writes, want the requested seat twice and one approval", len(bus.writes))
			}
		})
	}
}

// Risk (Quickstart 2): two adds for one seat run at once and each mints its
// own conversation and keys, or both clone into the same staging directory.
func TestSeatAddConcurrentLock(t *testing.T) {
	bus := seatAddFixture(t, "owner/name")
	dir := bus.local.SeatDir("desk")
	maintenanceOK(t, makeParents(dir))
	unlock, err := platform.Lock(filepath.Join(dir, "provision.lock"))
	maintenanceOK(t, err)
	done := make(chan int, 1)
	go func() {
		done <- cli.MainWithHandlers(append([]string{"seat", "add", "--json"}, seatDesk...), nil, io.Discard, io.Discard, Handlers())
	}()
	select {
	case <-done:
		t.Fatal("a second add ran while the first held the provision lock")
	case <-time.After(300 * time.Millisecond):
	}
	bus.mu.Lock()
	requests := len(bus.reads) + len(bus.writes)
	bus.mu.Unlock()
	requireMissing(t, filepath.Join(dir, "provision.json"))
	if requests != 0 {
		t.Fatalf("the waiting add made %d bus requests", requests)
	}
	maintenanceOK(t, unlock())
	select {
	case exit := <-done:
		if saved, _ := bus.checkpoint("desk"); exit != 0 || saved.Step != "approved" {
			t.Errorf("the waiting add: exit %d, checkpoint step %s", exit, saved.Step)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("the waiting add never ran")
	}
}

// Risk: the terminal program goes missing between an interrupted add and its
// re-run, and the resumed add approves a seat that cannot start.
func TestSeatAddResumeNeedsTerminal(t *testing.T) {
	bus := seatAddFixture(t, "owner/name")
	remote := filepath.Join(bus.remotes, "owner", "name.git")
	maintenanceOK(t, os.Rename(remote, remote+".away"))
	bus.add(contract.CodePrerequisiteMissing, seatDesk...)
	maintenanceOK(t, os.Rename(remote+".away", remote))
	maintenanceOK(t, os.Remove(bus.terminal))
	reply := bus.add(contract.CodePrerequisiteMissing, seatDesk...)
	if _, approved := bus.writes[len(bus.writes)-1].body["workspace"]; reply.Data["program"] != bus.terminal || len(bus.writes) != 1 || approved {
		t.Fatalf("data %v after %d seat writes; want the missing terminal program and no further write", reply.Data, len(bus.writes))
	}
	requireMissing(t, bus.final("sample", "desk"))
}
