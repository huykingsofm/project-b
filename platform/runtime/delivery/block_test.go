package delivery_test

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
)

func TestABlockIsMadeIntoWireBytesOnceWhoeverAsks(t *testing.T) {
	block := &delivery.Block{Events: []delivery.EncodedEvent{{Number: 0, Bytes: []byte("a")}}}
	var calls atomic.Int32
	encode := func(events []delivery.EncodedEvent) []byte {
		calls.Add(1)
		return append([]byte(nil), events[0].Bytes...)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if got := block.Encode(encode); string(got) != "a" {
				t.Errorf("the wire is %q, want a", got)
			}
		})
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("the block was encoded %d times, want 1", calls.Load())
	}
}
