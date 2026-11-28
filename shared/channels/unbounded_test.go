package channels_test

import (
	"context"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/huykingsofm/project-b/shared/channels"
)

func TestUnboundedKeepsEverythingSentInOrder(t *testing.T) {
	u := channels.NewUnbounded[int]()
	const n = 1000
	for i := range n {
		if !u.Send(i) {
			t.Fatalf("send %d refused", i)
		}
	}
	got := u.TakeNow()
	if len(got) != n || !slices.IsSorted(got) || got[0] != 0 || got[n-1] != n-1 {
		t.Fatalf("took %d values, out of order or missing", len(got))
	}
	if len(u.TakeNow()) != 0 {
		t.Fatal("the queue was not empty after it was taken")
	}
}

func TestUnboundedAValueThatWasSentIsThereToBeTakenAtOnce(t *testing.T) {
	u := channels.NewUnbounded[int]()
	for i := range 100 {
		u.Send(i)
		if got := u.TakeNow(); len(got) != 1 || got[0] != i {
			t.Fatalf("after sending %d, took %v", i, got)
		}
	}
}

func TestUnboundedTakeWaitsForAValueAndEndsWhenTheContextEnds(t *testing.T) {
	u := channels.NewUnbounded[int]()
	go func() {
		time.Sleep(10 * time.Millisecond)
		u.Send(7)
	}()
	batch, ok := u.Take(context.Background())
	if !ok || !slices.Equal(batch, []int{7}) {
		t.Fatalf("took %v, %v; want [7]", batch, ok)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if batch, ok := u.Take(ctx); ok || len(batch) != 0 {
		t.Fatalf("an empty queue gave %v, %v", batch, ok)
	}
}

func TestUnboundedClosedKeepsWhatWasSentAndRefusesTheRest(t *testing.T) {
	u := channels.NewUnbounded[int]()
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

func TestUnboundedManySendersLoseNothing(t *testing.T) {
	u := channels.NewUnbounded[int]()
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Go(func() {
			for j := range 100 {
				u.Send(i*100 + j)
			}
		})
	}
	wg.Wait()
	if got := u.Backlog(); got != 5000 {
		t.Fatalf("backlog %d, want 5000", got)
	}
}

func TestUnboundedWarnsOnceInAPeriodWhenItIsLongerThanTheLimit(t *testing.T) {
	u := channels.NewUnbounded[int]()
	var warnings, lastBacklog atomic.Int64
	u.WarnAbove(10, time.Hour, func(backlog int) {
		warnings.Add(1)
		lastBacklog.Store(int64(backlog))
	})
	for i := range 30 {
		u.Send(i)
	}
	if warnings.Load() != 1 || lastBacklog.Load() != 11 {
		t.Fatalf("%d warnings, the last at %d; want one at 11", warnings.Load(), lastBacklog.Load())
	}
}

func TestUnboundedRecycleGivesTheBatchBackAndTheNextOnesAreTheSame(t *testing.T) {
	u := channels.NewUnbounded[int]()
	for round := range 3 {
		for i := range 10 {
			u.Send(round*10 + i)
		}
		batch := u.TakeNow()
		if len(batch) != 10 || batch[0] != round*10 || batch[9] != round*10+9 {
			t.Fatalf("round %d took %v", round, batch)
		}
		u.Recycle(batch)
	}
	if allocs := testing.AllocsPerRun(100, func() {
		u.Send(1)
		u.Recycle(u.TakeNow())
	}); allocs != 0 {
		t.Fatalf("a queue that is taken and recycled allocated %v times", allocs)
	}
}
