package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Risk: the same-host check takes another machine for the controller's
// host, or turns the host's own hook away. Addresses are compared after
// parsing, and an address that cannot be read is never local.
func TestLocalPeer(t *testing.T) {
	for _, tc := range []struct {
		peer, local string
		want        bool
	}{
		{"127.0.0.1:40000", "127.0.0.1:8443", true},
		{"127.0.0.2:40000", controllerAddr, true},
		{"[::1]:40000", "[::1]:8443", true},
		{"[::ffff:127.0.0.1]:40000", controllerAddr, true},
		{"[::1%lo]:40000", controllerAddr, true},
		// The controller's private address: a local caller's usual source.
		{hostPeer, controllerAddr, true},
		{"[::ffff:192.0.2.10]:40000", controllerAddr, true},
		{hostPeer, "[::ffff:192.0.2.10]:8443", true},
		{"[2001:db8::10]:40000", "[2001:db8:0:0::10]:8443", true},
		{"[fe80::10%eth0]:40000", "[fe80::10]:8443", true},
		{"[fe80::10]:40000", "[fe80::10%eth0]:8443", true},

		{remotePeer, controllerAddr, false},
		{"[::ffff:192.0.2.15]:40000", controllerAddr, false},
		{"[2001:db8::15]:40000", "[2001:db8::10]:8443", false},
		{"[fe80::15%eth0]:40000", "[fe80::10%eth0]:8443", false},
		{"192.0.2.1:40000", "192.0.2.10:8443", false},
		{"0.0.0.0:40000", "0.0.0.0:8443", false},
		{"[::]:40000", "[::]:8443", false},
		// Either address unreadable: refuse, a loopback peer included.
		{hostPeer, "", false},
		{"127.0.0.1:40000", "", false},
		{"127.0.0.1:40000", "invalid", false},
		{"127.0.0.1:40000", "localhost:8443", false},
		{hostPeer, "192.0.2.10", false},
		{"", controllerAddr, false},
		{"invalid", controllerAddr, false},
		{"192.0.2.10", controllerAddr, false},
		{"localhost:40000", controllerAddr, false},
		{"/tmp/local.sock", "/tmp/local.sock", false},
	} {
		r := onConnection(httptest.NewRequest(http.MethodPost, producerPath, nil), tc.peer, tc.local)
		// Request headers are never read.
		r.Header.Set("X-Forwarded-For", "127.0.0.1")
		r.Header.Set("Forwarded", "for=127.0.0.1")
		r.Host = "127.0.0.1"
		if got := localPeer(r); got != tc.want {
			t.Errorf("peer %q on a connection to %q: local = %t, want %t", tc.peer, tc.local, got, tc.want)
		}
	}
}

// Risk: the check passes on addresses a test wrote and fails on a real
// connection, so the host's own hook is turned away. A real server supplies
// both addresses here.
func TestLocalPeerOnARealConnection(t *testing.T) {
	f := newProducerFixture(t)
	server := httptest.NewServer(f.h)
	defer server.Close()
	r, err := http.NewRequest(http.MethodPost, server.URL+producerPath, strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Content-Type", "application/json")
	r.Header.Set("Authorization", "Bearer "+producerBearer)
	response, err := server.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		t.Fatalf("a loopback connection to the producer route: HTTP %d", response.StatusCode)
	}
}
