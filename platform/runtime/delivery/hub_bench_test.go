package delivery_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/huykingsofm/project-b/platform/runtime/delivery"
	"github.com/huykingsofm/project-b/platform/runtime/delivery/deliverytest"
	"github.com/huykingsofm/project-b/platform/runtime/stable"
	"github.com/huykingsofm/project-b/platform/sim"
)

// BenchmarkHubTickOfOneEngine is what the hub does for one tick of one engine: the events that
// every connection listens to (all of them in a public channel), encoded once and given to the
// queue of every connection. It runs the connections that read, so none is closed.
func BenchmarkHubTickOfOneEngine(b *testing.B) {
	for _, connections := range []int{150, 2000} {
		for _, events := range []int{0, 150} {
			name := fmt.Sprintf("%d connections, %d events", connections, events)
			b.Run(name, func(b *testing.B) {
				game := deliverytest.NewGame()
				hub := deliverytest.RunHub(
					b, game, stable.NewStateStore(), func(c *delivery.Config[string]) {
						c.QueueSize = 4096
					},
				)
				tickEvents := make([]sim.Event, events)
				for i := range tickEvents {
					tickEvents[i] = toyEvent("move", publicKey)
				}
				var wg sync.WaitGroup
				last := uint64(b.N)
				for i := range connections {
					claim := delivery.ClaimKey{Kind: 1, ID: uint64(i)}
					game.SetInterests(claim, stateInterest(publicChannel))
					c := hub.Open()
					if err := hub.Attach(c, []delivery.ClaimKey{claim}); err != nil {
						b.Fatal(err)
					}
					wg.Go(func() {
						for d := range c.Out() {
							if frame, ok := d.(delivery.TickFrame); ok && frame.Tick == last {
								return
							}
						}
					})
				}
				b.ResetTimer()
				for tick := uint64(1); tick <= last; tick++ {
					hub.Emit(toyEngine, tick, tickEvents)
				}
				wg.Wait()
			})
		}
	}
}
