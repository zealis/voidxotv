// Package remoteurl validates and dials user-supplied remote URLs without
// allowing access to loopback, private, link-local, or metadata networks.
package remoteurl

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const (
	maxRedirects = 3
	resolveTTL   = 2 * time.Second
)

var errUnsafeURL = errors.New("remoteurl: unsafe URL")

var (
	trustedMu    sync.RWMutex
	trustedHosts []string
)

func Validate(raw string) error {
	return validate(context.Background(), raw, true)
}

func ValidatePublic(raw string) error {
	return validate(context.Background(), raw, false)
}

func validate(ctx context.Context, raw string, allowTrusted bool) error {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("%w: invalid URL", errUnsafeURL)
	}
	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return fmt.Errorf("%w: only HTTP and HTTPS are allowed", errUnsafeURL)
	}
	if parsed.Host == "" || parsed.User != nil {
		return fmt.Errorf("%w: missing host or embedded credentials", errUnsafeURL)
	}
	host := strings.ToLower(parsed.Hostname())
	if host == "" || strings.Contains(host, "%") {
		return fmt.Errorf("%w: invalid host", errUnsafeURL)
	}
	if allowTrusted {
		for _, trusted := range currentTrustedHosts() {
			if strings.EqualFold(host, trusted) {
				return nil
			}
		}
	}
	_, err = resolvePublicIPs(ctx, host)
	return err
}

// NewClient returns an HTTP client that validates every redirect and dials only
// the IP addresses that passed validation, closing the DNS-rebinding gap.
func NewClient(timeout time.Duration) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialContext = safeDialContext
	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			if len(via) >= maxRedirects {
				return fmt.Errorf("remoteurl: too many redirects")
			}
			return ValidatePublic(request.URL.String())
		},
	}
}

func safeDialContext(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid dial address", errUnsafeURL)
	}
	addresses, err := resolvePublicIPs(ctx, host)
	if err != nil {
		return nil, err
	}
	dialer := &net.Dialer{Timeout: 10 * time.Second, KeepAlive: 30 * time.Second}
	var lastErr error
	for _, address := range addresses {
		connection, err := dialer.DialContext(ctx, network, net.JoinHostPort(address.String(), port))
		if err == nil {
			return connection, nil
		}
		lastErr = err
	}
	return nil, fmt.Errorf("%w: dial failed: %v", errUnsafeURL, lastErr)
}

func resolvePublicIPs(ctx context.Context, host string) ([]net.IP, error) {
	var addresses []net.IP
	if ip := net.ParseIP(host); ip != nil {
		addresses = append(addresses, ip)
	} else {
		lookupCtx, cancel := context.WithTimeout(ctx, resolveTTL)
		defer cancel()
		resolved, err := net.DefaultResolver.LookupIPAddr(lookupCtx, host)
		if err != nil || len(resolved) == 0 {
			return nil, fmt.Errorf("%w: host does not resolve", errUnsafeURL)
		}
		for _, item := range resolved {
			addresses = append(addresses, item.IP)
		}
	}
	if len(addresses) == 0 {
		return nil, fmt.Errorf("%w: host does not resolve", errUnsafeURL)
	}
	for _, address := range addresses {
		if forbiddenIP(address) {
			return nil, fmt.Errorf("%w: target is in a forbidden network range", errUnsafeURL)
		}
	}
	return addresses, nil
}

func forbiddenIP(ip net.IP) bool {
	if ip.IsLoopback() || ip.IsUnspecified() || ip.IsMulticast() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsPrivate() {
		return true
	}
	for _, blocked := range []string{
		"169.254.169.254", "100.100.100.200", "192.0.0.192",
		"fd00:ec2::254", "fe80::", "::1",
	} {
		if ip.Equal(net.ParseIP(blocked)) {
			return true
		}
	}
	return false
}

func SetTrustedHosts(hosts []string) {
	trustedMu.Lock()
	defer trustedMu.Unlock()
	trustedHosts = append([]string(nil), hosts...)
}

func currentTrustedHosts() []string {
	trustedMu.RLock()
	defer trustedMu.RUnlock()
	return append([]string(nil), trustedHosts...)
}
