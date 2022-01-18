package metrics

import "github.com/prometheus/client_golang/prometheus"

var (
	activitySuccess = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "orchestrator_activity_success_total",
			Help: "Successful activity executions",
		},
		[]string{"node_type"},
	)
	activityFailure = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "orchestrator_activity_failure_total",
			Help: "Failed activity executions",
		},
		[]string{"node_type"},
	)
)

func init() {
	prometheus.MustRegister(activitySuccess, activityFailure)
}

// RecordActivityOutcome increments outcome counters.
func RecordActivityOutcome(nodeType string, success bool) {
	if success {
		activitySuccess.WithLabelValues(nodeType).Inc()
		return
	}
	activityFailure.WithLabelValues(nodeType).Inc()
}
