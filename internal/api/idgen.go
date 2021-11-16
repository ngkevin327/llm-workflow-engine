package api

import (
	"sync"
	"time"

	"github.com/google/uuid"
)

// IDGenerator produces unique workflow ids under rapid submits.
type IDGenerator struct {
	mu sync.Mutex
	last time.Time
	seq uint64
}

func NewIDGenerator() *IDGenerator { return &IDGenerator{} }

// New returns a time-ordered uuid string avoiding collisions.
func (g *IDGenerator) New() string {
	g.mu.Lock()
	defer g.mu.Unlock()
	now := time.Now()
	if now.Equal(g.last) {
		g.seq++
	} else {
		g.last = now
		g.seq = 0
	}
	if g.seq == 0 {
		return uuid.NewString()
	}
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte(now.String()+string(rune(g.seq)))).String()
}
