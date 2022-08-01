# Workflow Orchestrator Architecture

## Overview

The workflow orchestrator runs multi-step AI workflows as directed acyclic graphs (DAGs).
Temporal provides durable execution, retries, and visibility. PostgreSQL stores workflow
definitions and run metadata. Redis holds hot checkpoints for fast resume.

## Components

| Component | Role |
|-----------|------|
| `cmd/api` | HTTP API for submit, list, search, tenant provisioning |
| `cmd/worker` | Temporal worker executing DAG and branch workflows |
| `internal/dag` | Graph validation, topological sort, registry |
| `internal/temporal` | Workflows, activities (LLM, tool, delay), client helpers |
| `internal/state` | Checkpoint serialize/compress, Redis + Postgres dual store |
| `internal/api` | Public `/api/v2` routes, auth chain, admin internal routes |

## Execution flow

1. Client submits workflow definition via API.
2. API validates DAG, persists definition, starts Temporal workflow.
3. Worker walks nodes in topological order (or planner order), invoking activities.
4. Checkpoints flush to Redis; large blobs may gzip; Postgres is source of truth.
5. On failure, resume uses checkpoint completed set aligned to execution order.

## Observability

- JSON logs (Loki-friendly) with correlation, workflow, and tenant fields.
- OpenTelemetry traces link API requests to Temporal activities.
- Prometheus metrics and Grafana dashboards cover submit SLIs and queue latency.

## Deployment

- Container images use distroless bases.
- Helm chart bundles API, worker, Redis, and Postgres subcharts.
- Kubernetes manifests include PDB, HPA, ingress TLS, and ServiceMonitor resources.
