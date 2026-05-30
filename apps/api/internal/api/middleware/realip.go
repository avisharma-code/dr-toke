package middleware

import (
	"net"
	"net/http"
	"strings"
)

// RealIP only honours X-Forwarded-For / X-Real-IP when the request arrives
// from a trusted proxy CIDR. Pass nil or empty slice to never trust forwarding
// headers (correct for direct-to-internet exposure).
func RealIP(trustedCIDRs []*net.IPNet) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if len(trustedCIDRs) > 0 {
				peerIP, _, err := net.SplitHostPort(r.RemoteAddr)
				if err == nil && isTrusted(net.ParseIP(peerIP), trustedCIDRs) {
					if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
						// Use the leftmost (original client) IP
						parts := strings.Split(xff, ",")
						ip := strings.TrimSpace(parts[0])
						if net.ParseIP(ip) != nil {
							r = r.Clone(r.Context())
							r.RemoteAddr = ip + ":0"
						}
					} else if xri := r.Header.Get("X-Real-IP"); xri != "" {
						if net.ParseIP(xri) != nil {
							r = r.Clone(r.Context())
							r.RemoteAddr = xri + ":0"
						}
					}
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

func isTrusted(ip net.IP, cidrs []*net.IPNet) bool {
	for _, cidr := range cidrs {
		if cidr.Contains(ip) {
			return true
		}
	}
	return false
}

// ParseCIDRs parses a slice of CIDR strings. Ignores invalid entries.
func ParseCIDRs(ss []string) []*net.IPNet {
	var out []*net.IPNet
	for _, s := range ss {
		_, cidr, err := net.ParseCIDR(strings.TrimSpace(s))
		if err == nil {
			out = append(out, cidr)
		}
	}
	return out
}
