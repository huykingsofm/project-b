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
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterMoveToReplaceAction, error) {
	action := ZoneLayerCharacterMoveToReplaceAction{CharacterID: reader.Uint[state.CharacterID]()}
	return action, reader.Err()
}

func (action ZoneLayerCharacterMoveToReplaceAction) ID() sim.ActionID {
	return ZoneLayerCharacterMoveToReplaceActionID
}

func (action ZoneLayerCharacterMoveToReplaceAction) Priority() int16 { return PriorityOrder }

func (action ZoneLayerCharacterMoveToReplaceAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterMoveToReplaceAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply cancels every move of the character that is still to run, but the last one that has not
// taken its order number yet (the move of the last command that came in this tick).
func (action ZoneLayerCharacterMoveToReplaceAction) Apply(
	_ *sim.Context, _ *zonelayerstate.State, _ *sim.ActionRegistry[*zonelayerstate.State],
	plan *sim.Plan[*zonelayerstate.State],
) {
	var held *sim.PlanEntry[*zonelayerstate.State]
	moves := plan.FindByID[ZoneLayerCharacterMoveToAction](ZoneLayerCharacterMoveToActionID)
	for entry, move := range moves {
		if entry.Status() != sim.EntryPending || move.CharacterID != action.CharacterID {
			continue
		}
		if move.OrderNumber != 0 {
			plan.Cancel(entry)
			continue
		}
		if held != nil {
			plan.Cancel(held)
		}
		held = entry
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterMoveToReplaceAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
}
