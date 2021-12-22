package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"

	"github.com/orchestrator/workflow/internal/temporal/activity"
	wf "github.com/orchestrator/workflow/internal/temporal/workflow"
)

func main() {
	addr := os.Getenv("TEMPORAL_HOST")
	if addr == "" {
		addr = "localhost:7233"
	}
	queue := os.Getenv("TEMPORAL_TASK_QUEUE")
	if queue == "" {
		queue = "workflow-dag"
	}

	c, err := client.Dial(client.Options{HostPort: addr})
	if err != nil {
		log.Fatalf("temporal client: %v", err)
	}
	defer c.Close()

	w := worker.New(c, queue, worker.Options{})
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
