package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterSkillSlotMoveCommand puts the skill that a stack taught the character in
// another slot of its skills.
type ZoneLayerCharacterSkillSlotMoveCommand struct {
	CharacterID     state.CharacterID
	InventoryItemID state.InventoryItemID
	ToSlotIndex     uint32
}

// decodeZoneLayerCharacterSkillSlotMoveCommand reads what Encode wrote.
func decodeZoneLayerCharacterSkillSlotMoveCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterSkillSlotMoveCommand, error) {
	command := ZoneLayerCharacterSkillSlotMoveCommand{
		CharacterID:     reader.Uint[state.CharacterID](),
		InventoryItemID: reader.Uint[state.InventoryItemID](),
		ToSlotIndex:     reader.Uint[uint32](),
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterSkillSlotMoveCommand) ID() sim.CommandID {
	return ZoneLayerCharacterSkillSlotMoveCommandID
}

func (
	command ZoneLayerCharacterSkillSlotMoveCommand,
) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterSkillSlotMoveAction{
			CharacterID:     command.CharacterID,
			InventoryItemID: command.InventoryItemID,
			ToSlotIndex:     command.ToSlotIndex,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterSkillSlotMoveCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Uvarint(uint64(command.InventoryItemID))
	writer.Uvarint(uint64(command.ToSlotIndex))
	return nil
}
