package install

import (
	"bytes"
	"errors"
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/core"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

func TestCompactPreservesRecordsAndShrinksStore(t *testing.T) {
	families := migrate.Families()
	root := maintenanceRoot(t, families, "example-hat", testOrigin)
	st, err := storage.Open(root, families, storage.Options{Clock: platform.SystemClock{}})
	maintenanceOK(t, err)
	member, err := contract.NewID('s')
	maintenanceOK(t, err)
	agent, err := contract.NewID('a')
	maintenanceOK(t, err)

	const total = 512
	body := strings.Repeat("x", 1024)
	messages := st.Owner("messaging")
	for batch := range 8 {
		maintenanceOK(t, st.Update(func(tx *storage.Tx) error {
			tx.Change(storage.Change{By: "command", Name: "message.send"})
			for i := range total / 8 {
				seq := uint64(batch*(total/8) + i + 1)
				id, err := contract.NewID('m')
				if err != nil {
					return err
				}
				if err := messages.In(tx).PutRecord("messages", []any{seq}, map[string]any{
					"id": id, "sequence": seq, "conversation": "example", "kind": "request",
					"sender": core.MessageSender{Kind: "session", Agent: agent, Session: member, Role: "worker"},
					"to":     []string{member}, "recipients": []string{member}, "subject": nil, "body": body,
					"reply_to": nil, "outcome": nil, "work_ref": nil, "alert": nil, "intent_sha256": nil,
				}); err != nil {
					return err
				}
			}
			return nil
		}))
	}
	maintenanceOK(t, st.Update(func(tx *storage.Tx) error {
		tx.Change(storage.Change{By: "command", Name: "controller.compact"})
		for seq := uint64(2); seq <= total; seq++ {
			if err := messages.In(tx).Delete("messages", []any{seq}); err != nil {
				return err
			}
		}
		return nil
	}))
	var before maintenanceState
	maintenanceOK(t, before.read(st, true))
	maintenanceOK(t, st.Close())

	live := filepath.Join(root, maintenanceDB)
	raw := snapshot(t, live).data
	reader, err := platform.OpenOwnerOnly(live)
	maintenanceOK(t, err)
	defer func() { maintenanceOK(t, reader.Close()) }()
	compact := ControllerCompact(families)
	result, err := compact(t.Context(), map[string]string{"root": root}, nil)
	maintenanceOK(t, err)
	data := result.Data.(map[string]any)
	after := snapshot(t, live).data
	oldView, err := io.ReadAll(reader)
	maintenanceOK(t, err)
	if !bytes.Equal(oldView, raw) {
		t.Fatal("an existing reader lost the original database view")
	}
	if result.Code != contract.CodeOK || len(data) != 6 || data["root"] != platform.ToContractPath(root) ||
		data["digest"] != before.digest || data["generation"] != before.generation ||
		data["bytes_before"] != int64(len(raw)) || data["bytes_after"] != len(after) || len(after) >= len(raw) {
		t.Fatal("compaction did not report and publish a smaller, logically equivalent database")
	}
	backup := filepath.Join(root, data["backup"].(string))
	requireOwners(t, backup)
	requireOwners(t, live)
	if !bytes.Equal(snapshot(t, backup).data, raw) {
		t.Fatal("compaction did not back up the original bytes")
	}
	st, err = storage.Open(root, families, storage.Options{ReadOnly: true})
	maintenanceOK(t, err)
	var reopened maintenanceState
	maintenanceOK(t, reopened.read(st, true))
	maintenanceOK(t, st.Close())
	if reopened.digest != before.digest || reopened.generation != before.generation {
		t.Fatal("compaction changed records or generation")
	}
	requireNoMaintenanceTemps(t, root)
}

func TestMaintenanceBusy(t *testing.T) {
	f := newRestoreFixture(t)
	ready := make(chan error, 1)
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		unlock, err := storage.LockRoot(f.root)
		ready <- err
		if err == nil {
			<-release
			done <- unlock()
		}
	}()
	maintenanceOK(t, <-ready)
	defer func() {
		close(release)
		maintenanceOK(t, <-done)
	}()
	for _, handler := range []func() error{
		func() error {
			_, err := ControllerRestore(migrate.Families(), nil)(t.Context(), f.opts(""), nil)
			return err
		},
		func() error {
			_, err := ControllerCompact(migrate.Families())(t.Context(), f.opts(""), nil)
			return err
		},
	} {
		start := time.Now()
		err := handler()
		var refusal *contract.Refusal
		if !errors.Is(err, storage.ErrServerRunning) || !errors.As(err, &refusal) || refusal.RetryAfter != 1 ||
			time.Since(start) >= time.Second {
			t.Fatal("maintenance did not immediately refuse a held root lock")
		}
	}
}

func TestCompactDigestMismatchLeavesLiveDatabase(t *testing.T) {
	families := migrate.Families()
	root := maintenanceRoot(t, families, "example-hat", testOrigin)
	other := maintenanceRoot(t, families, "example-hat", testOrigin)
	st, err := storage.Open(other, families, storage.Options{ReadOnly: true})
	maintenanceOK(t, err)
	defer func() { maintenanceOK(t, st.Close()) }()
	var foreign maintenanceState
	maintenanceOK(t, foreign.read(st, true))

	compactCopy = func(src *storage.Store, path string) error {
		var original maintenanceState
		if err := original.read(src, true); err != nil {
			return err
		}
		if original.generation != foreign.generation || original.digest == foreign.digest {
			t.Error("fixture must differ only in digest among the two publication checks")
		}
		return st.CompactTo(path)
	}
	t.Cleanup(func() { compactCopy = (*storage.Store).CompactTo })
	live := filepath.Join(root, maintenanceDB)
	before := snapshot(t, live)
	_, err = ControllerCompact(families)(t.Context(), map[string]string{"root": root}, nil)
	requireRefusal(t, err, contract.CodeInternalError, nil)
	requireUnchanged(t, live, before)
	requireNoMaintenanceTemps(t, root)
}
