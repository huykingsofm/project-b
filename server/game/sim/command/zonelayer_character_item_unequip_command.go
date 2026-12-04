package command

import (
	"github.com/huykingsofm/project-b/platform/sim"
	"github.com/huykingsofm/project-b/server/game/sim/action"
	"github.com/huykingsofm/project-b/server/game/sim/state"
	zonelayerstate "github.com/huykingsofm/project-b/server/game/sim/state/zonelayer"
	"github.com/huykingsofm/project-b/shared/codec"
	"github.com/huykingsofm/project-b/shared/codec/binary"
)

// ZoneLayerCharacterItemUnequipCommand takes off what the character wears in the slot of equipment
// SlotIndex, to the first empty slot of its inventory.
type ZoneLayerCharacterItemUnequipCommand struct {
	CharacterID state.CharacterID
	SlotIndex   uint32
}

// decodeZoneLayerCharacterItemUnequipCommand reads what Encode wrote.
func decodeZoneLayerCharacterItemUnequipCommand(
	reader *binary.Reader, _ codec.Version,
) (ZoneLayerCharacterItemUnequipCommand, error) {
	command := ZoneLayerCharacterItemUnequipCommand{
		CharacterID: reader.Uint[state.CharacterID](),
		SlotIndex:   reader.Uint[uint32](),
	}
	return command, reader.Err()
}

func (ZoneLayerCharacterItemUnequipCommand) ID() sim.CommandID {
	return ZoneLayerCharacterItemUnequipCommandID
}

func (
	command ZoneLayerCharacterItemUnequipCommand,
) Translate() []sim.Action[*zonelayerstate.State] {
	return []sim.Action[*zonelayerstate.State]{
		action.ZoneLayerCharacterItemUnequipAction{
			CharacterID: command.CharacterID, SlotIndex: command.SlotIndex,
		},
	}
}

// Encode writes the fields of the command, not its ID: sim.EncodeCommand writes the ID first.
func (command ZoneLayerCharacterItemUnequipCommand) Encode(writer *binary.Writer) error {
	writer.Uvarint(uint64(command.CharacterID))
	writer.Uvarint(uint64(command.SlotIndex))
	return nil
}
