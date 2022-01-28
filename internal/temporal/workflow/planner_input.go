package workflow

import (
	"github.com/orchestrator/workflow/internal/domain"
	"github.com/orchestrator/workflow/internal/executor/planner"
)

// BuildDAGInput constructs workflow input from a planner execution order.
func BuildDAGInput(workflowID string, g domain.Graph) (DAGInput, error) {
	p := planner.New()
	order, err := p.Plan(g)
	if err != nil {
		return DAGInput{}, err
	}
	return DAGInput{
		WorkflowID:   workflowID,
		Graph:        g,
		PlannerOrder: order,
	}, nil
}
