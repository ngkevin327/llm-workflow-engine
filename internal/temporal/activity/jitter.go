package activity

import (
	"math/rand"
	"time"
)

// jitterDuration adds random jitter up to fraction of d (e.g. 0.2 = 20%).
func jitterDuration(d time.Duration, fraction float64) time.Duration {
	if fraction <= 0 || d <= 0 {
		return d
	}
	maxJitter := int64(float64(d) * fraction)
	if maxJitter <= 0 {
		return d
	}
	delta := rand.Int63n(maxJitter*2+1) - maxJitter
	out := d + time.Duration(delta)
	if out < 0 {
		return d
	}
	return out
}
