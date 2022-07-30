package state

// MergeCompletedInto merges node ids into dst, preserving uniqueness.
func MergeCompletedInto(dst *Checkpoint, nodeIDs []string) {
	if dst == nil || len(nodeIDs) == 0 {
		return
	}
	dst.mu.Lock()
	defer dst.mu.Unlock()
	seen := make(map[string]struct{}, len(dst.Completed)+len(nodeIDs))
	for _, id := range dst.Completed {
		seen[id] = struct{}{}
	}
	for _, id := range nodeIDs {
		if _, ok := seen[id]; ok {
			continue
		}
		dst.Completed = append(dst.Completed, id)
		seen[id] = struct{}{}
	}
}
