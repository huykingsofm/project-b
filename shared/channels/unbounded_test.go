package channels_test

import (
	"context"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/huykingsofm/project-b/shared/channels"
)

func TestUnboundedKeepsEverythingSentInOrderWhateverTheEntryCapacity(t *testing.T) {
	u := channels.NewUnbounded[int](1)
	const n = 1000
	for i := range n {
		if !u.Send(i) {
			t.Fatalf("send %d refused", i)
		}
	}
	var got []int
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	for len(got) < n {
		batch, ok := u.Take(ctx)
		if !ok {
			t.Fatalf("took %d of %d", len(got), n)
		}
		got = append(got, batch...)
	}
	if !slices.IsSorted(got) || got[0] != 0 || got[n-1] != n-1 {
		t.Fatalf("the values came out of order: %v ...", got[:10])
	}
}

func TestUnboundedTakeEndsWhenTheContextEnds(t *testing.T) {
	u := channels.NewUnbounded[int](4)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if batch, ok := u.Take(ctx); ok || len(batch) != 0 {
		t.Fatalf("an empty queue gave %v, %v", batch, ok)
	}
}

func TestUnboundedClosedKeepsWhatWasSentAndRefusesTheRest(t *testing.T) {
	u := channels.NewUnbounded[int](8)
	u.Send(1)
	u.Send(2)
	u.Close()
	if u.Send(3) {
		t.Fatal("a closed queue took a value")
	}
	batch, ok := u.Take(context.Background())
	if !ok || !slices.Equal(batch, []int{1, 2}) {
		t.Fatalf("took %v, %v; want [1 2]", batch, ok)
	}
	if batch, ok := u.Take(context.Background()); ok {
		t.Fatalf("a closed and empty queue gave %v", batch)
	}
}

func TestUnboundedBacklogCountsWhatWaits(t *testing.T) {
	u := channels.NewUnbounded[int](2)
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() { u.Send(i) })
	}
	wg.Wait()
	deadline := time.Now().Add(5 * time.Second)
	for u.Backlog() != 50 && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	if got := u.Backlog(); got != 50 {
		t.Fatalf("backlog %d, want 50", got)
	}
}
