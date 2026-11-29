package install

import (
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"testing"
)

func verifyCertificates(t *testing.T, ca, cert, key []byte, host string) {
	t.Helper()
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(ca) {
		t.Fatal("failed to load trust root")
	}
	block, _ := pem.Decode(key)
	if block == nil || block.Type != "PRIVATE KEY" {
		t.Fatal("key is missing a PKCS#8 PEM block")
	}
	pair, err := tls.X509KeyPair(cert, key)
	if err != nil {
		t.Fatal("certificate and private key did not load as a pair")
	}
	if _, err := pair.Leaf.Verify(x509.VerifyOptions{
		Roots: roots, DNSName: host, KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}); err != nil {
		t.Fatalf("server certificate failed verification: %v", err)
	}
}

func TestCertificatesForIPOrigin(t *testing.T) {
	ca, cert, key, err := certificates("example-hat", "https://192.0.2.1:8443")
	if err != nil {
		t.Fatal("certificate generation failed")
	}
	verifyCertificates(t, ca, cert, key, "192.0.2.1")
}
