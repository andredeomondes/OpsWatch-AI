package httpapi

import (
	"errors"
	"net"
	"net/http"
	"net/netip"
	"strings"
)

func ParseTrustedProxies(raw string) ([]netip.Addr, error) {
	if raw == "" {
		return nil, nil
	}
	parts := strings.Split(raw, ",")
	if len(parts) > 16 {
		return nil, errors.New("OPSWATCH_TRUSTED_PROXIES aceita até 16 endereços")
	}
	addresses := make([]netip.Addr, 0, len(parts))
	for _, part := range parts {
		ip, err := netip.ParseAddr(strings.TrimSpace(part))
		if err != nil || ip.Zone() != "" || (!ip.IsGlobalUnicast() && !ip.IsLoopback()) {
			return nil, errors.New("OPSWATCH_TRUSTED_PROXIES exige IPs exatos de proxies")
		}
		addresses = append(addresses, ip.Unmap())
	}
	return addresses, nil
}

func (c Config) credentialPeer(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	peer, err := netip.ParseAddr(host)
	if err != nil {
		return r.RemoteAddr
	}
	for _, trusted := range c.TrustedProxies {
		if trusted != peer.Unmap() {
			continue
		}
		values := r.Header.Values("X-Forwarded-For")
		if len(values) != 1 {
			break
		}
		forwarded, err := netip.ParseAddr(strings.TrimSpace(values[0]))
		if err == nil && forwarded.Zone() == "" && (forwarded.IsGlobalUnicast() || forwarded.IsLoopback()) {
			return net.JoinHostPort(forwarded.Unmap().String(), "0")
		}
		break
	}
	return r.RemoteAddr
}
