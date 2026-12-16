package security

import (
	"testing"
)

func TestScanForSecretLeaks(t *testing.T) {
	// 1. Test AWS Secret Key Leak
	findings := ScanForSecretLeaks("aws", "my-secret-resource", "aws_secret_key = \"wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY\"")
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding for AWS secret key leak, got %d", len(findings))
	}
	if findings[0].Severity != "CRITICAL" {
		t.Errorf("expected Severity 'CRITICAL', got '%s'", findings[0].Severity)
	}

	// 2. Test Private Key PEM Leak (RSA and PKCS#8)
	findings = ScanForSecretLeaks("gcp", "my-pem-resource", "-----BEGIN RSA PRIVATE KEY-----\nMIIEowIBAAKCAQ...")
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding for RSA private key leak, got %d", len(findings))
	}
	findings = ScanForSecretLeaks("gcp", "my-pkcs8-resource", "-----BEGIN PRIVATE KEY-----\nMIIEvQIBADANBgkqhki...")
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding for PKCS#8 private key leak, got %d", len(findings))
	}

	// 3. Test AWS Access Key ID and GitHub PAT
	findings = ScanForSecretLeaks("aws", "akia-res", "export AWS_ACCESS_KEY_ID=AKIAIOSFODNN7EXAMPLE")
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding for AWS Access Key ID leak, got %d", len(findings))
	}
	findings = ScanForSecretLeaks("aws", "gh-res", "token = ghp_1234567890abcdefghijklmnopqrstuvwxyz")
	if len(findings) != 1 {
		t.Fatalf("expected 1 finding for GitHub PAT leak, got %d", len(findings))
	}

	// 4. Test JSON-formatted AWS secret, GCP API Key, Azure Storage AccountKey, and Slack Token
	findings = ScanForSecretLeaks("aws", "json-res", `{"aws_secret_access_key": "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY"}`)
	if len(findings) != 1 || findings[0].SecretType != "AWS_SECRET_ACCESS_KEY" {
		t.Errorf("expected JSON-formatted AWS secret key to be detected, got %+v", findings)
	}
	findings = ScanForSecretLeaks("gcp", "gcp-api-res", "apiKey=AIzaSyDaGmWKa4JsXZ-HjGw7ISLn_3namBGewQe")
	if len(findings) != 1 || findings[0].SecretType != "GCP_API_KEY" {
		t.Errorf("expected GCP API key to be detected, got %+v", findings)
	}
	findings = ScanForSecretLeaks("azure", "az-stg-res", "DefaultEndpointsProtocol=https;AccountName=demo;AccountKey=Eby8vdM02xNOcqFlqUwJPLlmEtlCDXJ1OUzFT50uSRZ6IFsuFq2UVErCz4I6tq/K1SZFPTOtr/KBHBeksoGMGw==;")
	if len(findings) != 1 || findings[0].SecretType != "AZURE_STORAGE_KEY" {
		t.Errorf("expected Azure storage AccountKey to be detected, got %+v", findings)
	}
	findings = ScanForSecretLeaks("aws", "slack-res", "SLACK_TOKEN=xoxb-1234567890-abcdef123456")
	if len(findings) != 1 || findings[0].SecretType != "SLACK_TOKEN" {
		t.Errorf("expected Slack token to be detected, got %+v", findings)
	}

	// 5. Test Clean Input
	findings = ScanForSecretLeaks("azure", "clean-resource", "environment = 'production'")
	if len(findings) != 0 {
		t.Errorf("expected 0 findings for clean content, got %d", len(findings))
	}
}
