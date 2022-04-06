package state

import "time"

// FlushConfig tunes checkpoint persistence for long-running nodes.
type FlushConfig struct {
	Interval       time.Duration
	NodeThreshold  time.Duration
	ForceEveryNode bool
}

// DefaultFlushConfig returns periodic flush for nodes running longer than 30s.
func DefaultFlushConfig() FlushConfig {
	return FlushConfig{
		Interval:      10 * time.Second,
		NodeThreshold: 30 * time.Second,
	}
}

// ShouldFlush reports whether a checkpoint should be persisted now.
func (fc FlushConfig) ShouldFlush(nodeRunning time.Duration, nodesSinceFlush int) bool {
	if fc.ForceEveryNode && nodesSinceFlush > 0 {
		return true
	}
	if nodeRunning >= fc.NodeThreshold {
		return true
	}
	return false
}
