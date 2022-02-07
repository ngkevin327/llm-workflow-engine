package activity

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"go.temporal.io/sdk/activity"

	"github.com/orchestrator/workflow/internal/domain"
)

var (
	httpOnce   sync.Once
	sharedHTTP *http.Client
)

func sharedHTTPClient() *http.Client {
	httpOnce.Do(func() {
		sharedHTTP = &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 20,
				IdleConnTimeout:     90 * time.Second,
			},
		}
	})
	return sharedHTTP
}

// ToolActivities calls external HTTP tools.
type ToolActivities struct{}

func NewToolActivities() *ToolActivities { return &ToolActivities{} }

// Run performs HTTP tool invocation using the shared client pool.
func (t *ToolActivities) Run(ctx context.Context, n domain.Node) (string, error) {
	url := n.Config["url"]
	if url == "" {
		return "", fmt.Errorf("tool node %s: url required", n.ID)
	}
	activity.RecordHeartbeat(ctx, map[string]interface{}{
		"node_id": n.ID,
		"phase":   "request_start",
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	resp, err := sharedHTTPClient().Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	activity.RecordHeartbeat(ctx, map[string]interface{}{
		"node_id": n.ID,
		"phase":   "response_received",
		"status":  resp.StatusCode,
	})
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("tool http %d: %s", resp.StatusCode, string(body))
	}
	activity.RecordHeartbeat(ctx, map[string]interface{}{
		"node_id": n.ID,
		"phase":   "complete",
	})
	return string(body), nil
}
