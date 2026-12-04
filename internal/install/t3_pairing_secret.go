package install

import (
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

const t3PairingFile = "t3-pairing.json"

type t3Pairing struct {
	Version     int      `json:"schema_version"`
	Environment string   `json:"environment_id"`
	Bearer      string   `json:"access_token"`
	Scopes      []string `json:"scopes"`
	ExpiresAt   string   `json:"expires_at"`
}

var t3PairingScopes = []string{"orchestration:read", "orchestration:operate"}

var t3PairingText = &contract.Shape{Kind: contract.String, HasMinLen: true, MinLen: 1}
var t3PairingShape = &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: []contract.Member{
	contract.RequiredMember("environment_id", t3PairingText), contract.RequiredMember("access_token", t3PairingText),
	contract.RequiredMember("scopes", &contract.Shape{Kind: contract.Array, Items: t3PairingText}), contract.RequiredMember("expires_at", t3PairingText),
}}

func decodeT3Pairing(raw []byte) (t3Pairing, time.Time, bool) {
	var pairing t3Pairing
	if decodeMachine(raw, t3PairingShape, &pairing) != nil || !slices.Equal(pairing.Scopes, t3PairingScopes) {
		return t3Pairing{}, time.Time{}, false
	}
	expires, err := contract.ParseTime(pairing.ExpiresAt)
	if err != nil {
		return t3Pairing{}, time.Time{}, false
	}
	return pairing, expires, true
}

func openT3PairingOwner(path string, before os.FileInfo) (*os.File, os.FileInfo, error) {
	file, err := platform.OpenOwnerOnly(path)
	if err != nil {
		return nil, nil, err
	}
	info, err := file.Stat()
	if err == nil && os.SameFile(before, info) {
		return file, info, nil
	}
	file.Close()
	if err == nil {
		err = os.ErrPermission
	}
	return nil, nil, err
}

func (s hostedSuite) readT3Pairing() (t3Pairing, time.Time, os.FileInfo, string) {
	path := filepath.Join(s.root, t3PairingFile)
	raw, info, health := readHostedFile(path, openT3PairingOwner)
	if !s.current() || health == "ok" && !sameHostedDestination(path, info) {
		return t3Pairing{}, time.Time{}, nil, "unreadable"
	}
	if health != "ok" || info == nil {
		return t3Pairing{}, time.Time{}, nil, health
	}
	pairing, expires, valid := decodeT3Pairing(raw)
	if !valid {
		return t3Pairing{}, time.Time{}, info, "corrupt"
	}
	return pairing, expires, info, "ok"
}

func (s hostedSuite) invalidateT3Pairing(log io.Writer) error {
	failure := contract.Refuse(contract.CodeCouldNotCheck)
	dir, err := platform.OpenPublicationDir(s.root)
	if err != nil {
		return failure
	}
	defer dir.Close()
	path := filepath.Join(s.root, t3PairingFile)
	before, err := platform.CaptureIdentity(path)
	if err != nil {
		return failure
	}
	_, _, _, health := s.readT3Pairing()
	current, err := dir.Lstat(t3PairingFile)
	if err != nil || !os.SameFile(before, current) || !s.current() || dir.Verify() != nil {
		return failure
	}
	if err := dir.RemoveDurably(t3PairingFile); err != nil {
		if health != "unsafe" && health != "corrupt" {
			return failure
		}
		_, _, _, health = s.readT3Pairing()
		if health != "unsafe" && health != "corrupt" {
			return failure
		}
		logMaintenanceWarning(log, nil, "pairing_invalidation_failed", string(failure.Code))
		return nil
	}
	return restoreCheckpoint(restorePairingInvalidated)
}
