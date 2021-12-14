package dag

import (
	"fmt"

	"github.com/orchestrator/workflow/internal/domain"
)

// NodeValidator checks node-type-specific config.
type NodeValidator func(domain.Node) error

var nodeRegistry = map[domain.NodeType]NodeValidator{
	domain.NodeTypeLLM:   validateLLMNode,
	domain.NodeTypeTool:  validateToolNode,
	domain.NodeTypeDelay: validateDelayNode,
}

// RegisterNodeType allows extending supported node kinds at init time.
func RegisterNodeType(t domain.NodeType, v NodeValidator) {
	nodeRegistry[t] = v
}

// ValidateNodeTypes runs registry validators for every node in the graph.
func ValidateNodeTypes(g domain.Graph) error {
	for _, n := range g.Nodes {
		v, ok := nodeRegistry[n.Type]
		if !ok {
			return ValidationError{Field: "nodes", Message: fmt.Sprintf("unknown type %q on node %s", n.Type, n.ID)}
		}
		if err := v(n); err != nil {
			return err
		}
	}
	return nil
}

func validateLLMNode(n domain.Node) error {
	if n.Config["model"] == "" {
		return ValidationError{Field: n.ID + ".config.model", Message: "required for llm nodes"}
	}
	return nil
}

func validateToolNode(n domain.Node) error {
	if n.Config["url"] == "" {
		return ValidationError{Field: n.ID + ".config.url", Message: "required for tool nodes"}
	}
	return nil
}

func validateDelayNode(n domain.Node) error {
	if n.Config["duration"] == "" {
		return ValidationError{Field: n.ID + ".config.duration", Message: "required for delay nodes"}
	}
	return nil
}
