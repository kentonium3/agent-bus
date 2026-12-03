package core

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"

	"github.com/kentonium3/agent-bus/internal/contract"
)

func GenerateSecret() (string, error) {
	return generateSecret(rand.Reader)
}

func generateSecret(r io.Reader) (string, error) {
	var raw [32]byte
	for {
		if _, err := io.ReadFull(r, raw[:]); err != nil {
			return "", err
		}
		secret := base64.RawURLEncoding.EncodeToString(raw[:])
		if secret[0] != '-' {
			return secret, nil
		}
	}
}

// LaunchReadinessConfirmation authenticates an observation for one launch,
// bound session and confirmed channel nonce.
func LaunchReadinessConfirmation(proofSHA256, launchID, session, nonce string, body json.RawMessage) (string, error) {
	canonical, err := contract.Canonical(body)
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, []byte(proofSHA256))
	mac.Write([]byte("observation.report:" + launchID + ":" + session + ":" + nonce + ":"))
	mac.Write(canonical)
	return hex.EncodeToString(mac.Sum(nil)), nil
}
