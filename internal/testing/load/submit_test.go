package load

import "testing"

func TestConcurrentSubmits_smoke(t *testing.T) {
	ConcurrentSubmits(t, 4)
}
