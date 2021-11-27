//go:build ignore

package main

import (
	"fmt"
	"log"

	"github.com/orchestrator/workflow/internal/domain"
)

func main() {
	demo := domain.NewGraph("demo-llm-chain", []domain.Node{
		{ID: "ingest", Name: "Ingest", Type: domain.NodeTypeTool},
		{ID: "summarize", Name: "Summarize", Type: domain.NodeTypeLLM},
		{ID: "notify", Name: "Notify", Type: domain.NodeTypeTool},
	}, []domain.Edge{
		{From: "ingest", To: "summarize"},
		{From: "summarize", To: "notify"},
	})
	fmt.Printf("seed workflow id=%s nodes=%d\n", demo.ID, len(demo.Nodes))
	branching := domain.NewGraph("demo-parallel", []domain.Node{
		{ID: "root", Name: "Root", Type: domain.NodeTypeLLM},
		{ID: "branch_a", Name: "Branch A", Type: domain.NodeTypeTool},
		{ID: "branch_b", Name: "Branch B", Type: domain.NodeTypeTool},
		{ID: "join", Name: "Join", Type: domain.NodeTypeDelay},
	}, []domain.Edge{
		{From: "root", To: "branch_a"},
		{From: "root", To: "branch_b"},
		{From: "branch_a", To: "join"},
		{From: "branch_b", To: "join"},
	})
	log.Printf("seeded graphs: %s, %s", demo.Name, branching.Name)
}
