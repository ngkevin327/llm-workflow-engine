-- Audit-oriented indexes for workflow_run_events retention queries
CREATE INDEX IF NOT EXISTS idx_run_events_created_at ON workflow_run_events(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_run_events_type_created ON workflow_run_events(event_type, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_run_events_run_created ON workflow_run_events(run_id, created_at DESC);
