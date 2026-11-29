package install

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/kentonium3/agent-bus/internal/cli"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/migrate"
)

type ResetInput = struct {
	Origin, Hat string
	Clock       platform.Clock
}

type ResetResult = struct {
	Credentials, RegistrationKeys, Sessions, StalledWork, Alerts int
	OperatorID, OperatorSecret                                   string
}

const (
	maintenanceDB    = "store.db"
	restoreCandidate = "store.db.candidate"
	operatorBearer   = "operator.bearer"
	pendingBearer    = "operator.bearer.next"
)

var restoreCheckpoint = func(step int) error { return nil }

func ControllerRestore(families []storage.Family, reset func(*storage.Store, ResetInput) (ResetResult, error)) cli.Handler {
	return func(_ context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
		root, unlock, err := lockMaintenanceRoot(options["root"], unsafeLocation("root"))
		if err != nil {
			return contract.Result{}, err
		}
		defer unlock()
		return restore(root, options["snapshot"], options["confirm"], families, reset)
	}
}

func restore(root, name, confirm string, families []storage.Family, reset func(*storage.Store, ResetInput) (ResetResult, error)) (contract.Result, error) {
	dir := filepath.Join(root, "snapshots")
	manifest, err := migrate.ReadManifest(dir, name)
	switch {
	case errors.Is(err, migrate.ErrSnapshotName), errors.Is(err, migrate.ErrSnapshotMissing):
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	case errors.Is(err, migrate.ErrSnapshotUnsafe):
		return contract.Result{}, unsafeLocation("snapshot")
	case err != nil:
		return contract.Result{}, contract.Refuse(contract.CodeRecordCorrupt).WithData(map[string]string{"role": "snapshot_manifest"})
	}
	raw, err := readOwnerFile(filepath.Join(root, "endpoint.json"))
	if err != nil {
		return contract.Result{}, unsafeLocation("root")
	}
	var ep endpoint
	if err := decodeMachine(raw, endpointShape, &ep); err != nil {
		return contract.Result{}, err
	}
	switch {
	case manifest.Hat != ep.Hat:
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict).WithData(map[string]string{"member": "hat"})
	case manifest.Origin != ep.Origin:
		return contract.Result{}, contract.Refuse(contract.CodeStateConflict).WithData(map[string]string{"member": "origin"})
	case manifest.FormatVersion != storage.CurrentFormat:
		return contract.Result{}, storage.FormatRequired(manifest.FormatVersion)
	}

	candidate := filepath.Join(root, restoreCandidate)
	next := filepath.Join(root, pendingBearer)
	for _, path := range []string{candidate, next} {
		if err := removeMaintenanceFile(path); err != nil {
			return contract.Result{}, err
		}
	}
	source, err := openSnapshotSource(dir, name)
	if errors.Is(err, os.ErrNotExist) {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	if err != nil {
		return contract.Result{}, unsafeLocation("snapshot")
	}
	hash, err := copyMaintenanceFile(source, candidate)
	source.Close()
	if err != nil {
		return contract.Result{}, err
	}
	defer os.Remove(candidate)
	if err := restoreCheckpoint(1); err != nil {
		return contract.Result{}, err
	}
	if hash != manifest.SHA256 {
		return contract.Result{}, snapshotMismatch("sha256")
	}

	// Pin once and perform the reset on the very store that was verified.
	clock := platform.SystemClock{}
	st, pinned, err := openMaintenanceDB(candidate, families, storage.Options{Clock: clock})
	if err != nil {
		return contract.Result{}, snapshotMismatch("format_version")
	}
	defer func() {
		if st != nil {
			st.Close()
		}
	}()
	if pinned != hash {
		return contract.Result{}, snapshotMismatch("sha256")
	}
	if err := verifySnapshot(st, manifest); err != nil {
		return contract.Result{}, err
	}
	if err := restoreCheckpoint(2); err != nil {
		return contract.Result{}, err
	}

	live := filepath.Join(root, maintenanceDB)
	before, err := inspectMaintenanceDB(live, families, false)
	if err != nil {
		return contract.Result{}, err
	}
	input, _ := json.Marshal([2]string{hash, before.hash})
	expected := fmt.Sprintf("%x", sha256.Sum256(input))
	if confirm != expected {
		return contract.Result{}, contract.Refuse(contract.CodeConfirmationRequired).
			WithData(map[string]string{"expected_digest": expected})
	}
	backup, err := backupMaintenanceDB(root, before, clock.Now())
	if err != nil {
		return contract.Result{}, err
	}
	if err := restoreCheckpoint(3); err != nil {
		return contract.Result{}, err
	}

	resetResult, resetErr := reset(st, ResetInput{Origin: ep.Origin, Hat: ep.Hat, Clock: clock})
	closeErr := st.Close()
	st = nil
	if resetErr != nil || closeErr != nil || resetResult.OperatorSecret == "" {
		// A reset implementation can return an error containing sensitive input.
		return contract.Result{}, contract.Refuse(contract.CodeInternalError)
	}
	if err := restoreCheckpoint(4); err != nil {
		return contract.Result{}, err
	}
	after, err := inspectMaintenanceDB(candidate, families, false)
	if err != nil {
		return contract.Result{}, err
	}
	if err := restoreCheckpoint(5); err != nil {
		return contract.Result{}, err
	}
	if err := publishRestore(live, candidate, after.hash, next, resetResult.OperatorSecret); err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{
		"root": platform.ToContractPath(root), "snapshot": name, "backup": backup,
		"credentials_revoked": resetResult.Credentials, "registration_keys_revoked": resetResult.RegistrationKeys,
		"sessions_retired": resetResult.Sessions, "work_stalled": resetResult.StalledWork,
		"alerts": resetResult.Alerts, "operator_bearer_file": operatorBearer,
	}}, nil
}

func verifySnapshot(st *storage.Store, m migrate.Manifest) error {
	readMetadata := false
	err := st.WithSnapshot(func(meta storage.Meta, last uint64, _ func(io.Writer) error) error {
		readMetadata = true
		switch {
		case meta.FormatVersion != m.FormatVersion:
			return snapshotMismatch("format_version")
		case meta.Generation != m.Generation:
			return snapshotMismatch("generation")
		case last != m.LastSequence:
			return snapshotMismatch("last_sequence")
		case meta.Hat != m.Hat:
			return snapshotMismatch("hat")
		case meta.BusOrigin != m.Origin:
			return snapshotMismatch("origin")
		}
		return nil
	})
	if err != nil && !readMetadata {
		return snapshotMismatch("last_sequence")
	}
	return err
}

func snapshotMismatch(member string) error {
	return contract.Refuse(contract.CodeRecordCorrupt).WithData(map[string]string{"role": "snapshot", "member": member})
}

func publishRestore(live, candidate, hash, next, secret string) error {
	if err := platform.WriteAtomic(next, []byte(secret+"\n"), 0600); err != nil {
		return err
	}
	defer os.Remove(next)
	if err := restoreCheckpoint(6); err != nil {
		return err
	}
	bearer, err := readOwnerFile(next)
	if err != nil {
		return err
	}
	if string(bearer) != secret+"\n" {
		return contract.Refuse(contract.CodeInternalError)
	}
	if _, err := replaceMaintenanceDB(live, candidate, hash); err != nil {
		return err
	}
	if err := restoreCheckpoint(7); err != nil {
		return err
	}
	if err := platform.WriteAtomic(filepath.Join(filepath.Dir(live), operatorBearer), bearer, 0600); err != nil {
		return err
	}
	return restoreCheckpoint(8)
}

func openSnapshotSource(dir, name string) (*os.File, error) {
	root, err := platform.OpenOwnerRoot(dir)
	if err != nil {
		return nil, err
	}
	defer root.Close()
	return platform.VerifiedDatabase(root)(filepath.Join(dir, name), os.O_RDONLY, 0)
}

func lockMaintenanceRoot(path string, invalid error) (string, func() error, error) {
	abs, err := filepath.Abs(path)
	if err != nil || path == "" {
		return "", nil, contract.Refuse(contract.CodeUsageInvalid)
	}
	root, err := physicalRoot(abs)
	if err != nil || platform.CheckOwnerOnly(root) != nil {
		return "", nil, invalid
	}
	unlock, err := storage.LockRoot(root)
	return root, unlock, err
}

func openMaintenanceDB(path string, families []storage.Family, opts storage.Options) (*storage.Store, string, error) {
	root, err := platform.OpenOwnerRoot(filepath.Dir(path))
	if err != nil {
		return nil, "", err
	}
	defer root.Close()
	opts.OpenFile = platform.VerifiedDatabase(root)
	return storage.OpenPinned(path, families, opts)
}

type maintenanceState struct {
	generation uint64
	hash       string
	digest     string
}

func inspectMaintenanceDB(path string, families []storage.Family, digest bool) (maintenanceState, error) {
	st, hash, err := openMaintenanceDB(path, families, storage.Options{ReadOnly: true})
	if err != nil {
		return maintenanceState{}, err
	}
	state := maintenanceState{hash: hash}
	err = state.read(st, digest)
	return state, errors.Join(err, st.Close())
}

func (state *maintenanceState) read(st *storage.Store, digest bool) error {
	return st.View(func(tx *storage.Tx) error {
		state.generation = tx.Generation()
		if digest {
			var err error
			state.digest, err = tx.ContentDigest()
			return err
		}
		return nil
	})
}

func removeMaintenanceFile(path string) error {
	file, err := platform.OpenOwnerOnly(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Remove(path)
}

func copyMaintenanceFile(src io.Reader, path string) (string, error) {
	file, err := platform.CreateOwnerOnly(path)
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	_, err = io.Copy(io.MultiWriter(file, hash), src)
	if err == nil {
		err = file.Sync()
	}
	if err = errors.Join(err, file.Close()); err != nil {
		os.Remove(path)
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func backupMaintenanceDB(root string, live maintenanceState, stamp time.Time) (string, error) {
	dir, err := platform.OpenPublicationDir(root)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	source, err := dir.OpenOwnerFile(maintenanceDB)
	if err != nil {
		return "", err
	}
	defer source.Close()
	// Advance by a millisecond on collision to keep the contract's timestamp format.
	for ; ; stamp = stamp.Add(time.Millisecond) {
		name := fmt.Sprintf("%s.replaced-%d-%s", maintenanceDB, live.generation,
			strings.ReplaceAll(contract.FormatTime(stamp), ":", "-"))
		path := filepath.Join(root, name)
		hash, err := copyMaintenanceFile(source, path)
		if errors.Is(err, os.ErrExist) {
			continue
		}
		if err != nil {
			return "", err
		}
		if hash != live.hash {
			os.Remove(path)
			return "", contract.Refuse(contract.CodeInternalError)
		}
		return name, dir.Sync()
	}
}

func replaceMaintenanceDB(live, candidate, hash string) (int, error) {
	data, err := readOwnerFile(candidate)
	if err != nil {
		return 0, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != hash {
		return 0, contract.Refuse(contract.CodeInternalError)
	}
	return len(data), platform.WriteAtomic(live, data, 0600)
}
