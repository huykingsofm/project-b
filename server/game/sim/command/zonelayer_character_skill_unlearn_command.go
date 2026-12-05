package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterSkillUnlearnCommand stops learning the skill that a stack of the inventory of
// the character taught it.
type ZoneLayerCharacterSkillUnlearnCommand struct {
	CharacterID     state.CharacterID
	InventoryItemID state.InventoryItemID
}

// decodeZoneLayerCharacterSkillUnlearnCommand reads what Encode wrote.
func decodeZoneLayerCharacterSkillUnlearnCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterSkillUnlearnCommand, error) {
	command := ZoneLayerCharacterSkillUnlearnCommand{
		CharacterID:     reader.Uint[state.CharacterID](),
		InventoryItemID: reader.Uint[state.InventoryItemID](),
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterSkillUnlearnCommand) ID() sim.CommandID {
	return ZoneLayerCharacterSkillUnlearnCommandID
}

func (
	command ZoneLayerCharacterSkillUnlearnCommand,
) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterSkillUnlearnAction{
			CharacterID:     command.CharacterID,
			InventoryItemID: command.InventoryItemID,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterSkillUnlearnCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Uvarint(uint64(command.InventoryItemID))
	return nil
}
