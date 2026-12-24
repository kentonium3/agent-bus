package api

import (
	"net"
	"net/http"
	"net/netip"
)

// localPeer reports whether a request came from the controller's own host:
// its peer address is loopback, or is the accepted connection's own local
// address, which is what a local caller's source normally is when the
// controller listens on a private address. It reads no request header. If
// either address cannot be read the peer is not local.
func localPeer(r *http.Request) bool {
	own, _ := r.Context().Value(http.LocalAddrContextKey).(net.Addr)
	if own == nil {
		return false
	}
	peer, okPeer := connectionAddr(r.RemoteAddr)
	local, okLocal := connectionAddr(own.String())
	return okPeer && okLocal && !peer.IsUnspecified() && (peer.IsLoopback() || peer == local)
}

// connectionAddr parses the address of a host:port in one plain form: IPv4
// inside IPv6 becomes IPv4, and a zone suffix is dropped.
func connectionAddr(hostport string) (netip.Addr, bool) {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		return netip.Addr{}, false
	}
	addr, err := netip.ParseAddr(host)
	return addr.Unmap().WithZone(""), err == nil
}
