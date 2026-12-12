package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterItemEquipAction is a character wearing a stack of its inventory: the item goes
// to the slot of equipment of its kind (item_table.go) with the modifiers that the configuration
// gives it (`item.<name>.modifiers`), and what the slot held goes to the slot of the inventory that
// the item left. It does nothing when the character holds no such stack or the item is no
// equipment.
type ZoneLayerCharacterItemEquipAction struct {
	CharacterID     state.CharacterID
	InventoryItemID state.InventoryItemID
}

// decodeZoneLayerCharacterItemEquipAction reads what Encode wrote.
func decodeZoneLayerCharacterItemEquipAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterItemEquipAction, error) {
	action := ZoneLayerCharacterItemEquipAction{
		CharacterID:     reader.Uint[state.CharacterID](),
		InventoryItemID: reader.Uint[state.InventoryItemID](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterItemEquipAction) ID() sim.ActionID {
	return ZoneLayerCharacterItemEquipActionID
}

func (action ZoneLayerCharacterItemEquipAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterItemEquipAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterItemEquipAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply puts the item on.
func (action ZoneLayerCharacterItemEquipAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	character, found := zoneLayerState.CharacterByID(action.CharacterID)
	if !found || character.Health() <= 0 {
		return
	}
	breakCharacterActivitiesByOtherAction(
		context, registry.Config(), zoneLayerState, action.CharacterID,
	)
	inventory := character.Inventory()
	index, held := inventory.SlotIndexOf(action.InventoryItemID)
	if !held {
		return
	}
	slot, _ := inventory.Slot(index)
	kind, known := itemKindsByID[slot.ItemID()]
	if !known || kind.group != state.EquipmentItemGroup {
		return
	}
	zoneLayerState.EquipCharacterItem(
		action.CharacterID, action.InventoryItemID, kind.equipmentSlot,
		itemModifiersOf(kind.name, registry.Config()),
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterItemEquipAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(action.InventoryItemID))
}
