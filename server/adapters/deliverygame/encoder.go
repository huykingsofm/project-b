package deliverygame

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// ClientEncoder makes the bytes that go to a client: an event, and what each engine tells of
// itself. The code that makes the protocol files implements it. An event is written with its number
// in the tick as the entry of a frame, which the delivery joins with the others without looking
// inside; an event that a client is never told gives no bytes.
type ClientEncoder interface {
	EncodeEvent(from sim.StateID, number uint32, event sim.Event) []byte
	EncodeZoneLayerView(from sim.StateID, view zonelayer.ZoneLayerView) ([]byte, error)
	EncodeZoneView(from sim.StateID, view zone.ZoneView) ([]byte, error)
	EncodeWorldView(from sim.StateID, view world.WorldView) ([]byte, error)
}
