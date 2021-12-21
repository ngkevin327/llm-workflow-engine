package workflow

import (
	"time"

	"go.temporal.io/sdk/workflow"

	"github.com/orchestrator/workflow/internal/domain"
)

const DAGWorkflowName = "ExecuteDAGWorkflow"

// DAGInput carries workflow run parameters.
type DAGInput struct {
	WorkflowID string
	Graph      domain.Graph
}

// DAGResult summarizes execution outcome.
type DAGResult struct {
	Completed []string
	Failed    string
}

// ExecuteDAGWorkflow runs nodes in topological order via activities.
func ExecuteDAGWorkflow(ctx workflow.Context, in DAGInput) (DAGResult, error) {
	logger := workflow.GetLogger(ctx)
	logger.Info("starting dag workflow", "workflow_id", in.WorkflowID)

	order, err := topologicalOrder(in.Graph)
	if err != nil {
		return DAGResult{}, err
	}

	completed := make([]string, 0, len(order))
	for _, nodeID := range order {
		if workflow.GetInfo(ctx).GetContinueAsNewSuggested() {
			break
		}
		n, ok := in.Graph.NodeByID(nodeID)
		if !ok {
			return DAGResult{Completed: completed, Failed: nodeID}, errMissingNode(nodeID)
		}
		actCtx := workflow.WithActivityOptions(ctx, defaultActivityOptions(n.Type))
		var out string
		if err := workflow.ExecuteActivity(actCtx, "ExecuteNode", n).Get(actCtx, &out); err != nil {
			return DAGResult{Completed: completed, Failed: nodeID}, err
		}
		completed = append(completed, nodeID)
	}
	return DAGResult{Completed: completed}, nil
}

func topologicalOrder(g domain.Graph) ([]string, error) {
	// inline Kahn for workflow package to avoid importing dag in workflow sandbox
	inDegree := map[string]int{}
	adj := map[string][]string{}
	for _, n := range g.Nodes {
		inDegree[n.ID] = 0
	}
	for _, e := range g.Edges {
		adj[e.From] = append(adj[e.From], e.To)
		inDegree[e.To]++
	}
	queue := make([]string, 0)
	for id, d := range inDegree {
		if d == 0 {
			queue = append(queue, id)
		}
	}
	order := make([]string, 0, len(g.Nodes))
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		order = append(order, cur)
		for _, next := range adj[cur] {
			inDegree[next]--
			if inDegree[next] == 0 {
				queue = append(queue, next)
			}
		}
	}
	if len(order) != len(g.Nodes) {
		return nil, errCycle()
	}
	return order, nil
}

func defaultActivityOptions(t domain.NodeType) workflow.ActivityOptions {
	return workflow.ActivityOptions{
		StartToCloseTimeout: 2 * time.Minute,
		RetryPolicy:         nil,
	}
}

func errMissingNode(id string) error {
	return workflow.NewApplicationError("missing node", "MissingNode", id)
}

func errCycle() error {
	return workflow.NewApplicationError("cycle detected", "Cycle", nil)
}
