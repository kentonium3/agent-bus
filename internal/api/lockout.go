package api

import (
	"crypto/sha256"
	"fmt"
	"net"
	"net/http"
	"net/netip"
)

func peerKey(r *http.Request) string {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	addr, _ := netip.ParseAddr(host)
	addr = addr.Unmap()
	if addr.Is6() {
		addr = netip.PrefixFrom(addr, 64).Masked().Addr()
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(addr.String())))
}
