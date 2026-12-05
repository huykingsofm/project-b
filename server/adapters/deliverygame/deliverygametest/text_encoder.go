// Package deliverygametest is an encoder that writes text and accounts in memory, for the tests of
// what is built on the game that the delivery carries.
package deliverygametest

import (
	"fmt"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state/world"
	"github.com/huykingsofm/project-b/server/game/sim/state/zone"
	"github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
)

// TextEncoder writes an event as the name of its type and a view as a line of what it holds.
type TextEncoder struct{}

// EncodeEvent writes the name of the type of the event.
func (TextEncoder) EncodeEvent(_ sim.StateID, _ uint32, event sim.Event) []byte {
	return fmt.Appendf(nil, "%T", event)
}

// EncodeZoneLayerView writes the zone, the self and the number of entities.
func (TextEncoder) EncodeZoneLayerView(
	_ sim.StateID, view zonelayer.ZoneLayerView,
) ([]byte, error) {
	return fmt.Appendf(nil, "zonelayer zone=%d self=%d entities=%d",
		view.ZoneID, view.ViewerCharacterID, len(view.Entities)), nil
}

// EncodeZoneView writes the size of the map and the number of exits.
func (TextEncoder) EncodeZoneView(_ sim.StateID, view zone.ZoneView) ([]byte, error) {
	return fmt.Appendf(nil, "zone map=%dx%d exits=%d",
		view.WidthCells, view.HeightCells, len(view.Exits)), nil
}

// EncodeWorldView writes that it is the world, which tells nothing else yet.
func (TextEncoder) EncodeWorldView(_ sim.StateID, _ world.WorldView) ([]byte, error) {
	return []byte("world"), nil
}
