package logging

import (
	"regexp"
	"strings"
)

var (
	emailPattern = regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
	phonePattern = regexp.MustCompile(`\b\d{3}[-.]?\d{3}[-.]?\d{4}\b`)
)

// RedactPII masks common PII patterns from log messages.
func RedactPII(msg string) string {
	msg = emailPattern.ReplaceAllString(msg, "[email redacted]")
	msg = phonePattern.ReplaceAllString(msg, "[phone redacted]")
	if strings.Contains(strings.ToLower(msg), "ssn") {
		return "[pii redacted]"
	}
	return msg
}
