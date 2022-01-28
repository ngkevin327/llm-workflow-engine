package workflow

func executionOrder(in DAGInput) ([]string, error) {
	if len(in.PlannerOrder) > 0 {
		return in.PlannerOrder, nil
	}
	return topologicalOrder(in.Graph)
}
