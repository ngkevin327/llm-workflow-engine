package dag

import (
	"encoding/json"
	"fmt"

	"github.com/orchestrator/workflow/internal/domain"
)

// FieldErrors collects validation issues keyed by field path.
type FieldErrors map[string][]string

func (fe FieldErrors) Error() string {
	b, _ := json.Marshal(fe)
	return string(b)
}

func (fe FieldErrors) Add(field, msg string) {
	fe[field] = append(fe[field], msg)
}

// ErrCycleDetected reports a cycle in the DAG.
func ErrCycleDetected() error {
	return ValidationError{Field: "graph", Message: "cycle detected"}
}

// ValidateDetailed returns field-level validation errors.
func ValidateDetailed(g domain.Graph) error {
	fe := make(FieldErrors)
	ids := make(map[string]struct{}, len(g.Nodes))
	for i, n := range g.Nodes {
		if n.ID == "" {
			fe.Add(fmt.Sprintf("nodes[%d].id", i), "required")
		}
		ids[n.ID] = struct{}{}
	}
	for i, e := range g.Edges {
		if _, ok := ids[e.From]; !ok {
			fe.Add(fmt.Sprintf("edges[%d].from", i), fmt.Sprintf("unknown node %q", e.From))
		}
		if _, ok := ids[e.To]; !ok {
			fe.Add(fmt.Sprintf("edges[%d].to", i), fmt.Sprintf("unknown node %q", e.To))
		}
	}
	if len(fe) > 0 {
		return fe
	}
	if len(g.Nodes) == 0 {
		return ValidationError{Field: "graph", Message: "at least one node required"}
	}
	if err := ValidateNodeTypes(g); err != nil {
		return err
	}
	return validateAcyclic(g)
}
