package workflow

import (
	"time"

	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/workflow"

	act "github.com/orchestrator/workflow/internal/temporal/activity"
	"github.com/orchestrator/workflow/internal/domain"
	"github.com/orchestrator/workflow/internal/state"
)

const DAGWorkflowName = "ExecuteDAGWorkflow"

// DAGInput carries workflow run parameters.
type DAGInput struct {
	WorkflowID       string
	Graph            domain.Graph
	PlannerOrder     []string
	Priority         int
	ResumeCheckpoint state.Checkpoint
}

// DAGResult summarizes execution outcome.
type DAGResult struct {
	Completed []string
	Failed    string
}

// ExecuteDAGWorkflow runs nodes in topological order via activities.
func init() {
	RegisterStatusQueries()
}

func ExecuteDAGWorkflow(ctx workflow.Context, in DAGInput) (DAGResult, error) {
	logger := workflow.GetLogger(ctx)
	if err := registerStatusQuery(ctx, in.WorkflowID); err != nil {
		return DAGResult{}, err
	}
	logger.Info("starting dag workflow", "workflow_id", in.WorkflowID)
	setCurrentNode(ctx, "")

	order, err := executionOrder(in)
	if err != nil {
		return DAGResult{}, err
	}

	completed := make([]string, 0, len(order))
	if len(in.ResumeCheckpoint.Completed) > 0 {
		completed = append(completed, in.ResumeCheckpoint.Completed...)
	}
	startAt := resumeStartIndex(order, in.ResumeCheckpoint)
	order = order[startAt:]
	saga := NewSaga()
	for _, nodeID := range order {
		n, ok := in.Graph.NodeByID(nodeID)
		if !ok {
			return DAGResult{Completed: completed, Failed: nodeID}, errMissingNode(nodeID)
		}
		if n.Type == domain.NodeTypeDelay {
			if err := scheduleDelay(ctx, n); err != nil {
				logger.Error("delay failed", "node_id", nodeID, "error", err)
				return DAGResult{Completed: completed, Failed: nodeID}, err
			}
			completed = append(completed, nodeID)
			continue
		}
		actCtx := act.WithNodeRetry(ctx, n.Type)
		var out string
		if err := workflow.ExecuteActivity(actCtx, "ExecuteNode", n).Get(actCtx, &out); err != nil {
			logger.Error("node failed", "node_id", nodeID, "error", err)
			if n.Type == domain.NodeTypeTool {
				compCtx := act.WithNodeRetry(ctx, domain.NodeTypeTool)
				_ = workflow.ExecuteActivity(compCtx, "CompensateTool", n).Get(compCtx, nil)
			}
			saga.Rollback(ctx)
			return DAGResult{Completed: completed, Failed: nodeID}, err
		}
		completed = append(completed, nodeID)
		saga.Record(nodeID)
		setCurrentNode(ctx, nodeID)
	}

	if len(in.Graph.Edges) > 0 {
		branches := splitParallelBranches(in.Graph)
		if len(branches) > 1 {
			results, err := RunBranchesInParallel(ctx, in.WorkflowID, branches)
			if err != nil {
				return DAGResult{Completed: completed, Failed: "branch"}, err
			}
			for _, br := range results {
				completed = append(completed, br.Completed...)
			}
		}
	}
	return DAGResult{Completed: completed}, nil
}

func splitParallelBranches(g domain.Graph) []BranchInput {
	if len(g.Nodes) < 2 {
		return nil
	}
	mid := len(g.Nodes) / 2
	return []BranchInput{
		{BranchID: "a", Nodes: g.Nodes[:mid], Edges: g.Edges},
		{BranchID: "b", Nodes: g.Nodes[mid:], Edges: nil},
	}
}

func topologicalOrder(g domain.Graph) ([]string, error) {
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
	return temporal.NewApplicationError("missing node", "MissingNode", id)
}

func errCycle() error {
	return temporal.NewApplicationError("cycle detected", "Cycle", nil)
}
