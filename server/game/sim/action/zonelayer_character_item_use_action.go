package action

import (
	"github.com/huykingsofm/project-b/platform/config"
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterItemUseAction is a living character using one item of a stack of its
// inventory: the item is taken off the stack, does what its kind does (item_table.go), and the kind
// cannot be used again for `item.<name>.cooldown_milliseconds`. It does nothing when the character
// is dead, holds no such stack, the item is not one that is used, or the kind is not ready yet.
type ZoneLayerCharacterItemUseAction struct {
	CharacterID     state.CharacterID
	InventoryItemID state.InventoryItemID
}

// decodeZoneLayerCharacterItemUseAction reads what Encode wrote.
func decodeZoneLayerCharacterItemUseAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterItemUseAction, error) {
	action := ZoneLayerCharacterItemUseAction{
		CharacterID:     reader.Uint[state.CharacterID](),
		InventoryItemID: reader.Uint[state.InventoryItemID](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterItemUseAction) ID() sim.ActionID {
	return ZoneLayerCharacterItemUseActionID
}

func (action ZoneLayerCharacterItemUseAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterItemUseAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterItemUseAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply uses the item.
func (action ZoneLayerCharacterItemUseAction) Apply(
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
	if !known || kind.use == nil {
		return
	}
	configuration := registry.Config()
	cooldown := config.Lazy(
		configuration, "item."+kind.name+".cooldown_milliseconds", parseItemNumber, 0,
	)
	if zoneLayerState.ConsumeCharacterItem(
		action.CharacterID, action.InventoryItemID, uint64(cooldown),
	) {
		kind.use.apply(zoneLayerState, action.CharacterID, kind.name, configuration)
	}
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterItemUseAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(action.InventoryItemID))
}
