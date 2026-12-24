package identity

import (
	"cmp"
	"encoding/json"
	"slices"
	"strings"

	"github.com/kentonium3/agent-bus/internal/api/op"
	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/storage"
)

// A producer credential's capabilities are its signal types, each with this prefix.
const signalCapability = "signal:"

var (
	signalIssueShape = object(true, contract.RequiredMember("name", slug),
		contract.RequiredMember("types", &contract.Shape{Kind: contract.Array, Items: enumeration("power"), Unique: true, HasMinLen: true, MinLen: 1}),
		contract.RequiredMember("bearer_sha256", hashShape))
	signalRevokeShape = object(true, contract.RequiredMember("producer", contract.PatternedString(`^c-[0-9a-z]{26}$`)))
)

// ProducerView is a producer credential without its hash. Reason is null
// while valid, "restored" when a restore ended it and "revoked" otherwise.
type ProducerView struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Types    []string `json:"types"`
	IssuedAt string   `json:"issued_at"`
	Valid    bool     `json:"valid"`
	Reason   *string  `json:"reason"`
}

func signalTypes(entry credential) []string {
	types := []string{}
	for _, capability := range entry.Capabilities {
		if kind, ok := strings.CutPrefix(capability, signalCapability); ok {
			types = append(types, kind)
		}
	}
	return types
}

func producerView(entry credential, epoch uint64) ProducerView {
	view := ProducerView{ID: entry.ID, Name: entry.Subject, Types: signalTypes(entry), IssuedAt: entry.IssuedAt}
	switch {
	case entry.Epoch != epoch:
		view.Reason = new("restored")
	case entry.RevokedAt != nil:
		view.Reason = new("revoked")
	}
	view.Valid = view.Reason == nil
	return view
}

// Producers lists every producer credential, valid or not, ordered by issue
// time and then id.
func (s *Service) Producers(tx *storage.Tx) ([]ProducerView, error) {
	epoch, err := tx.IdentityEpoch()
	if err != nil {
		return nil, err
	}
	views := []ProducerView{}
	err = s.owned.In(tx).Scan("credentials", nil, func(_ []any, raw []byte) error {
		var entry credential
		if err := json.Unmarshal(raw, &entry); err != nil {
			return err
		}
		if entry.Kind == "producer" {
			views = append(views, producerView(entry, epoch))
		}
		return nil
	})
	slices.SortFunc(views, func(a, b ProducerView) int {
		return cmp.Or(cmp.Compare(a.IssuedAt, b.IssuedAt), cmp.Compare(a.ID, b.ID))
	})
	return views, err
}

func (s *Service) signalIssue(c *op.Call) (contract.Result, error) {
	var req struct {
		Name  string   `json:"name"`
		Types []string `json:"types"`
		Hash  string   `json:"bearer_sha256"`
	}
	if err := json.Unmarshal(c.Body, &req); err != nil {
		return contract.Result{}, err
	}
	if err := s.requireAvailableHash(c.Tx, req.Hash); err != nil {
		return contract.Result{}, err
	}
	id, err := contract.NewID('c')
	if err != nil {
		return contract.Result{}, err
	}
	entry, err := newCredential(c.Tx, id, "producer", req.Name, req.Hash, "")
	if err != nil {
		return contract.Result{}, err
	}
	for _, kind := range req.Types {
		entry.Capabilities = append(entry.Capabilities, signalCapability+kind)
	}
	if err := s.putNewCredential(c.Tx, entry); err != nil {
		return contract.Result{}, err
	}
	return contract.Result{Code: contract.CodeOK, Data: map[string]any{"producer": producerView(entry, entry.Epoch)}}, nil
}

// signalRevoke ends one producer credential. An id of any other kind is
// not_found, so this operation can revoke nothing else.
func (s *Service) signalRevoke(c *op.Call) (contract.Result, error) {
	var req struct {
		Producer string `json:"producer"`
	}
	if err := json.Unmarshal(c.Body, &req); err != nil {
		return contract.Result{}, err
	}
	bucket := s.owned.In(c.Tx)
	entry, exists, err := getRecord[credential](bucket, "credentials", req.Producer)
	if err != nil {
		return contract.Result{}, err
	}
	if !exists || entry.Kind != "producer" {
		return contract.Result{}, contract.Refuse(contract.CodeNotFound)
	}
	epoch, err := c.Tx.IdentityEpoch()
	if err != nil {
		return contract.Result{}, err
	}
	effects := []contract.Effect{}
	code := contract.CodeUnchanged
	if producerView(entry, epoch).Valid {
		entry.RevokedAt = new(contract.FormatTime(c.Now))
		if err := bucket.PutRecord("credentials", []any{entry.ID}, entry); err != nil {
			return contract.Result{}, err
		}
		effects = append(effects, contract.Effect{Kind: "credential", Target: entry.ID, Result: "applied"})
		code = contract.CodeOK
	}
	return contract.Result{Code: code, Data: map[string]any{"producer": producerView(entry, epoch), "effects": effects}}, nil
}
