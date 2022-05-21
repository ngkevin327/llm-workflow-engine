package audit

import (
	"context"
	"sync"
	"time"
)

// BatchSink buffers audit events before flushing to postgres.
type BatchSink struct {
	inner     *Sink
	mu        sync.Mutex
	buf       []Event
	maxBatch  int
	flushEvery time.Duration
}

// NewBatchSink wraps a sink with batching to reduce write amplification.
func NewBatchSink(inner *Sink, maxBatch int, flushEvery time.Duration) *BatchSink {
	if maxBatch <= 0 {
		maxBatch = 50
	}
	if flushEvery <= 0 {
		flushEvery = 2 * time.Second
	}
	b := &BatchSink{inner: inner, maxBatch: maxBatch, flushEvery: flushEvery}
	go b.loop()
	return b
}

func (b *BatchSink) loop() {
	tick := time.NewTicker(b.flushEvery)
	defer tick.Stop()
	for range tick.C {
		_ = b.Flush(context.Background())
	}
}

// Record queues an audit event for batched persistence.
func (b *BatchSink) Record(ctx context.Context, ev Event) error {
	b.mu.Lock()
	b.buf = append(b.buf, ev)
	needFlush := len(b.buf) >= b.maxBatch
	b.mu.Unlock()
	if needFlush {
		return b.Flush(ctx)
	}
	return nil
}

// Flush writes buffered events to the underlying sink.
func (b *BatchSink) Flush(ctx context.Context) error {
	b.mu.Lock()
	batch := b.buf
	b.buf = nil
	b.mu.Unlock()
	for _, ev := range batch {
		if err := b.inner.Record(ctx, ev); err != nil {
			return err
		}
	}
	return nil
}
