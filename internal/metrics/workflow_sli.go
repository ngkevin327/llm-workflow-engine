package metrics

import "github.com/prometheus/client_golang/prometheus"

var (
	workflowSubmitTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "orchestrator_workflow_submit_total",
			Help: "Workflow submit attempts by status",
		},
		[]string{"status"},
	)
	workflowTerminalTotal = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "orchestrator_workflow_terminal_total",
			Help: "Workflow runs reaching terminal states",
		},
		[]string{"state"},
	)
)

func init() {
	prometheus.MustRegister(workflowSubmitTotal, workflowTerminalTotal)
}

// IncSubmitOK records a successful workflow submission.
func IncSubmitOK() {
	workflowSubmitTotal.WithLabelValues("ok").Inc()
}

// IncSubmitError records a failed workflow submission.
func IncSubmitError() {
	workflowSubmitTotal.WithLabelValues("error").Inc()
}

// IncTerminal records a terminal workflow state transition.
func IncTerminal(state string) {
	workflowTerminalTotal.WithLabelValues(state).Inc()
}
