package config

// Defaults holds bootstrap configuration before full loader lands.
type Defaults struct {
	HTTPAddr     string
	ServiceName  string
}

func Bootstrap() Defaults {
	return Defaults{
		HTTPAddr:    ":8080",
		ServiceName: "workflow-orchestrator",
	}
}
