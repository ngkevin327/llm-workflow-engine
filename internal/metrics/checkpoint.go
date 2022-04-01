package metrics

import "github.com/prometheus/client_golang/prometheus"

var (
	checkpointBytes = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "orchestrator_checkpoint_bytes",
			Help:    "Serialized checkpoint payload size in bytes",
			Buckets: prometheus.ExponentialBuckets(256, 2, 12),
		},
		[]string{"store"},
	)
	checkpointSaveTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "orchestrator_checkpoint_save_total",
			Help: "Checkpoint save operations",
		},
		[]string{"store"},
	)
)

func init() {
	prometheus.MustRegister(checkpointBytes, checkpointSaveTotal)
}

// RecordCheckpointSize observes payload size for a store backend.
func RecordCheckpointSize(store string, nbytes int) {
	checkpointBytes.WithLabelValues(store).Observe(float64(nbytes))
	checkpointSaveTotal.WithLabelValues(store).Inc()
}
