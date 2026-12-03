package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"path/filepath"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type endpoint = contract.EndpointFile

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
	if _, refusal := contract.Decode(raw, contract.EndpointFileShape); refusal != nil {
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
