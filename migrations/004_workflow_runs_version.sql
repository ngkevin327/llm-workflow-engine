CREATE TABLE IF NOT EXISTS workflow_runs (
    id           UUID PRIMARY KEY,
    workflow_id  UUID NOT NULL,
    status       TEXT NOT NULL DEFAULT 'running',
    row_version  BIGINT NOT NULL DEFAULT 1,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_workflow_runs_workflow_id ON workflow_runs(workflow_id);
