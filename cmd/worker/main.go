package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"go.temporal.io/sdk/worker"

	"github.com/orchestrator/workflow/internal/config"
	tclient "github.com/orchestrator/workflow/internal/temporal/client"
	"github.com/orchestrator/workflow/internal/temporal/activity"
	wf "github.com/orchestrator/workflow/internal/temporal/workflow"
)

func main() {
	c, err := tclient.DialFromEnv()
	if err != nil {
		log.Fatalf("temporal client: %v", err)
	}
	defer c.Close()

	cfg := config.DefaultTemporal()
	if v := os.Getenv("TEMPORAL_WORKFLOW_POLLERS"); v != "" {
		if n, err := parseInt(v); err == nil && n > 0 {
			cfg.WorkflowPollers = n
		}
	}
	if v := os.Getenv("TEMPORAL_ACTIVITY_POLLERS"); v != "" {
		if n, err := parseInt(v); err == nil && n > 0 {
			cfg.ActivityPollers = n
		}
	}

	queue := tclient.TaskQueue()
	maxAct := 50
	if v := os.Getenv("MAX_CONCURRENT_ACTIVITIES"); v != "" {
		if n, err := parseInt(v); err == nil && n > 0 {
			maxAct = n
		}
	}
	w := worker.New(c, queue, worker.Options{
		MaxConcurrentActivityExecutionSize:      maxAct,
		MaxConcurrentLocalActivityExecutionSize: maxAct / 2,
		MaxConcurrentWorkflowTaskPollers:        cfg.WorkflowPollers,
		MaxConcurrentActivityTaskPollers:        cfg.ActivityPollers,
	})
	w.RegisterWorkflow(wf.ExecuteDAGWorkflow)
	activity.RegisterAll(w)

	go func() {
		if err := w.Run(worker.InterruptCh()); err != nil {
			log.Fatalf("worker run: %v", err)
		}
	}()

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
	log.Println("shutting down worker")
	w.Stop()
}

func parseInt(s string) (int, error) {
	var n int
	for _, c := range s {
		if c < '0' || c > '9' {
			return 0, os.ErrInvalid
		}
		n = n*10 + int(c-'0')
	}
	return n, nil
}
