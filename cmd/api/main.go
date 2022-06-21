package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/orchestrator/workflow/internal/api"
	"github.com/orchestrator/workflow/internal/http/health"
	"github.com/orchestrator/workflow/internal/logging"
)

const defaultAddr = ":8080"

func main() {
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = defaultAddr
	}
	logger := logging.New()
	deps := health.DependencyCheckFromEnv()

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", health.LivenessHandler(deps))
	mux.HandleFunc("/readyz", health.ReadyHandler(deps.PingFn()))
	mux.Handle("/", api.NewRouter(logger))

	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	coord := api.NewShutdownCoordinator(srv, 10*time.Second)

	go func() {
		log.Printf("api listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	if err := coord.Shutdown(context.Background()); err != nil {
		fmt.Fprintf(os.Stderr, "shutdown: %v\n", err)
	}
}
