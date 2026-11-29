package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"path/filepath"
	"regexp"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type endpoint struct {
	Hat         string `json:"hat"`
	Origin      string `json:"origin"`
	Listen      string `json:"listen"`
	Certificate string `json:"tls_certificate_file"`
	PrivateKey  string `json:"tls_private_file"`
}

var endpointShape = func() *contract.Shape {
	path := &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(`^/[^\r\n\x{2028}\x{2029}]*$`), HasMaxLen: true, MaxLen: 4096}
	return &contract.Shape{Kind: contract.ObjectKind, Version: true, Members: []contract.Member{
		{Name: "schema_version", Required: true, Shape: &contract.Shape{Kind: contract.Integer}},
		{Name: "hat", Required: true, Shape: &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(`^[a-z][a-z0-9-]{0,47}$`)}},
		{Name: "origin", Required: true, Shape: &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(`^https://[a-z0-9]([a-z0-9.-]{0,251}[a-z0-9])?(:[0-9]{1,5})?$`)}},
		{Name: "listen", Required: true, Shape: &contract.Shape{Kind: contract.String, Pattern: regexp.MustCompile(`^[A-Za-z0-9.-]+:[0-9]{1,5}$`)}},
		{Name: "trust_root_file", Required: true, Shape: path},
		{Name: "tls_certificate_file", Required: true, Shape: path},
		{Name: "tls_private_file", Required: true, Shape: path},
	}}
}()

func rootNotFound(root string) *contract.Refusal {
	digest := sha256.Sum256([]byte(root))
	return contract.Refuse(contract.CodeRootNotFound).WithScope(&contract.Scope{RootSHA256: hex.EncodeToString(digest[:])})
}

func readEndpoint(root string) (endpoint, error) {
	return readEndpointWithPath(root, platform.FromContractPath)
}

func readEndpointWithPath(root string, fromContractPath func(string) (string, error)) (endpoint, error) {
	var ep endpoint
	file, err := platform.OpenOwnerOnly(filepath.Join(root, "endpoint.json"))
	if errors.Is(err, fs.ErrNotExist) {
		return ep, rootNotFound(root)
	}
	if err != nil {
		return ep, errors.New("cannot open endpoint file")
	}
	defer file.Close()
	raw, err := io.ReadAll(file)
	if err != nil {
		return ep, errors.New("cannot read endpoint file")
	}
	if _, refusal := contract.Decode(raw, endpointShape); refusal != nil {
		return ep, refusal
	}
	if err := json.Unmarshal(raw, &ep); err != nil {
		return ep, err
	}
	for _, path := range []*string{&ep.Certificate, &ep.PrivateKey} {
		*path, err = fromContractPath(*path)
		if err != nil {
			return endpoint{}, rootNotFound(root)
		}
	}
	return ep, nil
}
