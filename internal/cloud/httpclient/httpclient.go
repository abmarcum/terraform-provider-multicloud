package httpclient

import (
	"crypto/tls"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

var (
	awsIPv6MetadataAddr = netip.MustParseAddr("fd00:ec2::254")
	alibabaMetadataAddr = netip.MustParseAddr("100.100.100.200")
)

// IsSafeOutboundURL validates that an endpoint URL uses https (or localhost http for testing)
// and blocks cloud metadata, link-local, unspecified, and userinfo-smuggled addresses to prevent SSRF.
func IsSafeOutboundURL(rawURL string) bool {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Host == "" || u.User != nil {
		return false
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if host == "" {
		return false
	}
	if host == "metadata.google.internal" || host == "metadata.goog" || strings.HasSuffix(host, ".metadata.google.internal") {
		return false
	}

	if addr, parseErr := netip.ParseAddr(host); parseErr == nil {
		addr = addr.Unmap()
		if addr.IsLinkLocalUnicast() || addr.IsLinkLocalMulticast() || addr.IsUnspecified() ||
			addr == awsIPv6MetadataAddr || addr == alibabaMetadataAddr {
			return false
		}
		if u.Scheme == "https" {
			return true
		}
		return u.Scheme == "http" && addr.IsLoopback()
	}

	if u.Scheme == "https" {
		return true
	}
	if u.Scheme == "http" && host == "localhost" {
		return true
	}
	return false
}

// NewHardened creates an HTTP client with TLS 1.2+, SSRF-safe redirect handling,
// and connection pooling tuned for concurrent Terraform operations.
func NewHardened(timeout time.Duration) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.MaxIdleConns = 100
	transport.MaxIdleConnsPerHost = 32
	transport.IdleConnTimeout = 90 * time.Second
	transport.TLSClientConfig = &tls.Config{
		MinVersion: tls.VersionTLS12,
	}
	return &http.Client{
		Timeout:   timeout,
		Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("stopped after 5 redirects")
			}
			if !IsSafeOutboundURL(req.URL.String()) {
				return errors.New("blocked redirect to unsafe outbound URL")
			}
			// Strip sensitive headers if the redirect changes scheme or host.
			if len(via) > 0 {
				prev := via[len(via)-1].URL
				if !strings.EqualFold(prev.Scheme, req.URL.Scheme) || !strings.EqualFold(prev.Host, req.URL.Host) {
					req.Header.Del("Authorization")
					req.Header.Del("X-Api-Key")
					req.Header.Del("X-Goog-Api-Key")
				}
			}
			return nil
		},
	}
}

// DrainAndClose drains a bounded remainder of an HTTP response body before closing it
// so Go's http.Transport can reuse the underlying keep-alive TCP/TLS connection.
func DrainAndClose(body io.ReadCloser) {
	if body == nil {
		return
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(body, 64*1024))
	_ = body.Close()
}
