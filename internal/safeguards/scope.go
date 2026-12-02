package safeguards

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"
)

// Scope: allowlist estricta. Valida host Y IP resuelta, y fija (pin) la IP.
// SensitiveCIDRs NUNCA se pueden autorizar; DeniedCIDRs solo con --allow-cidr.
type Scope struct {
	AllowedHosts   map[string]bool
	AllowedCIDRs   []*net.IPNet
	DeniedCIDRs    []*net.IPNet
	SensitiveCIDRs []*net.IPNet
}

func DefaultLabScope() *Scope {
	s := &Scope{AllowedHosts: map[string]bool{"127.0.0.1": true, "localhost": true, "::1": true}}
	for _, c := range []string{"169.254.0.0/16", "fe80::/10"} {
		_, cidr, _ := net.ParseCIDR(c)
		s.SensitiveCIDRs = append(s.SensitiveCIDRs, cidr)
	}
	for _, c := range []string{"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7"} {
		_, cidr, _ := net.ParseCIDR(c)
		s.DeniedCIDRs = append(s.DeniedCIDRs, cidr)
	}
	return s
}

// AllowCIDR autoriza explícitamente un rango (queda registrado en el reporte).
func (s *Scope) AllowCIDR(cidr string) error {
	_, n, err := net.ParseCIDR(cidr)
	if err != nil {
		return fmt.Errorf("CIDR inválido %q: %w", cidr, err)
	}
	for _, sens := range s.SensitiveCIDRs {
		if sens.Contains(n.IP) || n.Contains(sens.IP) {
			return fmt.Errorf("no se puede autorizar un rango sensible: %s", cidr)
		}
	}
	s.AllowedCIDRs = append(s.AllowedCIDRs, n)
	return nil
}

func (s *Scope) ResolveAndValidate(ctx context.Context, rawURL string) (net.IP, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, fmt.Errorf("url inválida: %w", err)
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return nil, fmt.Errorf("esquema no permitido: %s", u.Scheme)
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if !s.hostAllowed(host) {
		return nil, fmt.Errorf("host %q fuera del scope autorizado", host)
	}
	if ip := net.ParseIP(host); ip != nil { // IP literal: sin DNS, sin TOCTOU.
		if err := s.checkIP(ip); err != nil {
			return nil, err
		}
		return ip, nil
	}
	res := net.Resolver{}
	ips, err := res.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, fmt.Errorf("resolución de %q: %w", host, err)
	}
	for _, ipa := range ips {
		if err := s.checkIP(ipa.IP); err == nil {
			return ipa.IP, nil
		}
	}
	return nil, fmt.Errorf("ninguna IP resuelta de %q está autorizada", host)
}

func (s *Scope) checkIP(ip net.IP) error {
	for _, c := range s.SensitiveCIDRs {
		if c.Contains(ip) {
			return fmt.Errorf("IP %s en rango sensible (metadata/link-local): bloqueada", ip)
		}
	}
	if ip.IsLoopback() { // loopback = laboratorio; el host ya pasó la allowlist.
		return nil
	}
	for _, c := range s.AllowedCIDRs {
		if c.Contains(ip) {
			return nil
		}
	}
	for _, c := range s.DeniedCIDRs {
		if c.Contains(ip) {
			return fmt.Errorf("IP %s bloqueada (RFC1918/ULA sin autorización; use --allow-cidr)", ip)
		}
	}
	return fmt.Errorf("IP %s fuera de la allowlist de laboratorio", ip)
}

func (s *Scope) hostAllowed(h string) bool {
	if s.AllowedHosts[h] {
		return true
	}
	for a := range s.AllowedHosts {
		if strings.HasPrefix(a, "*.") && strings.HasSuffix(h, a[1:]) {
			return true
		}
	}
	return false
}

// AllowHost declara un dominio de prueba autorizado. La IP resuelta aún debe
// pasar checkIP (loopback o CIDR autorizado): declarar el host no salta el scope.
func (s *Scope) AllowHost(host string) error {
	host = strings.ToLower(strings.TrimSpace(host))
	if host == "" {
		return fmt.Errorf("host vacío")
	}
	if net.ParseIP(host) != nil {
		return fmt.Errorf("para IPs use --allow-cidr: %s", host)
	}
	s.AllowedHosts[host] = true
	return nil
}
