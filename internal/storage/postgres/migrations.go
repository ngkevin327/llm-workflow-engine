package postgres

// MigrationFiles returns ordered SQL migration paths.
func MigrationFiles() []string {
	return []string{
		"migrations/001_workflows.sql",
		"migrations/002_run_events.sql",
		"migrations/003_run_events_audit_indexes.sql",
	}
}
