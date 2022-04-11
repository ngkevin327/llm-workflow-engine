package api

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/orchestrator/workflow/internal/dag"
)

// SubmitSchema validates workflow submit payloads.
type SubmitSchema struct {
	MinNodes int
	MaxNodes int
}

func DefaultSubmitSchema() SubmitSchema {
	return SubmitSchema{MinNodes: 1, MaxNodes: 256}
}

// ValidateSubmitRequest checks JSON workflow submit shape.
func (s SubmitSchema) ValidateSubmitRequest(raw []byte) (submitRequest, error) {
	var req submitRequest
	if err := json.Unmarshal(raw, &req); err != nil {
		return req, fmt.Errorf("invalid json: %w", err)
	}
	if strings.TrimSpace(req.Name) == "" {
		return req, fmt.Errorf("name: required")
	}
	if len(req.Nodes) < s.MinNodes {
		return req, fmt.Errorf("nodes: at least %d required", s.MinNodes)
	}
	if s.MaxNodes > 0 && len(req.Nodes) > s.MaxNodes {
		return req, fmt.Errorf("nodes: max %d allowed", s.MaxNodes)
	}
	for _, n := range req.Nodes {
		if strings.TrimSpace(n.ID) == "" {
			return req, fmt.Errorf("node id required")
		}
	}
	g, err := dag.BuildGraph(req.Name, req.Nodes, req.Edges)
	if err != nil {
		return req, err
	}
	_ = g
	return req, nil
}
