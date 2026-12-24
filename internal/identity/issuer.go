package identity

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// ErrKnownCredential identifies an unauthenticated refusal for a known bearer hash.
var ErrKnownCredential = errors.New("known credential")

type knownRefusal struct {
	*contract.Refusal
}

func (r knownRefusal) Is(target error) bool { return target == ErrKnownCredential }
func (r knownRefusal) Unwrap() error        { return r.Refusal }

func bearerHash(bearer string) string {
	sum := sha256.Sum256([]byte(bearer))
	return hex.EncodeToString(sum[:])
}

func unauthenticated() *contract.Refusal {
	refusal := contract.Refuse(contract.CodeUnauthenticated)
	refusal.Header.Set("WWW-Authenticate", "Bearer")
	return refusal
}

func (i *Issuer) Lookup(tx *storage.Tx, route op.BearerKind, bearer string) (op.Principal, error) {
	if bearer == "" {
		return op.Principal{}, unauthenticated()
	}
	hash := bearerHash(bearer)
	bucket := i.service.owned.In(tx)
	index, exists, err := getRecord[credentialIndex](bucket, "credential_by_hash", hash)
	if err != nil {
		return op.Principal{}, err
	}
	if !exists {
		// Return the registration kind so the API can forbid it on other routes.
		return lookupRegistration(tx, bucket, hash)
	}
	if route == op.Registration {
		return op.Principal{}, knownRefusal{unauthenticated()}
	}
	entry, exists, err := getRecord[credential](bucket, "credentials", index.Target)
	if err != nil {
		return op.Principal{}, err
	}
	if !exists || entry.RevokedAt != nil {
		return op.Principal{}, knownRefusal{unauthenticated()}
	}
	epoch, err := tx.IdentityEpoch()
	if err != nil {
		return op.Principal{}, err
	}
	if entry.Epoch != epoch {
		return op.Principal{}, knownRefusal{unauthenticated()}
	}
	if entry.ExpiresAt != nil {
		expires, err := contract.ParseTime(*entry.ExpiresAt)
		if err != nil {
			return op.Principal{}, err
		}
		if !tx.Now().Before(expires) {
			return op.Principal{}, knownRefusal{unauthenticated()}
		}
	}
	switch entry.Kind {
	case "operator":
		return op.Principal{Kind: op.Operator, CredentialID: entry.ID}, nil
	case "base":
		return op.Principal{Kind: op.Base, CredentialID: entry.ID, AgentID: entry.Subject}, nil
	case "producer":
		return op.Principal{Kind: op.Producer, CredentialID: entry.ID, SignalTypes: signalTypes(entry)}, nil
	case "session":
		agent, session, ok := strings.Cut(entry.Subject, "/")
		if ok && agent != "" && session != "" && !strings.Contains(session, "/") {
			return op.Principal{Kind: op.Session, CredentialID: entry.ID, AgentID: agent, SessionID: session}, nil
		}
	}
	return op.Principal{}, knownRefusal{unauthenticated()}
}

func lookupRegistration(tx *storage.Tx, bucket *storage.Bucket, hash string) (op.Principal, error) {
	key, err := findRegistrationKey(bucket, hash)
	if err != nil {
		return op.Principal{}, err
	}
	if key.ID == "" {
		return op.Principal{}, unauthenticated()
	}
	epoch, err := tx.IdentityEpoch()
	if err != nil {
		return op.Principal{}, err
	}
	if key.Epoch != epoch || key.Status == "revoked" {
		return op.Principal{}, knownRefusal{unauthenticated()}
	}
	expires, err := contract.ParseTime(key.ExpiresAt)
	if err != nil {
		return op.Principal{}, err
	}
	if !tx.Now().Before(expires) {
		return op.Principal{}, knownRefusal{unauthenticated()}
	}
	if key.Status != "active" {
		return op.Principal{}, unauthenticated()
	}
	// Remaining uses are checked by the handler after the retry registry.
	return op.Principal{Kind: op.Registration, CredentialID: key.ID}, nil
}
