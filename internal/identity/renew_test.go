package identity

import (
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

func identityOp(t *testing.T, s *Service, name string) op.Op {
	t.Helper()
	for _, operation := range s.Ops() {
		if operation.Name == name {
			return operation
		}
	}
	t.Fatalf("missing %s operation", name)
	return op.Op{}
}

func renewalBody(hash string) json.RawMessage {
	return json.RawMessage(`{"schema_version":1,"bearer_sha256":"` + hash + `"}`)
}

// Exercise the API's reservation semantics without depending on its route setup.
func invokeRenewWithRetry(operation op.Op, call *op.Call, key string) (contract.Result, error) {
	scope, err := operation.Scope(call)
	if err != nil {
		return contract.Result{}, err
	}
	digest, err := contract.IntentSHA256(operation.Name, call.Body)
	if err != nil {
		return contract.Result{}, err
	}
	saved, found, err := call.Tx.Reservation(scope, key)
	if err != nil {
		return contract.Result{}, err
	}
	if found {
		if saved.Operation != operation.Name || saved.IntentSHA256 != digest {
			return contract.Result{}, contract.Refuse(contract.CodeRetryKeyReused)
		}
		return contract.Result{Code: contract.Code(saved.Result.Code), Data: saved.Result.Data, Replayed: true}, call.Tx.Replay(scope, key)
	}
	result, err := operation.Handle(call)
	if err != nil {
		return result, err
	}
	data, err := contract.Canonical(result.Data)
	if err != nil {
		return result, err
	}
	result.Data = json.RawMessage(data)
	return result, call.Tx.Reserve(scope, key, storage.Reservation{
		Operation: operation.Name, IntentSHA256: digest, Owner: operation.Owner,
		Result: storage.ReservedResult{
			Status: contract.Status(result.Code), Code: string(result.Code), HTTPStatus: operation.OK, Data: data,
		},
	})
}

func TestRenewAndReplay(t *testing.T) {
	const oldBearer, newBearer, otherBearer, key = "example-old", "example-new", "example-other", "example-retry-key"
	for _, tc := range []struct {
		kind   string
		bearer op.BearerKind
	}{{"base", op.Base}, {"session", op.Session}} {
		t.Run(tc.kind, func(t *testing.T) {
			store := storagetest.TempStore(t, Families(), nil)
			s := New(store.Owner("identity"), nil, Deps{})
			operation := identityOp(t, s, "identity.renew")
			handle := operation.Handle
			handlerCalls := 0
			operation.Handle = func(call *op.Call) (contract.Result, error) {
				handlerCalls++
				return handle(call)
			}
			id, otherID := "c-"+strings.Repeat("1", 26), "c-"+strings.Repeat("2", 26)
			subject := "a-" + strings.Repeat("1", 26)
			if tc.bearer == op.Session {
				subject += "/s-" + strings.Repeat("1", 26)
			}
			oldHash, newHash := bearerHash(oldBearer), bearerHash(newBearer)
			var original, other credential
			write(t, store, "identity.register", func(tx *storage.Tx) error {
				if err := tx.SetIdentityEpoch(3); err != nil {
					return err
				}
				var err error
				original, err = newCredential(tx, id, tc.kind, subject, oldHash, "https://renew.example.test")
				if err != nil {
					return err
				}
				if original.Epoch != 3 {
					t.Fatal("predecessor was not stamped with the current epoch")
				}
				expiry := contract.FormatTime(sampleTime.Add(time.Hour))
				original.ExpiresAt = &expiry
				original.Capabilities = []string{"example-grant"}
				if err := s.putNewCredential(tx, original); err != nil {
					return err
				}
				other = original
				other.ID, other.Hash = otherID, bearerHash(otherBearer)
				return s.putNewCredential(tx, other)
			})

			body := renewalBody(newHash)
			callWithBearer := func(tx *storage.Tx, bearer string, body json.RawMessage) *op.Call {
				t.Helper()
				principal, err := s.Issuer().Lookup(tx, operation.Bearers, bearer)
				if err != nil || principal.Kind != tc.bearer || principal.CredentialID != id {
					t.Fatalf("renewal bearer did not authenticate as the same credential: %v", err)
				}
				call := &op.Call{Tx: tx, Now: tx.Now(), Principal: principal, Body: body}
				scope, err := operation.Scope(call)
				if err != nil || !reflect.DeepEqual(scope, []any{"credential", id}) {
					t.Fatalf("wrong retry scope: %v, %v", scope, err)
				}
				return call
			}

			renewedAt := contract.FormatTime(sampleTime.Add(time.Minute))
			var first contract.Result
			write(t, store, operation.Name, func(tx *storage.Tx) error {
				tx.SetNow(sampleTime.Add(time.Minute))
				var err error
				first, err = invokeRenewWithRetry(operation, callWithBearer(tx, oldBearer, body), key)
				return err
			})
			wantData := `{"credential":{"id":"` + id + `","kind":"` + tc.kind + `","renewed_at":"` + renewedAt + `"}}`
			if first.Code != contract.CodeOK || first.Replayed || string(first.Data.(json.RawMessage)) != wantData {
				t.Fatal("initial result did not contain exactly the renewal metadata")
			}
			write(t, store, operation.Name, func(tx *storage.Tx) error {
				tx.SetNow(sampleTime.Add(2 * time.Minute))
				_, err := s.Issuer().Lookup(tx, operation.Bearers, oldBearer)
				requireRefusal(t, err, contract.CodeUnauthenticated)
				if !errors.Is(err, ErrKnownCredential) {
					t.Fatal("retired hash is unknown")
				}
				replayed, err := invokeRenewWithRetry(operation, callWithBearer(tx, newBearer, body), key)
				if err != nil || !replayed.Replayed || replayed.Code != first.Code || !reflect.DeepEqual(replayed.Data, first.Data) {
					t.Fatalf("replay did not return the saved result: %v", err)
				}
				conflictingBody := renewalBody(bearerHash("example-alternate"))
				_, err = invokeRenewWithRetry(operation, callWithBearer(tx, newBearer, conflictingBody), key)
				requireRefusal(t, err, contract.CodeRetryKeyReused)
				return nil
			})
			if handlerCalls != 1 {
				t.Fatalf("renewal handler ran %d times, want 1", handlerCalls)
			}

			if err := store.View(func(tx *storage.Tx) error {
				bucket := s.owned.In(tx)
				for _, want := range []credential{original, other} {
					if want.ID == id {
						want.Hash, want.RenewedAt = newHash, &renewedAt
					}
					got, found, err := getRecord[credential](bucket, "credentials", want.ID)
					if err != nil || !found || !reflect.DeepEqual(got, want) {
						t.Fatal("stored credential fields differ from expected")
					}
				}
				indexEntries := 0
				oldIndexed := false
				err := bucket.Scan("credential_by_hash", nil, func(key []any, raw []byte) error {
					var index credentialIndex
					if err := json.Unmarshal(raw, &index); err != nil {
						return err
					}
					if key[0] == oldHash {
						oldIndexed = true
						if index.Target != retiredMarker {
							t.Error("old hash does not target the retired marker")
						}
					}
					if index.Target == id {
						indexEntries++
						if key[0] != newHash {
							t.Error("credential is indexed under the wrong hash")
						}
					}
					return nil
				})
				if !oldIndexed {
					t.Error("old hash is missing from the index")
				}
				if indexEntries != 1 {
					t.Errorf("credential has %d index entries, want 1", indexEntries)
				}
				return err
			}); err != nil {
				t.Fatal(err)
			}
		})
	}
}

// previousLookupTarget follows the pre-mission index and credential lookup.
func previousLookupTarget(bucket *storage.Bucket, bearer string) (string, error) {
	index, found, err := getRecord[credentialIndex](bucket, "credential_by_hash", bearerHash(bearer))
	if err != nil || !found {
		return "", err
	}
	entry, found, err := getRecord[credential](bucket, "credentials", index.Target)
	if err == nil && !found {
		return "", unauthenticated()
	}
	return entry.ID, err
}

func TestRetiredHashSurvivesStoreValidation(t *testing.T) {
	const oldBearer, newBearer = "example-old", "example-new"
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(parent, "controller")
	if err := platform.CreateOwnerOnlyDir(root); err != nil {
		t.Fatal(err)
	}
	store, err := storage.Create(root, storage.Meta{Hat: "example", BusOrigin: "https://bus.example.test"}, Families(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if store != nil {
			if err := store.Close(); err != nil {
				t.Error(err)
			}
		}
	})
	s := New(store.Owner("identity"), nil, Deps{})
	agent, session := "a-"+strings.Repeat("1", 26), "s-"+strings.Repeat("1", 26)
	registration := "r-" + strings.Repeat("1", 26)
	var id string
	write(t, store, "identity.register", func(tx *storage.Tx) error {
		var err error
		id, err = s.CreateSession(tx, bearerHash(oldBearer), agent, session)
		if err != nil {
			return err
		}
		key := registrationKey{registrationView: registrationView{
			ID: registration, Status: "active", MaxRegistrations: 1,
			ExpiresAt: contract.FormatTime(sampleTime.Add(time.Hour)),
		}, Hash: bearerHash("example-registration"), Epoch: 1}
		return s.owned.In(tx).PutRecord("registration_keys", []any{registration}, key)
	})
	write(t, store, "identity.renew", func(tx *storage.Tx) error {
		_, err := s.renew(&op.Call{Tx: tx, Now: tx.Now(), Principal: op.Principal{Kind: op.Session, CredentialID: id},
			Body: renewalBody(bearerHash(newBearer))})
		return err
	})
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store, err = storage.Open(root, Families(), storage.Options{})
	if err != nil {
		t.Fatalf("strict reopen with retired marker: %v", err)
	}
	s = New(store.Owner("identity"), nil, Deps{})
	write(t, store, "identity.register", func(tx *storage.Tx) error {
		bucket := s.owned.In(tx)
		target, err := previousLookupTarget(bucket, oldBearer)
		requireRefusal(t, err, contract.CodeUnauthenticated)
		if target != "" {
			t.Fatal("previous lookup resolved the retired hash to a credential")
		}
		target, err = previousLookupTarget(bucket, newBearer)
		if err != nil || target != id {
			t.Fatalf("previous lookup did not resolve the current hash: %v", err)
		}

		oldHash := bearerHash(oldBearer)
		_, err = s.CreateOperator(tx, oldHash, "")
		requireRefusal(t, err, contract.CodeStateConflict)
		_, err = s.CreateSession(tx, oldHash, agent, session)
		requireRefusal(t, err, contract.CodeStateConflict)
		_, err = s.register(&op.Call{Tx: tx, Now: tx.Now(), Principal: op.Principal{Kind: op.Registration, CredentialID: registration},
			Body: renewalBody(oldHash)})
		requireRefusal(t, err, contract.CodeStateConflict)
		return nil
	})
	if err := store.Close(); err != nil {
		t.Fatal(err)
	}
	store = nil
	// The explicit read-only check runs the same store validator as server startup.
	if err := storage.WithMigrationStore(root, Families(), false, func(probe *storage.MigrationStore, _ int) error {
		return probe.Validate(storage.CurrentFormat)
	}); err != nil {
		t.Fatalf("integrity check with retired marker: %v", err)
	}
}

func TestRenewRefusesCollisionsAndRevokedCredential(t *testing.T) {
	t.Run("base", func(t *testing.T) {
		testRenewRefusals(t, "base", op.Base, "a-"+strings.Repeat("1", 26))
	})
	t.Run("session", func(t *testing.T) {
		testRenewRefusals(t, "session", op.Session, "a-"+strings.Repeat("1", 26)+"/s-"+strings.Repeat("1", 26))
	})
}

func testRenewRefusals(t *testing.T, kind string, principalKind op.BearerKind, subject string) {
	t.Helper()
	store := storagetest.TempStore(t, Families(), nil)
	s := New(store.Owner("identity"), nil, Deps{})
	id := "c-" + strings.Repeat("1", 26)
	revokedAt := contract.FormatTime(sampleTime)
	write(t, store, "identity.register", func(tx *storage.Tx) error {
		for i, bearer := range []string{"example-own", "example-live", "example-revoked"} {
			entry, err := newCredential(tx, "c-"+strings.Repeat(string('1'+rune(i)), 26), kind, subject, bearerHash(bearer), "")
			if err != nil {
				return err
			}
			if bearer == "example-revoked" {
				entry.RevokedAt = &revokedAt
			}
			if err := s.putNewCredential(tx, entry); err != nil {
				return err
			}
		}
		reg := registrationKey{
			registrationView: registrationView{ID: "r-" + strings.Repeat("1", 26), Status: "active", MaxRegistrations: 1,
				ExpiresAt: contract.FormatTime(sampleTime.Add(time.Hour))},
			Hash: bearerHash("example-registration"), Epoch: 1,
		}
		return s.owned.In(tx).PutRecord("registration_keys", []any{reg.ID}, reg)
	})
	snapshot := func(tx *storage.Tx) []string {
		t.Helper()
		var rows []string
		for _, family := range []string{"credentials", "credential_by_hash", "registration_keys"} {
			err := s.owned.In(tx).Scan(family, nil, func(key []any, raw []byte) error {
				rows = append(rows, family, key[0].(string), string(raw))
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		}
		return rows
	}
	for _, tc := range []struct {
		name, id, bearer string
		code             contract.Code
	}{
		{"own_hash", id, "example-own", contract.CodeStateConflict},
		{"live_hash", id, "example-live", contract.CodeStateConflict},
		{"revoked_hash", id, "example-revoked", contract.CodeStateConflict},
		{"registration_hash", id, "example-registration", contract.CodeStateConflict},
		{"revoked_target", "c-" + strings.Repeat("3", 26), "example-unused", contract.CodeUnauthenticated},
		{"missing_target", "c-" + strings.Repeat("4", 26), "example-unused", contract.CodeUnauthenticated},
	} {
		t.Run(tc.name, func(t *testing.T) {
			write(t, store, "identity.renew", func(tx *storage.Tx) error {
				before := snapshot(tx)
				generation := tx.Generation()
				_, err := s.renew(&op.Call{Tx: tx, Now: sampleTime, Principal: op.Principal{Kind: principalKind, CredentialID: tc.id},
					Body: renewalBody(bearerHash(tc.bearer))})
				requireRefusal(t, err, tc.code)
				if tx.Generation() != generation || !reflect.DeepEqual(snapshot(tx), before) {
					t.Fatal("refused renewal mutated the store")
				}
				return nil
			})
		})
	}
}

func TestRenewOperation(t *testing.T) {
	operation := identityOp(t, &Service{}, "identity.renew")
	if operation.Bearers != op.Base|op.Session || operation.Method != http.MethodPost ||
		operation.Owner != "identity" || operation.OK != http.StatusOK || operation.Replay != nil ||
		operation.Policy(nil, op.Principal{}) != (op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewNever}) {
		t.Fatal("wrong identity.renew registration")
	}
	body := renewalBody(bearerHash("example-new"))
	if _, refusal := contract.Decode(body, operation.Shape); refusal != nil {
		t.Fatal("shape rejected a valid renewal")
	}
	withTarget := strings.TrimSuffix(string(body), "}") + `,"credential_id":"c-` + strings.Repeat("2", 26) + `"}`
	if _, refusal := contract.Decode([]byte(withTarget), operation.Shape); refusal == nil || refusal.Code != contract.CodeRequestInvalid {
		t.Fatal("shape accepted an explicit renewal target")
	}
}
