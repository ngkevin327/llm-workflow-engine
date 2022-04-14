package metrics

import "github.com/prometheus/client_golang/prometheus"

var (
	queueDepth = prometheus.NewGaugeVec(
		prometheus.GaugeOpts{
			Name: "orchestrator_queue_depth",
			Help: "Pending tasks per queue",
		},
		[]string{"queue"},
	)
	queueLatency = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "orchestrator_queue_latency_seconds",
			Help:    "Time tasks spend waiting in queue",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"queue"},
	)
)

func init() {
	prometheus.MustRegister(queueDepth, queueLatency)
}

// SetQueueDepth updates depth gauge for a queue.
func SetQueueDepth(queue string, depth float64) {
	queueDepth.WithLabelValues(queue).Set(depth)
}

// ObserveQueueLatency records dequeue latency.
func ObserveQueueLatency(queue string, seconds float64) {
	queueLatency.WithLabelValues(queue).Observe(seconds)
}
