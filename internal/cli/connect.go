package cli

import (
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/url"
	"path/filepath"
	"time"

	"github.com/kentonium3/agent-bus/internal/contract"
	"github.com/kentonium3/agent-bus/internal/platform"
)

type target struct {
	address, host string
	tls           *tls.Config
	timeout       time.Duration
}

type rootEndpoint struct {
	Origin        string `json:"origin"`
	Hat           string `json:"hat"`
	Listen        string `json:"listen"`
	TrustRootFile string `json:"trust_root_file"`
}

var endpointPath = &contract.Shape{
	Kind:      contract.String,
	Pattern:   pattern(`^/[^\r\n\x{2028}\x{2029}]*$`).Pattern,
	HasMaxLen: true,
	MaxLen:    4096,
}
var endpointShape = versioned(object(required("hat", slugShape), required("origin", originShape),
	required("listen", addressShape), required("trust_root_file", endpointPath),
	required("tls_certificate_file", endpointPath), required("tls_private_file", endpointPath)))

func sha256Hex(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

func readEndpoint(root string) (*rootEndpoint, error) {
	return readEndpointWithPath(root, platform.FromContractPath)
}
func readEndpointWithPath(root string, fromContractPath func(string) (string, error)) (*rootEndpoint, error) {
	failure := contract.Refuse(contract.CodeRootNotFound).WithScope(&contract.Scope{RootSHA256: sha256Hex([]byte(root))})
	if root == "" {
		return nil, failure
	}
	data, err := readOwnerFile(filepath.Join(root, "endpoint.json"))
	var endpoint rootEndpoint
	if err == nil && decodeMachine(data, endpointShape, &endpoint, failure) == nil {
		if endpoint.TrustRootFile, err = fromContractPath(endpoint.TrustRootFile); err == nil {
			return &endpoint, nil
		}
	}
	return nil, failure
}

// connectTarget binds an optional stored credential to the exact trust bytes
// used to build the TLS pool. A nil tuple is for requests without a stored bearer.
func connectTarget(cfg Config, endpoint *rootEndpoint, tuple *ProvisioningTuple) (target, error) {
	failure := contract.Refuse(contract.CodeInsecureEndpoint)
	origin, err := url.Parse(cfg.Origin)
	if err != nil || origin.Scheme != "https" || origin.Hostname() == "" {
		return target{}, failure
	}
	certs, err := platform.ReadFile(cfg.TrustRootFile)
	if err != nil {
		return target{}, failure
	}
	digest := sha256Hex(certs)
	if tuple != nil && *tuple != (ProvisioningTuple{cfg.Origin, cfg.Hat, digest}) {
		return target{}, failure
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(certs) {
		return target{}, failure
	}
	address := origin.Host
	if origin.Port() == "" {
		address = net.JoinHostPort(origin.Hostname(), "443")
	}
	if cfg.Connect != nil {
		address = *cfg.Connect
	}
	if endpoint != nil {
		if endpoint.Origin != cfg.Origin || endpoint.Hat != cfg.Hat {
			return target{}, failure
		}
		if endpoint.TrustRootFile != cfg.TrustRootFile {
			rootCert, err := platform.ReadFile(endpoint.TrustRootFile)
			if err != nil || sha256Hex(rootCert) != digest {
				return target{}, failure
			}
		}
		address = endpoint.Listen
	}
	return target{address, origin.Host, &tls.Config{
		RootCAs: pool, ServerName: origin.Hostname(), MinVersion: tls.VersionTLS12, NextProtos: []string{"http/1.1"},
	}, time.Duration(cfg.ResponseTimeoutSeconds) * time.Second}, nil
}
