package formguard

import (
	"crypto/hmac"
	"crypto/sha256"
	"net/http"
	"net/netip"
	"strings"
	"time"
)

// HashIP is a keyed hash of a client's address that changes every day
// (UTC): HMAC-SHA256(key, date || address) truncated to 16 bytes. Rate
// limits and submissions use it in place of the address, so raw IPs are
// never stored or logged (NDPA: an IP is personal data), and the daily
// change stops one visitor being followed across days.
//
// An IPv4 address is hashed as it is. An IPv6 address is cut to its /64
// first: a subscriber is normally given a whole /64 and can change the
// rest freely, so anything finer would let one phone pose as millions. A
// value that is not an address (or "host:port") is hashed as text.
func HashIP(key []byte, ip string, day time.Time) [16]byte {
	m := hmac.New(sha256.New, key)
	m.Write([]byte(day.UTC().Format(time.DateOnly)))
	m.Write([]byte{0})
	m.Write(normaliseIP(ip))
	var out [16]byte
	copy(out[:], m.Sum(nil))
	return out
}

// ClientKey is a client's address as limits and identities must see it,
// as HashIP does: IPv4 as it is, IPv6 cut to its /64. It is for keys
// kept in memory or hashed again by the caller, never stored as is.
func ClientKey(ip string) string { return string(normaliseIP(ip)) }

// ForwardedFor is the address the proxy in front of the server saw the
// request come from: the last hop of X-Forwarded-For, read over every
// line of the header in the order they came. A proxy either appends to
// the line it was given or adds a line of its own after it; both put its
// hop last, and whatever the client sent comes before. The hop may carry
// a port or square brackets (hopAddr). "" when there is no header or its
// last hop is not an address, for the caller to use the
// peer address. Only a server told to trust its proxy calls it: without
// one, the whole header is the client's.
func ForwardedFor(h http.Header) string {
	lines := h.Values("X-Forwarded-For")
	if len(lines) == 0 {
		return ""
	}
	hops := strings.Split(strings.Join(lines, ","), ",")
	a, ok := hopAddr(strings.TrimSpace(hops[len(hops)-1]))
	if !ok {
		return ""
	}
	return a.WithZone("").Unmap().String()
}

// hopAddr reads one hop: an address, an address with its port
// ("203.0.113.7:51234", "[2001:db8::7]:51234"), or an address in square
// brackets, as some proxies write them.
func hopAddr(hop string) (netip.Addr, bool) {
	if a, err := netip.ParseAddr(hop); err == nil {
		return a, true
	}
	if ap, err := netip.ParseAddrPort(hop); err == nil {
		return ap.Addr(), true
	}
	if strings.HasPrefix(hop, "[") && strings.HasSuffix(hop, "]") {
		if a, err := netip.ParseAddr(hop[1 : len(hop)-1]); err == nil {
			return a, true
		}
	}
	return netip.Addr{}, false
}

// normaliseIP returns the bytes to hash for ip: 4 for IPv4 (including an
// IPv4-mapped IPv6 address), 16 for an IPv6 /64, or a marked string.
func normaliseIP(ip string) []byte {
	ip = strings.TrimSpace(ip)
	a, err := netip.ParseAddr(ip)
	if err != nil {
		ap, perr := netip.ParseAddrPort(ip)
		if perr != nil {
			return append([]byte{'?'}, ip...)
		}
		a = ap.Addr()
	}
	a = a.WithZone("").Unmap()
	if a.Is4() {
		b := a.As4()
		return b[:]
	}
	p, _ := a.Prefix(64) // cannot fail for a 16-byte address
	b := p.Addr().As16()
	return b[:]
}
