package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterItemSplitAction is a character taking Count items off a stack of its
// inventory, fewer than the stack holds, to the empty slot ToSlotIndex: they become a stack with a
// new ID. It does nothing when the stack, the count or the slot is not so.
type ZoneLayerCharacterItemSplitAction struct {
	CharacterID     state.CharacterID
	InventoryItemID state.InventoryItemID
	Count           uint32
	ToSlotIndex     uint32
}

// decodeZoneLayerCharacterItemSplitAction reads what Encode wrote.
func decodeZoneLayerCharacterItemSplitAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterItemSplitAction, error) {
	action := ZoneLayerCharacterItemSplitAction{
		CharacterID:     reader.Uint[state.CharacterID](),
		InventoryItemID: reader.Uint[state.InventoryItemID](),
		Count:           reader.Uint[uint32](),
		ToSlotIndex:     reader.Uint[uint32](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterItemSplitAction) ID() sim.ActionID {
	return ZoneLayerCharacterItemSplitActionID
}

func (action ZoneLayerCharacterItemSplitAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterItemSplitAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterItemSplitAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply splits the stack.
func (action ZoneLayerCharacterItemSplitAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	_ *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	zoneLayerState.SplitCharacterInventoryItem(
		action.CharacterID, action.InventoryItemID, action.Count, int(action.ToSlotIndex),
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterItemSplitAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(action.InventoryItemID))
	writer.Uvarint(uint64(action.Count))
	writer.Uvarint(uint64(action.ToSlotIndex))
}
