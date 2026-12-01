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
// every connection subscribes to (all of them in a public channel), encoded once and given to the
// queue of every connection. It runs the connections that read, so none is closed.
func BenchmarkHubTickOfOneEngine(b *testing.B) {
	for _, connections := range []int{150, 2000} {
		for _, events := range []int{0, 150} {
			name := fmt.Sprintf("%d connections, %d events", connections, events)
			b.Run(name, func(b *testing.B) {
				game := deliverytest.NewGame()
				hub := deliverytest.RunHub(
					b, game, stable.NewStateStore(), func(c *delivery.HubConfig[string]) {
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
					game.SetSubscriptions(claim, publicChannel)
					c := hub.Open()
					if err := hub.Takeover(c, []delivery.ClaimKey{claim}); err != nil {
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

// BenchmarkHubTickOfEventsInSeveralChannels is a tick of one engine for connections that subscribe
// to many channels, with events that go to several of them: the move of an entity that touches the
// cells of a grid. Each event goes to 1, 2 or 4 channels (as it does when a body is inside a cell,
// on the border of two, or at the corner of four), and every connection subscribes to all the
// channels, as the players of a crowd in one place do. The reader of each connection counts the
// events that it is given, which is more than the events of the tick when an event comes twice.
func BenchmarkHubTickOfEventsInSeveralChannels(b *testing.B) {
	const channels = 16
	for _, connections := range []int{150, 500} {
		name := fmt.Sprintf("%d connections, 300 events", connections)
		b.Run(name, func(b *testing.B) {
			game := deliverytest.NewGame()
			hub := deliverytest.RunHub(
				b, game, stable.NewStateStore(), func(c *delivery.HubConfig[string]) {
					c.QueueSize = 4096
				},
			)
			keys := make([]delivery.ChannelKey, channels)
			subscribed := make([]delivery.Channel, channels)
			for i := range keys {
				keys[i] = delivery.ChannelKey{Kind: 5, ID: uint64(i)}
				subscribed[i] = delivery.Channel{Engine: toyEngine, Key: keys[i]}
			}
			tickEvents := make([]sim.Event, 300)
			for i := range tickEvents {
				// 3 in 5 events are inside a cell, 1 in 5 across a border, 1 in 5 across a corner
				switch i % 5 {
				case 3:
					tickEvents[i] = toyEvent("move", keys[i%channels], keys[(i+1)%channels])
				case 4:
					tickEvents[i] = toyEvent(
						"move", keys[i%channels], keys[(i+1)%channels], keys[(i+2)%channels],
						keys[(i+3)%channels],
					)
				default:
					tickEvents[i] = toyEvent("move", keys[i%channels])
				}
			}
			var wg sync.WaitGroup
			var delivered, bytes sync.Map
			last := uint64(b.N)
			for i := range connections {
				claim := delivery.ClaimKey{Kind: 1, ID: uint64(i)}
				game.SetSubscriptions(claim, subscribed...)
				c := hub.Open()
				if err := hub.Takeover(c, []delivery.ClaimKey{claim}); err != nil {
					b.Fatal(err)
				}
				wg.Go(func() {
					events, size := 0, 0
					for d := range c.Out() {
						if frame, ok := d.(delivery.TickFrame); ok {
							for _, block := range frame.Blocks {
								events += block.Count
								size += len(block.Bytes)
							}
							if frame.Tick == last {
								break
							}
						}
					}
					delivered.Store(i, events)
					bytes.Store(i, size)
				})
			}
			b.ReportAllocs()
			b.ResetTimer()
			for tick := uint64(1); tick <= last; tick++ {
				hub.Emit(toyEngine, tick, tickEvents)
			}
			wg.Wait()
			b.StopTimer()
			events, size := 0, 0
			delivered.Range(func(_, v any) bool { events += v.(int); return true })
			bytes.Range(func(_, v any) bool { size += v.(int); return true })
			perConnection := float64(b.N) * float64(connections)
			b.ReportMetric(float64(events)/perConnection, "events/tick/connection")
			b.ReportMetric(float64(size)/perConnection, "bytes/tick/connection")
		})
	}
}
