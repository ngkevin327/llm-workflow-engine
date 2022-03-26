CREATE TABLE IF NOT EXISTS workflow_checkpoints (
    run_id       UUID PRIMARY KEY,
    workflow_id  UUID NOT NULL,
    version      BIGINT NOT NULL,
    payload      BYTEA NOT NULL,
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
