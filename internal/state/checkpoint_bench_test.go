package state

import (
	"context"
	"testing"

	"github.com/go-redis/redis/v8"
)

func BenchmarkCheckpointRestore(b *testing.B) {
	cp := Checkpoint{
		RunID:      "bench-run",
		WorkflowID: "bench-wf",
		Completed:  make([]string, 128),
	}
	for i := range cp.Completed {
		cp.Completed[i] = "node-" + string(rune('a'+i%26))
	}
	raw, err := Serialize(&cp)
	if err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := Deserialize(raw); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRedisCheckpointLoad(b *testing.B) {
	mr, err := redis.NewClient(&redis.Options{Addr: "127.0.0.1:6379"}).Ping(context.Background()).Result()
	_ = mr
	if err != nil {
		b.Skip("redis not available for integration bench")
	}
	store := NewRedisStore(redis.NewClient(&redis.Options{Addr: "127.0.0.1:6379"}), 0)
	ctx := context.Background()
	cp := Checkpoint{RunID: "bench", WorkflowID: "wf", Completed: []string{"a", "b"}}
	_ = store.SaveCheckpoint(ctx, cp)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = store.LoadCheckpoint(ctx, "bench")
	}
}
