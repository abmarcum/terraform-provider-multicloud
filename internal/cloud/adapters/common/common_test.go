package common

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestIsSafeOutboundURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{"valid https", "https://management.azure.com/subscriptions", true},
		{"valid localhost http", "http://127.0.0.1:8080/v1/traces", true},
		{"valid localhost hostname", "http://localhost:4318/v1/traces", true},
		{"valid ipv6 loopback", "http://[::1]:8080/test", true},
		{"reject plain http remote", "http://example.com/api", false},
		{"reject aws imds ipv4", "https://169.254.169.254/latest/meta-data/", false},
		{"reject aws ecs metadata", "https://169.254.170.2/v2/credentials", false},
		{"reject ipv4-mapped ipv6 imds", "https://[::ffff:169.254.169.254]/latest/meta-data/", false},
		{"reject ipv6 link-local", "https://[fe80::1]/secret", false},
		{"reject aws ipv6 imds", "https://[fd00:ec2::254]/latest/meta-data/", false},
		{"reject alibaba metadata", "https://100.100.100.200/latest/meta-data/", false},
		{"reject gcp metadata", "https://metadata.google.internal/computeMetadata/v1/", false},
		{"reject gcp metadata trailing dot", "https://metadata.google.internal./computeMetadata/v1/", false},
		{"reject gcp metadata.goog", "https://metadata.goog/computeMetadata/v1/", false},
		{"reject unspecified ipv4", "https://0.0.0.0/", false},
		{"reject unspecified ipv6", "https://[::]/", false},
		{"reject userinfo smuggling", "http://127.0.0.1:80@169.254.169.254/latest/meta-data/", false},
		{"reject empty", "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := IsSafeOutboundURL(tc.url); got != tc.want {
				t.Errorf("IsSafeOutboundURL(%q) = %v; want %v", tc.url, got, tc.want)
			}
		})
	}
}

func TestHardenedHTTPClientBlocksUnsafeRedirect(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "http://169.254.169.254/latest/meta-data/", http.StatusFound)
	}))
	defer srv.Close()

	client := NewHardenedHTTPClient(2 * time.Second)
	req, err := http.NewRequest(http.MethodGet, srv.URL, nil)
	if err != nil {
		t.Fatalf("NewRequest failed: %v", err)
	}
	req.Header.Set("Authorization", "Bearer top-secret")

	resp, err := client.Do(req)
	if err == nil {
		DrainAndClose(resp.Body)
		t.Fatalf("expected redirect to metadata IP to be blocked")
	}
	if !strings.Contains(err.Error(), "unsafe outbound URL") {
		t.Errorf("expected unsafe outbound URL error, got: %v", err)
	}
}

func TestHardenedHTTPClientStripsAuthOnCrossHostRedirect(t *testing.T) {
	var seenAuth string
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
	}))
	defer target.Close()

	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusFound)
	}))
	defer redirector.Close()

	client := NewHardenedHTTPClient(2 * time.Second)
	req, err := http.NewRequest(http.MethodGet, redirector.URL, nil)
	if err != nil {
		t.Fatalf("NewRequest failed: %v", err)
	}
	req.Header.Set("Authorization", "Bearer top-secret")

	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("unexpected error on safe redirect: %v", err)
	}
	DrainAndClose(resp.Body)

	if seenAuth != "" {
		t.Errorf("expected Authorization header to be stripped on cross-host redirect, got %q", seenAuth)
	}
}

func TestDrainAndClose(t *testing.T) {
	DrainAndClose(nil)
	rc := io.NopCloser(strings.NewReader("response body payload"))
	DrainAndClose(rc)
}
