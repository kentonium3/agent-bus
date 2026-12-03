package install

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/service"
)

var stageOperationID = regexp.MustCompile(`^[a-z]-[0-9a-z]{26}$`)

// Kept replaceable for deterministic discard failure tests.
var discardRelease = (*os.Root).RemoveAll

// stageReleaseSwapHook is nil in production. Tests in this package set it to
// replace the existing final release directory after stageRelease observes it.
var stageReleaseSwapHook func(path string)

func installedBinaryName() string {
	return installedBinaryNameFor(runtime.GOOS == "windows")
}

func installedBinaryNameFor(windows bool) string {
	if windows {
		return "agent-bus.exe"
	}
	return "agent-bus"
}

// stageRelease publishes a trusted release while the caller holds the install lock.
func stageRelease(ctx context.Context, installRoot, operation string, release trustedRelease) (string, error) {
	root, err := filepath.Abs(installRoot)
	if err != nil || installRoot == "" || !localVolume(root) || !stageOperationID.MatchString(operation) {
		return "", contract.Refuse(contract.CodeUsageInvalid)
	}
	root, err = physicalRoot(root)
	if err != nil {
		return "", stagingIOFailed()
	}
	releases, err := platform.OpenPublicationDir(filepath.Join(root, "releases"))
	if err != nil {
		return "", stagingIOFailed()
	}
	defer releases.Close()
	cleanup := func(name string) error {
		refuse := func(reason string) error {
			return contract.Refuse(contract.CodeStagingIOFailed).WithData(map[string]string{"reason": reason})
		}
		untrusted := false
		buses, err := service.RegisteredBusRoots(root, func(string) { untrusted = true })
		if err != nil || untrusted {
			return refuse("cannot verify registered bus roots before cleanup")
		}
		target := filepath.Join(releases.Name(), name)
		for _, bus := range buses {
			physical, err := filepath.EvalSymlinks(bus)
			if err != nil && !os.IsNotExist(err) {
				return refuse("cannot verify registered bus roots before cleanup")
			}
			if repairWithin(target, bus) || repairWithin(bus, target) ||
				physical != "" && (repairWithin(target, physical) || repairWithin(physical, target)) {
				return refuse("cleanup overlaps a registered bus root")
			}
		}
		info, err := releases.Lstat(name)
		if os.IsNotExist(err) {
			return nil
		}
		if err != nil || !info.IsDir() {
			return refuse("cannot discard release directory")
		}
		entries, err := fs.ReadDir(releases.FS(), name)
		if err != nil {
			return refuse("cannot discard release directory")
		}
		for _, entry := range entries {
			info, err := entry.Info()
			if err != nil || !regularReleaseFile(info) ||
				entry.Name() != installedBinaryName() && entry.Name() != releaseManifestName {
				return refuse("unexpected release directory contents")
			}
		}
		return discardRelease(releases.Root, name)
	}
	stagingName := ".staging-" + operation
	staging := filepath.Join(releases.Name(), stagingName)
	if _, err := releases.Lstat(stagingName); err == nil {
		if err := cleanup(stagingName); err != nil {
			return "", errors.Join(err, stagingIOFailed())
		}
	} else if !os.IsNotExist(err) {
		return "", stagingIOFailed()
	}
	final := filepath.Join(releases.Name(), release.ID())
	if _, err := os.Lstat(final); err == nil {
		if stageReleaseSwapHook != nil {
			stageReleaseSwapHook(final)
		}
		if verifyStagedRelease(final, release) {
			if err := releases.Sync(); err != nil {
				return "", stagingIOFailed()
			}
			return final, nil
		}
		if err := cleanup(release.ID()); err != nil {
			return "", errors.Join(err, contract.Refuse(contract.CodeStagingIOFailed).WithData(map[string]string{
				"reason": "cannot discard release directory",
			}))
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", stagingIOFailed()
	}

	if err := platform.CreateOwnerOnlyDir(staging); err != nil {
		return "", stagingIOFailed()
	}
	if err := fillReleaseStage(ctx, staging, release); err != nil {
		var refusal *contract.Refusal
		if errors.As(err, &refusal) && refusal.Code == contract.CodeStagingFailed {
			return "", errors.Join(err, os.Rename(staging, filepath.Join(releases.Name(), ".failed-"+operation)))
		}
		return "", errors.Join(cleanup(stagingName), err)
	}
	if err := releases.Verify(); err != nil {
		return "", stagingIOFailed()
	}
	if err := applyCheckpoint("before publish release"); err != nil {
		return "", err
	}
	if err := platform.PublishDir(staging, final); err != nil {
		return "", errors.Join(cleanup(stagingName), stagingIOFailed())
	}
	return final, nil
}

func fillReleaseStage(ctx context.Context, staging string, release trustedRelease) error {
	source, err := release.source.open(ctx, release.Artefact.File)
	if err != nil {
		return err
	}
	defer source.Close()
	binary, err := platform.CreateOwnerOnly(filepath.Join(staging, installedBinaryName()))
	if err != nil {
		return stagingIOFailed()
	}
	read := &stageSourceReader{Reader: source}
	n, copyErr := io.Copy(binary, io.LimitReader(read, release.Artefact.Size+1))
	var modeErr error
	if runtime.GOOS != "windows" {
		modeErr = binary.Chmod(0700)
	}
	closeErr := binary.Close()
	if read.err != nil {
		return sourceUnreachable(read.err)
	}
	if copyErr != nil || modeErr != nil || closeErr != nil {
		return stagingIOFailed()
	}

	manifest, err := platform.CreateOwnerOnly(filepath.Join(staging, releaseManifestName))
	if err != nil {
		return stagingIOFailed()
	}
	_, writeErr := manifest.Write(release.raw)
	if err := errors.Join(writeErr, manifest.Close()); err != nil {
		return stagingIOFailed()
	}
	if n != release.Artefact.Size || !verifyStagedRelease(staging, release) {
		return contract.Refuse(contract.CodeStagingFailed)
	}
	return nil
}

type stageSourceReader struct {
	io.Reader
	err error
}

func (r *stageSourceReader) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	if err != nil && !errors.Is(err, io.EOF) {
		r.err = err
	}
	return n, err
}

func verifyStagedRelease(dir string, release trustedRelease) bool {
	// Reject a substitute release directory before opening its contents.
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		return false
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		return false
	}
	defer root.Close()
	opened, err := root.Stat(".")
	if err != nil || !os.SameFile(info, opened) || !privateReleaseMode(dir, opened, os.ModeDir|0700) {
		return false
	}
	entries, err := fs.ReadDir(root.FS(), ".")
	if err != nil || len(entries) != 2 {
		return false
	}
	return checkReleaseFile(root, releaseManifestName, int64(len(release.raw)), release.ManifestSHA256, 0600) &&
		checkReleaseFile(root, installedBinaryName(), release.Artefact.Size, release.Artefact.SHA256, 0700)
}

func checkReleaseFile(root *os.Root, name string, size int64, digest string, mode os.FileMode) bool {
	file, err := openReleaseFile(root, name)
	if err != nil {
		return false
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil || !privateReleaseMode(filepath.Join(root.Name(), name), info, mode) {
		return false
	}
	hash := sha256.New()
	n, err := io.Copy(hash, io.LimitReader(file, size+1))
	return err == nil && n == size && hex.EncodeToString(hash.Sum(nil)) == digest
}

func stagingIOFailed() error {
	return contract.Refuse(contract.CodeStagingIOFailed).WithData(map[string]string{"reason": "cannot write staging"})
}
