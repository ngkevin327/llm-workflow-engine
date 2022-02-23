# Temporal Web UI Debugging

## Open the UI

1. Port-forward the Temporal frontend: `kubectl port-forward svc/temporal-web 8088:8088`
2. Browse to http://localhost:8088

## Inspect a failed DAG run

1. Search workflow type `ExecuteDAGWorkflow`
2. Open the **Queries** tab and run `node_status`
3. Compare activity failure stack traces under **Pending Activities**

## Common fixes

- Verify `TEMPORAL_TASK_QUEUE` matches the worker deployment
- Confirm activity heartbeats are recorded for long-running tool nodes
