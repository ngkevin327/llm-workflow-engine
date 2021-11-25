package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/orchestrator/workflow/internal/dag"
	"github.com/orchestrator/workflow/internal/domain"
)

func main() {
	path := flag.String("file", "", "path to workflow json")
	flag.Parse()
	if *path == "" {
		fmt.Fprintln(os.Stderr, "usage: validate-dag -file workflow.json")
		os.Exit(2)
	}
	b, err := os.ReadFile(*path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	var g domain.Graph
	if err := json.Unmarshal(b, &g); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := dag.ValidateDetailed(g); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	order, err := dag.TopologicalSort(g)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(map[string]interface{}{"valid": true, "order": order})
}
