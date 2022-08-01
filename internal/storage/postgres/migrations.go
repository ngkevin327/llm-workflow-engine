package postgres

// MigrationFiles returns ordered SQL migration paths.
func MigrationFiles() []string {
	return []string{
		"migrations/001_workflows.sql",
		"migrations/002_run_events.sql",
		"migrations/003_run_events_audit_indexes.sql",
		"migrations/004_workflow_runs_version.sql",
		"migrations/005_checkpoints.sql",
		"migrations/006_run_metadata_cleanup.sql",
	}
}
