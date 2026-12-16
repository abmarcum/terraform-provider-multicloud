package resiliency

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestExecuteWithRetryExhaustion(t *testing.T) {
	attempts := 0
	op := func() (string, error) {
		attempts++
		return "", errors.New("ThrottlingException: Rate exceeded")
	}

	ctx := context.Background()
	_, err := ExecuteWithRetry(ctx, op)

	if err == nil {
		t.Fatalf("expected error after retry exhaustion, got nil")
	}
	if attempts != 5 {
		t.Errorf("expected 5 retry attempts, got %d", attempts)
	}
}

func TestExecuteWithRetryContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())

	attempts := 0
	op := func() (string, error) {
		attempts++
		if attempts == 1 {
			cancel() // Cancel context after first attempt
		}
		return "", errors.New("429 Too Many Requests")
	}

	_, err := ExecuteWithRetry(ctx, op)
	if err == nil {
		t.Fatalf("expected context error, got nil")
	}
}

func TestExecuteWithRetryNonRetryableFastFail(t *testing.T) {
	attempts := 0
	op := func() (string, error) {
		attempts++
		return "", errors.New("400 Bad Request: Invalid Parameter")
	}

	ctx := context.Background()
	_, err := ExecuteWithRetry(ctx, op)

	if err == nil {
		t.Fatalf("expected error for 400 Bad Request, got nil")
	}
	if attempts != 1 {
		t.Errorf("expected fast-fail (1 attempt), got %d attempts", attempts)
	}
}

func TestRedactSensitiveLogInfo(t *testing.T) {
	rawErr := errors.New(`HTTP 401 Unauthorized: Authorization: Bearer eyJhbGciOiJIUzI1NiJ9.secret and api_key=supersecret123 and {"client_secret": "jsonSecretVal", "password": "dbPassword123"} failed`)
	redacted := RedactSensitiveLogInfo(rawErr)
	if redacted == nil {
		t.Fatalf("expected non-nil redacted error")
	}
	msg := redacted.Error()
	if msg == rawErr.Error() {
		t.Errorf("expected sensitive token and api_key to be redacted, got %q", msg)
	}
	if RedactSensitiveString(`{"client_secret": "jsonSecretVal"}`) == `{"client_secret": "jsonSecretVal"}` {
		t.Errorf("expected JSON-formatted client_secret to be redacted, got %q", msg)
	}

	// Verify AWS Access Key ID, GitHub PAT, and PEM private key redaction
	secretMsg := "key=AKIAIOSFODNN7EXAMPLE pat=ghp_1234567890abcdefghijklmnopqrstuvwxyz -----BEGIN RSA PRIVATE KEY-----\nabc\n-----END RSA PRIVATE KEY-----"
	cleaned := RedactSensitiveString(secretMsg)
	if strings.Contains(cleaned, "AKIAIOSFODNN7EXAMPLE") || strings.Contains(cleaned, "ghp_1234567890") || strings.Contains(cleaned, "BEGIN RSA PRIVATE KEY") {
		t.Errorf("expected secrets to be redacted, got %q", cleaned)
	}

	// Verify sentinel error matching (errors.Is) is preserved after redaction without leaking token
	sentinel := errors.New("resource not found")
	wrapped := fmt.Errorf("%w: Authorization: Bearer super-secret-jwt-value", sentinel)
	redactedWrapped := RedactSensitiveLogInfo(wrapped)
	if !errors.Is(redactedWrapped, sentinel) {
		t.Errorf("expected errors.Is to match wrapped sentinel after redaction")
	}
	if strings.Contains(redactedWrapped.Error(), "super-secret-jwt-value") {
		t.Errorf("expected bearer token to be redacted in wrapped error, got %q", redactedWrapped.Error())
	}
}

