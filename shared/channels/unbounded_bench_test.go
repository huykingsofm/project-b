package channels_test

import (
	"testing"

	"github.com/huykingsofm/project-b/shared/channels"
)

// BenchmarkUnboundedSend is a send and, every 64 sends, the take of what waits, which the taker
// gives back: what a queue costs one sender at a steady rate.
func BenchmarkUnboundedSend(b *testing.B) {
	u := channels.NewUnbounded[int]()
	for i := 0; b.Loop(); i++ {
		u.Send(i)
		if i%64 == 63 {
			u.Recycle(u.TakeNow())
		}
	}
}

// BenchmarkUnboundedSendFromManyGoroutines is the send from as many goroutines as the run has
// CPUs, to one queue that one goroutine takes from every 64 sends of its own.
func BenchmarkUnboundedSendFromManyGoroutines(b *testing.B) {
	u := channels.NewUnbounded[int]()
	b.RunParallel(func(pb *testing.PB) {
		for i := 0; pb.Next(); i++ {
			u.Send(i)
			if i%64 == 63 {
				u.Recycle(u.TakeNow())
			}
		}
	})
}
