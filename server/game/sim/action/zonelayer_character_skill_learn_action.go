package action

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
	"github.com/huykingsofm/project-b/shared/logging"
)

// ZoneLayerCharacterSkillLearnAction is a character learning the skill that a stack of its
// inventory teaches (item_table.go): the skill, with the numbers of `<species>.skill.<name>.*`,
// goes to the first empty slot of its skills, with the modifiers that the configuration gives the
// item (`item.<name>.modifiers`) for as long as it has it, and the stack stays in the inventory. It
// does nothing when the character holds no such stack, the item teaches no skill, the stack already
// taught one, the character owns a skill of the kind, or no slot is empty; a skill that the game
// does not have yet is logged.
type ZoneLayerCharacterSkillLearnAction struct {
	CharacterID     state.CharacterID
	InventoryItemID state.InventoryItemID
}

// decodeZoneLayerCharacterSkillLearnAction reads what Encode wrote.
func decodeZoneLayerCharacterSkillLearnAction(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterSkillLearnAction, error) {
	action := ZoneLayerCharacterSkillLearnAction{
		CharacterID:     reader.Uint[state.CharacterID](),
		InventoryItemID: reader.Uint[state.InventoryItemID](),
	}
	return action, reader.Err()
}

func (action ZoneLayerCharacterSkillLearnAction) ID() sim.ActionID {
	return ZoneLayerCharacterSkillLearnActionID
}

func (action ZoneLayerCharacterSkillLearnAction) Priority() int16 { return PriorityIntent }

func (action ZoneLayerCharacterSkillLearnAction) Actor() any { return action.CharacterID }

// Clone returns the action itself: it holds only values.
func (action ZoneLayerCharacterSkillLearnAction) Clone() sim.Action[*zonelayerstate.State] {
	return action
}

// Apply teaches the skill.
func (action ZoneLayerCharacterSkillLearnAction) Apply(
	_ *sim.Context, zoneLayerState *zonelayerstate.State,
	registry *sim.ActionRegistry[*zonelayerstate.State], _ *sim.Plan[*zonelayerstate.State],
) {
	character, found := zoneLayerState.CharacterByID(action.CharacterID)
	if !found {
		return
	}
	inventory := character.Inventory()
	index, held := inventory.SlotIndexOf(action.InventoryItemID)
	if !held {
		return
	}
	slot, _ := inventory.Slot(index)
	kind, known := itemKindsByID[slot.ItemID()]
	definition, defined := characterDefinitionsBySpecies[character.Species()]
	if !known || kind.skillName == "" || !defined {
		return
	}
	skill, made := NewSkill(kind.skillName, definition.configPrefix, registry.Config())
	if !made {
		logging.Warn("action: the item teaches a skill that is none, it is not learned",
			"item", kind.name, "skill", kind.skillName)
		return
	}
	zoneLayerState.LearnCharacterSkill(
		action.CharacterID, action.InventoryItemID, skill,
		itemModifiersOf(kind.name, registry.Config()),
	)
}

// Encode writes the fields of the action, not its ID: EncodeAction writes the ID first.
func (action ZoneLayerCharacterSkillLearnAction) Encode(writer *binary.Writer) {
	writer.Uvarint(uint64(action.CharacterID))
	writer.Uvarint(uint64(action.InventoryItemID))
}
