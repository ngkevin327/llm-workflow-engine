package activity

import (
	"testing"
	"time"
)

func TestJitterDuration_withinBounds(t *testing.T) {
	base := time.Second
	for i := 0; i < 50; i++ {
		got := jitterDuration(base, 0.2)
		if got < 800*time.Millisecond || got > 1200*time.Millisecond {
			t.Fatalf("jitter out of bounds: %v", got)
		}
	}
}
