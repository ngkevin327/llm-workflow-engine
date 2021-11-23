CREATE TABLE IF NOT EXISTS workflow_run_events (
    id           BIGSERIAL PRIMARY KEY,
    run_id       UUID NOT NULL,
    workflow_id  UUID NOT NULL,
    event_type   TEXT NOT NULL,
    payload      JSONB,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_run_events_run_id ON workflow_run_events(run_id);
CREATE INDEX IF NOT EXISTS idx_run_events_workflow_id ON workflow_run_events(workflow_id);
