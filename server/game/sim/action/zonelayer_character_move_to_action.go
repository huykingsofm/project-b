package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterMoveToAction is a character going through a list of points, a run of steps in
// each tick, by setting itself for the next tick until it ends. The server finds no way: the client
// works out the points, and the server goes straight to the next one along the line from where it
// began that stretch, as far as the speed of the character goes in the tick, and on along the next
// stretch with what is left (tilemap.Walk), so the path is the line and not a line that the
// rounding of each step has bent. A step that a corner is in the way of slides along it
// (tilemap.TileMap.Go); one that cannot go at all ends the move where the character stopped. It
// also ends when the character is at the last point, or when it has been given another order.
//
// The first run of the action gives the character a new order number; every run after it holds
// that number, and ends at once when the character has a later one, so a new move or an attack
// replaces this one. A move that begins in the same tick as another that is still to run is
// replaced by [ZoneLayerCharacterMoveToReplaceAction] before it runs. The map is the one of the
// zone, which the action reads from the state of the zone; when the zone has not published its
// state yet it does nothing in that tick and tries again in the next.
type ZoneLayerCharacterMoveToAction struct {
	CharacterID state.CharacterID
	Walk        tilemap.Walk // the points to go through, and how far the character is along them
	OrderNumber uint64       // 0 for the first run, which takes a number
}

// decodeZoneLayerCharacterMoveToAction reads what Encode wrote.
func decodeZoneLayerCharacterMoveToAction(
	r *binary.Reader, version codec.Version,
) (ZoneLayerCharacterMoveToAction, error) {
	a := ZoneLayerCharacterMoveToAction{
		CharacterID: r.Uint[state.CharacterID](),
		OrderNumber: r.Uvarint(),
	}
	walk, err := tilemap.DecodeWalk(r, version)
	a.Walk = walk
	if err != nil {
		return a, err
	}
	return a, r.Err()
}

func (a ZoneLayerCharacterMoveToAction) ID() sim.ActionID {
	return ZoneLayerCharacterMoveToActionID
}

func (a ZoneLayerCharacterMoveToAction) Priority() int16 { return PriorityIntent }

func (a ZoneLayerCharacterMoveToAction) Actor() any { return a.CharacterID }

// Clone returns a copy that shares its points with nothing.
func (a ZoneLayerCharacterMoveToAction) Clone() sim.Action[*zonelayerstate.State] {
	a.Walk = a.Walk.Clone()
	return a
}

// Apply moves the character a run of steps, or ends.
func (a ZoneLayerCharacterMoveToAction) Apply(
	_ *sim.Context, s *zonelayerstate.State, r *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	ch, ok := s.CharacterByID(a.CharacterID)
	body, found := s.CharacterEntityByCharacterID(a.CharacterID)
	if !ok || !found || ch.Health() <= 0 || s.SpeedPerTick(ch) <= 0 {
		return
	}
	if a.OrderNumber == 0 {
		a.OrderNumber = s.GiveOrder(a.CharacterID)
	} else if ch.OrderNumber() != a.OrderNumber {
		return
	}
	zone, err := r.Get[zonestate.ReadOnlyZoneState](s.ZoneID())
	if err != nil {
		r.ToSelf(a)
		return
	}
	tiles := zone.TileMap().WithOccupancy(s.Occupancy())
	walk, path, facing := tiles.StepWalk(a.Walk, body.Position(), s.SpeedPerTick(ch), ch.Radius())
	if len(path) == 0 {
		return
	}
	s.MoveEntityAlong(body.ID(), path, facing)
	if !walk.Done() {
		a.Walk = walk
		r.ToSelf(a)
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneLayerCharacterMoveToAction) Encode(w *binary.Writer) {
	w.Uvarint(uint64(a.CharacterID))
	w.Uvarint(a.OrderNumber)
	a.Walk.Encode(w)
}
