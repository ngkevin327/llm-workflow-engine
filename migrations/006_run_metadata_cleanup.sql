-- +migrate Up
-- consolidate legacy run metadata columns into metadata jsonb
ALTER TABLE workflow_runs
    ADD COLUMN IF NOT EXISTS metadata JSONB NOT NULL DEFAULT '{}'::jsonb;

UPDATE workflow_runs
SET metadata = metadata || jsonb_build_object(
    'legacy_status', status,
    'row_version', row_version
)
WHERE metadata = '{}'::jsonb OR metadata IS NULL;

ALTER TABLE workflow_runs DROP COLUMN IF EXISTS legacy_priority;
ALTER TABLE workflow_runs DROP COLUMN IF EXISTS legacy_labels;

CREATE INDEX IF NOT EXISTS idx_workflow_runs_metadata_gin ON workflow_runs USING gin (metadata);

-- +migrate Down
DROP INDEX IF EXISTS idx_workflow_runs_metadata_gin;
ALTER TABLE workflow_runs DROP COLUMN IF EXISTS metadata;
