package planner

import (
	"github.com/orchestrator/workflow/internal/dag"
	"github.com/orchestrator/workflow/internal/domain"
)

type Planner struct{}

func New() *Planner { return &Planner{} }

func (p *Planner) Plan(g domain.Graph) ([]string, error) {
	return dag.TopologicalSort(g)
}
