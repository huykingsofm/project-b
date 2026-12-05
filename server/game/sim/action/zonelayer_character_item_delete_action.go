package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterItemDeleteAction is a character deleting a whole stack of its inventory: the
// items are lost, never thrown on the ground. The client asks the player before it sends it. It
// does nothing when the character holds no such stack.
type ZoneLayerCharacterItemDeleteAction struct {
	CharacterID     state.CharacterID
	InventoryItemID state.InventoryItemID
}

// decodeZoneLayerCharacterItemDeleteAction reads what Encode wrote.
func decodeZoneLayerCharacterItemDeleteAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterItemDeleteAction, error) {
	action := ZoneLayerCharacterItemDeleteAction{
		CharacterID:     reader.Uint[state.CharacterID](),
		InventoryItemID: reader.Uint[state.InventoryItemID](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterItemDeleteAction) ID() sim.ActionID {
	return ZoneLayerCharacterItemDeleteActionID
}

func (action ZoneLayerCharacterItemDeleteAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterItemDeleteAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterItemDeleteAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply deletes the stack.
func (action ZoneLayerCharacterItemDeleteAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	_ *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	zoneLayerState.DeleteCharacterInventoryItem(action.CharacterID, action.InventoryItemID)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterItemDeleteAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(action.InventoryItemID))
}
