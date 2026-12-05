package gateway_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/gateway"
	"github.com/huykingsofm/project-b/server/gateway/gatewaytest"
	"github.com/huykingsofm/project-b/server/gateway/gatewaytest/toygateway"
	"github.com/huykingsofm/project-b/server/service/auth"
)

// BenchmarkTickToConnections is one tick of one engine with one event of 2,300 bytes, from the
// emit to the hub until every client has read the frame: the hub, the pump and the write of each
// session, the socket, and the read and decode of the client.
func BenchmarkTickToConnections(b *testing.B) {
	for _, connections := range []int{150, 2000} {
		b.Run(fmt.Sprintf("%d connections", connections), func(b *testing.B) {
			g := toygateway.Start(b, func(c *gateway.Config) { c.SyncTimeout = time.Hour })
			clients := make([]*gatewaytest.Client, connections)
			for i := range clients {
				g.Game.SetSubscriptions(
					toygateway.PlayerClaim(auth.PlayerID(i+1)), toygateway.PublicChannel,
				)
				clients[i] = gatewaytest.Dial(b, g.URL)
				clients[i].SendTemporaryHello("An")
				clients[i].Receive()
			}
			event := toyEvent(string(bytes.Repeat([]byte("x"), 2300)))
			tick := uint64(0)
			b.ReportAllocs()
			for b.Loop() {
				tick++
				g.Hub.Emit(toygateway.ToyEngine, tick, []sim.Event{event})
				for _, c := range clients {
					c.Receive()
				}
			}
		})
	}
}
