package activity

import "github.com/orchestrator/workflow/internal/domain"

// NodeLogFields returns structured fields for activity logging.
func NodeLogFields(n domain.Node) []interface{} {
	return []interface{}{
		"node_id", n.ID,
		"node_type", string(n.Type),
		"node_name", n.Name,
	}
}
