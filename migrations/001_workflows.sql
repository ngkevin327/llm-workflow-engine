-- +migrate Up
-- workflows and node definitions
CREATE TABLE IF NOT EXISTS workflows (
    id          UUID PRIMARY KEY,
    name        TEXT NOT NULL,
    version     INT  NOT NULL DEFAULT 1,
    definition  JSONB NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS workflow_nodes (
    id           UUID PRIMARY KEY,
    workflow_id  UUID NOT NULL REFERENCES workflows(id) ON DELETE CASCADE,
    node_key     TEXT NOT NULL,
    node_type    TEXT NOT NULL,
    config       JSONB,
    UNIQUE (workflow_id, node_key)
);

CREATE INDEX IF NOT EXISTS idx_workflow_nodes_workflow_id ON workflow_nodes(workflow_id);

-- +migrate Down
DROP INDEX IF EXISTS idx_workflow_nodes_workflow_id;
DROP TABLE IF EXISTS workflow_nodes;
DROP TABLE IF EXISTS workflows;
