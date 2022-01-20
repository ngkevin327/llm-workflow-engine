package activity

import (
	"errors"
	"strings"

	"go.temporal.io/sdk/temporal"
)

// IsRetryable reports whether the error should be retried by Temporal.
func IsRetryable(err error) bool {
	if err == nil {
		return false
	}
	var app *temporal.ApplicationError
	if errors.As(err, &app) {
		return !app.NonRetryable()
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "terminal") || strings.Contains(msg, "invalid") {
		return false
	}
	return true
}

// IsTerminal reports non-retryable failures.
func IsTerminal(err error) bool {
	if err == nil {
		return false
	}
	return !IsRetryable(err)
}
