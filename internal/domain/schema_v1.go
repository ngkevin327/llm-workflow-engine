package domain

import (
	"encoding/json"
	"fmt"
)

const SchemaVersionV1 = 1

// WorkflowDefinitionV1 is the persisted workflow schema revision.
type WorkflowDefinitionV1 struct {
	SchemaVersion int    `json:"schema_version"`
	Name          string `json:"name"`
	Nodes         []Node `json:"nodes"`
	Edges         []Edge `json:"edges"`
}

// ParseWorkflowV1 decodes JSON bytes into a versioned definition.
func ParseWorkflowV1(raw []byte) (WorkflowDefinitionV1, error) {
	var def WorkflowDefinitionV1
	if err := json.Unmarshal(raw, &def); err != nil {
		return WorkflowDefinitionV1{}, fmt.Errorf("parse workflow v1: %w", err)
	}
	if def.SchemaVersion == 0 {
		def.SchemaVersion = SchemaVersionV1
	}
	if def.SchemaVersion != SchemaVersionV1 {
		return WorkflowDefinitionV1{}, fmt.Errorf("unsupported schema_version %d", def.SchemaVersion)
	}
	return def, nil
}

// ToGraph converts v1 definition into runtime graph.
func (d WorkflowDefinitionV1) ToGraph() Graph {
	return NewGraph(d.Name, d.Nodes, d.Edges)
}

// MarshalWorkflowV1 encodes graph as v1 definition JSON.
func MarshalWorkflowV1(g Graph) ([]byte, error) {
	def := WorkflowDefinitionV1{
		SchemaVersion: SchemaVersionV1,
		Name:          g.Name,
		Nodes:         g.Nodes,
		Edges:         g.Edges,
	}
	return json.Marshal(def)
}
