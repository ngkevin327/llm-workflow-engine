package activity

// RegisterAll wires node and compensation activities on the worker.
func RegisterAll(w interface {
	RegisterActivity(interface{})
}) {
	a := &NodeActivities{Tool: NewToolActivities(), LLM: NewLLMActivities()}
	w.RegisterActivity(a.ExecuteNode)
	w.RegisterActivity(CompensateTool)
}
