package perform

import (
	"context"
	"testing"
	"time"
)

func TestInParallelCancelDoesNotPanicOnClosedChannel(t *testing.T) {
	for i := 0; i < 25; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		items := make([]int, 20)
		for i := range items {
			items[i] = i
		}
		res := InParallel(ctx, 4, items, func(ctx context.Context, v int) int {
			time.Sleep(2 * time.Millisecond)
			return v * 2
		})
		time.Sleep(1 * time.Millisecond)
		cancel()
		for range res {
		}
	}
}

func TestInParallelNonPositiveParallelism(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	res := InParallel(ctx, 0, []int{1, 2, 3}, func(_ context.Context, v int) int {
		return v + 1
	})
	var got []int
	for v := range res {
		got = append(got, v)
	}
	if len(got) != 3 {
		t.Fatalf("expected 3 results, got %d", len(got))
	}
}
