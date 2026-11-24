package safeguards

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"
)

// Scope: allowlist estricta (§3.8). Valida el host Y la IP resuelta,
// y fija (pin) la IP para el dial => sin bypass por DNS rebinding.
type Scope struct {
	AllowedHosts map[string]bool
	AllowedCIDRs []*net.IPNet
	DeniedCIDRs  []*net.IPNet
}

// DefaultLabScope: solo laboratorio por defecto.
func DefaultLabScope() *Scope {
	s := &Scope{AllowedHosts: map[string]bool{"127.0.0.1": true, "localhost": true, "::1": true}}
	for _, c := range []string{
		"169.254.0.0/16",                                // link-local + metadata (cloud)
		"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", // RFC1918 salvo autorización explícita
		"fc00::/7", "::1/128", // ULA + loopback fuera de laboratorio
	} {
		_, cidr, _ := net.ParseCIDR(c)
		s.DeniedCIDRs = append(s.DeniedCIDRs, cidr)
	}
	return s
}

// ResolveAndValidate devuelve la IP fijada a usar en el dial.
func (s *Scope) ResolveAndValidate(ctx context.Context, rawURL string) (net.IP, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("url inválida: %w", err)
	}
	host := u.Hostname()
	if !s.hostAllowed(host) {
		return nil, fmt.Errorf("host %q fuera del scope autorizado (exit 2)", host)
	}
	// Resolver con ctx para cancelación.
	res := net.Resolver{}
	ips, err := res.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("resolución de %q: %w", host, err)
	}
	for _, ipa := range ips {
		ip := ipa.IP
		if s.ipDenied(ip) {
			return nil, fmt.Errorf("IP resuelta %s bloqueada por denylist (metadata/rangos sensibles)", ip)
		}
		if s.ipAllowed(ip) || ip.IsLoopback() { // loopback permitido SOLO si está en allowlist
			if s.hostAllowed(host) {
				return ip, nil // pin de IP: el dial usará esta IP, no el hostname
			}
		}
	}
	return nil, fmt.Errorf("ninguna IP resuelta de %q está autorizada", host)
}

func (s *Scope) hostAllowed(h string) bool {
	h = strings.ToLower(strings.TrimSuffix(h, "."))
	if s.AllowedHosts[h] {
		return true
	}
	// wildcard *.dominio (R8-ext)
	for a := range s.AllowedHosts {
		if strings.HasPrefix(a, "*.") && strings.HasSuffix(h, a[1:]) {
			return true
		}
	}
	return false
}

func (s *Scope) ipAllowed(ip net.IP) bool {
	for _, c := range s.AllowedCIDRs {
		if c.Contains(ip) {
			return true
		}
	}
	return false
}

func (s *Scope) ipDenied(ip net.IP) bool {
	for _, c := range s.DeniedCIDRs {
		if c.Contains(ip) {
			return true
		}
	}
	return false
}
