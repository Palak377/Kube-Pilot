package services

import (
	"strings"
	"testing"
)

func TestSanitizeLogsRedactsCommonSecrets(t *testing.T) {
	input := `api_key=abc123 password: hunter2 Authorization: Bearer token-value`
	got := SanitizeLogs(input)
	for _, secret := range []string{"abc123", "hunter2", "token-value"} {
		if strings.Contains(got, secret) {
			t.Fatalf("expected %q to be redacted; got %q", secret, got)
		}
	}
	if !strings.Contains(got, "[REDACTED]") {
		t.Fatalf("expected redaction marker; got %q", got)
	}
}

func TestSanitizeLogsTruncatesLargeInput(t *testing.T) {
	got := SanitizeLogs(strings.Repeat("x", 12000))
	if len(got) > 10032 {
		t.Fatalf("expected output to be limited, got %d bytes", len(got))
	}
	if !strings.Contains(got, "[LOGS TRUNCATED]") {
		t.Fatal("expected truncation marker")
	}
}
