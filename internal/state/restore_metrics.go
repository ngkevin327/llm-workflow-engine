package state

import (
	"context"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

var restoreDuration = prometheus.NewHistogramVec(
	prometheus.HistogramOpts{
		Name:    "orchestrator_state_restore_duration_seconds",
		Help:    "Duration of checkpoint restore operations",
		Buckets: prometheus.DefBuckets,
	},
	[]string{"store"},
)

func init() {
	prometheus.MustRegister(restoreDuration)
}

// RestoreWithMetrics loads a checkpoint and records restore latency.
func RestoreWithMetrics(ctx context.Context, store Store, runID, storeName string) (Checkpoint, error) {
	start := time.Now()
	cp, err := store.LoadCheckpoint(ctx, runID)
	restoreDuration.WithLabelValues(storeName).Observe(time.Since(start).Seconds())
	return cp, err
}
