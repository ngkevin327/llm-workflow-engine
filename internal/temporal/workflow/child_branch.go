package workflow

import (
	"fmt"

	"go.temporal.io/sdk/workflow"

	"github.com/orchestrator/workflow/internal/domain"
)

const childBranchWorkflowName = "DAGBranchWorkflow"

// BranchInput is input for a parallel child branch.
type BranchInput struct {
	ParentWorkflowID string
	BranchID         string
	Nodes             []domain.Node
	Edges             []domain.Edge
}

// BranchResult reports branch completion.
type BranchResult struct {
	BranchID  string
	Completed []string
}

// DAGBranchWorkflow executes a subgraph in parallel under the parent.
func DAGBranchWorkflow(ctx workflow.Context, in BranchInput) (BranchResult, error) {
	g := domain.Graph{Name: in.BranchID, Nodes: in.Nodes, Edges: in.Edges}
	childCtx := workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{
		WorkflowID: fmt.Sprintf("%s-branch-%s", in.ParentWorkflowID, in.BranchID),
	})
	var result DAGResult
	if err := workflow.ExecuteChildWorkflow(childCtx, ExecuteDAGWorkflow, DAGInput{
		WorkflowID: in.ParentWorkflowID,
		Graph:      g,
	}).Get(childCtx, &result); err != nil {
		return BranchResult{BranchID: in.BranchID}, err
	}
	return BranchResult{BranchID: in.BranchID, Completed: result.Completed}, nil
}

// RunBranchesInParallel starts child workflows for each branch definition.
func RunBranchesInParallel(ctx workflow.Context, parentID string, branches []BranchInput) ([]BranchResult, error) {
	futures := make([]workflow.ChildWorkflowFuture, len(branches))
	for i, b := range branches {
		b.ParentWorkflowID = parentID
		childCtx := workflow.WithChildOptions(ctx, workflow.ChildWorkflowOptions{
			WorkflowID: fmt.Sprintf("%s-%s", parentID, b.BranchID),
		})
		futures[i] = workflow.ExecuteChildWorkflow(childCtx, DAGBranchWorkflow, b)
	}
	out := make([]BranchResult, len(futures))
	for i, f := range futures {
		if err := f.Get(ctx, &out[i]); err != nil {
			return out, err
		}
	}
	return out, nil
}
