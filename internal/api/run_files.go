package api

import (
	"crypto/tls"
	"io"
	"os"

	"github.com/kentonium3/agent-bus/internal/platform"
)

func controllerCertificate(ep endpoint) (tls.Certificate, error) {
	path, err := platform.VerifiedPath(ep.PrivateKey)
	if err != nil {
		return tls.Certificate{}, err
	}
	key, err := platform.OpenOwnerOnly(path)
	if err != nil {
		return tls.Certificate{}, err
	}
	defer key.Close()
	info, err := key.Stat()
	if err == nil {
		err = platform.MatchOwnerPath(path, info)
	}
	if err != nil {
		return tls.Certificate{}, err
	}
	private, err := io.ReadAll(key)
	if err != nil {
		return tls.Certificate{}, err
	}
	cert, err := os.ReadFile(ep.Certificate)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.X509KeyPair(cert, private)
}
