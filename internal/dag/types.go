package dag

import "github.com/google/uuid"

// NodeType identifies execution semantics for a DAG step.
type NodeType string

const (
	NodeTypeLLM   NodeType = "llm"
	NodeTypeTool  NodeType = "tool"
	NodeTypeDelay NodeType = "delay"
)

// Node is a vertex in the workflow DAG.
type Node struct {
	ID         string            `json:"id"`
	Name       string            `json:"name"`
	Type       NodeType          `json:"type"`
	Config     map[string]string `json:"config,omitempty"`
	DependsOn  []string          `json:"depends_on,omitempty"`
}

// Edge connects producer to consumer nodes.
type Edge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Graph is a workflow DAG definition.
type Graph struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Version int    `json:"version"`
	Nodes   []Node `json:"nodes"`
	Edges   []Edge `json:"edges"`
}

// NewGraph builds a graph with generated id when empty.
func NewGraph(name string, nodes []Node, edges []Edge) Graph {
	return Graph{
		ID:      uuid.NewString(),
		Name:    name,
		Version: 1,
		Nodes:   nodes,
		Edges:   edges,
	}
}

// NodeByID returns node and ok flag.
func (g Graph) NodeByID(id string) (Node, bool) {
	for _, n := range g.Nodes {
		if n.ID == id {
			return n, true
		}
	}
	return Node{}, false
}

// Adjacency builds outgoing adjacency list from edges.
func (g Graph) Adjacency() map[string][]string {
	adj := make(map[string][]string, len(g.Nodes))
	for _, n := range g.Nodes {
		adj[n.ID] = nil
	}
	for _, e := range g.Edges {
		adj[e.From] = append(adj[e.From], e.To)
	}
	return adj
}
