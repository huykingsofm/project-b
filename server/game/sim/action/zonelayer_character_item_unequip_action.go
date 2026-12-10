package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterItemUnequipAction is a character taking off what it wears in the slot of
// equipment SlotIndex: it goes to the first empty slot of its inventory, without its modifiers. It
// does nothing when the slot is empty or no slot, or the inventory has no empty slot.
type ZoneLayerCharacterItemUnequipAction struct {
	CharacterID state.CharacterID
	SlotIndex   uint32
}

// decodeZoneLayerCharacterItemUnequipAction reads what Encode wrote.
func decodeZoneLayerCharacterItemUnequipAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterItemUnequipAction, error) {
	action := ZoneLayerCharacterItemUnequipAction{
		CharacterID: reader.Uint[state.CharacterID](),
		SlotIndex:   reader.Uint[uint32](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterItemUnequipAction) ID() sim.ActionID {
	return ZoneLayerCharacterItemUnequipActionID
}

func (action ZoneLayerCharacterItemUnequipAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterItemUnequipAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterItemUnequipAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply takes the item off.
func (action ZoneLayerCharacterItemUnequipAction) Apply(
	context *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	if character, found := zoneLayerState.CharacterByID(action.CharacterID); !found ||
		character.Health() <= 0 {
		return
	}
	breakCharacterActivitiesByOtherAction(
		context, registry.Config(), zoneLayerState, action.CharacterID,
	)
	zoneLayerState.UnequipCharacterItem(action.CharacterID, int(action.SlotIndex))
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterItemUnequipAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(action.SlotIndex))
}
