package client

import "fmt"

// TaskQueueForPriority routes workflows to priority-specific queues.
func TaskQueueForPriority(priority int) string {
	base := TaskQueue()
	switch {
	case priority >= 10:
		return base + "-high"
	case priority <= 0:
		return base
	default:
		return fmt.Sprintf("%s-p%d", base, priority)
	}
}
