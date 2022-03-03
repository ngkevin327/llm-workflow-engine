package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"go.temporal.io/sdk/worker"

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

	queue := tclient.TaskQueue()
	w := worker.New(c, queue, worker.Options{
		MaxConcurrentActivityExecutionSize: 200,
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
