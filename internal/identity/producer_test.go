package identity

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/contract/shapetest"
	"github.com/kentonium3/agent-bus/internal/storage"
	"github.com/kentonium3/agent-bus/internal/storage/storagetest"
)

const producerSecret = "example-producer-secret"

func signalIssueBody(name, secret string) json.RawMessage {
	return json.RawMessage(fmt.Sprintf(`{"schema_version":1,"name":%q,"types":["power"],"bearer_sha256":%q}`, name, bearerHash(secret)))
}

func issueProducer(t *testing.T, s *Service, tx *storage.Tx, name, secret string) ProducerView {
	t.Helper()
	result, err := s.signalIssue(&op.Call{Tx: tx, Now: tx.Now(), Body: signalIssueBody(name, secret)})
	if err != nil || result.Code != contract.CodeOK {
		t.Fatalf("signal.issue: %+v, %v", result, err)
	}
	return result.Data.(map[string]any)["producer"].(ProducerView)
}

func revokeProducer(s *Service, tx *storage.Tx, id string) (contract.Result, error) {
	return s.signalRevoke(&op.Call{Tx: tx, Now: tx.Now(), Body: json.RawMessage(`{"schema_version":1,"producer":"` + id + `"}`)})
}

func TestSignalShapeConformance(t *testing.T) {
	for name, shape := range map[string]*contract.Shape{"issue": signalIssueShape, "revoke": signalRevokeShape} {
		t.Run(name, func(t *testing.T) {
			shapetest.AssertMatches(t, shape, "urn:agent-bus:contract:op.signal."+name+".request:1")
		})
	}
}

func TestSignalOperations(t *testing.T) {
	keyed := op.Policy{Header: op.HeaderRequired, Key: op.KeyFromHeader, Renew: op.RenewNever}
	for name, ok := range map[string]int{"signal.issue": http.StatusCreated, "signal.revoke": http.StatusOK} {
		operation := identityOp(t, &Service{}, name)
		if operation.Bearers != op.Operator || operation.Method != http.MethodPost || operation.Owner != "identity" ||
			operation.OK != ok || operation.Shape == nil || operation.LocalOnly || operation.Policy(nil, op.Principal{}) != keyed {
			t.Errorf("wrong %s registration", name)
		}
	}
}

// Risk: issuing stores or answers something other than the contract's
// producer credential, or lets one hash open two credentials.
func TestSignalIssue(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("identity"), nil, Deps{})
	write(t, store, "signal.issue", func(tx *storage.Tx) error {
		view := issueProducer(t, service, tx, "ups", producerSecret)
		want := ProducerView{ID: view.ID, Name: "ups", Types: []string{"power"}, IssuedAt: contract.FormatTime(sampleTime), Valid: true}
		if !strings.HasPrefix(view.ID, "c-") || !reflect.DeepEqual(view, want) {
			t.Fatalf("issued view = %+v", view)
		}
		entry, found, err := getRecord[credential](service.owned.In(tx), "credentials", view.ID)
		if err != nil || !found || entry.Kind != "producer" || entry.Subject != "ups" || entry.Hash != bearerHash(producerSecret) ||
			!reflect.DeepEqual(entry.Capabilities, []string{"signal:power"}) || entry.ExpiresAt != nil || entry.RevokedAt != nil || entry.Epoch != 1 {
			t.Fatalf("stored credential = %+v, %v", entry, err)
		}
		// A second credential may carry the same name, never the same hash.
		second := issueProducer(t, service, tx, "ups", "example-producer-second")
		if second.ID == view.ID || !second.Valid {
			t.Fatalf("second credential of the same name = %+v", second)
		}
		_, err = service.signalIssue(&op.Call{Tx: tx, Now: tx.Now(), Body: signalIssueBody("other", producerSecret)})
		if refusal := requireRefusal(t, err, contract.CodeStateConflict); refusal.Data != nil {
			t.Fatal("reused hash refusal carries data")
		}
		listed, err := service.Producers(tx)
		if err != nil || len(listed) != 2 || !reflect.DeepEqual(listed, sortedViews(view, second)) {
			t.Fatalf("producers = %+v, %v", listed, err)
		}
		return nil
	})
}

func sortedViews(a, b ProducerView) []ProducerView {
	if b.ID < a.ID {
		a, b = b, a
	}
	return []ProducerView{a, b}
}

// Risk: signal.revoke revokes a session, base or operator credential, or
// reports a change on a repeat.
func TestSignalRevoke(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("identity"), nil, Deps{})
	write(t, store, "signal.revoke", func(tx *storage.Tx) error {
		view := issueProducer(t, service, tx, "ups", producerSecret)
		kept := issueProducer(t, service, tx, "ups", "example-producer-second")
		operator, err := service.CreateOperator(tx, bearerHash("example-operator"), "")
		if err != nil {
			return err
		}
		session, err := service.CreateSession(tx, bearerHash("example-session"), "a-"+strings.Repeat("0", 26), "s-"+strings.Repeat("0", 26))
		if err != nil {
			return err
		}
		if err := seedResetBearer(service, tx, op.Base, "example-base", "a-"+strings.Repeat("1", 26), false); err != nil {
			return err
		}
		base, err := service.findCredential(tx, func(entry credential) bool { return entry.Kind == "base" })
		if err != nil {
			return err
		}
		for _, id := range []string{operator, session, base.ID, "c-" + strings.Repeat("9", 26)} {
			_, err := revokeProducer(service, tx, id)
			requireRefusal(t, err, contract.CodeNotFound)
			entry, _, _ := getRecord[credential](service.owned.In(tx), "credentials", id)
			if entry.RevokedAt != nil {
				t.Fatalf("signal.revoke revoked the %s credential", entry.Kind)
			}
		}
		revoked := view
		revoked.Valid, revoked.Reason = false, new("revoked")
		result, err := revokeProducer(service, tx, view.ID)
		want := map[string]any{"producer": revoked, "effects": []contract.Effect{{Kind: "credential", Target: view.ID, Result: "applied"}}}
		if err != nil || result.Code != contract.CodeOK || !reflect.DeepEqual(result.Data, want) {
			t.Fatalf("revoke = %+v, %v", result, err)
		}
		result, err = revokeProducer(service, tx, view.ID)
		want["effects"] = []contract.Effect{}
		if err != nil || result.Code != contract.CodeUnchanged || !reflect.DeepEqual(result.Data, want) {
			t.Fatalf("repeated revoke = %+v, %v", result, err)
		}
		if _, err := service.Issuer().Lookup(tx, op.Producer, "example-producer-second"); err != nil {
			t.Fatalf("revoking one credential ended another of the same name (%s): %v", kept.ID, err)
		}
		return nil
	})
}

// Security test 3. Risk: a producer reports a signal type it was not issued
// for. The emit handler asks the principal; this proves what the principal
// answers.
func TestProducerPrincipalCarriesOnlyIssuedTypes(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("identity"), nil, Deps{})
	write(t, store, "signal.issue", func(tx *storage.Tx) error {
		view := issueProducer(t, service, tx, "ups", producerSecret)
		// A stored credential for another type, and one whose capabilities
		// name no signal type at all.
		for secret, capabilities := range map[string][]string{
			"example-other-type": {"signal:example"},
			"example-no-type":    {"power", "other:power"},
		} {
			id, err := contract.NewID('c')
			if err != nil {
				return err
			}
			entry, err := newCredential(tx, id, "producer", "ups", bearerHash(secret), "")
			if err != nil {
				return err
			}
			entry.Capabilities = capabilities
			if err := service.putNewCredential(tx, entry); err != nil {
				return err
			}
		}
		lookup := func(secret string) op.Principal {
			t.Helper()
			p, err := service.Issuer().Lookup(tx, op.Producer, secret)
			if err != nil || p.Kind != op.Producer || p.AgentID != "" || p.SessionID != "" || p.Grants != nil {
				t.Fatalf("lookup of %s = %+v, %v", secret, p, err)
			}
			return p
		}
		power := lookup(producerSecret)
		if power.CredentialID != view.ID || !reflect.DeepEqual(power.SignalTypes, []string{"power"}) {
			t.Fatalf("principal = %+v", power)
		}
		for _, tc := range []struct {
			p    op.Principal
			kind string
			want bool
		}{
			{power, "power", true},
			{power, "example", false},
			{power, "", false},
			{power, "signal:power", false},
			{lookup("example-other-type"), "power", false},
			{lookup("example-other-type"), "example", true},
			{lookup("example-no-type"), "power", false},
			{op.Principal{Kind: op.Operator, SignalTypes: []string{"power"}}, "power", false},
		} {
			if got := tc.p.MayReport(tc.kind); got != tc.want {
				t.Errorf("%+v may report %q = %t, want %t", tc.p, tc.kind, got, tc.want)
			}
		}
		return nil
	})
}

// Security test 6. Risk: the producer kind is an exception to revocation or
// to the identity epoch, so a revoked credential, or one issued before a
// restore, still authenticates.
func TestRevokedAndPreRestoreProducerRefused(t *testing.T) {
	store := storagetest.TempStore(t, Families(), nil)
	service := New(store.Owner("identity"), nil, Deps{})
	refused := func(tx *storage.Tx, secret string) {
		t.Helper()
		for _, route := range []op.BearerKind{op.Producer, op.Operator, op.Session | op.Base} {
			p, err := service.Issuer().Lookup(tx, route, secret)
			refusal := requireRefusal(t, err, contract.CodeUnauthenticated)
			if !reflect.DeepEqual(p, op.Principal{}) || !errors.Is(err, ErrKnownCredential) || refusal.Data != nil {
				t.Fatalf("ended producer credential: principal %+v, refusal %+v", p, refusal)
			}
		}
	}
	var revoked, restored, stale ProducerView
	write(t, store, "signal.issue", func(tx *storage.Tx) error {
		revoked = issueProducer(t, service, tx, "ups", "example-revoked")
		restored = issueProducer(t, service, tx, "ups", "example-restored")
		stale = issueProducer(t, service, tx, "ups", "example-stale-epoch")
		if _, err := revokeProducer(service, tx, revoked.ID); err != nil {
			return err
		}
		refused(tx, "example-revoked")
		if _, err := service.Issuer().Lookup(tx, op.Producer, "example-restored"); err != nil {
			t.Fatalf("revoking one producer ended another: %v", err)
		}
		return nil
	})
	// A restore raises the epoch and revokes the whole family.
	write(t, store, "restore", func(tx *storage.Tx) error {
		if err := tx.SetIdentityEpoch(2); err != nil {
			return err
		}
		if _, err := service.ResetAll(tx); err != nil {
			return err
		}
		// The epoch alone ends a credential, whatever its revocation says.
		entry, _, err := getRecord[credential](service.owned.In(tx), "credentials", stale.ID)
		if err != nil {
			return err
		}
		entry.RevokedAt = nil
		return service.owned.In(tx).PutRecord("credentials", []any{stale.ID}, entry)
	})
	write(t, store, "signal.revoke", func(tx *storage.Tx) error {
		for _, secret := range []string{"example-revoked", "example-restored", "example-stale-epoch"} {
			refused(tx, secret)
		}
		listed, err := service.Producers(tx)
		if err != nil || len(listed) != 3 {
			t.Fatalf("producers = %+v, %v", listed, err)
		}
		for _, view := range listed {
			if view.Valid || view.Reason == nil || *view.Reason != "restored" {
				t.Errorf("producer %s after a restore = %+v", view.ID, view)
			}
		}
		result, err := revokeProducer(service, tx, restored.ID)
		if err != nil || result.Code != contract.CodeUnchanged {
			t.Fatalf("revoke of a restored producer = %+v, %v", result, err)
		}
		// A credential issued after the restore works.
		issueProducer(t, service, tx, "ups", "example-reissued")
		p, err := service.Issuer().Lookup(tx, op.Producer, "example-reissued")
		if err != nil || !p.MayReport("power") {
			t.Fatalf("reissued producer = %+v, %v", p, err)
		}
		return nil
	})
}
