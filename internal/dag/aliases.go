package dag

import "github.com/orchestrator/workflow/internal/domain"

type Node = domain.Node
type Edge = domain.Edge
type Graph = domain.Graph
type NodeType = domain.NodeType

const (
	NodeTypeLLM   = domain.NodeTypeLLM
	NodeTypeTool  = domain.NodeTypeTool
	NodeTypeDelay = domain.NodeTypeDelay
)

var NewGraph = domain.NewGraph
