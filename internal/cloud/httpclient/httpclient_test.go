package httpclient

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestIsSafeOutboundURL(t *testing.T) {
	if !IsSafeOutboundURL("https://api.github.com") {
		t.Errorf("expected https URL to be allowed")
	}
	if !IsSafeOutboundURL("http://127.0.0.1:4318/v1/traces") {
		t.Errorf("expected localhost HTTP URL to be allowed")
	}
	for _, blocked := range []string{
		"http://169.254.169.254/latest/meta-data/",
		"https://[::ffff:169.254.169.254]/",
		"https://[fe80::1]/",
		"https://[fd00:ec2::254]/",
		"https://100.100.100.200/",
		"https://metadata.google.internal./",
		"http://127.0.0.1:80@169.254.169.254/",
		"https://0.0.0.0/",
	} {
		if IsSafeOutboundURL(blocked) {
			t.Errorf("expected %q to be blocked", blocked)
		}
	}
}

func TestNewHardenedRedirectAndDrain(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://metadata.google.internal/computeMetadata/v1/", http.StatusFound)
	}))
	defer srv.Close()

	c := NewHardened(2 * time.Second)
	resp, err := c.Get(srv.URL)
	if err == nil {
		DrainAndClose(resp.Body)
		t.Fatalf("expected redirect to metadata.google.internal to be blocked")
	}

	DrainAndClose(nil)
	DrainAndClose(io.NopCloser(strings.NewReader("ok")))
}
