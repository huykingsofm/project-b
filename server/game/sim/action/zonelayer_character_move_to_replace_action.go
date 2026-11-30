package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterMoveToReplaceAction is what a move command does first: it cancels the moves of
// the character that are still to run in this tick and that the new move replaces, so that only one
// of them takes a step in the tick. A move that began in an earlier tick sets itself again for this
// one and would step before the new move takes the order number that stops it; a move of another
// command of this tick is replaced by the last one. Without it a character that is given a move
// while it walks takes two steps in the tick in which the command arrives.
//
// It runs before the moves (PriorityOrder), and it never sets itself again. A move that is not in
// the plan of this tick (one that waits for its zone) ends by its order number, as an attack
// replaces a move.
type ZoneLayerCharacterMoveToReplaceAction struct {
	CharacterID state.CharacterID
}

// decodeZoneLayerCharacterMoveToReplaceAction reads what Encode wrote.
func decodeZoneLayerCharacterMoveToReplaceAction(
	r *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterMoveToReplaceAction, error) {
	a := ZoneLayerCharacterMoveToReplaceAction{CharacterID: r.Uint[state.CharacterID]()}
	return a, r.Err()
}

func (a ZoneLayerCharacterMoveToReplaceAction) ID() sim.ActionID {
	return ZoneLayerCharacterMoveToReplaceActionID
}

func (a ZoneLayerCharacterMoveToReplaceAction) Priority() int16 { return PriorityOrder }

func (a ZoneLayerCharacterMoveToReplaceAction) Actor() any { return a.CharacterID }

// Clone returns the action itself: it holds only values.
func (a ZoneLayerCharacterMoveToReplaceAction) Clone() sim.Action[*zonelayerstate.State] {
	return a
}

// Apply cancels every move of the character that is still to run, but the last one that has not
// taken its order number yet (the move of the last command that came in this tick).
func (a ZoneLayerCharacterMoveToReplaceAction) Apply(
	_ *sim.Context, _ *zonelayerstate.State, _ *sim.ActionRegistry[*zonelayerstate.State],
	p *sim.Plan[*zonelayerstate.State],
) {
	var held *sim.PlanEntry[*zonelayerstate.State]
	moves := p.FindByID[ZoneLayerCharacterMoveToAction](ZoneLayerCharacterMoveToActionID)
	for e, move := range moves {
		if e.Status() != sim.EntryPending || move.CharacterID != a.CharacterID {
			continue
		}
		if move.OrderNumber != 0 {
			p.Cancel(e)
			continue
		}
		if held != nil {
			p.Cancel(held)
		}
		held = e
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (a ZoneLayerCharacterMoveToReplaceAction) Encode(w *binary.Writer) {
	w.Uvarint(uint64(a.CharacterID))
}
