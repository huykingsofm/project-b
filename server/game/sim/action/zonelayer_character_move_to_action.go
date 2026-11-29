package action

import (
	"slices"

	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonestate "github.com/huykingsofm/project-b/server/game/sim/state/zone"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/server/game/sim/tilemap"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterMoveToAction is a character going through a list of points, one step in each
// tick, by setting itself for the next tick until it ends. The server finds no way: the client
// works out the points, and the server goes straight to the next one along the line from where it
// began that stretch, as far as the speed of the character goes (tilemap.PointAlong), so the path
// is the line and not a line that the rounding of each step has bent. A step that a corner is in
// the way of slides along it (tilemap.TileMap.Go); one that cannot go at all ends the move where
// the character stopped. It also ends when the character is at the last point, or when it has been
// given another order.
//
// The first run of the action gives the character a new order number; every run after it holds
// that number, and ends at once when the character has a later one, so a new move or an attack
// replaces this one. The map is the one of the zone, which the action reads from the state of the
// zone; when the zone has not published its state yet it does nothing in that tick and tries again
// in the next.
type ZoneLayerCharacterMoveToAction struct {
	CharacterID state.CharacterID
	Points      []state.Vec // the points to go through, the last one is where the move ends
	OrderNumber uint64      // 0 for the first run, which takes a number

	next uint32 // the index of the point that the character is going to

	// the stretch to the point: where the character began it, and how far it has gone along it
	began    state.Vec
	traveled int32
	hasBegun bool
}

// decodeZoneLayerCharacterMoveToAction reads what Encode wrote.
func decodeZoneLayerCharacterMoveToAction(
	r *binary.Reader, version codec.Version,
) (ZoneLayerCharacterMoveToAction, error) {
	a := ZoneLayerCharacterMoveToAction{
		CharacterID: r.Uint[state.CharacterID](),
		OrderNumber: r.Uvarint(),
		next:        r.Uint[uint32](),
		began:       state.DecodeVec(r, version),
		traveled:    r.Int[int32](),
		hasBegun:    r.Bool(),
	}
	points, err := state.DecodeVecs(r, version)
	a.Points = points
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
	a.Points = slices.Clone(a.Points)
	return a
}

// Apply moves the character one step, or ends.
func (a ZoneLayerCharacterMoveToAction) Apply(
	_ *sim.Context, s *zonelayerstate.State, r *sim.ActionRegistry[*zonelayerstate.State],
	_ *sim.Plan[*zonelayerstate.State],
) {
	ch, ok := s.CharacterByID(a.CharacterID)
	body, found := s.CharacterEntityByCharacterID(a.CharacterID)
	if !ok || !found || ch.Health() <= 0 || ch.Speed() <= 0 {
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
	position := body.Position()
	for int(a.next) < len(a.Points) && position == a.Points[a.next] {
		a.next++
		a.hasBegun = false
	}
	if int(a.next) >= len(a.Points) {
		return
	}
	target := a.Points[a.next]
	if !a.hasBegun {
		a.began, a.traveled, a.hasBegun = position, 0, true
	}
	// a step is always shorter than a cell, which is what the rule of the walls needs
	a.traveled += min(ch.Speed(), tilemap.CellSize-1)
	step := tilemap.PointAlong(a.began, target, a.traveled)
	arrived, moved := zone.TileMap().Go(position, step, ch.Radius())
	if !moved {
		return
	}
	facing, _ := state.FacingOf(a.began, target)
	s.MoveEntityTo(body.ID(), arrived, facing)
	if arrived == target {
		a.next++
		a.hasBegun = false
	}
	if int(a.next) < len(a.Points) {
		r.ToSelf(a)
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneLayerCharacterMoveToAction) Encode(w *binary.Writer) {
	w.Uvarint(uint64(a.CharacterID))
	w.Uvarint(a.OrderNumber)
	w.Uvarint(uint64(a.next))
	a.began.Encode(w)
	w.Varint(int64(a.traveled))
	w.Bool(a.hasBegun)
	state.EncodeVecs(w, a.Points)
}
