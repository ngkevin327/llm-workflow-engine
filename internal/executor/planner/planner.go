package planner

import "github.com/orchestrator/workflow/internal/dag"

// Planner prepares execution order for a DAG.
type Planner struct{}

func New() *Planner { return &Planner{} }

// Plan returns node ids in dependency order (placeholder).
func (p *Planner) Plan(g dag.Graph) ([]string, error) {
	if err := dag.Validate(g); err != nil {
		return nil, err
	}
	order := make([]string, 0, len(g.Nodes))
	for _, n := range g.Nodes {
		order = append(order, n.ID)
	}
	return order, nil
}
