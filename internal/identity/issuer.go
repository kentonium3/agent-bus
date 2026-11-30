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

// ErrRevokedCredential identifies an unauthenticated refusal for a revoked bearer.
var ErrRevokedCredential = errors.New("revoked credential")

type revokedRefusal struct {
	*contract.Refusal
}

func (r revokedRefusal) Is(target error) bool { return target == ErrRevokedCredential }
func (r revokedRefusal) Unwrap() error        { return r.Refusal }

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
	entry, exists, err := getRecord[credential](bucket, "credentials", index.Target)
	if err != nil {
		return op.Principal{}, err
	}
	if exists && entry.RevokedAt != nil {
		return op.Principal{}, revokedRefusal{unauthenticated()}
	}
	if route == op.Registration {
		return lookupRegistration(tx, bucket, hash)
	}
	if !exists {
		return op.Principal{}, unauthenticated()
	}
	if entry.ExpiresAt != nil {
		expires, err := contract.ParseTime(*entry.ExpiresAt)
		if err != nil {
			return op.Principal{}, err
		}
		if !tx.Now().Before(expires) {
			return op.Principal{}, unauthenticated()
		}
	}
	switch entry.Kind {
	case "operator":
		return op.Principal{Kind: op.Operator, CredentialID: entry.ID}, nil
	case "base":
		return op.Principal{Kind: op.Base, CredentialID: entry.ID, AgentID: entry.Subject}, nil
	case "session":
		agent, session, ok := strings.Cut(entry.Subject, "/")
		if ok && agent != "" && session != "" {
			return op.Principal{Kind: op.Session, CredentialID: entry.ID, AgentID: agent, SessionID: session}, nil
		}
	}
	return op.Principal{}, unauthenticated()
}

func lookupRegistration(tx *storage.Tx, bucket *storage.Bucket, hash string) (op.Principal, error) {
	key, err := findRegistrationKey(bucket, hash)
	if err != nil {
		return op.Principal{}, err
	}
	if key.Status == "revoked" {
		return op.Principal{}, revokedRefusal{unauthenticated()}
	}
	if key.Status != "active" {
		return op.Principal{}, unauthenticated()
	}
	expires, err := contract.ParseTime(key.ExpiresAt)
	if err != nil {
		return op.Principal{}, err
	}
	if !tx.Now().Before(expires) {
		return op.Principal{}, unauthenticated()
	}
	// Remaining uses are checked by the handler after the retry registry.
	return op.Principal{Kind: op.Registration, CredentialID: key.ID}, nil
}
