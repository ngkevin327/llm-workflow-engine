package activity

import (
	"time"

	"github.com/orchestrator/workflow/internal/domain"
)

// StartToCloseFor returns tuned start-to-close timeout per node type.
func StartToCloseFor(t domain.NodeType) time.Duration {
	switch t {
	case domain.NodeTypeLLM:
		return 10 * time.Minute
	case domain.NodeTypeTool:
		return 2 * time.Minute
	case domain.NodeTypeDelay:
		return 30 * time.Minute
	default:
		return 5 * time.Minute
	}
}

// ScheduleToCloseFor bounds total schedule-to-close including retries.
func ScheduleToCloseFor(t domain.NodeType) time.Duration {
	return StartToCloseFor(t) * 3
}
