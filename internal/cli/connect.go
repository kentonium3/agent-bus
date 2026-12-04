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
	Origin        string
	Hat           string
	Listen        string
	TrustRootFile string
}

func sha256Hex(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

// ReadEndpoint validates the suite endpoint and resolves its trust-root path.
func ReadEndpoint(root string) (*rootEndpoint, error) { return readEndpoint(root) }

// ReadDefaultConfig validates the client config at its default location.
func ReadDefaultConfig() (Config, error) {
	local, err := DefaultLocal()
	if err != nil {
		return Config{}, err
	}
	return local.ReadConfig()
}

// CheckTrust checks the configuration against the endpoint's TLS trust.
func (e *rootEndpoint) CheckTrust(cfg Config) error {
	_, err := connectTarget(cfg, e, nil)
	return err
}

func readEndpoint(root string) (*rootEndpoint, error) {
	return readEndpointWithPath(root, platform.FromContractPath)
}
func readEndpointWithPath(root string, fromContractPath func(string) (string, error)) (*rootEndpoint, error) {
	failure := contract.Refuse(contract.CodeRootNotFound).WithScope(&contract.Scope{RootSHA256: sha256Hex([]byte(root))})
	if root == "" {
		return nil, failure
	}
	data, err := platform.ReadOwnerFile(filepath.Join(root, "endpoint.json"))
	var endpoint contract.EndpointFile
	if err == nil && decodeMachine(data, contract.EndpointFileShape, &endpoint, failure) == nil {
		if trustRoot, err := fromContractPath(endpoint.TrustRoot); err == nil {
			return &rootEndpoint{
				Origin: endpoint.Origin, Hat: endpoint.Hat, Listen: endpoint.Listen, TrustRootFile: trustRoot,
			}, nil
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
