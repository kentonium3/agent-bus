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
	Previous    *storage.Store
	LiveEpoch   uint64
}

type ResetResult = struct {
	Credentials, RegistrationKeys, Sessions, StalledWork, Alerts int
	OperatorID, OperatorSecret                                   string
}

const (
	maintenanceDB             = "store.db"
	restoreCandidate          = "store.db.candidate"
	operatorBearer            = "operator.bearer"
	pendingBearer             = "operator.bearer.next"
	restoreDatabasePublished  = 7
	restorePairingInvalidated = 9
)

var restoreCheckpoint = func(step int) error { return nil }
var copyMaintenanceBytes = io.Copy

func ControllerRestore(families []storage.Family, reset func(*storage.Store, ResetInput) (ResetResult, error)) cli.Handler {
	return func(_ context.Context, options map[string]string, _ io.Reader) (contract.Result, error) {
		root, unlock, err := lockMaintenanceRoot(options["root"], unsafeLocation("root"))
		if err != nil {
			return contract.Result{}, err
		}
		defer unlock()
		return restore(root, options["snapshot"], options["confirm"], families, reset, os.Stderr)
	}
}

func restore(root, name, confirm string, families []storage.Family, reset func(*storage.Store, ResetInput) (ResetResult, error), log io.Writer) (contract.Result, error) {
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
	source, err := openMaintenanceSource(dir, name)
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
	pin, err := platform.OpenOwnerOnly(candidate)
	if err != nil {
		return contract.Result{}, snapshotMismatch("format_version")
	}
	defer pin.Close()
	identity, err := pin.Stat()
	if err != nil {
		return contract.Result{}, snapshotMismatch("format_version")
	}
	st, pinned, err := openMaintenanceDBMatching(candidate, families, storage.Options{Clock: clock}, identity)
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
	before, err := inspectLiveMaintenanceDB(live, families)
	if errors.Is(err, storage.ErrServerRunning) {
		return contract.Result{}, err
	}
	if before.hash == "" {
		// An unreadable database can still be backed up as owner-only bytes.
		source, openErr := openMaintenanceSource(root, maintenanceDB)
		if openErr != nil {
			return contract.Result{}, err
		}
		rawHash, hashErr := maintenanceFileHash(source)
		if errors.Join(hashErr, source.Close()) != nil {
			return contract.Result{}, err
		}
		before.hash = rawHash
	}
	confirmation, _ := json.Marshal([2]string{hash, before.hash})
	expected := fmt.Sprintf("%x", sha256.Sum256(confirmation))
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

	input := ResetInput{Origin: ep.Origin, Hat: ep.Hat, Clock: clock, LiveEpoch: before.identityEpoch}
	if before.readable {
		previous, hash, err := openMaintenanceDB(filepath.Join(root, backup), families, storage.Options{ReadOnly: true})
		if err != nil || hash != before.hash {
			if previous != nil {
				_ = previous.Close()
			}
			return contract.Result{}, contract.Refuse(contract.CodeInternalError)
		}
		defer previous.Close()
		input.Previous = previous
	}
	resetResult, resetErr := reset(st, input)
	if input.Previous != nil && errors.Is(resetErr, storage.ErrLiveJoinIntentCorrupt) {
		// The failed update rolled back. Reopen the pinned candidate so reset
		// can claim fresh storage owner handles.
		closeErr := st.Close()
		st = nil
		if closeErr != nil {
			return contract.Result{}, contract.Refuse(contract.CodeInternalError)
		}
		st, _, err = openMaintenanceDBMatching(candidate, families, storage.Options{Clock: clock}, identity)
		if err != nil || verifySnapshot(st, manifest) != nil {
			return contract.Result{}, contract.Refuse(contract.CodeInternalError)
		}
		logMaintenanceWarning(log, clock, "damaged_join_intent_skipped", string(contract.CodeRecordCorrupt))
		input.Previous = nil
		resetResult, resetErr = reset(st, input)
	}
	closeErr := st.Close()
	st = nil
	if resetErr != nil || closeErr != nil || resetResult.OperatorSecret == "" {
		// A reset implementation can return an error containing sensitive input.
		return contract.Result{}, contract.Refuse(contract.CodeInternalError)
	}
	resetHash, err := maintenanceFileHash(pin)
	if err != nil {
		return contract.Result{}, contract.Refuse(contract.CodeInternalError)
	}
	if err := restoreCheckpoint(4); err != nil {
		return contract.Result{}, err
	}
	after, err := inspectMaintenanceDB(candidate, families, false)
	if err != nil || after.hash != resetHash {
		return contract.Result{}, contract.Refuse(contract.CodeInternalError)
	}
	if err := restoreCheckpoint(5); err != nil {
		return contract.Result{}, err
	}
	var suite hostedSuite
	if !sameHostedDestination(filepath.Join(root, hostedFeatureFile), nil) ||
		!sameHostedDestination(filepath.Join(root, t3PairingFile), nil) {
		suite, err = openHostedSuite(root, ep.Hat, ep.Origin)
		if err != nil {
			return contract.Result{}, err
		}
		release, _, err := suite.lock(false)
		if err != nil {
			return contract.Result{}, err
		}
		defer release()
	}
	if err := discardIssuanceAttempts(ep.Origin); err != nil {
		return contract.Result{}, err
	}
	if err := suite.publishRestore(live, candidate, resetHash, next, resetResult.OperatorSecret, log); err != nil {
		return contract.Result{}, err
	}
	data := map[string]any{
		"root": platform.ToContractPath(root), "snapshot": name, "backup": backup,
		"credentials_revoked": resetResult.Credentials, "registration_keys_revoked": resetResult.RegistrationKeys,
		"sessions_retired": resetResult.Sessions, "work_stalled": resetResult.StalledWork,
		"alerts": resetResult.Alerts, "operator_bearer_file": operatorBearer,
	}
	if before.identityEpoch == 0 {
		data["identity_epoch_fallback"] = true
	}
	return contract.Result{Code: contract.CodeOK, Data: data}, nil
}

func logMaintenanceWarning(w io.Writer, clock platform.Clock, event, code string) {
	const component = "maintenance"
	logger := platform.NewLogger(w, clock, platform.Registry{
		Components: []string{component}, Events: []string{event}, Codes: []string{code},
	})
	logger.Log("warn", component, event, platform.Fields{Code: code, Count: 1})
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

func (suite hostedSuite) publishRestore(live, candidate, hash, next, secret string, log io.Writer) error {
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
	if suite.root != "" && !sameHostedDestination(filepath.Join(suite.root, t3PairingFile), nil) {
		if err := suite.invalidateT3Pairing(log); err != nil {
			return err
		}
	}
	if _, err := replaceMaintenanceDB(live, candidate, hash, platform.WriteAtomicStrict); err != nil {
		return err
	}
	if err := restoreCheckpoint(restoreDatabasePublished); err != nil {
		return err
	}
	if err := platform.WriteAtomic(filepath.Join(filepath.Dir(live), operatorBearer), bearer, 0600); err != nil {
		return err
	}
	return restoreCheckpoint(8)
}

func openMaintenanceSource(dir, name string) (*os.File, error) {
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
	return openMaintenanceDBMatching(path, families, opts, nil)
}

func openMaintenanceDBMatching(path string, families []storage.Family, opts storage.Options, identity os.FileInfo) (*storage.Store, string, error) {
	root, err := platform.OpenOwnerRoot(filepath.Dir(path))
	if err != nil {
		return nil, "", err
	}
	defer root.Close()
	open := platform.VerifiedDatabase(root)
	opts.OpenFile = open
	if identity != nil {
		opts.OpenFile = func(path string, flags int, mode os.FileMode) (*os.File, error) {
			file, err := open(path, flags, mode)
			if err != nil {
				return nil, err
			}
			info, err := file.Stat()
			if err != nil || !os.SameFile(identity, info) {
				file.Close()
				return nil, os.ErrPermission
			}
			return file, nil
		}
	}
	return storage.OpenPinned(path, families, opts)
}

func maintenanceFileHash(file *os.File) (string, error) {
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

type maintenanceState struct {
	generation    uint64
	identityEpoch uint64
	hash          string
	digest        string
	readable      bool
}

func inspectLiveMaintenanceDB(path string, families []storage.Family) (maintenanceState, error) {
	root, err := platform.OpenOwnerRoot(filepath.Dir(path))
	if err != nil {
		return maintenanceState{}, err
	}
	defer root.Close()

	meta, hash, err := storage.InspectPinned(path, families, platform.VerifiedDatabase(root))
	state := maintenanceState{hash: hash, identityEpoch: meta.IdentityEpoch}
	if err == nil {
		state.generation, state.readable = meta.Generation, true
	}
	return state, err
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
		meta, err := tx.Meta()
		if err != nil {
			return err
		}
		state.generation, state.identityEpoch = meta.Generation, meta.IdentityEpoch
		if digest {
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
		err := dir.Publish(func(dst io.Writer) error {
			if _, err := source.Seek(0, io.SeekStart); err != nil {
				return err
			}
			hash := sha256.New()
			if _, err := copyMaintenanceBytes(io.MultiWriter(dst, hash), source); err != nil {
				return err
			}
			if hex.EncodeToString(hash.Sum(nil)) != live.hash {
				return contract.Refuse(contract.CodeInternalError)
			}
			return nil
		}, func() (string, error) { return name, nil })
		if errors.Is(err, os.ErrExist) {
			continue
		}
		return name, err
	}
}

func replaceMaintenanceDB(live, candidate, hash string, write func(string, []byte, os.FileMode) error) (int, error) {
	data, err := readOwnerFile(candidate)
	if err != nil {
		return 0, err
	}
	if fmt.Sprintf("%x", sha256.Sum256(data)) != hash {
		return 0, contract.Refuse(contract.CodeInternalError)
	}
	return len(data), write(live, data, 0600)
}
