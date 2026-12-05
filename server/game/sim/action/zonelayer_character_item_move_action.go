package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterItemMoveAction is a character moving a stack of its inventory to the slot
// ToSlotIndex: what that slot holds goes to the slot that the stack left, and both keep their IDs.
// It does nothing when the character holds no such stack or the slot is no other slot.
type ZoneLayerCharacterItemMoveAction struct {
	CharacterID     state.CharacterID
	InventoryItemID state.InventoryItemID
	ToSlotIndex     uint32
}

// decodeZoneLayerCharacterItemMoveAction reads what Encode wrote.
func decodeZoneLayerCharacterItemMoveAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterItemMoveAction, error) {
	action := ZoneLayerCharacterItemMoveAction{
		CharacterID:     reader.Uint[state.CharacterID](),
		InventoryItemID: reader.Uint[state.InventoryItemID](),
		ToSlotIndex:     reader.Uint[uint32](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterItemMoveAction) ID() sim.ActionID {
	return ZoneLayerCharacterItemMoveActionID
}

func (action ZoneLayerCharacterItemMoveAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterItemMoveAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterItemMoveAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply moves the stack.
func (action ZoneLayerCharacterItemMoveAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	_ *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	zoneLayerState.MoveCharacterInventoryItem(
		action.CharacterID, action.InventoryItemID, int(action.ToSlotIndex),
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterItemMoveAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(action.InventoryItemID))
	writer.Uvarint(uint64(action.ToSlotIndex))
}
