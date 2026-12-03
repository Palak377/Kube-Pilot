package services

import (
	"regexp"
	"strings"
)

var sensitivePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)(api[_-]?key|access[_-]?token|auth[_-]?token|password|passwd|secret)\s*[:=]\s*["']?[^"'\s,;]+`),
	regexp.MustCompile(`(?i)bearer\s+[a-zA-Z0-9._~+/=-]+`),
	regexp.MustCompile(`(?i)(authorization)\s*:\s*[^,\s]+`),
}

func redactSensitiveData(logs string) string {
	for _, pattern := range sensitivePatterns {
		logs = pattern.ReplaceAllString(logs, "[REDACTED]")
	}

	return logs
}

func truncateLogs(logs string, maxLength int) string {
	if len(logs) > maxLength {
		return logs[:maxLength] + "\n[LOGS TRUNCATED]"
	}

	return logs
}

func sanitizeLogs(logs string) string {
	logs = redactSensitiveData(logs)
	logs = strings.TrimSpace(logs)
	logs = truncateLogs(logs, 10000)

	return logs
}

// SanitizeLogs redacts common credential patterns and limits returned log size.
func SanitizeLogs(logs string) string {
	return sanitizeLogs(logs)
}
