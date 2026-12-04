package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterSkillSlotMoveAction is a character putting the skill that a stack taught it in
// the slot of its skills ToSlotIndex, and what that slot held in the slot that the skill left. It
// does nothing when the stack taught no skill that it has, or the slot is no slot or its own.
type ZoneLayerCharacterSkillSlotMoveAction struct {
	CharacterID     state.CharacterID
	InventoryItemID state.InventoryItemID
	ToSlotIndex     uint32
}

// decodeZoneLayerCharacterSkillSlotMoveAction reads what Encode wrote.
func decodeZoneLayerCharacterSkillSlotMoveAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterSkillSlotMoveAction, error) {
	action := ZoneLayerCharacterSkillSlotMoveAction{
		CharacterID:     reader.Uint[state.CharacterID](),
		InventoryItemID: reader.Uint[state.InventoryItemID](),
		ToSlotIndex:     reader.Uint[uint32](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterSkillSlotMoveAction) ID() sim.ActionID {
	return ZoneLayerCharacterSkillSlotMoveActionID
}

func (action ZoneLayerCharacterSkillSlotMoveAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterSkillSlotMoveAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterSkillSlotMoveAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply moves the skill.
func (action ZoneLayerCharacterSkillSlotMoveAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	_ *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	zoneLayerState.MoveCharacterSkillSlot(
		action.CharacterID, action.InventoryItemID, int(action.ToSlotIndex),
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterSkillSlotMoveAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(action.InventoryItemID))
	writer.Uvarint(uint64(action.ToSlotIndex))
}
