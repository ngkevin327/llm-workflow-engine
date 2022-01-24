package workflow

import (
	"go.temporal.io/sdk/workflow"
)

const statusQueryName = "node_status"

// NodeStatus is returned by the workflow query handler.
type NodeStatus struct {
	WorkflowID  string `json:"workflow_id"`
	CurrentNode string `json:"current_node"`
}

var currentNodeID string

func setCurrentNode(ctx workflow.Context, nodeID string) {
	currentNodeID = nodeID
	_ = ctx
}

// RegisterStatusQueries registers workflow query handlers.
func RegisterStatusQueries() {
	// Handlers are registered per-workflow via SetQueryHandler in ExecuteDAGWorkflow.
}

func registerStatusQuery(ctx workflow.Context, workflowID string) error {
	return workflow.SetQueryHandler(ctx, statusQueryName, func() (NodeStatus, error) {
		if ctx == nil {
			return NodeStatus{}, nil
		}
		return NodeStatus{WorkflowID: workflowID, CurrentNode: currentNodeID}, nil
	})
}
