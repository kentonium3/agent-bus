package core

import (
	"bytes"
	"errors"
	"strings"
	"testing"
)

func TestGenerateSecretRedrawsLeadingDash(t *testing.T) {
	// The three draws start with "--", "-A", and "AA" respectively.
	var draws [3 * 32]byte
	draws[0], draws[1] = 0xfb, 0xe0
	draws[32] = 0xf8
	got, err := generateSecret(bytes.NewReader(draws[:]))
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Repeat("A", 43); got != want {
		t.Fatalf("generateSecret() = %q, want %q", got, want)
	}
}

func TestGenerateSecretReturnsReadError(t *testing.T) {
	want := errors.New("random source unavailable")
	if _, err := generateSecret(secretErrorReader{want}); !errors.Is(err, want) {
		t.Fatalf("generateSecret() error = %v, want %v", err, want)
	}
}

type secretErrorReader struct{ err error }

func (r secretErrorReader) Read([]byte) (int, error) { return 0, r.err }
