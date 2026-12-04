// Package certs issues P-256 certificates for test fixtures.
package certs

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
)

// Key generates a fresh fixture key.
func Key() (*ecdsa.PrivateKey, error) {
	return ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
}

// Issue signs template with issuer's key and returns the certificate DER.
func Issue(template, issuer *x509.Certificate, key, signer *ecdsa.PrivateKey) ([]byte, error) {
	return x509.CreateCertificate(rand.Reader, template, issuer, &key.PublicKey, signer)
}
