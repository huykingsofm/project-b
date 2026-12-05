package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterUsableItemSlotSetAction is a character naming a kind of item that it uses in
// the slot SlotIndex of those items, or none with an ItemID of 0; the items stay in its inventory.
// It does nothing when the slot is no slot or the kind is not one that is used (item_table.go).
type ZoneLayerCharacterUsableItemSlotSetAction struct {
	CharacterID state.CharacterID
	SlotIndex   uint32
	ItemID      state.ItemID
}

// decodeZoneLayerCharacterUsableItemSlotSetAction reads what Encode wrote.
func decodeZoneLayerCharacterUsableItemSlotSetAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterUsableItemSlotSetAction, error) {
	action := ZoneLayerCharacterUsableItemSlotSetAction{
		CharacterID: reader.Uint[state.CharacterID](),
		SlotIndex:   reader.Uint[uint32](),
		ItemID:      reader.Uint[state.ItemID](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterUsableItemSlotSetAction) ID() sim.ActionID {
	return ZoneLayerCharacterUsableItemSlotSetActionID
}

func (action ZoneLayerCharacterUsableItemSlotSetAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterUsableItemSlotSetAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterUsableItemSlotSetAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply names the kind in the slot.
func (action ZoneLayerCharacterUsableItemSlotSetAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	_ *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	if kind, known := itemKindsByID[action.ItemID]; action.ItemID != 0 &&
		(!known || kind.use == nil) {
		return
	}
	zoneLayerState.SetCharacterUsableItemSlot(
		action.CharacterID, int(action.SlotIndex), action.ItemID,
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterUsableItemSlotSetAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(action.SlotIndex))
	writer.Uvarint(uint64(action.ItemID))
}
