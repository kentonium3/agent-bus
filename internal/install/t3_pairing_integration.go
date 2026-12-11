//go:build linux || darwin

package install

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// AcquireHostedLaunch holds the installed suite fence for a hosted CLI operation.
func AcquireHostedLaunch(root, hat, origin string) (func() error, contract.Code) {
	_, _, release, err := AcquireHostedFeature(root, hat, origin)
	if refusal, ok := errors.AsType[*contract.Refusal](err); ok {
		return nil, refusal.Code
	}
	if err != nil {
		return nil, contract.CodeCouldNotCheck
	}
	return release, contract.CodeOK
}

// LoadT3Pairing requires the shared feature fence and an independently verified environment.
func LoadT3Pairing(root, hat, origin, environment string) (string, time.Time, contract.Code) {
	suite, err := openHostedSuite(root, hat, origin)
	if err != nil {
		return "", time.Time{}, contract.CodeUnsafeLocation
	}
	pairing, expires, info, health := suite.readT3Pairing()
	switch {
	case info != nil && info.Sys().(*syscall.Stat_t).Nlink != 1, health == "unsafe", health == "unreadable":
		return "", time.Time{}, contract.CodeUnsafeLocation
	case health == "corrupt":
		return "", time.Time{}, contract.CodeRecordCorrupt
	case !expires.After(time.Now()):
		return "", time.Time{}, contract.CodeRePairRequired
	case pairing.Environment != environment:
		return "", time.Time{}, contract.CodeStateConflict
	}
	return pairing.Bearer, expires, contract.CodeOK
}

// PublishT3Pairing holds the stopped-suite lock and exclusive feature fence
// through exchange, descriptor recheck, and durable replacement.
func PublishT3Pairing(root, hat, origin string, exchange func() (environment, bearer string, expires time.Time, code contract.Code),
	verify func() (environment string, code contract.Code)) contract.Code {
	suite, err := openHostedSuite(root, hat, origin)
	if err != nil {
		return contract.CodeUnsafeLocation
	}
	unlock, err := storage.LockRoot(suite.root)
	if errors.Is(err, storage.ErrServerRunning) {
		return contract.CodeBusy
	}
	if err != nil {
		return contract.CodeUnsafeLocation
	}
	defer unlock()
	release, fence, err := suite.lock(false)
	if err != nil {
		return err.(*contract.Refusal).Code
	}
	defer release()
	path := filepath.Join(suite.root, t3PairingFile)
	before, _ := os.Lstat(path)
	if !sameHostedDestination(path, before) || before != nil && (before.Mode() != 0600 || before.Sys().(*syscall.Stat_t).Nlink != 1) {
		return contract.CodeUnsafeLocation
	}
	environment, bearer, expires, code := exchange()
	if code != contract.CodeOK {
		return code
	}
	current, code := verify()
	if code != contract.CodeOK {
		return code
	}
	if current != environment {
		return contract.CodeStateConflict
	}
	raw, _ := json.Marshal(t3Pairing{1, environment, bearer, t3PairingScopes, contract.FormatTime(expires)})
	_, deadline, valid := decodeT3Pairing(raw)
	if !valid || len(raw) > hostedFileLimit || !utf8.ValidString(environment) || !utf8.ValidString(bearer) {
		return contract.CodeRecordCorrupt
	}
	if after, _ := os.Lstat(path); !suite.current() || !sameHostedDestination(path, before) ||
		after != nil && (after.Mode() != 0600 || after.Sys().(*syscall.Stat_t).Nlink != 1) ||
		!sameHostedDestination(filepath.Join(suite.root, hostedFeatureLock), fence) {
		return contract.CodeUnsafeLocation
	}
	if !deadline.After(time.Now()) {
		return contract.CodeRePairRequired
	}
	if platform.WriteAtomicStrict(path, raw, 0600) != nil {
		return contract.CodeCouldNotCheck
	}
	return contract.CodeOK
}
