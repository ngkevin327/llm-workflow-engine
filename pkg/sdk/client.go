package sdk

import (
	"context"
	"fmt"

	"go.temporal.io/sdk/client"

	tclient "github.com/orchestrator/workflow/internal/temporal/client"
	wf "github.com/orchestrator/workflow/internal/temporal/workflow"
)

// Client submits DAG workflows to Temporal.
type Client struct {
	tc client.Client
}

// NewClient dials Temporal using service configuration.
func NewClient() (*Client, error) {
	tc, err := tclient.DialFromEnv()
	if err != nil {
		return nil, err
	}
	return &Client{tc: tc}, nil
}

// Close releases the underlying Temporal client.
func (c *Client) Close() { c.tc.Close() }

// SubmitWorkflow starts ExecuteDAGWorkflow on a priority-routed queue.
func (c *Client) SubmitWorkflow(ctx context.Context, in wf.DAGInput) (client.WorkflowRun, error) {
	queue := tclient.TaskQueueForPriority(in.Priority)
	opts := client.StartWorkflowOptions{
		ID:        in.WorkflowID,
		TaskQueue: queue,
	}
	run, err := c.tc.ExecuteWorkflow(ctx, opts, wf.ExecuteDAGWorkflow, in)
	if err != nil {
		return nil, fmt.Errorf("submit workflow: %w", err)
	}
	return run, nil
}
