package config

// TemporalConfig holds worker connection settings.
type TemporalConfig struct {
	Host      string `yaml:"host" env:"TEMPORAL_HOST"`
	Namespace string `yaml:"namespace" env:"TEMPORAL_NAMESPACE"`
	TaskQueue string `yaml:"task_queue" env:"TEMPORAL_TASK_QUEUE"`
}

// DefaultTemporal returns local development defaults.
func DefaultTemporal() TemporalConfig {
	return TemporalConfig{
		Host:      "localhost:7233",
		Namespace: "default",
		TaskQueue: "workflow-dag",
	}
}
