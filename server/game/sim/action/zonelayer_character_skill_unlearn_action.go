package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterSkillUnlearnAction is a character no longer learning the skill that a stack of
// its inventory taught it: the skill leaves its slot, with the modifiers of the stack, and the
// stack can be taught again or deleted. It does nothing when the stack taught no skill that it has.
type ZoneLayerCharacterSkillUnlearnAction struct {
	CharacterID     state.CharacterID
	InventoryItemID state.InventoryItemID
}

// decodeZoneLayerCharacterSkillUnlearnAction reads what Encode wrote.
func decodeZoneLayerCharacterSkillUnlearnAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterSkillUnlearnAction, error) {
	action := ZoneLayerCharacterSkillUnlearnAction{
		CharacterID:     reader.Uint[state.CharacterID](),
		InventoryItemID: reader.Uint[state.InventoryItemID](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterSkillUnlearnAction) ID() sim.ActionID {
	return ZoneLayerCharacterSkillUnlearnActionID
}

func (action ZoneLayerCharacterSkillUnlearnAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterSkillUnlearnAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterSkillUnlearnAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply takes the skill away.
func (action ZoneLayerCharacterSkillUnlearnAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	_ *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	zoneLayerState.UnlearnCharacterSkill(action.CharacterID, action.InventoryItemID)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterSkillUnlearnAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(action.InventoryItemID))
}
